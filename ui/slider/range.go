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
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/sliderface"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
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
			KeepFocus().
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
		gate := overlay.TrackAvailability(group, disReader, nil)
		winActive := c.WindowActive()
		winHidden := c.WindowHidden()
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
			if lowChanged {
				lowSig.Set(nextLow)
			}
			if highChanged {
				highSig.Set(nextHigh)
			}
			lastOwnLow, lastOwnHigh = lowSig.Peek(), highSig.Peek()
			hasLastOwnPair = true
			if slidercore.SameFloat(curLow, lastOwnLow) && slidercore.SameFloat(curHigh, lastOwnHigh) {
				return false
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
				// A blur commit belongs to this press even when the thumb hasn't moved.
				lastOwnLow, lastOwnHigh = lowSig.Peek(), highSig.Peek()
				hasLastOwnPair = true
				if !mount.FocusedEnabled(knobs[k], disReader) {
					retireDrag()
				}
			}
		}

		markSelfPress := watchOtherPress(group, func() {
			if activeDrag {
				retireDrag()
			}
		})
		var pointer dragPointer
		handlePointer := func(hit int, ev ui.PointerEvent) {
			press := ev.Kind == ui.PointerPress
			release := ev.Kind == ui.PointerRelease
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 || isDisabled() {
					retireDrag()
					return
				}
				drag.Reset()
				// When both hit boxes cover the press, let the track choose
				// the nearer thumb. Equal endpoints still need a relative grab.
				dragHit = hit
				if low, high := slidercore.NormalizeRange(lowSig.Peek(), highSig.Peek(), minVal, maxVal); hit >= 0 && low != high {
					dragHit = -1
				}
				markSelfPress()
				activeDrag = true
			case ui.PointerMove:
				if ev.Button != 0 {
					return
				}
			case ui.PointerRelease:
				defer retireDrag()
				if ev.Button != 0 {
					return
				}
			case ui.PointerCancel:
				retireDrag()
				group.Repaint()
				return
			default:
				return
			}
			if activeDrag && !press && hasLastOwnPair && (!slidercore.SameFloat(lowSig.Peek(), lastOwnLow) || !slidercore.SameFloat(highSig.Peek(), lastOwnHigh)) {
				retireDrag()
			}
			if !activeDrag || drag.KeyClaimed() {
				return
			}
			if !pointer.sample(ev) {
				return
			}
			w, inset := group.LayoutBounds().W, curInset()
			if isDisabled() || w <= 2*inset {
				retireDrag()
				if press && hit >= 0 {
					focusThumb(hit)
				}
				return
			}
			lx, ly, _ := sliderface.PointerLocal(group, ev)
			if press {
				pointer.offset = 0
				pressLocalX = lx
				pressedSig.Set(true)
			}
			in := slidercore.RangeDragInput{
				Hit: dragHit, LocalX: lx - pointer.offset, DragDX: lx - pressLocalX, Width: w, Inset: inset, RTL: rtlReader.Peek(),
				Low: lowSig.Peek(), High: highSig.Peek(), MinVal: minVal, MaxVal: maxVal, Step: o.Step,
			}
			res := drag.Update(in)
			// While an adjacent pair waits for direction, let the focused thumb
			// own both the pressed state and the bubble.
			if !res.Applied && res.Low != res.High {
				if press && !ui.Untrack(group.FocusWithin) {
					focusThumb(res.ActiveKnob)
				}
				return
			}
			if !release {
				dragKnobSig.Set(res.ActiveKnob)
			}
			if res.Applied {
				focusThumb(res.ActiveKnob)
				if !activeDrag || isDisabled() {
					return
				}
				// A focus change can commit an editor's draft. Hit-test the
				// displayed thumb, then drag relative to its committed value.
				beforeLow, beforeHigh := in.Low, in.High
				in.Low, in.High = lowSig.Peek(), highSig.Peek()
				committed := !slidercore.SameFloat(in.Low, beforeLow) || !slidercore.SameFloat(in.High, beforeHigh)
				if committed {
					res = drag.Update(in)
				}
				if press {
					lo, hi := slidercore.NormalizeRange(beforeLow, beforeHigh, minVal, maxVal)
					center := func(low, high float64) float32 {
						value := low
						if res.ActiveKnob == 1 {
							value = high
						}
						return slidercore.ThumbCenterX(0, w, inset, slidercore.VisualFraction(value, minVal, maxVal, in.RTL))
					}
					if lo < hi && pointer.grab(lx, ly, center(lo, hi), inset) {
						if committed {
							pointer.offset = lx - center(slidercore.NormalizeRange(in.Low, in.High, minVal, maxVal))
						}
						group.Repaint()
						return
					}
				}
				if res.Changed {
					applyPair(res.Low, res.High)
				}
			} else if press && hit >= 0 {
				focusThumb(hit)
			}
			group.Repaint()
		}

		group.Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Shrink(1),
			s.Height(func() float32 { return paintutil.NativeSpace(tokens.Get(), heightFactor) }),
		)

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
							lo, hi := slidercore.NormalizeRange(lowSig.Get(), highSig.Get(), minVal, maxVal)
							value := lo
							if idx == 1 {
								value = hi
							}
							frac := slidercore.Fraction(value, minVal, maxVal)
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
			_, _ = lowSig.Get(), highSig.Get()
			return 0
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
						lowSig.Set(clampedLow)
						curLow = lowSig.Peek()
					}
					if !slidercore.SameFloat(clampedHigh, curHigh) {
						highSig.Set(clampedHigh)
						curHigh = highSig.Peek()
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
				knobs[0].Range(minVal, normHigh, normLow)
				knobs[0].Step(accStep)
			}
			if knobs[1].Valid() {
				knobs[1].Range(normLow, maxVal, normHigh)
				knobs[1].Step(accStep)
			}
			group.Repaint()
		}, nil)

		watchTrackAvailability(group, gate, retireDrag)

		themeStamp := ui.NewMemo(func() uint64 { return paintutil.TokenStamp(tokens.Get()) })
		var bubble *sliderBubbleController
		if !o.HideBubble {
			bubble = newSliderBubbleController(c, group, baseTokens)
		}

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
		lastThumb := func() int {
			if bubble != nil {
				return bubble.core.LastThumbIdx()
			}
			return curActive
		}
		readers.WatchFunc(func() uint64 {
			lowVal, highVal := lowSig.Get(), highSig.Get()
			a := gate.Get()
			dis, iv, wh, wa := a.Disabled, a.InView, a.Hidden, !a.Inactive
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
			tokStamp := themeStamp.Get()
			_ = keyStepRevSig.Get()
			if bubble != nil {
				curWidth = bubble.trackSize.Get().Width
				_ = bubble.windowSize.Get()
				_ = bubble.keyStepTickSig.Get()
			}

			activeThumb := slidercore.RangeActiveThumb(lastThumb(), pressed, dk, foc[0], foc[1])
			normLow, normHigh := slidercore.NormalizeRange(lowVal, highVal, minVal, maxVal)
			activeVal := normLow
			if activeThumb == 1 {
				activeVal = normHigh
			}
			var label string
			if bubble != nil && !dis && iv && !wh && wa {
				label = bubble.readLabel(o, activeVal, minVal, maxVal, pressed || fvis[0] || fvis[1], foc[0] || foc[1], pendingKeyStep)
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

			still := curReduced || curDis || !curVis || !curWinAct
			if bubble != nil {
				tok := tokens.Peek()
				inset := paintutil.NativeSpace(tok, 2.5)
				activeVal := curLow
				if curActive == 1 {
					activeVal = curHigh
				}
				visFrac := slidercore.VisualFraction(activeVal, minVal, maxVal, curRTL)
				localX := slidercore.ThumbCenterX(0, curWidth, inset, visFrac)

				anyFocusVis := curFocusVis[0] || curFocusVis[1]
				anyFocus := curFoc[0] || curFoc[1]

				bubble.update(bubbleUpdateInput{
					now:          c.Now(),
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
				})
			}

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
				if still {
					paintutil.Snap(hoverAnim[k], hoverTarget)
					paintutil.Snap(activeAnim[k], activeTarget)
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
			pal := themerecipe.PrecisionTrack(tok, p.Theme(), drawDis)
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
			activeThumb := slidercore.RangeActiveThumb(lastThumb(), pressed, dk, foc[0], foc[1])
			lowOnTop := slidercore.RangeLowOnTop(activeThumb, pressed, foc[0], hoveredSig[0].Peek() && !drawDis && wa)

			drawThumb := func(k int, cx float32) {
				h, a := hoverAnim[k].Peek(), activeAnim[k].Peek()
				f := fvis[k]
				if drawDis {
					h, a, f = 0, 0, false
				}
				paintPrecisionThumb(p, tok, cx, cy, h, a, f, pal)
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
	rangePointerRemountCtx = make(map[rangePointerRemountKey]uint64)
	rangePointerGeneration uint64
)

func markRangePointerRemount(c *ui.Context, low, high *ui.Signal[float64]) {
	if c == nil || low == nil && high == nil {
		return
	}
	key := makeRangePointerRemountKey(c, low, high)
	rangePointerRemountMu.Lock()
	// A closed window no longer drains Post. Bound stale weak keys
	// without adding a timer to every window.
	if len(rangePointerRemountCtx) >= 32 {
		for k := range rangePointerRemountCtx {
			if k.ctx.Value() == nil {
				delete(rangePointerRemountCtx, k)
			}
		}
	}
	rangePointerGeneration++
	gen := rangePointerGeneration
	rangePointerRemountCtx[key] = gen
	rangePointerRemountMu.Unlock()
	// Focus rescue is synchronous with remount. A later mount of the same
	// signals must not inherit stale pointer focus.
	c.Post(func() {
		rangePointerRemountMu.Lock()
		if rangePointerRemountCtx[key] == gen {
			delete(rangePointerRemountCtx, key)
		}
		rangePointerRemountMu.Unlock()
	})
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
