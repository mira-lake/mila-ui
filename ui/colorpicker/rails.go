package colorpicker

import (
	"fmt"
	"math"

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

func channelSlider(
	c *ui.Context,
	ch sliderChannel,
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
			st.track()
			return ch.value(st.hsv)
		}).
		Step(1).
		Value(func() string {
			st.track()
			return fmt.Sprintf("%d%s", int(math.Round(ch.value(st.hsv))), unit)
		}).
		Disabled(func() bool { return readDisabled() || readReadOnly() }).
		DimDisabled(ui.Untrack(readDisabled)).
		Focusable().
		FocusRing(false)

	ui.Watch(readDisabled, func(d, _ bool) {
		if el.Valid() {
			el.DimDisabled(d)
		}
	})

	el.Style(s.Dynamic(func() s.Attr {
		cur := s.CursorDefault
		if editableFn() {
			cur = s.CursorPointer
		}
		return s.Of(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Height(24),
			s.Padding(0, railThumbRadius),
			s.Cursor(cur),
		)
	}))

	inView := el.InView(ui.InViewOptions{})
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

	commit := func(val float64) {
		if !canEdit() || st.bindGen != bindGen {
			return
		}
		val = max(0, min(limit, val))
		next := st.hsv
		if ch == opacityChannel {
			next.A = val / 100
		} else {
			next.H = val
		}
		st.applyHSVResolved(next, colorSig, nativeTheme(tokens.Peek()), peekChange(readOnChange))
	}

	dragActive := false
	hasLastVal := false
	lastVal := 0.0
	cancelDrag := func() {
		if !dragActive {
			return
		}
		dragActive = false
		hasLastVal = false
		draggingSig.Set(false)
	}

	applyPoint := func(wx, wy, localX float32) {
		if !canEdit() || st.bindGen != bindGen {
			cancelDrag()
			return
		}
		lx, _, ok := el.WindowToLocal(wx, wy)
		if !ok {
			lx = localX
		}
		w := el.LayoutBounds().W
		if w <= 2*railThumbRadius {
			return
		}
		fraction := colorcore.Clamp01(float64(lx-railThumbRadius) / float64(w-2*railThumbRadius))
		if dirReader.Peek() == ui.RightToLeft {
			fraction = 1 - fraction
		}
		val := math.Round(limit * fraction)
		if hasLastVal && val == lastVal {
			return
		}
		hasLastVal = true
		lastVal = val
		if math.Abs(val-ch.value(st.hsv)) > 1e-6 {
			commit(val)
		}
	}

	el.OnPointer(func(ev ui.PointerEvent) {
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
			hasLastVal = false
			draggingSig.Set(true)
			if !ui.Untrack(el.Focused) {
				el.Focus(ui.FocusOptions{PreventScroll: true})
			}
			applyPoint(ev.Window.X, ev.Window.Y, ev.X)
		case ui.PointerMove:
			if !dragActive {
				return
			}
			applyPoint(ev.Window.X, ev.Window.Y, ev.X)
		case ui.PointerRelease:
			if ev.Button != 0 {
				cancelDrag()
				return
			}
			if dragActive {
				applyPoint(ev.Window.X, ev.Window.Y, ev.X)
			}
			cancelDrag()
		case ui.PointerCancel:
			cancelDrag()
		}
	})
	el.OnPressOutside(cancelDrag)
	el.OnFocus(func(focused bool) {
		if !focused {
			cancelDrag()
		}
	})

	el.OnKey(func(ev ui.KeyEvent) bool {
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
		step := 1.0
		if ev.Mods == ui.Shift {
			step = 10.0
		}
		switch ev.Key {
		case incKey, ui.KeyUp:
			cancelDrag()
			commit(min(limit, ch.value(st.hsv)+step))
			return true
		case decKey, ui.KeyDown:
			cancelDrag()
			commit(max(0, ch.value(st.hsv)-step))
			return true
		case ui.KeyPageUp:
			if ev.Mods != 0 {
				return false
			}
			cancelDrag()
			commit(min(limit, ch.value(st.hsv)+10))
			return true
		case ui.KeyPageDown:
			if ev.Mods != 0 {
				return false
			}
			cancelDrag()
			commit(max(0, ch.value(st.hsv)-10))
			return true
		case ui.KeyHome:
			if ev.Mods != 0 {
				return false
			}
			cancelDrag()
			commit(0)
			return true
		case ui.KeyEnd:
			if ev.Mods != 0 {
				return false
			}
			cancelDrag()
			commit(limit)
			return true
		}
		return false
	})

	readers.WatchSnapshot(func() [6]uint64 {
		st.track()
		tok := tokens.Get()
		var fv uint64
		if el.FocusVisible() {
			fv = 1
		}
		var colBits uint64
		if colorSig != nil {
			rgba := toCoreRGBAResolved(nativeTheme(tok), colorSig.Get())
			colBits = uint64(rgba.R)<<24 | uint64(rgba.G)<<16 | uint64(rgba.B)<<8 | uint64(rgba.A)
		}
		return [6]uint64{
			math.Float64bits(st.hsv.H),
			math.Float64bits(st.hsv.A),
			colBits,
			uint64(math.Float32bits(scaleAnim.Get())),
			fv,
			uint64(dirReader.Get()),
		}
	}, func(_, _ [6]uint64) {
		if el.Valid() {
			el.Repaint()
		}
	})

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		rtl := dirReader.Peek() == ui.RightToLeft
		hsv := st.hsv
		frac := float32(colorcore.Clamp01(ch.value(hsv) / limit))
		angle := float32(90)
		if rtl {
			frac = 1 - frac
			angle = 270
		}

		checker := ch == opacityChannel
		gradient := ui.LinearGradient{Angle: angle, Stops: hueGradientStops[:]}
		var sample s.Color
		if checker {
			if colorSig != nil {
				sample = paintutil.Color(p.Theme(), colorSig.Peek()).SRGB()
			}
			opaque := hsv
			opaque.A = 1
			gradient = ui.LinearGradient{From: spectrumTransparent, To: fromCoreRGBA(opaque.ToRGBA8()), Angle: angle}
		} else {
			sample = fromCoreRGBA((colorcore.HSVA{H: hsv.H, S: 1, V: 1, A: 1}).ToRGBA8())
		}

		const trackH float32 = 12
		track := ui.Rect{X: r.X, Y: r.Y + (r.H-trackH)/2, W: r.W, H: trackH}
		if checker {
			p.Clip(track, trackH/2, func() {
				paintCheckerPattern(p, track, 6, tok.Mode)
				p.FillGradient(track, gradient, 0)
			})
		} else {
			p.FillGradient(track, gradient, trackH/2)
		}
		p.Border(track, paintutil.Color(p.Theme(), tok.Border.Control), 1, trackH/2)

		cx := r.X + railThumbRadius + (r.W-2*railThumbRadius)*frac
		scale := scaleAnim.Peek()
		focusVis := ui.Untrack(el.FocusVisible)
		paintSliderThumb(p, cx, r.Y+r.H/2, railThumbRadius*scale, sample, checker, focusVis, resolveSliderThumbStyle(tok))
	})

	return el
}
