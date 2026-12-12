package slider

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SliderMark names a position on the numerical scale. Use sparse, short labels
// that remain distinct at the consuming layout's narrowest width.
type SliderMark struct {
	Value float64
	Label string
}

// Options configures a horizontal precision slider or dual-thumb range slider.
// Step zero is continuous; a positive Step divides Max-Min into equal
// intervals, including both ends. Marks label positions without changing the
// allowed values. Icons decorate the endpoints; Label supplies the control's
// accessible name. Reactive *Func fields take precedence over their static
// counterparts.
type Options struct {
	Label         string
	LabelFunc     func() string
	Step          float64
	StepFunc      func() float64
	Marks         []SliderMark
	MarksFunc     func() []SliderMark
	StartIcon     *ui.SVG
	StartIconFunc func() *ui.SVG
	EndIcon       *ui.SVG
	EndIconFunc   func() *ui.SVG
	Disabled      bool
	DisabledFunc  func() bool
	OnChange      func()
	// FormatBubble formats the value shown in the floating bubble while
	// dragging or adjusting with the keyboard. When nil, the value is
	// formatted automatically from the step and range precision.
	FormatBubble     func(float64) string
	FormatBubbleFunc func() func(float64) string
	// HideBubble disables the floating value bubble while keeping the
	// precision track and hollow ring thumb.
	HideBubble     bool
	HideBubbleFunc func() bool
	// ReduceMotion disables spring overshoot and velocity-driven bubble tilt,
	// combining with the window's reduced-motion preference.
	ReduceMotion     bool
	ReduceMotionFunc func() bool

	// ValueFunc optionally returns the active value signal for Slider so host
	// owner swaps preserve the mounted control's identity while retiring active
	// drag capture and bubble state cleanly.
	ValueFunc func() *ui.Signal[float64]
	// LowFunc and HighFunc optionally return the active endpoint signals for
	// RangeSlider across owner swaps.
	LowFunc  func() *ui.Signal[float64]
	HighFunc func() *ui.Signal[float64]
	// MinFunc and MaxFunc optionally supply reactive scale bounds overriding
	// the static min and max arguments.
	MinFunc func() float64
	MaxFunc func() float64
}

type sliderScaleState struct {
	minVal float64
	maxVal float64
	step   float64
}

// Slider sets a caller-owned value with a precision monochrome track, hollow
// ring thumb, and an inverse value bubble during active drag or keyboard
// adjustment. It returns the focusable slider control with RoleSlider
// accessibility, pointer/keyboard behavior, and OnChange notifications. Bounds
// must be finite with min < max, and Step must be zero or a positive divisor
// of max-min.
func Slider(value *ui.Signal[float64], minVal, maxVal float64, o Options) ui.Element {
	c := ui.Current()
	readMin, minDyn := optFloat64(minVal, o.MinFunc)
	readMax, maxDyn := optFloat64(maxVal, o.MaxFunc)
	readStep, stepDyn := optFloat64(o.Step, o.StepFunc)
	readMarks, marksDyn := optMarks(o.Marks, o.MarksFunc)
	readDis, _ := readers.Option(o.Disabled, o.DisabledFunc)
	readHideBubble, _ := readers.Option(o.HideBubble, o.HideBubbleFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	initMin, initMax, initStep := ui.Untrack(readMin), ui.Untrack(readMax), ui.Untrack(readStep)
	initMarks := ui.Untrack(readMarks)
	checkSliderBoundsValues(initMin, initMax, initStep, initMarks)

	readValSig, valSigDyn, valFallback := resolveFloatSignal(value, o.ValueFunc, initMin)

	readFormat := func() func(float64) string {
		if o.FormatBubbleFunc != nil {
			return o.FormatBubbleFunc()
		}
		return o.FormatBubble
	}

	var control ui.Element
	sliderLayout(c, readMin, readMax, minDyn || maxDyn, readMarks, marksDyn, o, func(track ui.Element) {
		// Apply component-managed Disabled on the enclosing track wrapper so
		// dynamic DisabledFunc updates never clear caller-chained control.Disabled(true).
		applyConditionalDisabled(track, o.Disabled, o.DisabledFunc)

		control = ui.Box().
			Focusable().
			Role(ui.RoleSlider).
			Orientation(ui.Horizontal).
			FocusRing(false).
			DimDisabled(false)

		bindLabel(control, o.Label, o.LabelFunc)
		if o.OnChange != nil {
			control.OnChange(o.OnChange)
		}

		probe := attachPaintStateProbe(c, control, readDis, nil)
		rtlReader := mount.WatchRTL(c, control, func(bool) {
			control.Repaint()
		})
		inView := control.InView(ui.InViewOptions{})
		ctrlSize := control.Size()
		winActive := c.WindowActive()
		winHidden := c.WindowHidden()
		winSize := c.Size()
		paintutil.RepaintOnWindowState(control)

		hoverAnim := ui.NewAnimated(0, precisionThumbAnim)
		activeAnim := ui.NewAnimated(0, precisionThumbAnim)
		ui.Watch(func() [2]float32 {
			return [2]float32{hoverAnim.Get(), activeAnim.Get()}
		}, func(_, _ [2]float32) {
			control.Repaint()
		})

		pressedSig := ui.NewSignal(false).OwnedWrite()
		hoveredSig := ui.NewSignal(false).OwnedWrite()
		keyStepRevSig := ui.NewSignal(uint64(0)).OwnedWrite()
		rebindRevSig := ui.NewSignal(uint64(0)).OwnedWrite()

		var (
			activeDrag      bool
			dragOwner       *ui.Signal[float64]
			dragMin         float64
			dragMax         float64
			dragStep        float64
			hasLastOwnWrite bool
			lastOwnWrite    float64
			seenInView      bool
			lastOwner       = ui.Untrack(readValSig)
			pendingKeyStep  bool
			keyStepAt       time.Time
			pendingRotated  bool
		)

		isDisabled := func() bool {
			return ui.Untrack(readDis) || probe.PeekPaintDisabled()
		}

		curScale := func() (float64, float64, float64) {
			return ui.Untrack(readMin), ui.Untrack(readMax), ui.Untrack(readStep)
		}

		curInset := func() float32 {
			return paintutil.NativeSpace(probe.PeekTokens(), 2.5)
		}

		retireDrag := func() {
			if activeDrag {
				activeDrag = false
				dragOwner = nil
				pressedSig.Set(false)
			}
		}

		applyUserValue := func(sig *ui.Signal[float64], next float64) {
			if sig == nil {
				return
			}
			cur := sig.Peek()
			if slidercore.SameFloat(cur, next) {
				return
			}
			lastOwnWrite = next
			hasLastOwnWrite = true
			sig.Set(next)
			control.SetChanged()
		}

		// Style: width/height reacts to theme spacing and ticks.
		control.Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Shrink(1),
			s.Dynamic(func() s.Attr {
				tok := probe.Tokens()
				lo, hi, st := readMin(), readMax(), readStep()
				ticks := slidercore.TickCount(lo, hi, st)
				height := paintutil.NativeSpace(tok, 5)
				if ticks > 0 {
					height = paintutil.NativeSpace(tok, 7)
				}
				return s.Height(height)
			}),
		)

		control.OnHover(func(in bool) {
			hoveredSig.Set(in)
		})

		control.OnFocus(func(in bool) {
			if !in && activeDrag {
				retireDrag()
			}
			control.Repaint()
		})

		control.OnPressOutside(func() {
			if activeDrag {
				retireDrag()
			}
		})

		control.OnPointer(func(ev ui.PointerEvent) {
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
				sig := ui.Untrack(readValSig)
				lo, hi, st := curScale()
				activeDrag = true
				dragOwner = sig
				dragMin, dragMax, dragStep = lo, hi, st
				pressedSig.Set(true)
				lx, _, _ := pointerLocalPos(control, ev)
				next := valueAtTrackX(lx, control.LayoutBounds().W, curInset(), rtlReader.Peek(), lo, hi, st)
				applyUserValue(sig, next)
			case ui.PointerMove:
				if !activeDrag || ev.Button != 0 {
					return
				}
				if isDisabled() {
					retireDrag()
					return
				}
				sig := ui.Untrack(readValSig)
				lo, hi, st := curScale()
				if sig != dragOwner || !sameScale(lo, hi, st, dragMin, dragMax, dragStep) {
					retireDrag()
					pendingRotated = true
					rebindRevSig.Set(rebindRevSig.Peek() + 1)
					return
				}
				lx, _, _ := pointerLocalPos(control, ev)
				next := valueAtTrackX(lx, control.LayoutBounds().W, curInset(), rtlReader.Peek(), lo, hi, st)
				applyUserValue(sig, next)
			case ui.PointerRelease:
				if !activeDrag || ev.Button != 0 {
					retireDrag()
					return
				}
				sig := ui.Untrack(readValSig)
				lo, hi, st := curScale()
				if !isDisabled() && sig == dragOwner && sameScale(lo, hi, st, dragMin, dragMax, dragStep) {
					lx, _, _ := pointerLocalPos(control, ev)
					next := valueAtTrackX(lx, control.LayoutBounds().W, curInset(), rtlReader.Peek(), lo, hi, st)
					applyUserValue(sig, next)
				} else if sig != dragOwner || !sameScale(lo, hi, st, dragMin, dragMax, dragStep) {
					pendingRotated = true
					rebindRevSig.Set(rebindRevSig.Peek() + 1)
				}
				retireDrag()
			case ui.PointerCancel:
				retireDrag()
			}
		})

		control.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || isDisabled() {
				return false
			}
			action, ok := sliderKeyAction(ev.Key, rtlReader.Peek())
			if !ok {
				return false
			}
			if activeDrag {
				retireDrag()
			}
			pendingKeyStep = true
			keyStepAt = c.Now()
			keyStepRevSig.Set(keyStepRevSig.Peek() + 1)

			sig := ui.Untrack(readValSig)
			lo, hi, st := curScale()
			if next, changed := singleApplyKey(sig.Peek(), lo, hi, st, action); changed {
				applyUserValue(sig, next)
			}
			return true
		})

		// Watch scale, value, owner swap, and external writes.
		type accessSnap struct {
			sig    *ui.Signal[float64]
			val    float64
			minVal float64
			maxVal float64
			step   float64
		}
		ui.WatchFunc(func() accessSnap {
			sig := readValSig()
			lo, hi, st := readMin(), readMax(), readStep()
			if minDyn || maxDyn || stepDyn || marksDyn {
				checkSliderBoundsValues(lo, hi, st, readMarks())
			}
			return accessSnap{
				sig:    sig,
				val:    sig.Get(),
				minVal: lo,
				maxVal: hi,
				step:   st,
			}
		}, func(next, _ accessSnap) {
			if valSigDyn && next.sig != lastOwner {
				lastOwner = next.sig
				hasLastOwnWrite = false
				if next.sig == valFallback {
					valFallback.Set(next.minVal)
					next.val = next.minVal
				}
				retireDrag()
				pendingRotated = true
				rebindRevSig.Set(rebindRevSig.Peek() + 1)
			} else if activeDrag && !sameScale(next.minVal, next.maxVal, next.step, dragMin, dragMax, dragStep) {
				// Scale contract changed mid-drag: retire gesture and bubble cleanly.
				retireDrag()
				pendingRotated = true
				rebindRevSig.Set(rebindRevSig.Peek() + 1)
			} else if activeDrag && hasLastOwnWrite && !slidercore.SameFloat(next.val, lastOwnWrite) {
				// External host write while dragging supersedes the held drag.
				retireDrag()
			}
			lastOwnWrite = next.val
			hasLastOwnWrite = true
			control.Range(next.minVal, next.maxVal, next.val)
			control.Step(accessStepFor(next.minVal, next.maxVal, next.step))
			control.Repaint()
		}, func(a, b accessSnap) bool {
			return a.sig == b.sig &&
				slidercore.SameFloat(a.val, b.val) &&
				slidercore.SameFloat(a.minVal, b.minVal) &&
				slidercore.SameFloat(a.maxVal, b.maxVal) &&
				slidercore.SameFloat(a.step, b.step)
		})

		// Watch interruptions (disable, hidden, offscreen) to retire active drag.
		interruptInit := false
		ui.Watch(func() [3]bool {
			dis := readDis() || probe.PaintDisabled()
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
				control.Repaint()
			}
			interruptInit = true
		})

		bubble := newSliderBubbleController(c, control, probe)

		// Watch thumb animation targets and floating bubble state.
		type visualSnap struct {
			sig          *ui.Signal[float64]
			val          float64
			minVal       float64
			maxVal       float64
			step         float64
			label        string
			disabled     bool
			visible      bool
			windowActive bool
			reduced      bool
			hideBubble   bool
			pressed      bool
			hovered      bool
			focused      bool
			focusVisible bool
			rtl          bool
			size         ui.Size
			winSize      ui.Size
			tok          *theme.Tokens
			keyStepRev   uint64
			keyStepTick  uint64
			rebindRev    uint64
		}
		visualInit := false
		ui.WatchFunc(func() visualSnap {
			sig := readValSig()
			val := sig.Get()
			lo, hi, st := readMin(), readMax(), readStep()
			dis := readDis() || probe.PaintDisabled()
			iv := inView.Get()
			wh := winHidden.Get()
			wa := winActive.Get()
			red := reduced.Get()
			hide := readHideBubble()
			pressed := pressedSig.Get() && !dis && iv && !wh && wa
			hovered := hoveredSig.Get() && !dis && wa
			hasFocus := control.Focused() && !dis && wa
			focusVis := control.FocusVisible() && !dis && wa
			rtl := rtlReader.Get()
			sz := ctrlSize.Get()
			ws := winSize.Get()
			tok := probe.Tokens()
			ksRev := keyStepRevSig.Get()
			ksTick := bubble.keyStepTickSig.Get()
			rbRev := rebindRevSig.Get()

			var label string
			if !hide && !dis {
				formatFn := readFormat()
				label = slidercore.FormatBubbleValue(val, lo, hi, st, formatFn)
			}
			return visualSnap{
				sig:          sig,
				val:          val,
				minVal:       lo,
				maxVal:       hi,
				step:         st,
				label:        label,
				disabled:     dis,
				visible:      iv && !wh,
				windowActive: wa,
				reduced:      red,
				hideBubble:   hide,
				pressed:      pressed,
				hovered:      hovered,
				focused:      hasFocus,
				focusVisible: focusVis,
				rtl:          rtl,
				size:         sz,
				winSize:      ws,
				tok:          tok,
				keyStepRev:   ksRev,
				keyStepTick:  ksTick,
				rebindRev:    rbRev,
			}
		}, func(vs, prev visualSnap) {
			ksFired := pendingKeyStep
			ksAt := keyStepAt
			pendingKeyStep = false

			rotated := pendingRotated
			pendingRotated = false

			inset := paintutil.NativeSpace(vs.tok, 2.5)
			cyOffset := inset
			visFrac := slidercore.VisualFraction(vs.val, vs.minVal, vs.maxVal, vs.rtl)
			localX := slidercore.ThumbCenterX(0, vs.size.Width, inset, visFrac)
			pal := resolvePrecisionPalette(vs.tok, vs.tok.Native, vs.disabled)

			bf := bubble.update(bubbleUpdateInput{
				now:          c.Now(),
				hideBubble:   vs.hideBubble,
				reduced:      vs.reduced,
				disabled:     vs.disabled,
				visible:      vs.visible,
				windowActive: vs.windowActive,
				rotated:      rotated,
				pressed:      vs.pressed,
				focusVisible: vs.focusVisible,
				hasFocus:     vs.focused,
				keyStepFired: ksFired,
				keyStepAt:    ksAt,
				value:        vs.val,
				minVal:       vs.minVal,
				maxVal:       vs.maxVal,
				step:         vs.step,
				thumbIdx:     0,
				localX:       localX,
				cy:           cyOffset,
				label:        vs.label,
				tok:          vs.tok,
				pal:          pal,
			})

			hoverTarget := float32(0)
			if vs.hovered || vs.pressed {
				hoverTarget = 1
			}
			activeTarget := float32(0)
			if vs.pressed || vs.focusVisible {
				activeTarget = 1
			}
			if bf.Still || rotated {
				if hoverAnim.Peek() != hoverTarget || !ui.Untrack(hoverAnim.Settled) {
					hoverAnim.Jump(hoverTarget)
				}
				if activeAnim.Peek() != activeTarget || !ui.Untrack(activeAnim.Settled) {
					activeAnim.Jump(activeTarget)
				}
			} else {
				if hoverAnim.Target() != hoverTarget {
					hoverAnim.Animate(hoverTarget, precisionThumbAnim)
				}
				if activeAnim.Target() != activeTarget {
					activeAnim.Animate(activeTarget, precisionThumbAnim)
				}
			}
			needRepaint := visualInit && (!slidercore.SameFloat(vs.val, prev.val) ||
				!slidercore.SameFloat(vs.minVal, prev.minVal) ||
				!slidercore.SameFloat(vs.maxVal, prev.maxVal) ||
				!slidercore.SameFloat(vs.step, prev.step) ||
				vs.disabled != prev.disabled ||
				vs.windowActive != prev.windowActive ||
				vs.pressed != prev.pressed ||
				vs.hovered != prev.hovered ||
				vs.focusVisible != prev.focusVisible ||
				vs.rtl != prev.rtl ||
				vs.tok != prev.tok ||
				rotated)
			visualInit = true
			if needRepaint && vs.visible {
				control.Repaint()
			}
		}, nil)

		control.Draw(func(p *ui.Painter, r ui.Rect) {
			if winHidden.Peek() || !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			drawDis := ui.Untrack(readDis) || p.Disabled()
			tok := probe.ForPainter(p)
			pal := resolvePrecisionPalette(tok, p.Theme(), drawDis)
			lo, hi, st := curScale()
			val := ui.Untrack(readValSig).Peek()
			rtl := rtlReader.Peek()
			ticks := slidercore.TickCount(lo, hi, st)
			inset := paintutil.NativeSpace(tok, 2.5)
			cy := r.Y + inset

			drawHover, drawActive := hoverAnim.Peek(), activeAnim.Peek()
			drawFocused := ui.Untrack(control.FocusVisible) && !drawDis && winActive.Peek()
			if drawDis {
				drawHover, drawActive, drawFocused = 0, 0, false
			}

			visFrac := slidercore.VisualFraction(val, lo, hi, rtl)
			thumbX := slidercore.ThumbCenterX(r.X, r.W, inset, visFrac)
			fillStart := slidercore.PrecisionFillStart(r.X, r.W, inset, rtl)
			paintPrecisionTrack(p, r, inset, cy, pal, ticks, fillStart, thumbX)
			paintPrecisionThumb(p, thumbX, cy, drawHover, drawActive, drawFocused, pal)
		})
	})
	return control
}

func sliderLayout(
	c *ui.Context,
	readMin, readMax func() float64,
	boundsDyn bool,
	readMarks func() []SliderMark,
	marksDyn bool,
	o Options,
	build func(ui.Element),
) {
	tokens := theme.TokensOf()
	readStart, startDyn := readers.Option(o.StartIcon, o.StartIconFunc)
	readEnd, endDyn := readers.Option(o.EndIcon, o.EndIconFunc)

	endpoint := func(read func() *ui.SVG, dyn bool) {
		if !dyn {
			icon := ui.Untrack(read)
			if icon == nil {
				return
			}
			ui.Box().Style(
				s.Width(theme.IconLarge),
				s.Height(36),
				s.Justify(s.Center),
				s.Align(s.Center),
			).Children(func() {
				ui.Icon(icon).AccessHidden(true).Style(
					s.Width(theme.IconLarge),
					s.Height(theme.IconLarge),
					s.Dynamic(func() s.Attr {
						return s.TextColor(tokens.Get().Text.Muted)
					}),
				)
			})
			return
		}
		hasIcon := ui.NewMemo(func() bool { return read() != nil })
		ui.Show(hasIcon, func() {
			ui.Box().Style(
				s.Width(theme.IconLarge),
				s.Height(36),
				s.Justify(s.Center),
				s.Align(s.Center),
			).Children(func() {
				ui.Icon(read).AccessHidden(true).Style(
					s.Width(theme.IconLarge),
					s.Height(theme.IconLarge),
					s.Dynamic(func() s.Attr {
						return s.TextColor(tokens.Get().Text.Muted)
					}),
				)
			})
		})
	}

	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Start),
		s.Gap(theme.SpaceControl),
	).Children(func() {
		endpoint(readStart, startDyn)
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			track := ui.Row().DimDisabled(false).Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.MinHeight(36),
				s.Align(s.Center),
			)
			track.Children(func() { build(track) })
			if marksDyn {
				hasMarks := ui.NewMemo(func() bool { return len(readMarks()) > 0 })
				ui.Show(hasMarks, func() {
					sliderMarks(c, readMin, readMax, boundsDyn, readMarks, true, tokens)
				})
			} else if len(ui.Untrack(readMarks)) > 0 {
				sliderMarks(c, readMin, readMax, boundsDyn, readMarks, false, tokens)
			}
		})
		endpoint(readEnd, endDyn)
	})
}

func sliderMarks(
	_ *ui.Context,
	readMin, readMax func() float64,
	boundsDyn bool,
	readMarks func() []SliderMark,
	marksDyn bool,
	tokens ui.Reader[*theme.Tokens],
) {
	// Match the thumb's half-width inset, not the surrounding hit rectangle.
	ui.Box().AccessHidden(true).Style(
		s.Width(s.Fill),
		s.Height(20),
		s.Dynamic(func() s.Attr {
			return s.PaddingX(paintutil.NativeSpace(tokens.Get(), 2.5))
		}),
	).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(20)).Children(func() {
			renderMark := func(mark SliderMark) {
				ui.Text(mark.Label).Style(
					s.Position(s.Absolute),
					s.Top(0),
					s.Width(48),
					s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						lo, hi := readMin(), readMax()
						place := slidercore.ComputeMarkPlacement(mark.Value, lo, hi, 48)
						return s.Of(
							s.InsetStart(s.Percent(place.StartPercent)),
							s.MarginStart(place.MarginStart),
							s.FontSize(tok.Typography.Caption),
							s.TextColor(tok.Text.Muted),
							s.TextAlign(toStyleAlign(place.Align)),
						)
					}),
				)
			}
			if !marksDyn {
				for _, mark := range ui.Untrack(readMarks) {
					renderMark(mark)
				}
				return
			}
			type indexedMark struct {
				idx  int
				mark SliderMark
			}
			indexed := ui.NewMemoFunc(func() []indexedMark {
				ms := readMarks()
				out := make([]indexedMark, len(ms))
				for i, m := range ms {
					out[i] = indexedMark{idx: i, mark: m}
				}
				return out
			}, slices.Equal)
			ui.For(indexed, func(item indexedMark) int { return item.idx }, func(item indexedMark) {
				renderMark(item.mark)
			})
		})
	})
	_ = boundsDyn
}

func toCoreRect(r ui.Rect) slidercore.Rect {
	return slidercore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func fromCoreRect(r slidercore.Rect) ui.Rect {
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func checkSliderBoundsValues(minVal, maxVal, step float64, marks []SliderMark) {
	switch slidercore.ValidateScale(minVal, maxVal, step) {
	case slidercore.ScaleInvalidBounds:
		panic("mila: slider requires finite increasing bounds")
	case slidercore.ScaleInvalidStep:
		panic("mila: slider step must be finite and nonnegative")
	case slidercore.ScaleIndivisibleStep:
		panic("mila: slider step must divide its range into equal intervals")
	}
	for _, mark := range marks {
		if !slidercore.ValidateMark(mark.Value, minVal, maxVal) {
			panic("mila: slider mark must be within its range")
		}
	}
}

// paintSliderFocus follows the native outer ring geometry at the painted
// thumb or track bounds rather than the enclosing slider hit box.
func paintSliderFocus(p *ui.Painter, r ui.Rect, radius float32, focus theme.FocusTokens) {
	ring, ringRadius, width, ok := slidercore.FocusRingGeometry(toCoreRect(r), radius, focus.Offset, focus.Width, theme.BorderWidthStrong)
	if ok {
		p.Border(fromCoreRect(ring), focus.Ring, width, ringRadius)
	}
}
