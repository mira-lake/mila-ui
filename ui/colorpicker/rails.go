package colorpicker

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type railInput struct {
	value   float64
	pressed bool
}

func (r *railInput) sync(shown float64, pressed bool) railInput {
	previous := *r
	// While captured, MyGo updates the binding at every pass. Retain its
	// last input separately from the color the host displays.
	if !pressed || !r.pressed {
		r.value = shown
	}
	r.pressed = pressed
	return previous
}

type sliderChannel string

const (
	hueChannel      sliderChannel = "hue-slider"
	opacityChannel  sliderChannel = "opacity-slider"
	railThumbRadius float32       = 9.5
)

func (ch sliderChannel) value(hsv colorcore.HSVA) float64 {
	if ch == opacityChannel {
		return hsv.A * 100
	}
	return hsv.H
}

func channelSlider(c *ui.Context, ch sliderChannel, state *State, color *ui.Color, o Options, reduced bool, tok *theme.Tokens, canEdit func() bool) {
	rtl := c.Direction() == ui.RightToLeft
	editable := !o.Disabled && !o.ReadOnly
	input, limit := &state.hueInput, 360.0
	label, unit := "colorPickerHueLabel", "°"
	if ch == opacityChannel {
		input, limit = &state.opacityInput, 100
		label, unit = "colorPickerOpacityLabel", "%"
	}
	shown := ch.value(state.hsv)
	s := ui.SliderBase(c.Key(string(ch)), &input.value, 0, limit).
		FillWidth().MinWidth(0).Height(24).PaddingX(railThumbRadius).
		Step(1).Range(0, limit, shown).FocusRing(false).
		Label(i18n.Text(c, label, nil)).
		Value(fmt.Sprintf("%d%s", int(math.Round(shown)), unit)).
		Disabled(!editable).DimDisabled(o.Disabled)

	btn, held := s.PressedButton()
	pressed := editable && held && btn == 0
	previous := input.sync(shown, pressed)
	if editable {
		commit := func(value float64) {
			if !canEdit() {
				return
			}
			next := state.hsv
			if ch == opacityChannel {
				next.A = value / 100
			} else {
				next.H = value
			}
			state.applyHSV(next, color, o.OnChange)
		}
		s.OnChange(func() { commit(input.value) })
		increase, decrease := ui.KeyRight, ui.KeyLeft
		if rtl {
			increase, decrease = decrease, increase
		}
		stepUp := func() { commit(min(limit, ch.value(state.hsv)+10)) }
		stepDown := func() { commit(max(0, ch.value(state.hsv)-10)) }
		s.OnShortcut(ui.Shift, increase, stepUp)
		s.OnShortcut(ui.Shift, ui.KeyUp, stepUp)
		s.OnShortcut(ui.Shift, decrease, stepDown)
		s.OnShortcut(ui.Shift, ui.KeyDown, stepDown)

		if px, _, over := s.PointerPosition(); !held && over && s.Clicked() {
			if w := s.Bounds().W; w > 2*railThumbRadius {
				fraction := colorcore.Clamp01(float64(px-railThumbRadius) / float64(w-2*railThumbRadius))
				if rtl {
					fraction = 1 - fraction
				}
				value := math.Round(limit * fraction)
				if (!previous.pressed || previous.value != value) && math.Abs(value-shown) > 1e-6 {
					commit(value)
				}
			}
		}
	}

	scale := sampleScale(s, "thumb-scale", pressed, reduced)
	frac := float32(colorcore.Clamp01(ch.value(state.hsv) / limit))
	angle := float32(90)
	if rtl {
		frac = 1 - frac
		angle = 270
	}
	drawChannelRail(s, ch, state.hsv, *color, frac, angle, scale, tok)
}

func drawChannelRail(s ui.Element, ch sliderChannel, hsv colorcore.HSVA, current ui.Color, frac, angle, scale float32, tok *theme.Tokens) {
	checker := ch == opacityChannel
	gradient := ui.LinearGradient{Angle: angle, Stops: hueGradientStops[:]}
	var sample ui.Color
	if checker {
		sample = current.SRGB()
		hsv.A = 1
		gradient = ui.LinearGradient{From: spectrumTransparent, To: fromCoreRGBA(hsv.ToRGBA8()), Angle: angle}
	} else {
		sample = fromCoreRGBA((colorcore.HSVA{H: hsv.H, S: 1, V: 1, A: 1}).ToRGBA8())
	}
	focusVis := s.FocusVisible()
	mode := tok.Mode
	borderControl := tok.Border.Control
	thumbStyle := resolveSliderThumbStyle(tok)
	s.Draw(func(p *ui.Painter, r ui.Rect) {
		const trackH float32 = 12
		track := ui.Rect{X: r.X, Y: r.Y + (r.H-trackH)/2, W: r.W, H: trackH}
		if checker {
			p.Clip(track, trackH/2, func() {
				paintCheckerPattern(p, track, 6, mode)
				p.FillGradient(track, gradient, 0)
			})
		} else {
			p.FillGradient(track, gradient, trackH/2)
		}
		p.Stroke(track, borderControl, trackH/2, 1)

		cx := r.X + railThumbRadius + (r.W-2*railThumbRadius)*frac
		paintSliderThumb(p, cx, r.Y+r.H/2, railThumbRadius*scale, sample, checker, focusVis, thumbStyle)
	})
}
