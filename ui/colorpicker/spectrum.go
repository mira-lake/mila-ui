package colorpicker

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

var hueGradientStops = [7]ui.GradientStop{
	{Color: ui.RGB(255, 0, 0), At: 0},
	{Color: ui.RGB(255, 255, 0), At: 1.0 / 6.0},
	{Color: ui.RGB(0, 255, 0), At: 2.0 / 6.0},
	{Color: ui.RGB(0, 255, 255), At: 3.0 / 6.0},
	{Color: ui.RGB(0, 0, 255), At: 4.0 / 6.0},
	{Color: ui.RGB(255, 0, 255), At: 5.0 / 6.0},
	{Color: ui.RGB(255, 0, 0), At: 1},
}

type spectrumPress struct {
	saturation, brightness float64
	active                 bool
}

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

func paintColorWell(p *ui.Painter, r ui.Rect, radius float32, color ui.Color, dark bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	if color.A < 255 {
		p.Clip(r, radius, func() {
			paintCheckerPattern(p, r, 5, dark)
			p.Fill(r, color, 0)
		})
	} else {
		p.Fill(r, color, radius)
	}
	rim := ui.RGBA(0, 0, 0, 0.11)
	if dark {
		rim = ui.RGBA(255, 255, 255, 0.15)
	}
	p.Stroke(r, rim, radius, 1)
}

func paintCheckerPattern(p *ui.Painter, r ui.Rect, cell float32, dark bool) {
	lightCheck := ui.RGB(255, 255, 255)
	darkCheck := ui.RGB(220, 218, 211)
	if dark {
		lightCheck = ui.RGB(52, 52, 48)
		darkCheck = ui.RGB(34, 34, 31)
	}
	p.Fill(r, lightCheck, 0)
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
			p.Fill(ui.Rect{X: x, Y: y, W: w, H: h}, darkCheck, 0)
		}
	}
}

func spectrumCanvas(c *ui.Context, state *ColorPickerState, color *ui.Color, o ColorPickerOptions, reduced bool) ui.Element {
	t := c.Theme()
	rtl := c.Direction() == ui.RightToLeft
	editable := !o.Disabled && !o.ReadOnly
	satPct := math.Round(state.hsv.S * 100)
	valPct := math.Round(state.hsv.V * 100)

	c.Key("sv-spectrum")
	sq := ui.Box(c).FillWidth().MinWidth(0).Height(152).Radius(8).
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
		if b.W > 0 && b.H > 0 {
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
			next := state.hsv
			next.S = 0
			state.applyHSV(next, color, o.OnChange)
		})
		sq.OnShortcut(0, ui.KeyEnd, func() {
			next := state.hsv
			next.S = 1
			next.V = 1
			state.applyHSV(next, color, o.OnChange)
		})
	}

	activeScale := float32(1)
	if dragging {
		activeScale = 1.12
	}
	if !reduced {
		activeScale = sq.AnimateTo("sv-loupe-scale", activeScale, ui.Animation{Duration: 110 * time.Millisecond})
	}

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
	dark := t.Dark

	sq.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Clip(r, 8, func() {
			p.FillGradient(r, ui.LinearGradient{
				From:  ui.RGB(255, 255, 255),
				To:    pureHue,
				Angle: horizAngle,
			}, 0)
			p.FillGradient(r, ui.LinearGradient{
				From:  ui.RGBA(0, 0, 0, 0),
				To:    ui.RGB(0, 0, 0),
				Angle: 180,
			}, 0)
		})
		rim := ui.RGBA(0, 0, 0, 0.09)
		if dark {
			rim = ui.RGBA(255, 255, 255, 0.12)
		}
		p.Stroke(r, rim, 8, 1)

		cx := r.X + satFrac*r.W
		cy := r.Y + valFrac*r.H
		rad := 9.5 * activeScale
		thumb := ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}
		p.Shadow(thumb, rad, 0, 1.5, 4.5, 0, ui.RGBA(0, 0, 0, 0.34))
		p.Fill(thumb, ui.RGB(255, 255, 255), rad)
		inner := rad - 2.5
		if inner > 1 {
			p.Fill(ui.Rect{X: cx - inner, Y: cy - inner, W: inner * 2, H: inner * 2}, opaqueSample, inner)
		}
		p.Stroke(thumb, ui.RGBA(0, 0, 0, 0.16), rad, 0.75)
		if focusVis {
			p.FocusRing(thumb, [4]float32{rad, rad, rad, rad})
		}
	})
	return sq
}

func hueSlider(c *ui.Context, state *ColorPickerState, color *ui.Color, o ColorPickerOptions, reduced bool) ui.Element {
	const thumbRadius float32 = 9.5
	rtl := c.Direction() == ui.RightToLeft
	editable := !o.Disabled && !o.ReadOnly

	c.Key("hue-slider")
	input := &state.hueInput
	hue := state.hsv.H
	s := ui.SliderBase(c, &input.value, 0, 360).
		FillWidth().MinWidth(0).Height(24).PaddingX(thumbRadius).
		Step(1).Range(0, 360, hue).FocusRing(false).
		Label(i18n.Text(c, "colorPickerHueLabel", nil)).
		Value(fmt.Sprintf("%d°", int(math.Round(hue)))).
		Disabled(o.Disabled || o.ReadOnly).DimDisabled(o.Disabled)

	btn, held := s.PressedButton()
	previous := input.sync(hue, editable && held && btn == 0)
	if editable {
		s.OnChange(func() {
			next := state.hsv
			next.H = input.value
			state.applyHSV(next, color, o.OnChange)
		})
		incKey, decKey := ui.KeyRight, ui.KeyLeft
		if rtl {
			incKey, decKey = ui.KeyLeft, ui.KeyRight
		}
		stepHue := func(dh float64) {
			next := state.hsv
			next.H = max(0, min(360, next.H+dh))
			state.applyHSV(next, color, o.OnChange)
		}
		s.OnShortcut(ui.Shift, incKey, func() { stepHue(10) })
		s.OnShortcut(ui.Shift, ui.KeyUp, func() { stepHue(10) })
		s.OnShortcut(ui.Shift, decKey, func() { stepHue(-10) })
		s.OnShortcut(ui.Shift, ui.KeyDown, func() { stepHue(-10) })
	}

	if px, _, over := s.PointerPosition(); editable && !held && over && s.Clicked() {
		if b := s.Bounds(); b.W > 2*thumbRadius {
			f := colorcore.Clamp01(float64(px-thumbRadius) / float64(b.W-2*thumbRadius))
			if rtl {
				f = 1 - f
			}
			h := math.Round(f * 360)
			if (!previous.pressed || previous.value != h) && math.Abs(h-hue) > 1e-6 {
				next := state.hsv
				next.H = h
				state.applyHSV(next, color, o.OnChange)
			}
		}
	}
	thumbScale := float32(1)
	if editable && held && btn == 0 {
		thumbScale = 1.12
	}
	if !reduced {
		thumbScale = s.AnimateTo("hue-thumb-scale", thumbScale, ui.Animation{Duration: 110 * time.Millisecond})
	}

	frac := float32(colorcore.Clamp01(state.hsv.H / 360))
	if rtl {
		frac = 1 - frac
	}
	angle := float32(90)
	if rtl {
		angle = 270
	}
	pureHue := fromCoreRGBA((colorcore.HSVA{H: state.hsv.H, S: 1, V: 1, A: 1}).ToRGBA8())
	focusVis := s.FocusVisible()
	dark := c.Theme().Dark

	s.Draw(func(p *ui.Painter, r ui.Rect) {
		const trackH float32 = 12
		track := ui.Rect{X: r.X, Y: r.Y + (r.H-trackH)/2, W: r.W, H: trackH}
		p.FillGradient(track, ui.LinearGradient{
			Angle: angle,
			Stops: hueGradientStops[:],
		}, trackH/2)
		rim := ui.RGBA(0, 0, 0, 0.10)
		if dark {
			rim = ui.RGBA(255, 255, 255, 0.14)
		}
		p.Stroke(track, rim, trackH/2, 1)

		cx := r.X + thumbRadius + (r.W-2*thumbRadius)*frac
		cy := r.Y + r.H/2
		paintSliderThumb(p, cx, cy, thumbRadius*thumbScale, pureHue, false, dark, focusVis)
	})
	return s
}

func opacitySlider(c *ui.Context, state *ColorPickerState, color *ui.Color, o ColorPickerOptions, reduced bool) ui.Element {
	const thumbRadius float32 = 9.5
	rtl := c.Direction() == ui.RightToLeft
	editable := !o.Disabled && !o.ReadOnly

	c.Key("opacity-slider")
	input := &state.opacityInput
	alphaPct := state.hsv.A * 100
	s := ui.SliderBase(c, &input.value, 0, 100).
		FillWidth().MinWidth(0).Height(24).PaddingX(thumbRadius).
		Step(1).Range(0, 100, alphaPct).FocusRing(false).
		Label(i18n.Text(c, "colorPickerOpacityLabel", nil)).
		Value(fmt.Sprintf("%d%%", int(math.Round(alphaPct)))).
		Disabled(o.Disabled || o.ReadOnly).DimDisabled(o.Disabled)

	btn, held := s.PressedButton()
	previous := input.sync(alphaPct, editable && held && btn == 0)
	if editable {
		s.OnChange(func() {
			next := state.hsv
			next.A = colorcore.Clamp01(input.value / 100)
			state.applyHSV(next, color, o.OnChange)
		})
		incKey, decKey := ui.KeyRight, ui.KeyLeft
		if rtl {
			incKey, decKey = ui.KeyLeft, ui.KeyRight
		}
		stepAlpha := func(da float64) {
			next := state.hsv
			next.A = colorcore.Clamp01(next.A + da)
			state.applyHSV(next, color, o.OnChange)
		}
		s.OnShortcut(ui.Shift, incKey, func() { stepAlpha(0.10) })
		s.OnShortcut(ui.Shift, ui.KeyUp, func() { stepAlpha(0.10) })
		s.OnShortcut(ui.Shift, decKey, func() { stepAlpha(-0.10) })
		s.OnShortcut(ui.Shift, ui.KeyDown, func() { stepAlpha(-0.10) })
	}

	if px, _, over := s.PointerPosition(); editable && !held && over && s.Clicked() {
		if b := s.Bounds(); b.W > 2*thumbRadius {
			f := colorcore.Clamp01(float64(px-thumbRadius) / float64(b.W-2*thumbRadius))
			if rtl {
				f = 1 - f
			}
			pct := math.Round(f * 100)
			if (!previous.pressed || previous.value != pct) && math.Abs(pct-alphaPct) > 1e-6 {
				next := state.hsv
				next.A = pct / 100
				state.applyHSV(next, color, o.OnChange)
			}
		}
	}
	thumbScale := float32(1)
	if editable && held && btn == 0 {
		thumbScale = 1.12
	}
	if !reduced {
		thumbScale = s.AnimateTo("opacity-thumb-scale", thumbScale, ui.Animation{Duration: 110 * time.Millisecond})
	}

	frac := float32(colorcore.Clamp01(state.hsv.A))
	if rtl {
		frac = 1 - frac
	}
	angle := float32(90)
	if rtl {
		angle = 270
	}
	opaqueRGB := fromCoreRGBA((colorcore.HSVA{H: state.hsv.H, S: state.hsv.S, V: state.hsv.V, A: 1}).ToRGBA8())
	current := color.SRGB()
	focusVis := s.FocusVisible()
	dark := c.Theme().Dark

	s.Draw(func(p *ui.Painter, r ui.Rect) {
		const trackH float32 = 12
		track := ui.Rect{X: r.X, Y: r.Y + (r.H-trackH)/2, W: r.W, H: trackH}
		p.Clip(track, trackH/2, func() {
			paintCheckerPattern(p, track, 6, dark)
			p.FillGradient(track, ui.LinearGradient{
				From:  opaqueRGB.Alpha(0),
				To:    opaqueRGB,
				Angle: angle,
			}, 0)
		})
		rim := ui.RGBA(0, 0, 0, 0.10)
		if dark {
			rim = ui.RGBA(255, 255, 255, 0.14)
		}
		p.Stroke(track, rim, trackH/2, 1)

		cx := r.X + thumbRadius + (r.W-2*thumbRadius)*frac
		cy := r.Y + r.H/2
		paintSliderThumb(p, cx, cy, thumbRadius*thumbScale, current, true, dark, focusVis)
	})
	return s
}

func paintSliderThumb(p *ui.Painter, cx, cy, rad float32, fill ui.Color, checker, dark, focusVis bool) {
	thumb := ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}
	p.Shadow(thumb, rad, 0, 1.5, 4, 0, ui.RGBA(0, 0, 0, 0.30))
	p.Fill(thumb, ui.RGB(255, 255, 255), rad)
	inner := rad - 2.5
	if inner > 1 {
		ir := ui.Rect{X: cx - inner, Y: cy - inner, W: inner * 2, H: inner * 2}
		if checker && fill.A < 255 {
			p.Clip(ir, inner, func() {
				paintCheckerPattern(p, ir, 3.5, dark)
				p.Fill(ir, fill, 0)
			})
		} else {
			p.Fill(ir, fill, inner)
		}
	}
	p.Stroke(thumb, ui.RGBA(0, 0, 0, 0.16), rad, 0.75)
	if focusVis {
		p.FocusRing(thumb, [4]float32{rad, rad, rad, rad})
	}
}
