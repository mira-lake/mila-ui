package colorpicker

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type spectrumPress struct {
	saturation, brightness float64
	active                 bool
}

func sampleScale(el ui.Element, key string, pressed, reduced bool) float32 {
	scale := float32(1)
	if pressed {
		scale = 1.12
	}
	if reduced {
		return scale
	}
	return el.AnimateTo(key, scale, ui.Animation{Duration: 110 * time.Millisecond})
}

func paintColorWell(p *ui.Painter, r ui.Rect, radius float32, color ui.Color, mode theme.AppearanceMode, rim ui.Color) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	if color.A < 255 {
		p.Clip(r, radius, func() {
			paintCheckerPattern(p, r, 5, mode)
			p.Fill(r, color, 0)
		})
	} else {
		p.Fill(r, color, radius)
	}
	p.Stroke(r, rim, radius, 1)
}

func paintCheckerPattern(p *ui.Painter, r ui.Rect, cell float32, mode theme.AppearanceMode) {
	pair := lightChecker
	if mode != theme.AppearanceLight {
		pair = darkChecker
	}
	p.Fill(r, pair[0], 0)
	if cell <= 0 {
		return
	}
	cols := int(math.Ceil(float64(r.W / cell)))
	rows := int(math.Ceil(float64(r.H / cell)))
	for row := range rows {
		y := r.Y + float32(row)*cell
		h := min(cell, r.Y+r.H-y)
		for col := row % 2; col < cols; col += 2 {
			x := r.X + float32(col)*cell
			w := min(cell, r.X+r.W-x)
			p.Fill(ui.Rect{X: x, Y: y, W: w, H: h}, pair[1], 0)
		}
	}
}

func spectrumCanvas(c *ui.Context, state *State, color *ui.Color, o Options, reduced bool, tok *theme.Tokens, canEdit func() bool) ui.Element {
	rtl := c.Direction() == ui.RightToLeft
	editable := !o.Disabled && !o.ReadOnly
	satPct := math.Round(state.hsv.S * 100)
	valPct := math.Round(state.hsv.V * 100)

	spectrumRadius := tok.Radius.Card
	c.Key("sv-spectrum")
	sq := ui.Box(c).FillWidth().MinWidth(0).Height(152).Radius(spectrumRadius).
		Role(ui.RoleSlider).
		Label(i18n.Text(c, "colorPickerSVLabel", nil)).
		Range(0, 100, satPct).Step(1).
		Value(fmt.Sprintf("%d%%, %d%%", int(satPct), int(valPct))).
		Disabled(o.Disabled || o.ReadOnly).DimDisabled(o.Disabled).FocusRing(false)
	if editable {
		sq.Focusable().Cursor(ui.CursorCrosshair)
	}

	_, _, _ = sq.Dragged()
	px, py, over := sq.PointerPosition()
	btn, held := sq.PressedButton()
	primary := editable && held && btn == 0
	dragging := primary || (editable && over && sq.Clicked())
	if dragging {
		b := sq.Bounds()
		if b.W > 0 && b.H > 0 && canEdit() {
			u := colorcore.Clamp01(float64(px) / float64(b.W))
			if rtl {
				u = 1 - u
			}
			v := colorcore.Clamp01(1 - float64(py)/float64(b.H))
			sample := spectrumPress{u, v, true}
			if sample != state.spectrumPress && (math.Abs(u-state.hsv.S) > 1e-6 || math.Abs(v-state.hsv.V) > 1e-6) {
				next := state.hsv
				next.S = u
				next.V = v
				state.applyHSV(next, color, o.OnChange)
				c.Invalidate()
			}
			state.spectrumPress = sample
		}
		if !sq.Focused() {
			sq.Focus()
		}
	}
	if !primary {
		state.spectrumPress = spectrumPress{}
	}

	if editable {
		incKey, decKey := ui.KeyRight, ui.KeyLeft
		if rtl {
			incKey, decKey = ui.KeyLeft, ui.KeyRight
		}
		stepSV := func(ds, dv float64) {
			if !canEdit() {
				return
			}
			next := state.hsv
			next.S = colorcore.Clamp01(next.S + ds)
			next.V = colorcore.Clamp01(next.V + dv)
			state.applyHSV(next, color, o.OnChange)
		}
		sq.OnShortcut(0, incKey, func() { stepSV(0.01, 0) })
		sq.OnShortcut(0, decKey, func() { stepSV(-0.01, 0) })
		sq.OnShortcut(0, ui.KeyUp, func() { stepSV(0, 0.01) })
		sq.OnShortcut(0, ui.KeyDown, func() { stepSV(0, -0.01) })
		sq.OnShortcut(ui.Shift, incKey, func() { stepSV(0.10, 0) })
		sq.OnShortcut(ui.Shift, decKey, func() { stepSV(-0.10, 0) })
		sq.OnShortcut(ui.Shift, ui.KeyUp, func() { stepSV(0, 0.10) })
		sq.OnShortcut(ui.Shift, ui.KeyDown, func() { stepSV(0, -0.10) })
		sq.OnShortcut(0, ui.KeyHome, func() {
			if !canEdit() {
				return
			}
			next := state.hsv
			next.S = 0
			state.applyHSV(next, color, o.OnChange)
		})
		sq.OnShortcut(0, ui.KeyEnd, func() {
			if !canEdit() {
				return
			}
			next := state.hsv
			next.S = 1
			next.V = 1
			state.applyHSV(next, color, o.OnChange)
		})
	}

	activeScale := sampleScale(sq, "sv-loupe-scale", dragging, reduced)

	pureHue := fromCoreRGBA((colorcore.HSVA{H: state.hsv.H, S: 1, V: 1, A: 1}).ToRGBA8())
	opaqueSample := fromCoreRGBA((colorcore.HSVA{H: state.hsv.H, S: state.hsv.S, V: state.hsv.V, A: 1}).ToRGBA8())
	satFrac := float32(state.hsv.S)
	if rtl {
		satFrac = 1 - satFrac
	}
	valFrac := float32(1 - state.hsv.V)
	horizAngle := float32(90)
	if rtl {
		horizAngle = 270
	}
	focusVis := sq.FocusVisible()
	borderControl := tok.Border.Control
	thumbStyle := resolveSliderThumbStyle(tok)

	sq.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Clip(r, spectrumRadius, func() {
			p.FillGradient(r, ui.LinearGradient{
				From:  spectrumWhite,
				To:    pureHue,
				Angle: horizAngle,
			}, 0)
			p.FillGradient(r, valueGradient, 0)
		})
		p.Stroke(r, borderControl, spectrumRadius, 1)

		cx := r.X + satFrac*r.W
		cy := r.Y + valFrac*r.H
		paintSliderThumb(p, cx, cy, 9.5*activeScale, opaqueSample, false, focusVis, thumbStyle)
	})
	return sq
}

type sliderThumbStyle struct {
	shadow theme.ShadowSpec
	mode   theme.AppearanceMode
	focus  theme.FocusTokens
}

func resolveSliderThumbStyle(tok *theme.Tokens) sliderThumbStyle {
	return sliderThumbStyle{
		shadow: tok.Shadow.Subtle,
		mode:   tok.Mode,
		focus:  tok.Focus,
	}
}

func paintSliderThumb(p *ui.Painter, cx, cy, rad float32, fill ui.Color, checker, focusVis bool, style sliderThumbStyle) {
	thumb := ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}
	style.shadow.Paint(p, thumb, rad)
	p.Fill(thumb, sampleLightInk, rad)
	inner := rad - 2.5
	if inner > 1 {
		ir := ui.Rect{X: cx - inner, Y: cy - inner, W: inner * 2, H: inner * 2}
		if checker && fill.A < 255 {
			p.Clip(ir, inner, func() {
				paintCheckerPattern(p, ir, 3.5, style.mode)
				p.Fill(ir, fill, 0)
			})
		} else {
			p.Fill(ir, fill, inner)
		}
	}
	p.Stroke(thumb, sampleDarkInk, rad, 0.75)
	if focusVis {
		paintSampleFocus(p, thumb, rad, style.focus)
	}
}

// Paint the ring around the sampled color, which moves independently of its control.
func paintSampleFocus(p *ui.Painter, r ui.Rect, radius float32, focus theme.FocusTokens) {
	width := focus.Width
	if width <= 0 {
		width = theme.BorderWidthStrong
	}
	expand := focus.Offset + width
	outer := ui.Rect{X: r.X - expand, Y: r.Y - expand, W: r.W + 2*expand, H: r.H + 2*expand}
	p.Stroke(outer, focus.Ring, max(0, radius+expand), width)
}
