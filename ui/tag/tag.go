package tag

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	tagHeight        float32 = 24
	tagCloseSize     float32 = 18
	tagIconSize      float32 = 13
	tagCloseIconSize float32 = 12
	tagPadX          float32 = 8
	tagIconPad       float32 = 6
	tagClosePad      float32 = 3
	tagGap           float32 = 4
)

var tagPressTransition = &ui.Transition{
	Animation: ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationRelease, Bounce: 0.12}},
	Pose:      true,
}

// Variant selects a tag's surface treatment without changing its behavior.
type Variant uint8

const (
	// Subtle pairs a soft semantic tint with a quiet matching border.
	Subtle Variant = iota
	// Solid fills the tag with a high-contrast semantic or custom color.
	Solid
	// Outline uses a transparent face with a 1-DIP semantic border.
	Outline
)

// Tone selects a semantic role from the active Mila appearance.
type Tone uint8

const (
	// TagNeutral selects the quiet neutral status tone.
	TagNeutral Tone = iota
	// TagBrand selects the brand accent tone.
	TagBrand
	// TagProcessing selects the active window accent or info tone.
	TagProcessing
	// TagSuccess selects the success status tone.
	TagSuccess
	// TagWarning selects the warning status tone.
	TagWarning
	// TagDanger selects the danger status tone.
	TagDanger
)

// Size selects a tag's vertical density without changing its semantics.
type Size uint8

const (
	// TagMedium is the standard 24-DIP tag pill.
	TagMedium Size = iota
	// TagMicro is a dense inline pill for table cells and compact metadata badges.
	TagMicro
)

// Options configures a compact metadata, status, removable or checkable tag.
// OnClose adds a trailing native remove button on Tag; the consuming host owns
// the collection and may approve, defer or reject removal (preventing default).
// Spin continuously rotates Icon during painting without rebuilding the view;
// system and scoped reduced motion keep the glyph static.
// Pill rounds the tag into a full capsule (theme.RadiusPill).
// Dot renders a 6x6 semantic status indicator before the label when neither
// Spin nor Icon is set (precedence: Spin > Icon > Dot).
// Disable tags by chaining native Element.Disabled on the returned element or
// an ancestor container, and configure reduced motion via theme.WithReducedMotion
// or motion.Adopt.
type Options struct {
	Tone       func() Tone
	Variant    Variant
	Size       Size
	Pill       bool
	Dot        bool
	Monospace  bool
	Color      func() s.Color
	Borderless bool
	Icon       func() *ui.SVG
	Spin       prop.Bool
	OnClose    func()
	CloseIcon  func() *ui.SVG
	CloseLabel prop.Text
}

// LinkTagOptions configures a navigable tag backed by native ui.Link.
// External announces an off-app destination without forcing browser tabs or
// bypassing the host's URL service.
type LinkTagOptions struct {
	Tone       func() Tone
	Variant    Variant
	Color      func() s.Color
	Borderless bool
	Icon       func() *ui.SVG
	External   bool
}

type tagFaceColors struct {
	bg, fg, edge, hoverBg, pressBg s.Color
}

func readToneOrNeutral(fn func() Tone) Tone {
	if fn != nil {
		return fn()
	}
	return TagNeutral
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
	case TagBrand:
		return tok.Accent.Brand
	case TagProcessing:
		accent = paintutil.Color(tok.Native, accent)
		if accent.A != 0 {
			return tok.ToneFromSeed(accent)
		}
		return tok.Status.Info
	case TagSuccess:
		return tok.Status.Success
	case TagWarning:
		return tok.Status.Warning
	case TagDanger:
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
		if toneKind == TagWarning && custom.A == 0 && tok.Mode != theme.AppearanceLight {
			// Dark/OLED solid warning tags use warm amber fill with dark canvas
			// ink instead of muddy brown + white for crisp AAA legibility.
			colors = tagFaceColors{
				bg:      tone.Mark,
				fg:      tok.Surface.Canvas,
				edge:    tone.Mark,
				hoverBg: tone.Mark.Mix(tone.Text, .22),
				pressBg: tone.Mark.Mix(tone.Fill, .22),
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
	if borderless && variant != Outline {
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
		micro:    sz == TagMicro,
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
	glyphDyn bool,
	readSpin func() bool,
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	resolveInk func(tok theme.Tokens, disabled bool) s.Color,
	spinStaticFalse bool,
) {
	if !glyphDyn {
		return
	}
	if spinStaticFalse {
		hasGlyph := ui.NewMemo(func() bool { return readGlyph() != nil })
		ui.Show(hasGlyph, func() {
			ui.Icon(readGlyph).
				Style(s.Size(s.Px(tagIconSize), s.Px(tagIconSize)), s.NoShrink(true)).
				AccessHidden(true)
		})
		return
	}

	c := ui.Current()
	paceReader := motion.PaceOf(motion.CadenceAmbient)
	activeReader := c.WindowActive()
	hiddenReader := c.WindowHidden()

	mountSpinBox := func() {
		icon := ui.Box().
			Style(s.Size(s.Px(tagIconSize), s.Px(tagIconSize)), s.NoShrink(true)).
			AccessHidden(true).
			DimDisabled(false)
		inView := icon.InView(ui.InViewOptions{})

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
		})

		var (
			initialized bool
			prevGlyph   *ui.SVG
			prevSpin    bool
			prevReduced bool
			prevActive  bool
			prevHidden  bool
			prevInView  bool
			prevPace    motion.FramePace
			prevStamp   uint64
		)
		ui.Effect(func() {
			glyph := readGlyph()
			spin := readSpin()
			red := reduced.Get()
			act := activeReader.Get()
			hid := hiddenReader.Get()
			view := inView.Get()
			pace := paceReader.Get()
			stamp := paintutil.TokenStamp(tokens.Get())
			if !alive {
				return
			}
			if !initialized {
				initialized = true
				prevGlyph, prevSpin, prevReduced, prevActive, prevHidden, prevInView, prevPace, prevStamp =
					glyph, spin, red, act, hid, view, pace, stamp
				return
			}
			if glyph == prevGlyph && spin == prevSpin && red == prevReduced &&
				act == prevActive && hid == prevHidden && view == prevInView &&
				pace == prevPace && stamp == prevStamp {
				return
			}
			// On Frame 1 settlement, inView transitions false -> true after
			// Draw already painted visibly and scheduled its cadence timer.
			onlyFirstInView := !prevInView && view && paintedVisibly &&
				glyph == prevGlyph && spin == prevSpin && red == prevReduced &&
				act == prevActive && hid == prevHidden && pace == prevPace && stamp == prevStamp
			prevGlyph, prevSpin, prevReduced, prevActive, prevHidden, prevInView, prevPace, prevStamp =
				glyph, spin, red, act, hid, view, pace, stamp
			if onlyFirstInView {
				return
			}
			stopTimer()
			if !view {
				paintedVisibly = false
				return
			}
			if icon.Valid() {
				icon.Repaint()
			}
		})

		icon.Draw(func(p *ui.Painter, r ui.Rect) {
			if !alive {
				return
			}
			stopTimer()
			var glyph *ui.SVG
			readers.Untrack(func() { glyph = readGlyph() })
			if glyph == nil {
				paintedVisibly = false
				return
			}
			clip := p.Visible()
			if !paintutil.VisibleOverlap(r, clip) {
				paintedVisibly = false
				return
			}
			dis := p.Disabled()
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			fg := p.Theme().Resolve(resolveInk(*tok, dis))
			canSpin := ui.Untrack(readSpin) && !dis && !reduced.Peek() && paintutil.PaintActive(c, r, clip)
			if !canSpin {
				paintedVisibly = false
				p.Icon(glyph, r, fg)
				return
			}
			paintedVisibly = true

			const turn = 1200 * time.Millisecond
			const step = turn / 24
			now := p.Now()
			sample := now.Truncate(step)
			delay := sample.Add(step).Sub(now)
			if fps := paceReader.Peek().EffectiveFPS(p.Accelerated()); fps > 0 && float64(fps) < 1/step.Seconds() {
				if d, ok := motion.FrameInterval(float64(fps)); ok {
					delay = d
				}
			}
			cancelTimer = c.After(motion.ClampFrameDelay(delay), func() {
				cancelTimer = nil
				if alive && icon.Valid() {
					icon.Repaint()
				}
			})

			angle := float32(360 * paintutil.CyclePhase(sample, turn))
			p.Transform(ui.Rotation(angle).Around(r.X+r.W/2, r.Y+r.H/2), func() {
				p.Icon(glyph, r, fg)
			})
		})
	}

	hasGlyph := ui.NewMemo(func() bool { return readGlyph() != nil })
	ui.Show(hasGlyph, mountSpinBox)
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
	if size == TagMicro {
		weight = s.Regular
	}
	attrs := make([]s.Attr, 0, 10)
	attrs = append(attrs,
		s.FontSize(func() float32 {
			tok := tokens.Get()
			if size == TagMicro {
				return tok.Typography.Micro
			}
			return tok.Typography.Caption
		}),
		s.FontWeight(weight),
		s.LineHeight(1.33),
		s.MinWidth(0),
		s.NoWrap(true),
		s.MaxLines(1),
		s.Ellipsis("…"),
		s.Shrink(1),
	)
	if mono {
		attrs = append(attrs, s.Font(func() string { return tokens.Get().Typography.MonoFont }))
	}
	return ui.Text(readLabel).Style(attrs...)
}

func labelGetter(read func() string, _ bool, _ string) func() string { return read }

// Tag renders a compact metadata chip. Set OnClose to add a keyboard-accessible
// dismiss button. Chain Element.Disabled on the returned element or an ancestor
// to disable it.
func Tag[S ui.StringValue](label S, o Options) ui.Element {
	return mountTag(ui.Current(), labelGetter(readers.MemoString(label)), o)
}

func mountTag(c *ui.Context, readLabel func() string, o Options) ui.Element {
	readIcon := func() *ui.SVG { return readSVGOrNil(o.Icon) }
	readSpin := func() bool { return prop.ReadBool(o.Spin) }
	reduced := motion.Reduced(false)

	row := ui.Row().DimDisabled(false)
	tokens := paintutil.ObserveTheme(row)
	var disProbe ui.Element
	if o.OnClose != nil {
		disProbe = paintutil.DisabledProbe(row)
	}

	showDot := func() bool {
		return o.Dot && readIcon() == nil && !readSpin()
	}

	resolveColors := func(tok theme.Tokens) (theme.Tone, tagFaceColors, tagFaceColors) {
		tk := readToneOrNeutral(o.Tone)
		custom := paintutil.Color(tok.Native, readColorOrZero(o.Color))
		tone := resolveTagTone(tok, tok.AccentSeed(), tk, custom)
		colors := resolveTagColors(tok, tone, tk, custom, o.Variant, o.Borderless)
		disColors := disabledTagColors(tok, colors, o.Variant)
		return tone, colors, disColors
	}

	row.Style(s.Dynamic(func() s.Attr {
		tok := *tokens.Get()
		_, colors, disColors := resolveColors(tok)
		leading := readIcon() != nil || showDot()
		m := resolveTagMetrics(o.Size, leading, o.OnClose != nil)
		radius := tagRadius(tok, o.Pill)
		var clipAttr s.Attr
		if o.Pill && o.OnClose == nil {
			clipAttr = s.Overflow(s.Clip)
		}
		var shrinkAttr s.Attr
		if m.micro {
			shrinkAttr = s.NoShrink(true)
		}
		return s.Of(
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.MinHeight(m.minH),
			s.Padding(m.padY, m.padEnd, m.padY, m.padStart),
			s.Gap(tagGap),
			s.Align(s.Center),
			s.Radius(radius),
			s.Background(colors.bg),
			s.TextColor(colors.fg),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(colors.edge),
			s.Disabled(
				s.Background(disColors.bg),
				s.TextColor(disColors.fg),
				s.BorderColor(disColors.edge),
			),
			clipAttr,
			shrinkAttr,
		)
	}))

	row.Children(func() {
		renderLabel := func() {
			tagLeadingIcon(
				readIcon, o.Icon != nil,
				readSpin, reduced, tokens,
				func(tok theme.Tokens, disabled bool) s.Color {
					_, colors, disColors := resolveColors(tok)
					if disabled {
						return disColors.fg
					}
					return colors.fg
				},
				o.Spin == nil,
			)

			tagLeadingDot(tokens, o.Dot && (o.Icon != nil || o.Spin != nil), showDot, func(tok theme.Tokens) s.Color {
				tone, colors, _ := resolveColors(tok)
				if o.Variant == Solid {
					return colors.fg
				}
				return tone.Mark
			})

			tagText(tokens, o.Size, o.Monospace, readLabel)
		}

		if o.OnClose != nil {
			// Shrink the label group first so the close button stays reachable in narrow containers.
			ui.Row().
				Style(s.MinWidth(0), s.Shrink(1), s.Gap(tagGap), s.Align(s.Center), s.Overflow(s.ClipX)).
				Children(renderLabel)

			closeBtn := ui.ButtonBase().DimDisabled(false)
			isDisabledNow := func() bool { return paintutil.DisabledNow(row, disProbe) }
			consumeBlocked := bindReleaseBlocked(closeBtn, isDisabledNow)

			resolveCloseLabel := func() string {
				if lbl := prop.ReadText(o.CloseLabel); lbl != "" {
					return lbl
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "tagClose", map[string]any{"label": readLabel()})
			}
			closeBtn.Label(resolveCloseLabel).Tooltip(resolveCloseLabel)
			bindTagFocusRing(closeBtn, tokens)

			closeBtn.Style(s.Dynamic(func() s.Attr {
				tok := *tokens.Get()
				_, colors, disColors := resolveColors(tok)
				radius := tagRadius(tok, o.Pill)
				return s.Of(
					s.Size(s.Px(tagCloseSize), s.Px(tagCloseSize)),
					s.NoShrink(true),
					s.Radius(theme.NestedRadius(radius, 2)),
					s.Cursor(s.CursorPointer),
					s.Background(s.Transparent),
					s.TextColor(colors.fg),
					s.Hover(s.Background(colors.hoverBg)),
					s.Pressed(s.Background(colors.pressBg)),
					s.Disabled(
						s.Cursor(s.CursorDefault),
						s.Background(s.Transparent),
						s.TextColor(disColors.fg),
					),
				)
			}))

			closeBtn.Children(func() {
				ui.Icon(func() *ui.SVG {
					if g := readSVGOrNil(o.CloseIcon); g != nil {
						return g
					}
					return icons.X()
				}).Style(s.Size(s.Px(tagCloseIconSize), s.Px(tagCloseIconSize))).AccessHidden(true)
			})

			closeFn := func() {
				if o.OnClose == nil || consumeBlocked() {
					return
				}
				o.OnClose()
			}
			closeBtn.OnClick(closeFn)
			closeBtn.OnShortcut(0, ui.KeyDelete, closeFn)
			closeBtn.OnShortcut(0, ui.KeyBackspace, closeFn)
		} else {
			renderLabel()
		}
	})
	return row
}

// LinkTag renders a compact tag backed by native ui.Link navigation.
// Relative paths push to an enclosing Router; full URLs open via host services.
// Click and Enter activate; Space retains native page scrolling.
// Passing an empty url disables the inner link safely.
func LinkTag[S ui.StringValue](label S, url string, o LinkTagOptions) ui.Element {
	return mountLinkTag(ui.Current(), url, labelGetter(readers.MemoString(label)), o)
}

func mountLinkTag(c *ui.Context, url string, readLabel func() string, o LinkTagOptions) ui.Element {
	readIcon := func() *ui.SVG { return readSVGOrNil(o.Icon) }
	reduced := motion.Reduced(false)

	box := ui.Row().
		Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Align(s.Stretch)).
		DimDisabled(false)
	tokens := paintutil.ObserveTheme(box)
	dirReader := mount.WatchDirection(c, box)

	alive := true
	ui.OnCleanup(func() { alive = false })
	tempBlock := ui.NewSignal(false).OwnedWrite()

	resolveLinkColors := func(tok theme.Tokens) (tagFaceColors, tagFaceColors) {
		tk := readToneOrNeutral(o.Tone)
		custom := paintutil.Color(tok.Native, readColorOrZero(o.Color))
		tone := resolveTagTone(tok, tok.AccentSeed(), tk, custom)
		colors := resolveTagColors(tok, tone, tk, custom, o.Variant, o.Borderless)
		disColors := disabledTagColors(tok, colors, o.Variant)
		return colors, disColors
	}

	var obsEnabledRelease bool
	box.Children(func() {
		link := ui.Link(readLabel, url).Label(readLabel).DimDisabled(false)
		link.Disabled(func() bool { return url == "" || tempBlock.Get() })

		var pointerPressed bool
		link.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 {
					pointerPressed = true
					obsEnabledRelease = false
				}
			case ui.PointerRelease:
				if ev.Button != 0 {
					return
				}
				wasPressed := pointerPressed
				pointerPressed = false
				r := link.LayoutBounds()
				inBounds := ev.X >= 0 && ev.Y >= 0 && ev.X <= r.W && ev.Y <= r.H
				if !wasPressed || !inBounds {
					obsEnabledRelease = false
					return
				}
				blocked := !obsEnabledRelease
				obsEnabledRelease = false
				if blocked {
					tempBlock.Set(true)
					c.Post(func() {
						if alive {
							tempBlock.Set(false)
						}
					})
				}
			case ui.PointerCancel:
				pointerPressed = false
				obsEnabledRelease = false
			}
		})
		link.OnKey(func(ui.KeyEvent) bool {
			obsEnabledRelease = false
			if tempBlock.Peek() {
				tempBlock.Set(false)
			}
			return false
		})

		bindTagFocusRing(link, tokens)

		if o.External {
			link.Description(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "linkExternal", nil)
			})
		}

		link.Style(s.Dynamic(func() s.Attr {
			tok := *tokens.Get()
			colors, disColors := resolveLinkColors(tok)
			red := reduced.Get()

			padStart := tagPadX
			if readIcon() != nil {
				padStart = tagIconPad + tagIconSize + tagGap
			}
			padEnd := tagPadX
			if o.External {
				padEnd = tagIconPad + tagCloseIconSize + tagGap
			}

			pressAttr := s.Pressed(s.Background(colors.pressBg), s.Underline(false))
			var animAttr s.Attr
			if !red {
				pressAttr = s.Pressed(s.Background(colors.pressBg), s.Underline(false), s.Scale(0.975))
				animAttr = ui.Animate(tagPressTransition)
			}

			return s.Of(
				s.MinWidth(0),
				s.MaxWidth(s.Percent(100)),
				s.Shrink(1),
				s.MinHeight(tagHeight),
				s.Padding(3, padEnd, 3, padStart),
				s.Radius(tok.Radius.Small),
				s.FontSize(tok.Typography.Caption),
				s.FontWeight(s.Medium),
				s.LineHeight(1.34),
				s.NoWrap(true),
				s.MaxLines(1),
				s.Ellipsis("…"),
				s.Underline(false),
				s.Background(colors.bg),
				s.TextColor(colors.fg),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(colors.edge),
				s.Hover(s.Background(colors.hoverBg), s.Underline(false)),
				pressAttr,
				s.Disabled(
					s.Background(disColors.bg),
					s.TextColor(disColors.fg),
					s.BorderColor(disColors.edge),
					s.Underline(false),
					s.Cursor(s.CursorDefault),
					s.Scale(1),
				),
				animAttr,
			)
		}))

		var (
			decorInit      bool
			curIcon        *ui.SVG
			curDir         ui.Direction
			lastDecorStamp uint64
			decorRev       uint64
		)
		readers.WatchUint64(func() uint64 {
			icon := readIcon()
			dir := dirReader.Get()
			stamp := paintutil.TokenStamp(tokens.Get())
			if !decorInit || icon != curIcon || dir != curDir || stamp != lastDecorStamp {
				curIcon = icon
				curDir = dir
				lastDecorStamp = stamp
				decorRev++
			}
			return decorRev
		}, func(_, _ uint64) {
			if !decorInit {
				decorInit = true
				return
			}
			if alive && link.Valid() {
				link.Repaint()
			}
		})

		// Paint leading and external icons over the native ui.Link so the link
		// retains RoleLink, keyboard Enter navigation, and Router/URL dispatch.
		link.DrawOver(func(p *ui.Painter, r ui.Rect) {
			var startIcon *ui.SVG
			readers.Untrack(func() { startIcon = readIcon() })
			if startIcon == nil && !o.External {
				return
			}
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			var normal, disabled tagFaceColors
			readers.Untrack(func() { normal, disabled = resolveLinkColors(*tok) })
			fg := normal.fg
			if p.Disabled() {
				fg = disabled.fg
			}
			fg = p.Theme().Resolve(fg)
			rtl := dirReader.Peek() == ui.RightToLeft
			if startIcon != nil {
				x := r.X + tagIconPad
				if rtl {
					x = r.X + r.W - tagIconPad - tagIconSize
				}
				p.Icon(startIcon, ui.Rect{X: x, Y: r.Y + (r.H-tagIconSize)/2, W: tagIconSize, H: tagIconSize}, fg)
			}
			if o.External {
				x := r.X + r.W - tagIconPad - tagCloseIconSize
				if rtl {
					x = r.X + tagIconPad
				}
				p.Icon(icons.ExternalLink(), ui.Rect{X: x, Y: r.Y + (r.H-tagCloseIconSize)/2, W: tagCloseIconSize, H: tagCloseIconSize}, fg)
			}
		})

		// Passive sibling observer detects ancestor/box Disabled(true) synchronously
		// at PointerRelease without touching caller-owned box.Disabled.
		mount.ObserveRelease(box, func(ev ui.InputEvent) {
			if !alive {
				return
			}
			switch ev.Kind {
			case ui.InputPointerDown:
				if ev.Button == 0 {
					obsEnabledRelease = false
					if tempBlock.Peek() {
						tempBlock.Set(false)
					}
				}
			case ui.InputPointerUp:
				if ev.Button == 0 && !ev.Canceled {
					obsEnabledRelease = true
				}
			}
		})
	})

	return box
}

// CheckableTag edits a boolean filter or category selection with native checkbox
// semantics (RoleCheckBox, Space and pointer toggle, OnChange notices).
// Unchecked tags rest in a quiet neutral state; checked tags adopt Tone or Color
// (defaulting to TagProcessing when Tone is TagNeutral and Color is unset).
// Passing a nil signal renders an inert checkbox with disabled accessibility
// semantics without binding Element.Disabled on the returned root.
func CheckableTag[S ui.StringValue](checked *ui.Signal[bool], label S, o Options) ui.Element {
	return mountCheckableTag(checked, labelGetter(readers.MemoString(label)), o)
}

func mountCheckableTag(checked *ui.Signal[bool], readLabel func() string, o Options) ui.Element {
	readIcon := func() *ui.SVG { return readSVGOrNil(o.Icon) }
	readSpin := func() bool { return prop.ReadBool(o.Spin) }
	reduced := motion.Reduced(false)

	writable := checked != nil
	readChecked := readers.False
	if writable {
		readChecked = checked.Get
	}

	var (
		cb             ui.Element
		tokens         ui.Reader[*theme.Tokens]
		consumeBlocked func() bool
		unavailable    ui.Reader[bool]
	)
	if writable {
		unavailable = readers.Func[bool](func() bool {
			return consumeBlocked != nil && consumeBlocked()
		})
	}
	cb = choiceinput.Checkbox(checked, unavailable).DimDisabled(false)
	cb.Label(readLabel)
	tokens = paintutil.ObserveTheme(cb)
	if writable {
		disProbe := paintutil.DisabledProbe(cb)
		consumeBlocked = bindReleaseBlocked(cb, func() bool {
			return paintutil.DisabledNow(cb, disProbe)
		})
		bindTagFocusRing(cb, tokens)
	} else {
		cb.AccessDisabled(true).TabStop(false)
	}

	showDot := func() bool {
		return o.Dot && readIcon() == nil && !readSpin()
	}

	resolveCheckColors := func(tok theme.Tokens, on bool) (theme.Tone, tagFaceColors, tagFaceColors, s.Color) {
		tk := readToneOrNeutral(o.Tone)
		vr := o.Variant
		custom := paintutil.Color(tok.Native, readColorOrZero(o.Color))
		bl := o.Borderless
		activeTone := tk
		if activeTone == TagNeutral && custom.A == 0 {
			activeTone = TagProcessing
		}
		tone := tok.Status.Neutral
		var colors tagFaceColors
		if on {
			tone = resolveTagTone(tok, tok.AccentSeed(), activeTone, custom)
			colors = resolveTagColors(tok, tone, activeTone, custom, vr, bl)
			if tok.Traits.FlatRestingSurfaces && vr == Subtle {
				// Elevate selected OLED checkable tags above resting black pills so
				// selected state stays clearly crisper and brighter than unselected.
				colors.bg = tone.SurfacePressed
				colors.fg = tone.Text.Mix(tok.Text.Primary, .28)
				colors.hoverBg = tone.SurfacePressed.Mix(tone.Mark, .14)
				colors.pressBg = tone.SurfacePressed.Mix(tone.Mark, .24)
				if !bl {
					colors.edge = tone.Border.Mix(tone.Text, .45)
				}
			}
		} else {
			// Unchecked tags use the same quiet face regardless of solid emphasis.
			variant := Subtle
			if vr == Outline {
				variant = Outline
			}
			colors = resolveTagColors(tok, tone, TagNeutral, s.Color{}, variant, bl)
			if tok.Traits.FlatRestingSurfaces && variant != Outline {
				colors.fg = tok.Text.Secondary
				if colors.edge.A != 0 {
					colors.edge = tok.Border.Subtle
				}
			} else if colors.edge.A != 0 {
				colors.edge = tok.Border.Control
			}
		}
		hoverFg := colors.fg
		if !on {
			hoverFg = tok.Text.Primary
			if vr == Outline {
				hoverFg = outlineTagInk(tok, hoverFg, colors.hoverBg, colors.pressBg)
			}
		}
		disColors := disabledTagColors(tok, colors, vr)
		return tone, colors, disColors, hoverFg
	}

	cb.Style(s.Dynamic(func() s.Attr {
		tok := *tokens.Get()
		on := readChecked()
		_, colors, disColors, hoverFg := resolveCheckColors(tok, on)
		leading := readIcon() != nil || showDot()
		m := resolveTagMetrics(o.Size, leading, false)
		radius := tagRadius(tok, o.Pill)
		red := reduced.Get()

		var shrinkAttr s.Attr
		if m.micro {
			shrinkAttr = s.NoShrink(true)
		}
		if !writable {
			return s.Of(
				s.MinWidth(0),
				s.MaxWidth(s.Percent(100)),
				s.MinHeight(m.minH),
				s.Padding(m.padY, m.padEnd, m.padY, m.padStart),
				s.Gap(tagGap),
				s.Align(s.Center),
				s.Radius(radius),
				s.Cursor(s.CursorDefault),
				s.Background(disColors.bg),
				s.TextColor(disColors.fg),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(disColors.edge),
				shrinkAttr,
			)
		}

		pressAttr := s.Pressed(s.Background(colors.pressBg), s.TextColor(colors.fg))
		var animAttr s.Attr
		if !red {
			pressAttr = s.Pressed(s.Background(colors.pressBg), s.TextColor(colors.fg), s.Scale(0.975))
			animAttr = ui.Animate(tagPressTransition)
		}

		return s.Of(
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.MinHeight(m.minH),
			s.Padding(m.padY, m.padEnd, m.padY, m.padStart),
			s.Gap(tagGap),
			s.Align(s.Center),
			s.Radius(radius),
			s.Cursor(s.CursorPointer),
			s.Background(colors.bg),
			s.TextColor(colors.fg),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(colors.edge),
			s.Hover(s.Background(colors.hoverBg), s.TextColor(hoverFg)),
			pressAttr,
			s.Disabled(
				s.Cursor(s.CursorDefault),
				s.Background(disColors.bg),
				s.TextColor(disColors.fg),
				s.BorderColor(disColors.edge),
				s.Scale(1),
			),
			shrinkAttr,
			animAttr,
		)
	}))

	cb.Children(func() {
		tagLeadingIcon(
			readIcon, o.Icon != nil,
			func() bool { return writable && readSpin() && readChecked() },
			reduced, tokens,
			func(tok theme.Tokens, disabled bool) s.Color {
				on := ui.Untrack(readChecked)
				_, colors, disColors, _ := resolveCheckColors(tok, on)
				if !writable || disabled {
					return disColors.fg
				}
				return colors.fg
			},
			!writable || o.Spin == nil,
		)

		tagLeadingDot(tokens, o.Dot && (o.Icon != nil || o.Spin != nil), showDot, func(tok theme.Tokens) s.Color {
			on := readChecked()
			tone, colors, _, _ := resolveCheckColors(tok, on)
			if !writable {
				return tok.Disabled.Icon
			}
			if on && o.Variant == Solid {
				return colors.fg
			}
			return tone.Mark
		})

		tagText(tokens, o.Size, o.Monospace, readLabel).AccessHidden(true)
	})
	return cb
}
