package colorpicker

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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

func (ch sliderChannel) center(b ui.Rect, hsv colorcore.HSVA, rtl bool) ui.Point {
	limit := 360.0
	if ch == opacityChannel {
		limit = 100
	}
	frac := float32(colorcore.Clamp01(ch.value(hsv) / limit))
	if rtl {
		frac = 1 - frac
	}
	return ui.Point{X: railThumbRadius + (b.W-2*railThumbRadius)*frac, Y: b.H / 2}
}

func channelSlider(
	c *ui.Context,
	ch sliderChannel,
	st *State,
	colorSig *ui.Signal[s.Color],
	tokens ui.Reader[*theme.Tokens],
	tokenStamp ui.Reader[uint64],
	dirReader ui.Reader[ui.Direction],
	readDisabled func() bool,
	readReadOnly func() bool,
	reduced ui.Reader[bool],
	onChange func(s.Color),
	canEdit func() bool,
	registerCancel func(func()) func(),
) ui.Element {
	editableFn := func() bool { return !readDisabled() && !readReadOnly() }

	limit := 360.0
	labelKey, unit := "colorPickerHueLabel", "°"
	if ch == opacityChannel {
		limit = 100.0
		labelKey, unit = "colorPickerOpacityLabel", "%"
	}

	el := ui.Box().
		Role(ui.RoleSlider).
		Label(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, nil)
		}).
		Range(0, limit, func() float64 {
			st.trackHSV()
			return ch.value(st.hsv)
		}).
		Step(1).
		Value(func() string {
			st.trackHSV()
			return strconv.Itoa(int(math.Round(ch.value(st.hsv)))) + unit
		}).
		Disabled(func() bool { return readDisabled() || readReadOnly() }).
		Focusable().
		FocusRing(false)

	el.Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(24),
		s.Padding(0, railThumbRadius),
		s.Dynamic(func() s.Attr {
			if editableFn() {
				return s.Cursor(s.CursorPointer)
			}
			return s.Cursor(s.CursorDefault)
		}),
	)

	commit := func(val float64) {
		if !canEdit() {
			return
		}
		val = max(0, min(limit, val))
		if math.Abs(val-ch.value(st.hsv)) <= 1e-6 {
			return
		}
		next := st.hsv
		if ch == opacityChannel {
			next.A = val / 100
		} else {
			next.H = val
		}
		st.applyHSVResolved(next, colorSig, nativeTheme(tokens.Peek()), onChange)
	}

	hasLastVal := false
	lastVal := 0.0
	pad := bindDragPad(c, el, readDisabled, editableFn, reduced, canEdit,
		func() { hasLastVal = false },
		func(b ui.Rect) ui.Point { return ch.center(b, st.hsv, dirReader.Peek() == ui.RightToLeft) },
		func(pt ui.Point, b ui.Rect) {
			if b.W <= 2*railThumbRadius {
				return
			}
			fraction := colorcore.Clamp01(float64(pt.X-railThumbRadius) / float64(b.W-2*railThumbRadius))
			if dirReader.Peek() == ui.RightToLeft {
				fraction = 1 - fraction
			}
			val := math.Round(limit * fraction)
			if hasLastVal && val == lastVal {
				return
			}
			hasLastVal = true
			lastVal = val
			commit(val)
		},
	)
	if registerCancel != nil {
		unreg := registerCancel(pad.cancel)
		ui.OnCleanup(unreg)
	}

	el.OnKey(func(ev ui.KeyEvent) bool {
		if !ui.Untrack(editableFn) || !canEdit() {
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
		step := 1.0
		if ev.Mods == ui.Shift {
			step = 10.0
		}
		switch ev.Key {
		case incKey, ui.KeyUp:
			pad.cancel()
			commit(min(limit, ch.value(st.hsv)+step))
			return true
		case decKey, ui.KeyDown:
			pad.cancel()
			commit(max(0, ch.value(st.hsv)-step))
			return true
		case ui.KeyPageUp:
			if ev.Mods != 0 {
				return false
			}
			pad.cancel()
			commit(min(limit, ch.value(st.hsv)+10))
			return true
		case ui.KeyPageDown:
			if ev.Mods != 0 {
				return false
			}
			pad.cancel()
			commit(max(0, ch.value(st.hsv)-10))
			return true
		case ui.KeyHome:
			if ev.Mods != 0 {
				return false
			}
			pad.cancel()
			commit(0)
			return true
		case ui.KeyEnd:
			if ev.Mods != 0 {
				return false
			}
			pad.cancel()
			commit(limit)
			return true
		}
		return false
	})

	if ch == hueChannel {
		readers.WatchFunc(func() [4]uint64 {
			st.trackHSV()
			var flags uint64
			if el.FocusVisible() {
				flags |= 1
			}
			flags |= uint64(dirReader.Get()) << 1
			return [4]uint64{
				tokenStamp.Get(),
				math.Float64bits(st.hsv.H),
				uint64(math.Float32bits(pad.scaleAnim.Get())),
				flags,
			}
		}, func(_, _ [4]uint64) {
			if el.Valid() {
				el.Repaint()
			}
		}, func(a, b [4]uint64) bool { return a == b })
	} else {
		readers.WatchFunc(func() [6]uint64 {
			st.trackHSV()
			tok := tokens.Get()
			var flags uint64
			if el.FocusVisible() {
				flags |= 1
			}
			flags |= uint64(dirReader.Get()) << 1
			colBits := packRGBA8(toCoreRGBAResolved(nativeTheme(tok), colorSig.Get()))
			opaque := st.hsv
			opaque.A = 1
			return [6]uint64{
				tokenStamp.Get(),
				packRGBA8(opaque.ToRGBA8()),
				colBits,
				math.Float64bits(st.hsv.A),
				uint64(math.Float32bits(pad.scaleAnim.Get())),
				flags,
			}
		}, func(_, _ [6]uint64) {
			if el.Valid() {
				el.Repaint()
			}
		}, func(a, b [6]uint64) bool { return a == b })
	}

	var hueStops [len(hueGradientStops) + 2]ui.GradientStop
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		rtl := dirReader.Peek() == ui.RightToLeft
		paintChannelRail(p, r, ch, tok, rtl, st.hsv, colorSig.Peek(), pad.scaleAnim.Peek(), ui.Untrack(el.FocusVisible), &hueStops)
	})

	return el
}

func paintChannelRail(
	p *ui.Painter,
	r ui.Rect,
	ch sliderChannel,
	tok *theme.Tokens,
	rtl bool,
	hsv colorcore.HSVA,
	rawCol s.Color,
	thumbScale float32,
	focusVis bool,
	hueStops *[len(hueGradientStops) + 2]ui.GradientStop,
) {
	angle := float32(90)
	if rtl {
		angle = 270
	}

	// Align the color ramp with the thumb-center travel interval
	// [railThumbRadius, r.W-railThumbRadius], keeping solid endpoint caps.
	inset := float32(0.5)
	if r.W > 2*railThumbRadius {
		inset = railThumbRadius / r.W
	}
	start, end := inset, 1-inset

	checker := ch == opacityChannel
	var gradient ui.LinearGradient
	var sample s.Color
	if checker {
		sample = paintutil.Color(p.Theme(), rawCol).SRGB()
		opaque := hsv
		opaque.A = 1
		gradient = ui.LinearGradient{
			From:  spectrumTransparent,
			To:    fromCoreRGBA(opaque.ToRGBA8()),
			Angle: angle,
			Start: start,
			End:   end,
		}
	} else {
		span := end - start
		hueStops[0] = ui.GradientStop{Color: hueGradientStops[0].Color, At: 0}
		for i, gs := range hueGradientStops {
			hueStops[i+1] = ui.GradientStop{Color: gs.Color, At: start + gs.At*span}
		}
		hueStops[len(hueStops)-1] = ui.GradientStop{Color: hueGradientStops[len(hueGradientStops)-1].Color, At: 1}
		gradient = ui.LinearGradient{Angle: angle, Stops: hueStops[:]}
		sample = fromCoreRGBA((colorcore.HSVA{H: hsv.H, S: 1, V: 1, A: 1}).ToRGBA8())
	}

	const trackH float32 = 12
	track := ui.Rect{X: r.X, Y: r.Y + (r.H-trackH)/2, W: r.W, H: trackH}
	if checker {
		p.Clip(track, trackH/2, func() {
			paintCheckerPattern(p, track, 6, isDarkCanvas(tok))
			p.FillGradient(track, gradient, 0)
		})
	} else {
		p.FillGradient(track, gradient, trackH/2)
	}
	p.Border(track, paintutil.Color(p.Theme(), tok.Border.Control), 1, trackH/2)

	center := ch.center(r, hsv, rtl)
	paintSliderThumb(p, r.X+center.X, r.Y+center.Y, railThumbRadius*thumbScale, sample, checker, focusVis, resolveSliderThumbStyle(tok))
}
