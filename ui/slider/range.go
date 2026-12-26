package slider

import (
	"math"
	"slices"
	"sync"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/sliderface"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RangeSlider sets two ordered caller-owned endpoints on one precision
// monochrome track with twin hollow ring thumbs and a single active value
// bubble. Keyboard Tab visits both endpoints as separate RoleSlider controls
// inside a RoleGroup, and neither endpoint can cross the other. Overlapping
// thumbs disambiguate cleanly on the first effective directional drag movement.
func RangeSlider(low, high *ui.Signal[float64], minVal, maxVal float64, o Options) ui.Element {
	c := ui.Current()
	marks := slices.Clone(o.Marks)
	checkSliderBoundsValues(minVal, maxVal, o.Step, marks)

	lowSig := low
	if lowSig == nil {
		lowSig = ui.NewSignal(minVal).OwnedWrite()
	}
	highSig := high
	if highSig == nil {
		highSig = ui.NewSignal(maxVal).OwnedWrite()
	}
	reduced := motion.Reduced()
	ticks := slidercore.TickCount(minVal, maxVal, o.Step)
	accStep := accessStepFor(minVal, maxVal, o.Step)
	heightFactor := float32(5)
	if ticks > 0 {
		heightFactor = 7
	}

	return sliderLayout(minVal, maxVal, marks, o.StartIcon, o.EndIcon, func() (ui.Element, ui.Reader[*theme.Tokens], ui.Reader[bool]) {
		group := ui.Box().
			Role(ui.RoleGroup).
			DimDisabled(false)

		sliderface.BindPropLabel(group, o.Label)
		if o.OnChange != nil {
			group.OnChange(o.OnChange)
		}

		baseTokens := theme.TokensOf()
		tokens := paintutil.ObserveTheme(group)
		disReader, isDisabled := sliderface.ObserveControlDisabled(group)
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
		springInit := false
		readers.WatchFunc(func() uint64 {
			_ = hoverAnim[0].Get()
			_ = activeAnim[0].Get()
			_ = hoverAnim[1].Get()
			_ = activeAnim[1].Get()
			return 0
		}, func(_, _ uint64) {
			if springInit {
				group.Repaint()
			}
			springInit = true
		}, nil)

		pressedSig := ui.NewSignal(false).OwnedWrite()
		dragKnobSig := ui.NewSignal(-1).OwnedWrite()
		pointerFocusedKnob := ui.NewSignal(-1).OwnedWrite()
		var hoveredSig [2]*ui.Signal[bool]
		hoveredSig[0] = ui.NewSignal(false).OwnedWrite()
		hoveredSig[1] = ui.NewSignal(false).OwnedWrite()
		keyStepRevSig := ui.NewSignal(uint64(0)).OwnedWrite()

		var (
			drag                slidercore.RangeDrag
			activeDrag          bool
			dragHit             int
			pressLocalX         float32
			hasLastOwnPair      bool
			lastOwnLow          float64
			lastOwnHigh         float64
			seenInView          bool
			pendingKeyStep      bool
			keyStepAt           time.Time
			knobs               [2]ui.Element
			focusingFromPointer bool
			paintedOnce         bool
			watchInitialized    bool
			normPostGen         uint64
			alive               = true
		)
		ui.OnCleanup(func() {
			alive = false
			normPostGen++
			if pointerFocusedKnob.Peek() >= 0 {
				markRangePointerRemount(c, low, high)
			}
		})

		curInset := func() float32 {
			return paintutil.NativeSpace(tokens.Peek(), 2.5)
		}

		retireDrag := func() {
			if activeDrag || drag.Knob() >= 0 || drag.KeyClaimed() {
				activeDrag = false
				drag.Reset()
				pressedSig.Set(false)
				dragKnobSig.Set(-1)
			}
		}

		applyPair := func(nextLow, nextHigh float64) bool {
			curLow, curHigh := lowSig.Peek(), highSig.Peek()
			lowChanged := !slidercore.SameFloat(curLow, nextLow)
			highChanged := !slidercore.SameFloat(curHigh, nextHigh)
			if !lowChanged && !highChanged {
				return false
			}
			lastOwnLow, lastOwnHigh = nextLow, nextHigh
			hasLastOwnPair = true
			if lowChanged {
				lowSig.Set(nextLow)
			}
			if highChanged {
				highSig.Set(nextHigh)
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
				drag.Reset()
				activeDrag = true
				dragHit = hit
				lx, _, _ := sliderface.PointerLocal(group, ev)
				pressLocalX = lx
				res := drag.Update(slidercore.RangeDragInput{
					Hit:    hit,
					LocalX: lx,
					DragDX: 0,
					Width:  group.LayoutBounds().W,
					Inset:  curInset(),
					RTL:    rtlReader.Peek(),
					Low:    lowSig.Peek(),
					High:   highSig.Peek(),
					MinVal: minVal,
					MaxVal: maxVal,
					Step:   o.Step,
				})
				pressedSig.Set(true)
				dragKnobSig.Set(res.ActiveKnob)
				if res.Applied {
					focusThumb(res.ActiveKnob)
					if res.Changed {
						applyPair(res.Low, res.High)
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
				lx, _, _ := sliderface.PointerLocal(group, ev)
				res := drag.Update(slidercore.RangeDragInput{
					Hit:    dragHit,
					LocalX: lx,
					DragDX: lx - pressLocalX,
					Width:  group.LayoutBounds().W,
					Inset:  curInset(),
					RTL:    rtlReader.Peek(),
					Low:    lowSig.Peek(),
					High:   highSig.Peek(),
					MinVal: minVal,
					MaxVal: maxVal,
					Step:   o.Step,
				})
				dragKnobSig.Set(res.ActiveKnob)
				if res.Applied {
					focusThumb(res.ActiveKnob)
					if res.Changed {
						applyPair(res.Low, res.High)
					}
				}
				group.Repaint()
			case ui.PointerRelease:
				if !activeDrag || ev.Button != 0 {
					retireDrag()
					return
				}
				if !drag.KeyClaimed() && !isDisabled() {
					lx, _, _ := sliderface.PointerLocal(group, ev)
					res := drag.Update(slidercore.RangeDragInput{
						Hit:    dragHit,
						LocalX: lx,
						DragDX: lx - pressLocalX,
						Width:  group.LayoutBounds().W,
						Inset:  curInset(),
						RTL:    rtlReader.Peek(),
						Low:    lowSig.Peek(),
						High:   highSig.Peek(),
						MinVal: minVal,
						MaxVal: maxVal,
						Step:   o.Step,
					})
					if res.Applied {
						focusThumb(res.ActiveKnob)
						if res.Changed {
							applyPair(res.Low, res.High)
						}
					}
				}
				retireDrag()
				group.Repaint()
			case ui.PointerCancel:
				retireDrag()
				group.Repaint()
			}
		}

		group.Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Shrink(1),
			s.Height(func() float32 { return paintutil.NativeSpace(tokens.Get(), heightFactor) }),
		)

		group.OnPressOutside(func() {
			if activeDrag {
				retireDrag()
			}
		})

		group.OnPointer(func(ev ui.PointerEvent) {
			handlePointer(-1, ev)
		})

		knobSpan := func() float32 {
			return paintutil.NativeSpace(tokens.Get(), 5)
		}

		group.Children(func() {
			rail := ui.Box().
				PassThrough(true).
				Style(
					s.Position(s.Absolute),
					s.InsetStart(0),
					s.Top(0),
					s.InsetEnd(knobSpan),
					s.Height(knobSpan),
				)
			rail.Children(func() {
				for k := range 2 {
					idx := k
					sig := lowSig
					if idx == 1 {
						sig = highSig
					}
					knob := ui.Box().
						Focusable().
						Role(ui.RoleSlider).
						Orientation(ui.Horizontal).
						FocusRing(false).
						DimDisabled(false)

					knob.Label(ui.NewMemo(func() string {
						loc := i18n.ResolveLocaleIn(c)
						return slidercore.RangeKnobLabel(
							prop.ReadText(o.Label),
							i18n.TextFor(loc, "sliderRangeMinimum", nil),
							i18n.TextFor(loc, "sliderRangeMaximum", nil),
							idx,
						)
					}).Get)

					knob.Style(
						s.Position(s.Absolute),
						s.Top(0),
						s.Width(knobSpan),
						s.Height(knobSpan),
						s.InsetStart(func() s.Length {
							frac := slidercore.Fraction(sig.Get(), minVal, maxVal)
							return s.Percent(frac * 100)
						}),
					)

					knob.OnHover(func(in bool) {
						hoveredSig[idx].Set(in)
					})
					knob.OnFocus(func(in bool) {
						if in {
							if !focusingFromPointer {
								if !paintedOnce && consumeRangePointerRemount(c, low, high) {
									// Focus rescued during a container remount after a pointer
									// drag (where knobs[k].Focus() enabled focus-visible) must
									// not pop open the floating bubble on the new instance.
									pointerFocusedKnob.Set(idx)
								} else if pointerFocusedKnob.Peek() == idx {
									pointerFocusedKnob.Set(-1)
								}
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
						action, ok := sliderface.KeyAction(ev.Key, rtlReader.Peek())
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

						newLow, newHigh, changed := slidercore.RangeApplyKey(
							lowSig.Peek(), highSig.Peek(), minVal, maxVal, o.Step, idx, action,
						)
						if changed {
							applyPair(newLow, newHigh)
						}
						group.Repaint()
						return true
					})

					knobs[idx] = knob
				}
			})
		})

		// Watch range values, clamp finite out-of-range endpoints, sync access,
		// and retire drag on external host writes (nil equality handles same-batch rejection).
		readers.WatchFunc(func() uint64 {
			loVal, hiVal := lowSig.Get(), highSig.Get()
			h := hashFloat64(14695981039346656037, loVal)
			return hashFloat64(h, hiVal)
		}, func(_, _ uint64) {
			// Clamp finite out-of-range or inverted endpoints at mount so initial
			// construction never exposes out-of-range values. After mount, defer
			// cross-endpoint inversion clamping to c.Post so sequential host writes
			// (low.Set(45); high.Set(85)) do not clobber each other mid-update.
			curLow, curHigh := lowSig.Peek(), highSig.Peek()
			if !math.IsNaN(curLow) && !math.IsNaN(curHigh) {
				clampedLow, clampedHigh := slidercore.NormalizeRange(curLow, curHigh, minVal, maxVal)
				if !watchInitialized {
					if !slidercore.SameFloat(clampedLow, curLow) {
						curLow = clampedLow
						lowSig.Set(clampedLow)
					}
					if !slidercore.SameFloat(clampedHigh, curHigh) {
						curHigh = clampedHigh
						highSig.Set(clampedHigh)
					}
				} else if !slidercore.SameFloat(clampedLow, curLow) || !slidercore.SameFloat(clampedHigh, curHigh) {
					normPostGen++
					gen := normPostGen
					c.Post(func() {
						if !alive || gen != normPostGen {
							return
						}
						lv, hv := lowSig.Peek(), highSig.Peek()
						if math.IsNaN(lv) || math.IsNaN(hv) {
							return
						}
						nl, nh := slidercore.NormalizeRange(lv, hv, minVal, maxVal)
						if !slidercore.SameFloat(nl, lv) {
							lowSig.Set(nl)
						}
						if !slidercore.SameFloat(nh, hv) {
							highSig.Set(nh)
						}
					})
				} else {
					normPostGen++
				}
			}
			watchInitialized = true

			if activeDrag && hasLastOwnPair &&
				(!slidercore.SameFloat(curLow, lastOwnLow) || !slidercore.SameFloat(curHigh, lastOwnHigh)) {
				retireDrag()
			}
			lastOwnLow, lastOwnHigh = curLow, curHigh
			hasLastOwnPair = true

			normLow, normHigh := slidercore.NormalizeRange(curLow, curHigh, minVal, maxVal)
			if knobs[0].Valid() {
				knobs[0].Range(minVal, maxVal, normLow)
				knobs[0].Step(accStep)
			}
			if knobs[1].Valid() {
				knobs[1].Range(minVal, maxVal, normHigh)
				knobs[1].Step(accStep)
			}
			group.Repaint()
		}, nil)

		// Watch interruptions (disable, hidden, offscreen) to retire active drag.
		interruptInit := false
		readers.WatchInt(func() int {
			bits := 0
			if disReader.Get() {
				bits |= 1
			}
			if inView.Get() {
				bits |= 2
			}
			if winHidden.Get() {
				bits |= 4
			}
			return bits
		}, func(bits, prev int) {
			dis, iv, wh := bits&1 != 0, bits&2 != 0, bits&4 != 0
			if iv {
				seenInView = true
			}
			if dis || wh || (seenInView && !iv) {
				retireDrag()
			}
			if interruptInit && (bits&1) != (prev&1) && iv && !wh {
				group.Repaint()
			}
			interruptInit = true
		})

		bubble := newSliderBubbleController(c, group, baseTokens)

		// Watch thumb animations and single active endpoint floating bubble.
		var (
			curLow      float64
			curHigh     float64
			curLabel    string
			curActive   int
			curDis      bool
			curVis      bool
			curWinAct   bool
			curReduced  bool
			curPressed  bool
			curHov      [2]bool
			curFoc      [2]bool
			curFocusVis [2]bool
			curRTL      bool
			curWidth    float32
			visualInit  bool
		)
		readers.WatchFunc(func() uint64 {
			lowVal, highVal := lowSig.Get(), highSig.Get()
			dis := disReader.Get()
			iv := inView.Get()
			wh := winHidden.Get()
			wa := winActive.Get()
			red := reduced.Get()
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
			_ = winSize.Get()
			tokStamp := paintutil.TokenStamp(tokens.Get())
			_ = keyStepRevSig.Get()
			_ = bubble.keyStepTickSig.Get()

			activeThumb := slidercore.RangeActiveThumb(bubble.core.LastThumbIdx(), pressed, dk, foc[0], foc[1])
			normLow, normHigh := slidercore.NormalizeRange(lowVal, highVal, minVal, maxVal)
			activeVal := normLow
			if activeThumb == 1 {
				activeVal = normHigh
			}
			var label string
			if !o.HideBubble && !dis {
				label = slidercore.FormatBubbleValue(activeVal, minVal, maxVal, o.Step, o.FormatBubble)
			}

			curLow = normLow
			curHigh = normHigh
			curLabel = label
			curActive = activeThumb
			curDis = dis
			curVis = iv && !wh
			curWinAct = wa
			curReduced = red
			curPressed = pressed
			curHov = hov
			curFoc = foc
			curFocusVis = fvis
			curRTL = rtl
			curWidth = sz.Width

			h := uint64(14695981039346656037)
			h = hashFloat64(h, normLow)
			h = hashFloat64(h, normHigh)
			h = sliderface.HashMix(h, uint64(dk+2))
			h = sliderface.HashMix(h, sliderface.HashBoolBits(dis, wa, pressed, hov[0], hov[1], foc[0], foc[1], fvis[0], fvis[1], rtl))
			h = sliderface.HashMix(h, tokStamp)
			return h
		}, func(repaintKey, prevKey uint64) {
			ksFired := pendingKeyStep
			ksAt := keyStepAt
			pendingKeyStep = false

			tok := tokens.Peek()
			inset := paintutil.NativeSpace(tok, 2.5)
			activeVal := curLow
			if curActive == 1 {
				activeVal = curHigh
			}
			visFrac := slidercore.VisualFraction(activeVal, minVal, maxVal, curRTL)
			localX := slidercore.ThumbCenterX(0, curWidth, inset, visFrac)
			pal := resolvePrecisionPalette(tok, tok.Native, curDis)

			anyFocusVis := curFocusVis[0] || curFocusVis[1]
			anyFocus := curFoc[0] || curFoc[1]

			bf := bubble.update(bubbleUpdateInput{
				now:          c.Now(),
				hideBubble:   o.HideBubble,
				reduced:      curReduced,
				disabled:     curDis,
				visible:      curVis,
				windowActive: curWinAct,
				pressed:      curPressed,
				focusVisible: anyFocusVis,
				hasFocus:     anyFocus,
				keyStepFired: ksFired,
				keyStepAt:    ksAt,
				value:        activeVal,
				minVal:       minVal,
				maxVal:       maxVal,
				step:         o.Step,
				thumbIdx:     curActive,
				localX:       localX,
				cy:           inset,
				label:        curLabel,
				tok:          tok,
				pal:          pal,
			})

			for k := range 2 {
				kPressed := curPressed && curActive == k
				hoverTarget := float32(0)
				if curHov[k] || kPressed {
					hoverTarget = 1
				}
				activeTarget := float32(0)
				if kPressed || curFocusVis[k] {
					activeTarget = 1
				}
				if bf.Still {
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
			needRepaint := visualInit && repaintKey != prevKey
			visualInit = true
			if needRepaint && curVis {
				group.Repaint()
			}
		}, nil)

		group.Draw(func(p *ui.Painter, r ui.Rect) {
			if !paintedOnce {
				paintedOnce = true
				consumeRangePointerRemount(c, low, high)
			}
			if winHidden.Peek() || !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			drawDis := p.Disabled()
			tok := paintutil.PaintTokens(baseTokens.Peek(), p.Theme())
			pal := resolvePrecisionPalette(tok, p.Theme(), drawDis)
			normLow, normHigh := slidercore.NormalizeRange(lowSig.Peek(), highSig.Peek(), minVal, maxVal)
			rtl := rtlReader.Peek()
			inset := paintutil.NativeSpace(tok, 2.5)
			cy := r.Y + inset

			x0 := slidercore.ThumbCenterX(r.X, r.W, inset, slidercore.VisualFraction(normLow, minVal, maxVal, rtl))
			x1 := slidercore.ThumbCenterX(r.X, r.W, inset, slidercore.VisualFraction(normHigh, minVal, maxVal, rtl))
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

		return group, tokens, disReader
	})
}

type rangePointerRemountKey struct {
	ctx weak.Pointer[ui.Context]
	low weak.Pointer[ui.Signal[float64]]
	hi  weak.Pointer[ui.Signal[float64]]
}

func makeRangePointerRemountKey(c *ui.Context, low, high *ui.Signal[float64]) rangePointerRemountKey {
	k := rangePointerRemountKey{ctx: weak.Make(c)}
	if low != nil {
		k.low = weak.Make(low)
	}
	if high != nil {
		k.hi = weak.Make(high)
	}
	return k
}

var (
	rangePointerRemountMu  sync.Mutex
	rangePointerRemountCtx map[rangePointerRemountKey]struct{}
)

func markRangePointerRemount(c *ui.Context, low, high *ui.Signal[float64]) {
	if c == nil || (low == nil && high == nil) {
		return
	}
	key := makeRangePointerRemountKey(c, low, high)
	rangePointerRemountMu.Lock()
	if rangePointerRemountCtx == nil {
		rangePointerRemountCtx = make(map[rangePointerRemountKey]struct{})
	} else if len(rangePointerRemountCtx) > 8 {
		for k := range rangePointerRemountCtx {
			if k.ctx.Value() == nil ||
				(k.low != (weak.Pointer[ui.Signal[float64]]{}) && k.low.Value() == nil) ||
				(k.hi != (weak.Pointer[ui.Signal[float64]]{}) && k.hi.Value() == nil) {
				delete(rangePointerRemountCtx, k)
			}
		}
	}
	rangePointerRemountCtx[key] = struct{}{}
	rangePointerRemountMu.Unlock()
}

func consumeRangePointerRemount(c *ui.Context, low, high *ui.Signal[float64]) bool {
	if c == nil || (low == nil && high == nil) {
		return false
	}
	key := makeRangePointerRemountKey(c, low, high)
	rangePointerRemountMu.Lock()
	_, ok := rangePointerRemountCtx[key]
	if ok {
		delete(rangePointerRemountCtx, key)
	}
	rangePointerRemountMu.Unlock()
	return ok
}
