package slider

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RangeSlider edits ordered low/high values with two independently focusable
// native slider thumbs inside a group, styled with a precision monochrome
// track, hollow ring thumbs, and a single floating value bubble above the
// active endpoint. The thumbs cannot cross; Tab selects the other endpoint.
// Overlapping thumbs wait for the first effective drag step to pick the
// minimum or maximum endpoint, including in RTL. Initialize finite in-range
// values in the host; this is not a validator for external data. The returned
// element is the range group, with its Changed notice.
func RangeSlider(c *ui.Context, low, high *float64, minVal, maxVal float64, o Options) ui.Element {
	checkSliderBounds(minVal, maxVal, o)
	// Clamp and order both inputs before building so the first frame never
	// exposes NaN, inverted, or out-of-range endpoints.
	*low, *high = slidercore.NormalizeRange(*low, *high, minVal, maxVal)

	var control ui.Element
	sliderLayout(c, minVal, maxVal, o, func(track ui.Element) {
		state, rotated := keySliderRangeControl(c, track, low, high, o.Disabled)
		kw := c.Theme().Space(5)
		inset := c.Theme().Space(2.5)
		cyOffset := inset
		ticks := slidercore.TickCount(minVal, maxVal, o.Step)
		height := c.Theme().Space(5)
		if ticks > 0 {
			height = c.Theme().Space(7)
		}
		keyStep, _ := slidercore.StepSizes(minVal, maxVal, o.Step)

		control = ui.Box(c).
			Height(height).
			PaddingX(inset).
			FillWidth().
			MinWidth(0).
			Shrink(1).
			Role(ui.RoleGroup).
			Label(o.Label).
			Disabled(o.Disabled).
			DimDisabled(false).
			OnChange(o.OnChange)

		drag := ui.Local(control, "range-drag", func() slidercore.RangeDrag { return slidercore.RangeDrag{} })
		bs := ui.Local(track, "range-bubble", func() sliderBubbleState { return sliderBubbleState{} })
		watch := paintutil.BindDisabledWatch(c, control)

		rtl := c.Direction() == ui.RightToLeft
		disabled := control.IsDisabled() || state.cut || bs.paintDisabled
		if rotated || disabled {
			drag.Reset()
		}

		input := stepRangeSliderInput(c, control, track, low, high, minVal, maxVal, kw, inset, keyStep, o, drag, disabled, rtl)
		state.hasPair, state.lastLow, state.lastHigh = true, *low, *high
		state.pressed = input.pressed && !disabled && !state.cut

		visible := control.InView() && !c.WindowHidden()
		hasFocus := input.focused0 || input.focused1
		focusVisible := input.focus0 || input.focus1
		bf := bs.resolveFrame(c, o, disabled, visible, rotated, input.pressed, focusVisible, hasFocus, input.keyStepFired, input.keyStepAt)

		activeThumb := slidercore.RangeActiveThumb(bs.core.LastThumbIdx(), input.pressed, drag.Knob(), input.focused0, input.focused1)

		tok := theme.TokensOf(c)
		pal := resolvePrecisionPalette(tok, disabled)
		f0 := slidercore.VisualFraction(*low, minVal, maxVal, rtl)
		f1 := slidercore.VisualFraction(*high, minVal, maxVal, rtl)
		paintRangeSlider(c, track, control, watch, bs, tok, pal, input, activeThumb, ticks, inset, cyOffset, f0, f1, disabled, bf.Still || rotated)

		layout := control.LayoutBounds()
		x0Local := slidercore.ThumbCenterX(0, layout.W, inset, f0)
		x1Local := slidercore.ThumbCenterX(0, layout.W, inset, f1)
		activeVal, activeLocalX := *high, x1Local
		if activeThumb == 0 {
			activeVal, activeLocalX = *low, x0Local
		}
		renderSliderBubble(c, track, control, bs, bubbleRenderParams{
			value:    activeVal,
			minVal:   minVal,
			maxVal:   maxVal,
			step:     o.Step,
			thumbIdx: activeThumb,
			localX:   activeLocalX,
			cy:       cyOffset,
			active:   bf.BubbleActive,
			dragging: input.pressed,
			still:    bf.Still,
			hardCut:  bf.HardCut,
			palette:  pal,
			format:   o.FormatBubble,
		})
	})
	return control
}

type rangeSliderInputState struct {
	hover0, hover1     bool
	focus0, focus1     bool
	focused0, focused1 bool
	pressed            bool
	keyStepFired       bool
	keyStepAt          time.Time
}

func stepRangeSliderInput(
	c *ui.Context,
	control, track ui.Element,
	low, high *float64,
	minVal, maxVal float64,
	kw, inset float32,
	keyStep float64,
	o Options,
	drag *slidercore.RangeDrag,
	disabled, rtl bool,
) rangeSliderInputState {
	var out rangeSliderInputState
	control.Children(func() {
		var knobs [2]ui.Element
		for k := range 2 {
			knobs[k] = ui.Box(c.Key(k)).
				Absolute().
				Top(0).
				Bottom(0).
				Width(kw).
				Focusable().
				FocusRing(false).
				Role(ui.RoleSlider).
				Label(slidercore.RangeKnobLabel(o.Label, k)).
				Step(keyStep)
		}

		// Always register drag/click flags so native pointer capture
		// attaches on the first press of either knob or the track.
		trackDX, _, trackDrag := control.Dragged()
		k0DX, _, k0Drag := knobs[0].Dragged()
		k1DX, _, k1Drag := knobs[1].Dragged()
		trackClick := control.Clicked()
		k0Click := knobs[0].Clicked()
		k1Click := knobs[1].Clicked()

		if !disabled && !c.WindowHidden() && c.WindowActive() {
			back, forth := ui.KeyLeft, ui.KeyRight
			if rtl {
				back, forth = ui.KeyRight, ui.KeyLeft
			}
			for k := range 2 {
				knob := knobs[k]
				var action slidercore.KeyAction
				fired := true
				switch {
				case knob.Shortcut(0, back), knob.Shortcut(0, ui.KeyDown):
					action = slidercore.KeyStepBack
				case knob.Shortcut(0, forth), knob.Shortcut(0, ui.KeyUp):
					action = slidercore.KeyStepForward
				case knob.Shortcut(0, ui.KeyPageDown):
					action = slidercore.KeyPageBack
				case knob.Shortcut(0, ui.KeyPageUp):
					action = slidercore.KeyPageForward
				case knob.Shortcut(0, ui.KeyHome):
					action = slidercore.KeyHome
				case knob.Shortcut(0, ui.KeyEnd):
					action = slidercore.KeyEnd
				default:
					fired = false
				}
				if fired {
					nextLow, nextHigh, changed := slidercore.RangeApplyKey(*low, *high, minVal, maxVal, o.Step, k, action)
					if changed {
						*low, *high = nextLow, nextHigh
						control.SetChanged()
					}
					out.keyStepFired, out.keyStepAt = true, c.Now()
				}
			}

			hit := -1
			dragDX := trackDX
			switch {
			case k1Drag:
				hit, dragDX = 1, k1DX
			case k0Drag:
				hit, dragDX = 0, k0DX
			}
			rawPressed := trackDrag || hit >= 0
			if rawPressed && out.keyStepFired {
				drag.MarkKeyClaimed()
			}
			out.pressed = rawPressed && !drag.KeyClaimed()

			layoutW := control.LayoutBounds().W
			if out.pressed {
				px := rangePointerLocalX(control, knobs, hit)
				res := drag.Update(slidercore.RangeDragInput{
					Hit:    hit,
					LocalX: px,
					DragDX: dragDX,
					Width:  layoutW,
					Inset:  inset,
					RTL:    rtl,
					Low:    *low,
					High:   *high,
					MinVal: minVal,
					MaxVal: maxVal,
					Step:   o.Step,
				})
				if res.Changed {
					*low, *high = res.Low, res.High
					control.SetChanged()
				}
				knobs[res.ActiveKnob].Focus(ui.FocusOptions{PreventScroll: true})
			} else if !rawPressed {
				if drag.Knob() < 0 && !drag.KeyClaimed() && !out.keyStepFired {
					switch {
					case trackClick:
						px, _, _ := control.PointerPosition()
						res := slidercore.ClickTrack(px, layoutW, inset, rtl, *low, *high, minVal, maxVal, o.Step)
						if res.Changed {
							*low, *high = res.Low, res.High
							control.SetChanged()
						}
						knobs[res.ActiveKnob].Focus(ui.FocusOptions{PreventScroll: true})
					case k1Click:
						knobs[1].Focus(ui.FocusOptions{PreventScroll: true})
					case k0Click:
						knobs[0].Focus(ui.FocusOptions{PreventScroll: true})
					}
				}
				drag.Reset()
			}
		} else {
			drag.Reset()
		}

		// Position knobs and update accessibility ranges from final values.
		for k, v := range [2]*float64{low, high} {
			frac := slidercore.Fraction(*v, minVal, maxVal)
			knobs[k].Range(minVal, maxVal, *v).StartPercent(frac * 100).MarginStart(-frac * kw)
		}

		winActive := c.WindowActive()
		visible := control.InView() && !c.WindowHidden()
		out.hover0 = knobs[0].Hovered() && !disabled && !out.pressed && winActive
		out.hover1 = knobs[1].Hovered() && !disabled && !out.pressed && winActive
		out.focus0 = knobs[0].FocusVisible() && !disabled && visible && winActive
		out.focus1 = knobs[1].FocusVisible() && !disabled && visible && winActive
		out.focused0 = knobs[0].Focused() && !disabled && visible && winActive
		out.focused1 = knobs[1].Focused() && !disabled && visible && winActive
	})

	if drag.KeyClaimed() {
		// A release and the next press can both arrive before another build.
		track.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
				drag.Reset()
			}
		})
	}
	return out
}

func paintRangeSlider(
	c *ui.Context,
	track, control ui.Element,
	watch paintutil.DisabledWatch,
	bs *sliderBubbleState,
	tok theme.Tokens,
	pal precisionPalette,
	input rangeSliderInputState,
	activeThumb, ticks int,
	inset, cyOffset, f0, f1 float32,
	disabled, still bool,
) {
	hover0Target, hover1Target := float32(0), float32(0)
	if input.hover0 || (input.pressed && activeThumb == 0) {
		hover0Target = 1
	}
	if input.hover1 || (input.pressed && activeThumb == 1) {
		hover1Target = 1
	}
	active0Target, active1Target := float32(0), float32(0)
	if (input.pressed && activeThumb == 0) || input.focus0 {
		active0Target = 1
	}
	if (input.pressed && activeThumb == 1) || input.focus1 {
		active1Target = 1
	}
	h0Level := animatePrecisionLevel(track, "range-hover-0", hover0Target, still)
	h1Level := animatePrecisionLevel(track, "range-hover-1", hover1Target, still)
	a0Level := animatePrecisionLevel(track, "range-active-0", active0Target, still)
	a1Level := animatePrecisionLevel(track, "range-active-1", active1Target, still)

	disabledPal := resolvePrecisionPalette(tok, true)
	lowOnTop := slidercore.RangeLowOnTop(activeThumb, input.pressed, input.focused0, input.hover0)
	control.Draw(func(p *ui.Painter, r ui.Rect) {
		paintDisabled, _ := watch.Sample(c, &bs.paintDisabled)
		if c.WindowHidden() || !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		drawPal := pal
		dh0, dh1 := h0Level, h1Level
		da0, da1 := a0Level, a1Level
		df0, df1 := input.focus0, input.focus1
		if paintDisabled && !disabled {
			drawPal = disabledPal
			dh0, dh1, da0, da1 = 0, 0, 0, 0
			df0, df1 = false, false
		}
		cy := r.Y + cyOffset
		x0 := slidercore.ThumbCenterX(r.X, r.W, inset, f0)
		x1 := slidercore.ThumbCenterX(r.X, r.W, inset, f1)
		paintPrecisionTrack(p, r, inset, cy, drawPal, ticks, x0, x1)
		if lowOnTop {
			paintPrecisionThumb(p, x1, cy, dh1, da1, df1, drawPal)
			paintPrecisionThumb(p, x0, cy, dh0, da0, df0, drawPal)
		} else {
			paintPrecisionThumb(p, x0, cy, dh0, da0, df0, drawPal)
			paintPrecisionThumb(p, x1, cy, dh1, da1, df1, drawPal)
		}
	})
}

func rangePointerLocalX(control ui.Element, knobs [2]ui.Element, hit int) float32 {
	if hit >= 0 {
		kx, ky, _ := knobs[hit].PointerPosition()
		wx, wy := knobs[hit].LocalToWindow(kx, ky)
		if cx, _, ok := control.WindowToLocal(wx, wy); ok {
			return cx
		}
	}
	cx, _, _ := control.PointerPosition()
	return cx
}
