package tag

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type tagFaceColors struct {
	bg, fg, edge, hoverBg, pressBg s.Color
}

func readToneOrNeutral(fn func() Tone) Tone {
	if fn != nil {
		return fn()
	}
	return Neutral
}

func readColorOrZero(fn func() s.Color) s.Color {
	if fn != nil {
		return fn()
	}
	return s.Color{}
}

func readSVGOrNil(fn func() *ui.SVG) *ui.SVG {
	if fn != nil {
		return fn()
	}
	return nil
}

func resolveTagTone(tok theme.Tokens, accent s.Color, tone Tone, custom s.Color) theme.Tone {
	custom = paintutil.Color(tok.Native, custom)
	if custom.A != 0 {
		return tok.ToneFromSeed(custom)
	}
	switch tone {
	case Brand:
		return tok.Accent.Brand
	case Processing:
		accent = paintutil.Color(tok.Native, accent)
		if accent.A != 0 {
			return tok.ToneFromSeed(accent)
		}
		return tok.Status.Info
	case Success:
		return tok.Status.Success
	case Warning:
		return tok.Status.Warning
	case Danger:
		return tok.Status.Danger
	default:
		return tok.Status.Neutral
	}
}

func resolveTagColors(tok theme.Tokens, tone theme.Tone, toneKind Tone, custom s.Color, variant Variant, borderless bool) tagFaceColors {
	custom = paintutil.Color(tok.Native, custom)
	colors := tagFaceColors{
		bg: tone.Surface, fg: tone.Text, edge: tone.Border,
		hoverBg: tone.SurfaceHover, pressBg: tone.SurfacePressed,
	}
	switch variant {
	case Solid:
		if toneKind == Warning && custom.A == 0 && tok.Mode != theme.AppearanceLight {
			// Dark/OLED solid warning tags use warm amber fill with dark canvas
			// ink instead of muddy brown + white for crisp AAA legibility.
			colors = tagFaceColors{
				bg:      tone.Mark,
				fg:      tok.Surface.Canvas,
				edge:    tone.Mark,
				hoverBg: tone.Text,
				pressBg: paintutil.FitInk(tone.Fill, tok.Surface.Canvas, theme.ContrastAAA, tone.Mark),
			}
		} else {
			colors = tagFaceColors{
				bg: tone.Fill, fg: tone.OnFill, edge: tone.Fill,
				hoverBg: tone.FillHover, pressBg: tone.FillPressed,
			}
		}
	case Outline:
		colors.bg = s.Transparent
		colors.fg = outlineTagInk(tok, colors.fg, colors.hoverBg, colors.pressBg)
	}
	if borderless && variant != Outline && (variant != Subtle || (colors.bg.A != 0 && colors.bg != tok.Surface.Canvas)) {
		colors.edge = s.Transparent
	}
	return colors
}

func outlineTagInk(tok theme.Tokens, ink s.Color, hover, press s.Color) s.Color {
	// An outline tag can sit inside an interactive parent. Check its own
	// states on the parent surfaces as well as on the resting canvas.
	surf := tok.Surface
	rawBackdrops := [...]s.Color{surf.Canvas, surf.Base, surf.Inset, surf.Raised, surf.Hover, surf.Pressed}
	var backdrops [6]s.Color
	nBackdrops := 0
	for _, b := range rawBackdrops {
		dup := false
		for i := range nBackdrops {
			if backdrops[i] == b {
				dup = true
				break
			}
		}
		if !dup {
			backdrops[nBackdrops] = b
			nBackdrops++
		}
	}

	var fills [3]s.Color
	fills[0] = s.Transparent
	nFills := 1
	if hover != s.Transparent {
		fills[nFills] = hover
		nFills++
	}
	if press != s.Transparent && press != hover {
		fills[nFills] = press
		nFills++
	}

	candidates := [...]s.Color{ink, tok.Text.Secondary, tok.Text.Primary, tok.Text.OnAccent}
	for _, candidate := range candidates {
		ok := true
		for _, backdrop := range backdrops[:nBackdrops] {
			for _, fill := range fills[:nFills] {
				if theme.ContrastRatio(candidate, theme.Composite(fill, backdrop)) < theme.ContrastNormalText {
					ok = false
					break
				}
			}
			if !ok {
				break
			}
		}
		if ok {
			return candidate
		}
	}

	best, bestRatio := ink, float64(0)
	for _, candidate := range candidates {
		lowest := float64(21)
		for _, backdrop := range backdrops[:nBackdrops] {
			for _, fill := range fills[:nFills] {
				lowest = min(lowest, theme.ContrastRatio(candidate, theme.Composite(fill, backdrop)))
			}
		}
		if lowest > bestRatio {
			best, bestRatio = candidate, lowest
		}
	}
	return best
}

func disabledTagColors(tok theme.Tokens, colors tagFaceColors, variant Variant) tagFaceColors {
	// Disabled tags still communicate metadata. Use the readable muted text
	// role on the disabled face and keep outline and borderless treatments.
	colors.fg = tok.Text.Muted
	if variant == Outline {
		colors.fg = outlineTagInk(tok, colors.fg, s.Transparent, s.Transparent)
	} else {
		colors.bg = tok.Disabled.Surface
	}
	if colors.edge.A != 0 {
		colors.edge = tok.Disabled.Border
	}
	return colors
}

func tagRadius(tok theme.Tokens, pill bool) float32 {
	if pill {
		return theme.RadiusPill
	}
	return tok.Radius.Small
}

type tagMetrics struct {
	micro    bool
	minH     float32
	padY     float32
	padStart float32
	padEnd   float32
}

func resolveTagMetrics(sz Size, leading, closable bool) tagMetrics {
	m := tagMetrics{
		micro:    sz == Micro,
		minH:     tagHeight,
		padStart: tagPadX,
		padEnd:   tagPadX,
	}
	if leading {
		m.padStart = tagIconPad
	}
	if closable {
		m.padEnd = tagClosePad
	}
	if m.micro {
		m.minH = 0
		m.padY = 1
		m.padStart = 5
		m.padEnd = 5
		if closable {
			m.padEnd = 2
		}
	}
	return m
}

func tagLeadingIcon(
	readGlyph func() *ui.SVG,
	readSpin func() bool,
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	resolveInk func(tok *theme.Tokens, disabled bool) s.Color,
	canRotate bool,
	checked func() bool,
	repaintSlot *func(),
) {
	if readGlyph == nil {
		return
	}
	hasGlyph := ui.NewMemo(func() bool { return readGlyph() != nil })
	staticIcon := func() {
		ui.Icon(readGlyph).Style(s.Size(s.Px(tagIconSize), s.Px(tagIconSize)), s.NoShrink(true)).AccessHidden(true)
	}
	if !canRotate {
		ui.Show(hasGlyph, staticIcon)
		return
	}

	c := ui.Current()
	paceReader := motion.PaceOf(motion.CadenceAmbient)

	mountSpinBox := func() {
		icon := ui.Box().
			Style(s.Size(s.Px(tagIconSize), s.Px(tagIconSize)), s.NoShrink(true)).
			AccessHidden(true).
			DimDisabled(false)
		gate := overlay.TrackAvailability(icon, nil, nil)

		alive := true
		paintedVisibly := false
		var cancelTimer func()
		stopTimer := func() {
			if cancelTimer != nil {
				cancelTimer()
				cancelTimer = nil
			}
		}
		ui.OnCleanup(func() {
			alive = false
			stopTimer()
			if repaintSlot != nil {
				*repaintSlot = nil
			}
		})
		if repaintSlot != nil {
			*repaintSlot = func() {
				if alive && icon.Valid() {
					icon.Repaint()
				}
			}
		}

		type tagIconEnv struct {
			glyph   *ui.SVG
			spin    bool
			reduced bool
			active  bool
			hidden  bool
			inView  bool
			pace    motion.FramePace
			stamp   uint64
		}
		var env, pending tagIconEnv
		readers.Watch(func() bool {
			a := gate.Get()
			pending = tagIconEnv{
				glyph: readGlyph(), spin: readSpin(), reduced: reduced.Get(),
				active: !a.Inactive, hidden: a.Hidden, inView: a.InView,
				pace: paceReader.Get(), stamp: paintutil.TokenStamp(tokens.Get()),
			}
			return pending == env
		}, func() {
			next, prev := pending, env
			env = next
			if !alive || prev.stamp == 0 {
				return
			}
			// On Frame 1 settlement, inView transitions false -> true after
			// Draw already painted visibly and scheduled its cadence timer.
			onlyFirstInView := !prev.inView && next.inView && paintedVisibly &&
				next.glyph == prev.glyph && next.spin == prev.spin && next.reduced == prev.reduced &&
				next.active == prev.active && next.hidden == prev.hidden && next.pace == prev.pace && next.stamp == prev.stamp
			if onlyFirstInView {
				return
			}
			stopTimer()
			if !next.inView {
				paintedVisibly = false
				return
			}
			if icon.Valid() {
				icon.Repaint()
			}
		})

		tick := func() {
			cancelTimer = nil
			if alive && icon.Valid() {
				a := gate.Peek()
				if a.InView && !a.Hidden && !a.Inactive && !a.Disabled {
					icon.Repaint()
				}
			}
		}
		icon.Draw(func(p *ui.Painter, r ui.Rect) {
			if !alive {
				return
			}
			glyph := env.glyph
			if glyph == nil {
				stopTimer()
				paintedVisibly = false
				return
			}
			clip := p.Visible()
			if !paintutil.VisibleOverlap(r, clip) {
				stopTimer()
				paintedVisibly = false
				return
			}
			dis := p.Disabled()
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			fg := p.Theme().Resolve(resolveInk(tok, dis))
			canSpin := env.spin && !dis && !env.reduced && env.active && !env.hidden
			if !canSpin {
				stopTimer()
				paintedVisibly = false
				p.Icon(glyph, r, fg)
				return
			}
			paintedVisibly = true

			const turn = 1200 * time.Millisecond
			const step = turn / 24
			now := p.Now()
			sample := now.Truncate(step)
			if cancelTimer == nil {
				delay := sample.Add(step).Sub(now)
				if fps := env.pace.EffectiveFPS(p.Accelerated()); fps > 0 && float64(fps) < 1/step.Seconds() {
					d, ok := motion.FrameInterval(float64(fps))
					if !ok {
						p.Icon(glyph, r, fg)
						return
					}
					delay = d
				}
				cancelTimer = c.After(motion.ClampFrameDelay(delay), tick)
			}

			angle := float32(360 * paintutil.CyclePhase(sample, turn))
			p.Transform(ui.Rotation(angle).Around(r.X+r.W/2, r.Y+r.H/2), func() {
				p.Icon(glyph, r, fg)
			})
		})
	}

	ui.Show(hasGlyph, func() {
		if checked == nil {
			mountSpinBox()
			return
		}
		// An unchecked checkbox inherits its hover and press ink from the parent.
		ui.Show(checked, mountSpinBox, staticIcon)
	})
}

func bindTagFocusRing(el ui.Element, tokens ui.Reader[*theme.Tokens]) {
	ui.Effect(func() {
		tok := tokens.Get()
		if el.Valid() && tok != nil {
			tok.ConfigureFocusRing(el, false)
		}
	})
}

// bindReleaseBlocked detects when an element (or an ancestor) becomes disabled
// between primary PointerPress and PointerRelease without an intervening frame,
// while leaving legitimate focus shifts and off-element releases unaffected.
func bindReleaseBlocked(el ui.Element, isDisabledNow func() bool) func() bool {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	var (
		pointerPressed bool
		releaseFromPtr bool
		enabledRelease bool
		fallbackBlock  bool
	)
	reset := func() {
		releaseFromPtr = false
		enabledRelease = false
		fallbackBlock = false
	}
	obsMounted := mount.ObserveRelease(el, func(ev ui.InputEvent) {
		if !alive || ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			reset()
		case ui.InputPointerUp:
			enabledRelease = !ev.Canceled
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pointerPressed = true
				reset()
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			wasPressed := pointerPressed
			pointerPressed = false
			r := el.LayoutBounds()
			inBounds := ev.X >= 0 && ev.Y >= 0 && ev.X <= r.W && ev.Y <= r.H
			if !wasPressed || !inBounds {
				reset()
				return
			}
			if obsMounted {
				releaseFromPtr = true
			} else if isDisabledNow != nil && isDisabledNow() {
				fallbackBlock = true
			}
			c.Post(func() {
				if alive {
					reset()
				}
			})
		case ui.PointerCancel:
			pointerPressed = false
			reset()
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		reset()
		return false
	})
	return func() bool {
		if releaseFromPtr {
			ok := enabledRelease
			reset()
			if !ok {
				return true
			}
		} else if fallbackBlock {
			fallbackBlock = false
			return true
		}
		return isDisabledNow != nil && isDisabledNow()
	}
}

func tagLeadingDot(tokens ui.Reader[*theme.Tokens], dynamic bool, showDot func() bool, readDotColor func(theme.Tokens) s.Color) {
	render := func() {
		ui.Box().
			Style(
				s.Size(6, 6),
				s.NoShrink(true),
				s.Radius(theme.RadiusPill),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.Background(readDotColor(*tok)),
						s.Disabled(s.Background(tok.Disabled.Icon)),
					)
				}),
			).
			AccessHidden(true).
			DimDisabled(false)
	}
	if dynamic {
		ui.Show(ui.NewMemo(showDot), render)
	} else if showDot() {
		render()
	}
}

func tagText(tokens ui.Reader[*theme.Tokens], size Size, mono bool, readLabel func() string) ui.Element {
	weight := s.Medium
	if size == Micro {
		weight = s.Regular
	}
	attrs := make([]s.Attr, 0, 10)
	attrs = append(attrs,
		s.FontSize(func() float32 {
			tok := tokens.Get()
			if size == Micro {
				return tok.Typography.Micro
			}
			return tok.Typography.Caption
		}),
		s.FontWeight(weight),
		s.LineHeight(1.33),
		s.MinWidth(0),
		s.SingleLine(true),
		s.Ellipsis("…"),
		s.Shrink(1),
	)
	if mono {
		attrs = append(attrs, s.Font(func() string { return tokens.Get().Typography.MonoFont }))
	}
	return ui.Text(readLabel).Style(attrs...)
}
