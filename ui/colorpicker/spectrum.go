package colorpicker

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var thumbScaleAnimSpec = ui.Animation{Duration: 110 * time.Millisecond}

func paintColorWell(p *ui.Painter, r ui.Rect, radius float32, color s.Color, mode theme.AppearanceMode, rim s.Color) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	col := paintutil.Color(p.Theme(), color).SRGB()
	rim = paintutil.Color(p.Theme(), rim)
	if col.A < 255 {
		p.Clip(r, radius, func() {
			paintCheckerPattern(p, r, 5, mode)
			p.Fill(r, col, 0)
		})
	} else {
		p.Fill(r, col, radius)
	}
	p.Border(r, rim, 1, radius)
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

func spectrumCanvas(
	c *ui.Context,
	st *State,
	colorSig *ui.Signal[s.Color],
	bindGen uint64,
	tokens ui.Reader[*theme.Tokens],
	dirReader ui.Reader[ui.Direction],
	readDisabled func() bool,
	readReadOnly func() bool,
	reduced ui.Reader[bool],
	readOnChange func() func(s.Color),
	canEdit func() bool,
) ui.Element {
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	editableFn := func() bool { return !readDisabled() && !readReadOnly() }

	sq := ui.Box().
		Role(ui.RoleSlider).
		Label(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerSVLabel", nil)
		}).
		Range(0, 100, func() float64 {
			st.track()
			return math.Round(st.hsv.S * 100)
		}).
		Step(1).
		Value(func() string {
			st.track()
			return fmt.Sprintf("%d%%, %d%%", int(math.Round(st.hsv.S*100)), int(math.Round(st.hsv.V*100)))
		}).
		Disabled(func() bool { return readDisabled() || readReadOnly() }).
		DimDisabled(ui.Untrack(readDisabled)).
		Focusable().
		FocusRing(false)

	ui.Watch(readDisabled, func(d, _ bool) {
		if sq.Valid() {
			sq.DimDisabled(d)
		}
	})

	sq.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		cur := s.CursorDefault
		if editableFn() {
			cur = s.CursorCrosshair
		}
		return s.Of(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Height(152),
			s.Radius(tok.Radius.Card),
			s.Cursor(cur),
		)
	}))

	inView := sq.InView(ui.InViewOptions{})
	draggingSig := ui.NewSignal(false).OwnedWrite()
	scaleAnim := ui.NewAnimated(1, thumbScaleAnimSpec)

	canAnimate := func() bool {
		return !reduced.Get() && !winHidden.Get() && winActive.Get() && inView.Get() && !readDisabled()
	}
	readers.WatchSnapshot(func() [2]bool {
		return [2]bool{draggingSig.Get(), canAnimate()}
	}, func(next, _ [2]bool) {
		target := float32(1)
		if next[0] {
			target = 1.12
		}
		if !next[1] {
			paintutil.Snap(scaleAnim, target)
			return
		}
		scaleAnim.Set(target)
	})

	dragActive := false
	lastU, lastV := -1.0, -1.0
	cancelDrag := func() {
		if !dragActive {
			return
		}
		dragActive = false
		lastU, lastV = -1, -1
		draggingSig.Set(false)
	}

	applyPoint := func(wx, wy, localX, localY float32) {
		if !canEdit() || st.bindGen != bindGen {
			cancelDrag()
			return
		}
		lx, ly, ok := sq.WindowToLocal(wx, wy)
		if !ok {
			lx, ly = localX, localY
		}
		b := sq.LayoutBounds()
		if b.W <= 0 || b.H <= 0 {
			return
		}
		u := colorcore.Clamp01(float64(lx) / float64(b.W))
		if dirReader.Peek() == ui.RightToLeft {
			u = 1 - u
		}
		v := colorcore.Clamp01(1 - float64(ly)/float64(b.H))
		if u == lastU && v == lastV {
			return
		}
		lastU, lastV = u, v
		if math.Abs(u-st.hsv.S) > 1e-6 || math.Abs(v-st.hsv.V) > 1e-6 {
			next := st.hsv
			next.S = u
			next.V = v
			st.applyHSVResolved(next, colorSig, nativeTheme(tokens.Peek()), peekChange(readOnChange))
		}
	}

	sq.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				cancelDrag()
				return
			}
			if !ui.Untrack(editableFn) || !canEdit() || st.bindGen != bindGen {
				cancelDrag()
				return
			}
			dragActive = true
			lastU, lastV = -1, -1
			draggingSig.Set(true)
			if !ui.Untrack(sq.Focused) {
				sq.Focus(ui.FocusOptions{PreventScroll: true})
			}
			applyPoint(ev.Window.X, ev.Window.Y, ev.X, ev.Y)
		case ui.PointerMove:
			if !dragActive {
				return
			}
			applyPoint(ev.Window.X, ev.Window.Y, ev.X, ev.Y)
		case ui.PointerRelease:
			if ev.Button != 0 {
				cancelDrag()
				return
			}
			if dragActive {
				applyPoint(ev.Window.X, ev.Window.Y, ev.X, ev.Y)
			}
			cancelDrag()
		case ui.PointerCancel:
			cancelDrag()
		}
	})
	sq.OnPressOutside(cancelDrag)
	sq.OnFocus(func(focused bool) {
		if !focused {
			cancelDrag()
		}
	})

	sq.OnKey(func(ev ui.KeyEvent) bool {
		if !ui.Untrack(editableFn) || !canEdit() || st.bindGen != bindGen {
			return false
		}
		if ev.Mods != 0 && ev.Mods != ui.Shift {
			return false
		}
		rtl := dirReader.Peek() == ui.RightToLeft
		incKey, decKey := ui.KeyRight, ui.KeyLeft
		if rtl {
			incKey, decKey = ui.KeyLeft, ui.KeyRight
		}
		step := 0.01
		if ev.Mods == ui.Shift {
			step = 0.10
		}
		applyStep := func(ds, dv float64) bool {
			cancelDrag()
			next := st.hsv
			next.S = colorcore.Clamp01(next.S + ds)
			next.V = colorcore.Clamp01(next.V + dv)
			st.applyHSVResolved(next, colorSig, nativeTheme(tokens.Peek()), peekChange(readOnChange))
			return true
		}
		switch ev.Key {
		case incKey:
			return applyStep(step, 0)
		case decKey:
			return applyStep(-step, 0)
		case ui.KeyUp:
			return applyStep(0, step)
		case ui.KeyDown:
			return applyStep(0, -step)
		case ui.KeyHome:
			if ev.Mods != 0 {
				return false
			}
			cancelDrag()
			next := st.hsv
			next.S = 0
			st.applyHSVResolved(next, colorSig, nativeTheme(tokens.Peek()), peekChange(readOnChange))
			return true
		case ui.KeyEnd:
			if ev.Mods != 0 {
				return false
			}
			cancelDrag()
			next := st.hsv
			next.S = 1
			next.V = 1
			st.applyHSVResolved(next, colorSig, nativeTheme(tokens.Peek()), peekChange(readOnChange))
			return true
		}
		return false
	})

	// Repaint when HSV, thumb scale, focus visibility, direction, or theme changes.
	readers.WatchSnapshot(func() [6]uint64 {
		st.track()
		_ = tokens.Get()
		var fv uint64
		if sq.FocusVisible() {
			fv = 1
		}
		return [6]uint64{
			math.Float64bits(st.hsv.H),
			math.Float64bits(st.hsv.S),
			math.Float64bits(st.hsv.V),
			uint64(math.Float32bits(scaleAnim.Get())),
			fv,
			uint64(dirReader.Get()),
		}
	}, func(_, _ [6]uint64) {
		if sq.Valid() {
			sq.Repaint()
		}
	})

	sq.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		rtl := dirReader.Peek() == ui.RightToLeft
		hsv := st.hsv
		spectrumRadius := tok.Radius.Card
		pureHue := fromCoreRGBA((colorcore.HSVA{H: hsv.H, S: 1, V: 1, A: 1}).ToRGBA8())
		opaqueSample := fromCoreRGBA((colorcore.HSVA{H: hsv.H, S: hsv.S, V: hsv.V, A: 1}).ToRGBA8())
		satFrac := float32(hsv.S)
		horizAngle := float32(90)
		if rtl {
			satFrac = 1 - satFrac
			horizAngle = 270
		}
		valFrac := float32(1 - hsv.V)

		p.Clip(r, spectrumRadius, func() {
			p.FillGradient(r, ui.LinearGradient{
				From:  spectrumWhite,
				To:    pureHue,
				Angle: horizAngle,
			}, 0)
			p.FillGradient(r, valueGradient, 0)
		})
		p.Border(r, paintutil.Color(p.Theme(), tok.Border.Control), 1, spectrumRadius)

		cx := r.X + satFrac*r.W
		cy := r.Y + valFrac*r.H
		activeScale := scaleAnim.Peek()
		focusVis := ui.Untrack(sq.FocusVisible)
		paintSliderThumb(p, cx, cy, 9.5*activeScale, opaqueSample, false, focusVis, resolveSliderThumbStyle(tok))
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

func paintSliderThumb(p *ui.Painter, cx, cy, rad float32, fill s.Color, checker, focusVis bool, style sliderThumbStyle) {
	thumb := ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}
	style.shadow.Paint(p, thumb, rad)
	p.Fill(thumb, sampleLightInk, rad)
	inner := rad - 2.5
	if inner > 1 {
		ir := ui.Rect{X: cx - inner, Y: cy - inner, W: inner * 2, H: inner * 2}
		resolved := paintutil.Color(p.Theme(), fill).SRGB()
		if checker && resolved.A < 255 {
			p.Clip(ir, inner, func() {
				paintCheckerPattern(p, ir, 3.5, style.mode)
				p.Fill(ir, resolved, 0)
			})
		} else {
			p.Fill(ir, resolved, inner)
		}
	}
	p.Border(thumb, sampleDarkInk, 0.75, rad)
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
	p.Border(outer, paintutil.Color(p.Theme(), focus.Ring), width, max(0, radius+expand))
}
