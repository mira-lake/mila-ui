package slider

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RangeSlider sets two ordered caller-owned endpoints on one precision
// monochrome track with twin hollow ring thumbs and a single active value
// bubble. Keyboard Tab visits both endpoints as separate RoleSlider controls
// inside a RoleGroup, and neither endpoint can cross the other. Overlapping
// thumbs disambiguate cleanly on the first effective directional drag movement.
func RangeSlider(low, high *ui.Signal[float64], minVal, maxVal float64, o Options) ui.Element {
	c := ui.Current()
	readMin, minDyn := optFloat64(minVal, o.MinFunc)
	readMax, maxDyn := optFloat64(maxVal, o.MaxFunc)
	readStep, stepDyn := optFloat64(o.Step, o.StepFunc)
	readMarks, marksDyn := optMarks(o.Marks, o.MarksFunc)
	readLabel, _ := readers.Option(o.Label, o.LabelFunc)
	readDis, _ := readers.Option(o.Disabled, o.DisabledFunc)
	readHideBubble, _ := readers.Option(o.HideBubble, o.HideBubbleFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	initMin, initMax, initStep := ui.Untrack(readMin), ui.Untrack(readMax), ui.Untrack(readStep)
	initMarks := readers.UntrackValue(readMarks)
	checkSliderBoundsValues(initMin, initMax, initStep, initMarks)

	readLowSig, lowSigDyn, lowFallback := resolveFloatSignal(low, o.LowFunc, initMin)
	readHighSig, highSigDyn, highFallback := resolveFloatSignal(high, o.HighFunc, initMax)

	readFormat := func() func(float64) string {
		if o.FormatBubbleFunc != nil {
			return o.FormatBubbleFunc()
		}
		return o.FormatBubble
	}

	var group ui.Element
	sliderLayout(readMin, readMax, readMarks, marksDyn, o, func(track ui.Element) {
		// Apply component-managed Disabled on the enclosing track wrapper so
		// dynamic DisabledFunc updates never clear caller-chained group.Disabled(true).
		applyConditionalDisabled(track, o.Disabled, o.DisabledFunc)

		group = ui.Box().
			Role(ui.RoleGroup).
			DimDisabled(false)

		bindLabel(group, o.Label, o.LabelFunc)
		if o.OnChange != nil {
			group.OnChange(o.OnChange)
		}

		probe := observeSlider(group, readDis)
		rtlReader := mount.WatchRTL(c, group, func(bool) {
			group.Repaint()
		})
		inView := group.InView(ui.InViewOptions{})
		groupSize := group.Size()
		winActive := c.WindowActive()
		winHidden := c.WindowHidden()
		winSize := c.Size()
		paintutil.RepaintOnWindowState(group)

		var hoverAnim, activeAnim [2]*ui.Animated
		for k := range 2 {
			hoverAnim[k] = ui.NewAnimated(0, precisionThumbAnim)
			activeAnim[k] = ui.NewAnimated(0, precisionThumbAnim)
		}
		readers.WatchSnapshot(func() [4]float32 {
			return [4]float32{
				hoverAnim[0].Get(), activeAnim[0].Get(),
				hoverAnim[1].Get(), activeAnim[1].Get(),
			}
		}, func(_, _ [4]float32) {
			group.Repaint()
		})

		pressedSig := ui.NewSignal(false).OwnedWrite()
		dragKnobSig := ui.NewSignal(-1).OwnedWrite()
		pointerFocusedKnob := ui.NewSignal(-1).OwnedWrite()
		var hoveredSig [2]*ui.Signal[bool]
		hoveredSig[0] = ui.NewSignal(false).OwnedWrite()
		hoveredSig[1] = ui.NewSignal(false).OwnedWrite()
		keyStepRevSig := ui.NewSignal(uint64(0)).OwnedWrite()
		rebindRevSig := ui.NewSignal(uint64(0)).OwnedWrite()

		var (
			drag                slidercore.RangeDrag
			activeDrag          bool
			dragHit             int
			pressLocalX         float32
			dragLowOwner        *ui.Signal[float64]
			dragHighOwner       *ui.Signal[float64]
			dragMin             float64
			dragMax             float64
			dragStep            float64
			hasLastOwnPair      bool
			lastOwnLow          float64
			lastOwnHigh         float64
			lastLowOwner        = ui.Untrack(readLowSig)
			lastHighOwner       = ui.Untrack(readHighSig)
			seenInView          bool
			pendingKeyStep      bool
			keyStepAt           time.Time
			pendingRotated      bool
			knobs               [2]ui.Element
			focusingFromPointer bool
			watchInitialized    bool
			normPostGen         uint64
			alive               = true
		)
		ui.OnCleanup(func() {
			alive = false
			normPostGen++
		})

		isDisabled := func() bool {
			return ui.Untrack(readDis) || probe.IsDisabledSync()
		}

		curScale := func() (float64, float64, float64) {
			return ui.Untrack(readMin), ui.Untrack(readMax), ui.Untrack(readStep)
		}

		curInset := func() float32 {
			return paintutil.NativeSpace(probe.Tokens().Peek(), 2.5)
		}

		retireDrag := func() {
			if activeDrag || drag.Knob() >= 0 || drag.KeyClaimed() {
				activeDrag = false
				dragLowOwner = nil
				dragHighOwner = nil
				drag.Reset()
				pressedSig.Set(false)
				dragKnobSig.Set(-1)
			}
		}

		applyPair := func(loSig, hiSig *ui.Signal[float64], nextLow, nextHigh float64) bool {
			if loSig == nil || hiSig == nil {
				return false
			}
			curLow, curHigh := loSig.Peek(), hiSig.Peek()
			lowChanged := !slidercore.SameFloat(curLow, nextLow)
			highChanged := !slidercore.SameFloat(curHigh, nextHigh)
			if !lowChanged && !highChanged {
				return false
			}
			lastOwnLow, lastOwnHigh = nextLow, nextHigh
			hasLastOwnPair = true
			if lowChanged {
				loSig.Set(nextLow)
			}
			if highChanged {
				hiSig.Set(nextHigh)
			}
			group.SetChanged()
			return true
		}

		focusThumb := func(k int) {
			if k < 0 || k > 1 || isDisabled() {
				return
			}
			if knobs[k].Valid() && !ui.Untrack(knobs[k].Focused) {
				focusingFromPointer = true
				pointerFocusedKnob.Set(k)
				knobs[k].Focus()
				focusingFromPointer = false
			}
		}

		handlePointer := func(hit int, ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					if activeDrag {
						retireDrag()
					}
					return
				}
				if isDisabled() {
					return
				}
				loSig, hiSig := ui.Untrack(readLowSig), ui.Untrack(readHighSig)
				lo, hi, st := curScale()
				drag.Reset()
				activeDrag = true
				dragHit = hit
				dragLowOwner = loSig
				dragHighOwner = hiSig
				dragMin, dragMax, dragStep = lo, hi, st
				lx, _, _ := pointerLocalPos(group, ev)
				pressLocalX = lx
				w := group.LayoutBounds().W
				res := drag.Update(slidercore.RangeDragInput{
					Hit:    hit,
					LocalX: lx,
					DragDX: 0,
					Width:  w,
					Inset:  curInset(),
					RTL:    rtlReader.Peek(),
					Low:    loSig.Peek(),
					High:   hiSig.Peek(),
					MinVal: lo,
					MaxVal: hi,
					Step:   st,
				})
				pressedSig.Set(true)
				dragKnobSig.Set(res.ActiveKnob)
				if res.Applied {
					focusThumb(res.ActiveKnob)
					if res.Changed {
						applyPair(loSig, hiSig, res.Low, res.High)
					}
				} else if hit >= 0 {
					// Overlapping grab awaits first effective directional move;
					// retain pointer focus on the pressed knob without editing.
					focusThumb(hit)
				}
				group.Repaint()
			case ui.PointerMove:
				if !activeDrag || drag.KeyClaimed() || ev.Button != 0 {
					return
				}
				if isDisabled() {
					retireDrag()
					return
				}
				loSig, hiSig := ui.Untrack(readLowSig), ui.Untrack(readHighSig)
				lo, hi, st := curScale()
				if loSig != dragLowOwner || hiSig != dragHighOwner || !sameScale(lo, hi, st, dragMin, dragMax, dragStep) {
					retireDrag()
					pendingRotated = true
					rebindRevSig.Set(rebindRevSig.Peek() + 1)
					return
				}
				lx, _, _ := pointerLocalPos(group, ev)
				res := drag.Update(slidercore.RangeDragInput{
					Hit:    dragHit,
					LocalX: lx,
					DragDX: lx - pressLocalX,
					Width:  group.LayoutBounds().W,
					Inset:  curInset(),
					RTL:    rtlReader.Peek(),
					Low:    loSig.Peek(),
					High:   hiSig.Peek(),
					MinVal: lo,
					MaxVal: hi,
					Step:   st,
				})
				dragKnobSig.Set(res.ActiveKnob)
				if res.Applied {
					focusThumb(res.ActiveKnob)
					if res.Changed {
						applyPair(loSig, hiSig, res.Low, res.High)
					}
				}
				group.Repaint()
			case ui.PointerRelease:
				if !activeDrag || ev.Button != 0 {
					retireDrag()
					return
				}
				loSig, hiSig := ui.Untrack(readLowSig), ui.Untrack(readHighSig)
				lo, hi, st := curScale()
				if !drag.KeyClaimed() && !isDisabled() && loSig == dragLowOwner && hiSig == dragHighOwner && sameScale(lo, hi, st, dragMin, dragMax, dragStep) {
					lx, _, _ := pointerLocalPos(group, ev)
					res := drag.Update(slidercore.RangeDragInput{
						Hit:    dragHit,
						LocalX: lx,
						DragDX: lx - pressLocalX,
						Width:  group.LayoutBounds().W,
						Inset:  curInset(),
						RTL:    rtlReader.Peek(),
						Low:    loSig.Peek(),
						High:   hiSig.Peek(),
						MinVal: lo,
						MaxVal: hi,
						Step:   st,
					})
					if res.Applied {
						focusThumb(res.ActiveKnob)
						if res.Changed {
							applyPair(loSig, hiSig, res.Low, res.High)
						}
					}
				} else if loSig != dragLowOwner || hiSig != dragHighOwner || !sameScale(lo, hi, st, dragMin, dragMax, dragStep) {
					pendingRotated = true
					rebindRevSig.Set(rebindRevSig.Peek() + 1)
				}
				retireDrag()
				group.Repaint()
			case ui.PointerCancel:
				retireDrag()
				group.Repaint()
			}
		}

		// Style: width/height reacts to theme spacing and ticks.
		group.Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Shrink(1),
			s.Dynamic(func() s.Attr {
				tok := probe.Tokens().Get()
				lo, hi, st := readMin(), readMax(), readStep()
				ticks := slidercore.TickCount(lo, hi, st)
				height := paintutil.NativeSpace(tok, 5)
				if ticks > 0 {
					height = paintutil.NativeSpace(tok, 7)
				}
				return s.Height(height)
			}),
		)

		group.OnPressOutside(func() {
			if activeDrag {
				retireDrag()
			}
		})

		group.OnPointer(func(ev ui.PointerEvent) {
			// Detect whether KeepFocus was attached on group or ancestor:
			// if an existing focus owner stayed outside group during track press,
			// we still avoid stealing focus only when group.KeepFocus is used?
			// Note: KeepFocus on group already prevents pointerDown from moving
			// focus; only call focusThumb when another thumb or focus target
			// wasn't deliberately held by KeepFocus.
			handlePointer(-1, ev)
		})

		// Detect KeepFocus semantics: if user clicks track while a thumb is already
		// focused and KeepFocus was set on group, observe via Track focus.
		group.Children(func() {
			rail := ui.Box().
				PassThrough(true).
				Style(
					s.Position(s.Absolute),
					s.InsetStart(0),
					s.Top(0),
					s.Dynamic(func() s.Attr {
						tok := probe.Tokens().Get()
						knobW := paintutil.NativeSpace(tok, 5)
						return s.Of(s.InsetEnd(knobW), s.Height(knobW))
					}),
				)
			rail.Children(func() {
				for k := range 2 {
					idx := k
					knob := ui.Box().
						Focusable().
						Role(ui.RoleSlider).
						Orientation(ui.Horizontal).
						FocusRing(false).
						DimDisabled(false)

					knob.Label(func() string {
						return slidercore.RangeKnobLabel(readLabel(), idx)
					})

					knob.Style(
						s.Position(s.Absolute),
						s.Top(0),
						s.Dynamic(func() s.Attr {
							tok := probe.Tokens().Get()
							knobW := paintutil.NativeSpace(tok, 5)
							lo, hi := readMin(), readMax()
							var val float64
							if idx == 0 {
								val = readLowSig().Get()
							} else {
								val = readHighSig().Get()
							}
							frac := slidercore.Fraction(val, lo, hi)
							return s.Of(
								s.Width(knobW),
								s.Height(knobW),
								s.InsetStart(s.Percent(frac*100)),
							)
						}),
					)

					knob.OnHover(func(in bool) {
						hoveredSig[idx].Set(in)
					})
					knob.OnFocus(func(in bool) {
						if in {
							if !focusingFromPointer && pointerFocusedKnob.Peek() == idx {
								pointerFocusedKnob.Set(-1)
							}
						} else {
							if pointerFocusedKnob.Peek() == idx {
								pointerFocusedKnob.Set(-1)
							}
							if activeDrag && !focusingFromPointer {
								retireDrag()
							}
						}
						group.Repaint()
					})
					knob.OnPointer(func(ev ui.PointerEvent) {
						handlePointer(idx, ev)
					})
					knob.OnKey(func(ev ui.KeyEvent) bool {
						if ev.Mods != 0 || isDisabled() {
							return false
						}
						action, ok := sliderKeyAction(ev.Key, rtlReader.Peek())
						if !ok {
							return false
						}
						if pointerFocusedKnob.Peek() == idx {
							pointerFocusedKnob.Set(-1)
						}
						if activeDrag {
							// Keyboard takes ownership of the held thumb and
							// retires residual pointer moves/release until next press.
							drag.MarkKeyClaimed()
							pressedSig.Set(false)
							dragKnobSig.Set(-1)
						}
						pendingKeyStep = true
						keyStepAt = c.Now()
						keyStepRevSig.Set(keyStepRevSig.Peek() + 1)

						loSig, hiSig := ui.Untrack(readLowSig), ui.Untrack(readHighSig)
						lo, hi, st := curScale()
						newLow, newHigh, changed := slidercore.RangeApplyKey(
							loSig.Peek(), hiSig.Peek(), lo, hi, st, idx, action,
						)
						if changed {
							applyPair(loSig, hiSig, newLow, newHigh)
						}
						group.Repaint()
						return true
					})

					knobs[idx] = knob
				}
			})
		})

		// Watch range values, clamp finite out-of-range endpoints, sync access,
		// detect owner swaps and external host writes during drag.
		type rangeAccessSnap struct {
			loSig  *ui.Signal[float64]
			hiSig  *ui.Signal[float64]
			low    float64
			high   float64
			minVal float64
			maxVal float64
			step   float64
		}
		readers.WatchFunc(func() rangeAccessSnap {
			loSig := readLowSig()
			hiSig := readHighSig()
			lo, hi, st := readMin(), readMax(), readStep()
			if minDyn || maxDyn || stepDyn || marksDyn {
				checkSliderBoundsValues(lo, hi, st, readMarks())
			}
			return rangeAccessSnap{
				loSig:  loSig,
				hiSig:  hiSig,
				low:    loSig.Get(),
				high:   hiSig.Get(),
				minVal: lo,
				maxVal: hi,
				step:   st,
			}
		}, func(next, _ rangeAccessSnap) {
			rebound := (lowSigDyn || highSigDyn) && (next.loSig != lastLowOwner || next.hiSig != lastHighOwner)
			if rebound {
				if next.loSig != lastLowOwner && next.loSig == lowFallback {
					lowFallback.Set(next.minVal)
					next.low = next.minVal
				}
				if next.hiSig != lastHighOwner && next.hiSig == highFallback {
					highFallback.Set(next.maxVal)
					next.high = next.maxVal
				}
				lastLowOwner, lastHighOwner = next.loSig, next.hiSig
				hasLastOwnPair = false
				retireDrag()
				pendingRotated = true
				rebindRevSig.Set(rebindRevSig.Peek() + 1)
			} else if activeDrag && !sameScale(next.minVal, next.maxVal, next.step, dragMin, dragMax, dragStep) {
				retireDrag()
				pendingRotated = true
				rebindRevSig.Set(rebindRevSig.Peek() + 1)
			}

			// Clamp finite out-of-range or inverted endpoints at mount so initial
			// construction never exposes out-of-range values. After mount, defer
			// cross-endpoint inversion clamping to c.Post so sequential host writes
			// (low.Set(45); high.Set(85)) do not clobber each other mid-update.
			curLow, curHigh := next.low, next.high
			if !math.IsNaN(curLow) && !math.IsNaN(curHigh) {
				clampedLow, clampedHigh := slidercore.NormalizeRange(curLow, curHigh, next.minVal, next.maxVal)
				if !watchInitialized {
					if !slidercore.SameFloat(clampedLow, curLow) {
						curLow = clampedLow
						next.loSig.Set(clampedLow)
					}
					if !slidercore.SameFloat(clampedHigh, curHigh) {
						curHigh = clampedHigh
						next.hiSig.Set(clampedHigh)
					}
				} else if !slidercore.SameFloat(clampedLow, curLow) || !slidercore.SameFloat(clampedHigh, curHigh) {
					normPostGen++
					gen := normPostGen
					c.Post(func() {
						if !alive || gen != normPostGen {
							return
						}
						ls, hs := ui.Untrack(readLowSig), ui.Untrack(readHighSig)
						lo, hi, _ := curScale()
						lv, hv := ls.Peek(), hs.Peek()
						if math.IsNaN(lv) || math.IsNaN(hv) {
							return
						}
						nl, nh := slidercore.NormalizeRange(lv, hv, lo, hi)
						if !slidercore.SameFloat(nl, lv) {
							ls.Set(nl)
						}
						if !slidercore.SameFloat(nh, hv) {
							hs.Set(nh)
						}
					})
				} else {
					normPostGen++
				}
			}
			watchInitialized = true

			if !rebound && activeDrag && hasLastOwnPair &&
				(!slidercore.SameFloat(curLow, lastOwnLow) || !slidercore.SameFloat(curHigh, lastOwnHigh)) {
				// External host write while dragging supersedes the held drag.
				retireDrag()
			}
			lastOwnLow, lastOwnHigh = curLow, curHigh
			hasLastOwnPair = true

			normLow, normHigh := slidercore.NormalizeRange(curLow, curHigh, next.minVal, next.maxVal)
			accStep := accessStepFor(next.minVal, next.maxVal, next.step)
			if knobs[0].Valid() {
				knobs[0].Range(next.minVal, next.maxVal, normLow)
				knobs[0].Step(accStep)
			}
			if knobs[1].Valid() {
				knobs[1].Range(next.minVal, next.maxVal, normHigh)
				knobs[1].Step(accStep)
			}
			group.Repaint()
		}, func(a, b rangeAccessSnap) bool {
			return a.loSig == b.loSig && a.hiSig == b.hiSig &&
				slidercore.SameFloat(a.low, b.low) &&
				slidercore.SameFloat(a.high, b.high) &&
				slidercore.SameFloat(a.minVal, b.minVal) &&
				slidercore.SameFloat(a.maxVal, b.maxVal) &&
				slidercore.SameFloat(a.step, b.step)
		})

		// Watch interruptions (disable, hidden, offscreen) to retire active drag.
		interruptInit := false
		readers.WatchSnapshot(func() [3]bool {
			dis := readDis() || probe.Get()
			iv := inView.Get()
			wh := winHidden.Get()
			return [3]bool{dis, iv, wh}
		}, func(st, prev [3]bool) {
			dis, iv, wh := st[0], st[1], st[2]
			if iv {
				seenInView = true
			}
			cut := dis || wh || (seenInView && !iv)
			if cut {
				retireDrag()
			}
			if interruptInit && dis != prev[0] && iv && !wh {
				group.Repaint()
			}
			interruptInit = true
		})

		bubble := newSliderBubbleController(c, group, probe)

		// Watch thumb animations and single active endpoint floating bubble.
		type rangeVisualSnap struct {
			loSig        *ui.Signal[float64]
			hiSig        *ui.Signal[float64]
			low          float64
			high         float64
			minVal       float64
			maxVal       float64
			step         float64
			label        string
			activeThumb  int
			disabled     bool
			visible      bool
			windowActive bool
			reduced      bool
			hideBubble   bool
			pressed      bool
			dragKnob     int
			hovered      [2]bool
			focused      [2]bool
			focusVisible [2]bool
			rtl          bool
			size         ui.Size
			winSize      ui.Size
			tok          *theme.Tokens
			keyStepRev   uint64
			keyStepTick  uint64
			rebindRev    uint64
		}
		visualInit := false
		readers.WatchFunc(func() rangeVisualSnap {
			loSig := readLowSig()
			hiSig := readHighSig()
			lowVal, highVal := loSig.Get(), hiSig.Get()
			lo, hi, st := readMin(), readMax(), readStep()
			dis := readDis() || probe.Get()
			iv := inView.Get()
			wh := winHidden.Get()
			wa := winActive.Get()
			red := reduced.Get()
			hide := readHideBubble()
			pressed := pressedSig.Get() && !dis && iv && !wh && wa
			dk := dragKnobSig.Get()
			hov := [2]bool{
				hoveredSig[0].Get() && !dis && wa,
				hoveredSig[1].Get() && !dis && wa,
			}
			foc := [2]bool{
				knobs[0].Focused() && !dis && wa,
				knobs[1].Focused() && !dis && wa,
			}
			pfk := pointerFocusedKnob.Get()
			fvis := [2]bool{
				knobs[0].FocusVisible() && pfk != 0 && !dis && wa,
				knobs[1].FocusVisible() && pfk != 1 && !dis && wa,
			}
			rtl := rtlReader.Get()
			sz := groupSize.Get()
			ws := winSize.Get()
			tok := probe.Tokens().Get()
			ksRev := keyStepRevSig.Get()
			ksTick := bubble.keyStepTickSig.Get()
			rbRev := rebindRevSig.Get()

			activeThumb := slidercore.RangeActiveThumb(bubble.core.LastThumbIdx(), pressed, dk, foc[0], foc[1])
			normLow, normHigh := slidercore.NormalizeRange(lowVal, highVal, lo, hi)
			activeVal := normLow
			if activeThumb == 1 {
				activeVal = normHigh
			}
			var label string
			if !hide && !dis {
				formatFn := readFormat()
				label = slidercore.FormatBubbleValue(activeVal, lo, hi, st, formatFn)
			}
			return rangeVisualSnap{
				loSig:        loSig,
				hiSig:        hiSig,
				low:          normLow,
				high:         normHigh,
				minVal:       lo,
				maxVal:       hi,
				step:         st,
				label:        label,
				activeThumb:  activeThumb,
				disabled:     dis,
				visible:      iv && !wh,
				windowActive: wa,
				reduced:      red,
				hideBubble:   hide,
				pressed:      pressed,
				dragKnob:     dk,
				hovered:      hov,
				focused:      foc,
				focusVisible: fvis,
				rtl:          rtl,
				size:         sz,
				winSize:      ws,
				tok:          tok,
				keyStepRev:   ksRev,
				keyStepTick:  ksTick,
				rebindRev:    rbRev,
			}
		}, func(vs, prev rangeVisualSnap) {
			ksFired := pendingKeyStep
			ksAt := keyStepAt
			pendingKeyStep = false

			rotated := pendingRotated
			pendingRotated = false

			inset := paintutil.NativeSpace(vs.tok, 2.5)
			cyOffset := inset
			activeVal := vs.low
			if vs.activeThumb == 1 {
				activeVal = vs.high
			}
			visFrac := slidercore.VisualFraction(activeVal, vs.minVal, vs.maxVal, vs.rtl)
			localX := slidercore.ThumbCenterX(0, vs.size.Width, inset, visFrac)
			pal := resolvePrecisionPalette(vs.tok, vs.tok.Native, vs.disabled)

			anyFocusVis := vs.focusVisible[0] || vs.focusVisible[1]
			anyFocus := vs.focused[0] || vs.focused[1]

			bf := bubble.update(bubbleUpdateInput{
				now:          c.Now(),
				hideBubble:   vs.hideBubble,
				reduced:      vs.reduced,
				disabled:     vs.disabled,
				visible:      vs.visible,
				windowActive: vs.windowActive,
				rotated:      rotated,
				pressed:      vs.pressed,
				focusVisible: anyFocusVis,
				hasFocus:     anyFocus,
				keyStepFired: ksFired,
				keyStepAt:    ksAt,
				value:        activeVal,
				minVal:       vs.minVal,
				maxVal:       vs.maxVal,
				step:         vs.step,
				thumbIdx:     vs.activeThumb,
				localX:       localX,
				cy:           cyOffset,
				label:        vs.label,
				tok:          vs.tok,
				pal:          pal,
			})

			for k := range 2 {
				kPressed := vs.pressed && vs.activeThumb == k
				hoverTarget := float32(0)
				if vs.hovered[k] || kPressed {
					hoverTarget = 1
				}
				activeTarget := float32(0)
				if kPressed || vs.focusVisible[k] {
					activeTarget = 1
				}
				if bf.Still || rotated {
					if hoverAnim[k].Peek() != hoverTarget || !ui.Untrack(hoverAnim[k].Settled) {
						hoverAnim[k].Jump(hoverTarget)
					}
					if activeAnim[k].Peek() != activeTarget || !ui.Untrack(activeAnim[k].Settled) {
						activeAnim[k].Jump(activeTarget)
					}
				} else {
					if hoverAnim[k].Target() != hoverTarget {
						hoverAnim[k].Animate(hoverTarget, precisionThumbAnim)
					}
					if activeAnim[k].Target() != activeTarget {
						activeAnim[k].Animate(activeTarget, precisionThumbAnim)
					}
				}
			}
			needRepaint := visualInit && (!slidercore.SameFloat(vs.low, prev.low) ||
				!slidercore.SameFloat(vs.high, prev.high) ||
				!slidercore.SameFloat(vs.minVal, prev.minVal) ||
				!slidercore.SameFloat(vs.maxVal, prev.maxVal) ||
				!slidercore.SameFloat(vs.step, prev.step) ||
				vs.disabled != prev.disabled ||
				vs.windowActive != prev.windowActive ||
				vs.pressed != prev.pressed ||
				vs.dragKnob != prev.dragKnob ||
				vs.hovered != prev.hovered ||
				vs.focused != prev.focused ||
				vs.focusVisible != prev.focusVisible ||
				vs.rtl != prev.rtl ||
				vs.tok != prev.tok ||
				rotated)
			visualInit = true
			if needRepaint && vs.visible {
				group.Repaint()
			}
		}, nil)

		group.Draw(func(p *ui.Painter, r ui.Rect) {
			if winHidden.Peek() || !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			drawDis := ui.Untrack(readDis) || p.Disabled()
			tok := paintutil.PaintTokens(probe.Tokens().Base.Peek(), p.Theme())
			pal := resolvePrecisionPalette(tok, p.Theme(), drawDis)
			lo, hi, st := curScale()
			loVal := ui.Untrack(readLowSig).Peek()
			hiVal := ui.Untrack(readHighSig).Peek()
			normLow, normHigh := slidercore.NormalizeRange(loVal, hiVal, lo, hi)
			rtl := rtlReader.Peek()
			ticks := slidercore.TickCount(lo, hi, st)
			inset := paintutil.NativeSpace(tok, 2.5)
			cy := r.Y + inset

			x0 := slidercore.ThumbCenterX(r.X, r.W, inset, slidercore.VisualFraction(normLow, lo, hi, rtl))
			x1 := slidercore.ThumbCenterX(r.X, r.W, inset, slidercore.VisualFraction(normHigh, lo, hi, rtl))
			paintPrecisionTrack(p, r, inset, cy, pal, ticks, x0, x1)

			wa := winActive.Peek()
			pfk := pointerFocusedKnob.Peek()
			fvis := [2]bool{
				ui.Untrack(knobs[0].FocusVisible) && pfk != 0 && !drawDis && wa,
				ui.Untrack(knobs[1].FocusVisible) && pfk != 1 && !drawDis && wa,
			}
			foc := [2]bool{
				ui.Untrack(knobs[0].Focused) && !drawDis && wa,
				ui.Untrack(knobs[1].Focused) && !drawDis && wa,
			}
			pressed := pressedSig.Peek() && !drawDis && wa
			dk := dragKnobSig.Peek()
			activeThumb := slidercore.RangeActiveThumb(bubble.core.LastThumbIdx(), pressed, dk, foc[0], foc[1])
			lowOnTop := slidercore.RangeLowOnTop(activeThumb, pressed, foc[0], hoveredSig[0].Peek() && !drawDis && wa)

			drawThumb := func(k int, cx float32) {
				h, a := hoverAnim[k].Peek(), activeAnim[k].Peek()
				f := fvis[k]
				if drawDis {
					h, a, f = 0, 0, false
				}
				paintPrecisionThumb(p, cx, cy, h, a, f, pal)
			}
			if lowOnTop {
				drawThumb(1, x1)
				drawThumb(0, x0)
			} else {
				drawThumb(0, x0)
				drawThumb(1, x1)
			}
		})
	})
	return group
}
