package slider

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type rangeDragState struct {
	knob        int
	keyClaimed  bool
	pending     bool
	overlapGrab bool
	startValue  float64
	startFrac   float32
}

func (d *rangeDragState) reset() {
	*d = rangeDragState{knob: -1}
}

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
	if math.IsNaN(*low) {
		*low = minVal
	}
	if math.IsNaN(*high) {
		*high = maxVal
	}
	*low = math.Max(minVal, math.Min(maxVal, *low))
	*high = math.Max(minVal, math.Min(maxVal, *high))
	if *low > *high {
		*low, *high = *high, *low
	}

	var control ui.Element
	sliderLayout(c, minVal, maxVal, o, func(track ui.Element) {
		state, rotated := keySliderRangeControl(c, track, low, high, o.Disabled)
		kw := c.Theme().Space(5)
		inset := c.Theme().Space(2.5)
		cyOffset := inset
		ticks := sliderTickCount(minVal, maxVal, o.Step)
		height := c.Theme().Space(5)
		if ticks > 0 {
			height = c.Theme().Space(7)
		}
		keyStep := o.Step
		if keyStep <= 0 {
			keyStep = (maxVal - minVal) / 100
		}
		pageStep := (maxVal - minVal) / 10
		if o.Step > 0 {
			pageStep = max(o.Step, math.Round(pageStep/o.Step)*o.Step)
		}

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

		drag := ui.Local(control, "range-drag", func() rangeDragState { return rangeDragState{knob: -1} })
		bs := ui.Local(track, "range-bubble", func() sliderBubbleState { return sliderBubbleState{} })
		watch := paintutil.BindDisabledWatch(c, control)

		rtl := c.Direction() == ui.RightToLeft
		disabled := control.IsDisabled() || state.cut || bs.paintDisabled
		if rotated || disabled {
			drag.reset()
		}

		input := stepRangeSliderInput(c, control, track, low, high, minVal, maxVal, kw, inset, keyStep, pageStep, o, drag, disabled, rtl)
		state.hasPair, state.lastLow, state.lastHigh = true, *low, *high
		state.pressed = input.pressed && !disabled && !state.cut

		visible := control.InView() && !c.WindowHidden()
		hasFocus := input.focused0 || input.focused1
		focusVisible := input.focus0 || input.focus1
		bf := bs.resolveFrame(c, o, disabled, visible, rotated, input.pressed, focusVisible, hasFocus, input.keyStepFired, input.keyStepAt)

		activeThumb := bs.lastThumbIdx
		switch {
		case input.pressed && drag.knob >= 0:
			activeThumb = drag.knob
		case input.focused0:
			activeThumb = 0
		case input.focused1:
			activeThumb = 1
		}

		tok := theme.TokensOf(c)
		pal := resolvePrecisionPalette(tok, disabled)
		f0 := sliderVisualFraction(*low, minVal, maxVal, rtl)
		f1 := sliderVisualFraction(*high, minVal, maxVal, rtl)
		paintRangeSlider(c, track, control, watch, bs, tok, pal, input, activeThumb, ticks, inset, cyOffset, f0, f1, disabled, bf.still || rotated)

		layout := control.LayoutBounds()
		x0Local := sliderThumbCenterX(0, layout.W, inset, f0)
		x1Local := sliderThumbCenterX(0, layout.W, inset, f1)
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
			active:   bf.bubbleActive,
			dragging: input.pressed,
			still:    bf.still,
			hardCut:  bf.hardCut,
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
	keyStep, pageStep float64,
	o Options,
	drag *rangeDragState,
	disabled, rtl bool,
) rangeSliderInputState {
	setEndpoint := func(v *float64, to, from, until float64) {
		if math.IsNaN(to) {
			return
		}
		snapped := snapSliderValue(math.Max(from, math.Min(until, to)), minVal, maxVal, o.Step)
		if snapped < from {
			snapped = from
		} else if snapped > until {
			snapped = until
		}
		if !sameSliderFloat(snapped, *v) {
			*v = snapped
			control.SetChanged()
		}
	}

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
				Label(rangeKnobLabel(o.Label, k)).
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
			// Keyboard edits on the focused thumb.
			back, forth := ui.KeyLeft, ui.KeyRight
			if rtl {
				back, forth = ui.KeyRight, ui.KeyLeft
			}
			vals := [2]*float64{low, high}
			for k := range 2 {
				from, to := minVal, *high
				if k == 1 {
					from, to = *low, maxVal
				}
				knob := knobs[k]
				switch {
				case knob.Shortcut(0, back), knob.Shortcut(0, ui.KeyDown):
					setEndpoint(vals[k], *vals[k]-keyStep, from, to)
					out.keyStepFired, out.keyStepAt = true, c.Now()
				case knob.Shortcut(0, forth), knob.Shortcut(0, ui.KeyUp):
					setEndpoint(vals[k], *vals[k]+keyStep, from, to)
					out.keyStepFired, out.keyStepAt = true, c.Now()
				case knob.Shortcut(0, ui.KeyPageDown):
					setEndpoint(vals[k], *vals[k]-pageStep, from, to)
					out.keyStepFired, out.keyStepAt = true, c.Now()
				case knob.Shortcut(0, ui.KeyPageUp):
					setEndpoint(vals[k], *vals[k]+pageStep, from, to)
					out.keyStepFired, out.keyStepAt = true, c.Now()
				case knob.Shortcut(0, ui.KeyHome):
					setEndpoint(vals[k], from, from, to)
					out.keyStepFired, out.keyStepAt = true, c.Now()
				case knob.Shortcut(0, ui.KeyEnd):
					setEndpoint(vals[k], to, from, to)
					out.keyStepFired, out.keyStepAt = true, c.Now()
				}
			}

			// Pointer capture on a child knob or the track.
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
				drag.keyClaimed = true
			}
			out.pressed = rawPressed && !drag.keyClaimed

			layoutW := control.LayoutBounds().W
			if out.pressed {
				px := rangePointerLocalX(control, knobs, hit)
				f := rangeRawFraction(px, layoutW, inset, rtl)
				xVal := minVal + float64(max(0, min(1, f)))*(maxVal-minVal)
				if drag.knob < 0 {
					drag.knob = hit
					if hit < 0 {
						drag.knob = 0
						if math.Abs(xVal-*high) < math.Abs(xVal-*low) || xVal > *high {
							drag.knob = 1
						}
					}
					drag.pending = *low == *high
					drag.overlapGrab = drag.pending && hit >= 0
					drag.startValue = *low
					drag.startFrac = rangeRawFraction(px-dragDX, layoutW, inset, rtl)
				}
				if drag.overlapGrab {
					xVal = drag.startValue + (float64(f)-float64(drag.startFrac))*(maxVal-minVal)
				}
				apply := true
				if drag.pending {
					to := snapSliderValue(xVal, minVal, maxVal, o.Step)
					switch {
					case xVal < *low && to < *low:
						drag.knob = 0
						drag.pending = false
					case xVal > *high && to > *high:
						drag.knob = 1
						drag.pending = false
					default:
						apply = false
					}
				}
				if apply {
					if drag.knob == 0 {
						setEndpoint(low, xVal, minVal, *high)
					} else {
						setEndpoint(high, xVal, *low, maxVal)
					}
				}
				knobs[drag.knob].Focus(ui.FocusOptions{PreventScroll: true})
			} else if !rawPressed {
				// Single-frame press+release without a preceding Dragged frame.
				if drag.knob < 0 && !drag.keyClaimed && !out.keyStepFired {
					switch {
					case trackClick:
						px, _, _ := control.PointerPosition()
						f := rangeRawFraction(px, layoutW, inset, rtl)
						xVal := minVal + float64(max(0, min(1, f)))*(maxVal-minVal)
						chosen := 0
						if math.Abs(xVal-*high) < math.Abs(xVal-*low) || xVal > *high {
							chosen = 1
						}
						if chosen == 0 {
							setEndpoint(low, xVal, minVal, *high)
						} else {
							setEndpoint(high, xVal, *low, maxVal)
						}
						knobs[chosen].Focus(ui.FocusOptions{PreventScroll: true})
					case k1Click:
						knobs[1].Focus(ui.FocusOptions{PreventScroll: true})
					case k0Click:
						knobs[0].Focus(ui.FocusOptions{PreventScroll: true})
					}
				}
				drag.reset()
			}
		} else {
			drag.reset()
		}

		// Position knobs and update accessibility ranges from final values.
		for k, v := range [2]*float64{low, high} {
			frac := sliderFraction(*v, minVal, maxVal)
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

	if drag.keyClaimed {
		// A release and the next press can both arrive before another build.
		track.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
				drag.reset()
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
	lowOnTop := (activeThumb == 0 && (input.pressed || input.focused0)) || input.hover0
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
		x0 := sliderThumbCenterX(r.X, r.W, inset, f0)
		x1 := sliderThumbCenterX(r.X, r.W, inset, f1)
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

func rangeKnobLabel(groupLabel string, idx int) string {
	suffix := "minimum"
	if idx == 1 {
		suffix = "maximum"
	}
	if groupLabel == "" {
		return suffix
	}
	return groupLabel + " " + suffix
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

func rangeRawFraction(localX, width, inset float32, rtl bool) float32 {
	spanW := max(width-2*inset, 1)
	f := (localX - inset) / spanW
	if rtl {
		f = 1 - f
	}
	return f
}

func snapSliderValue(v, minVal, maxVal, step float64) float64 {
	v = math.Max(minVal, math.Min(maxVal, v))
	if step <= 0 {
		return v
	}
	v = minVal + math.Round((v-minVal)/step)*step
	if v > maxVal {
		v -= step
	}
	if v < minVal {
		v = minVal
	}
	d := max(floatDecimals(step), floatDecimals(minVal))
	if d >= 15 {
		return v
	}
	r, err := strconv.ParseFloat(strconv.FormatFloat(v, 'f', d, 64), 64)
	if err != nil {
		return v
	}
	if r == 0 {
		r = 0
	}
	return r
}
