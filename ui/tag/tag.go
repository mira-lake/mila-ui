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
	TagNeutral Tone = iota
	TagBrand
	TagProcessing
	TagSuccess
	TagWarning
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
// system and instance ReduceMotion keep the glyph static.
// Pill rounds the tag into a full capsule (theme.RadiusPill).
// Dot renders a 6x6 semantic status indicator before the label when neither
// Spin nor Icon is set (precedence: Spin > Icon > Dot).
// Optional *Func fields override their static counterparts reactively when non-nil.
type Options struct {
	Tone             Tone
	ToneFunc         func() Tone
	Variant          Variant
	VariantFunc      func() Variant
	Size             Size
	SizeFunc         func() Size
	Pill             bool
	PillFunc         func() bool
	Dot              bool
	DotFunc          func() bool
	Monospace        bool
	MonospaceFunc    func() bool
	Color            s.Color
	ColorFunc        func() s.Color
	Borderless       bool
	BorderlessFunc   func() bool
	Icon             *ui.SVG
	IconFunc         func() *ui.SVG
	Spin             bool
	SpinFunc         func() bool
	OnClose          func()
	CloseIcon        *ui.SVG
	CloseIconFunc    func() *ui.SVG
	CloseLabel       string
	CloseLabelFunc   func() string
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

// LinkTagOptions configures a navigable tag backed by native ui.Link.
// External announces an off-app destination without forcing browser tabs or
// bypassing the host's URL service.
// Optional *Func fields override their static counterparts reactively when non-nil.
type LinkTagOptions struct {
	Tone             Tone
	ToneFunc         func() Tone
	Variant          Variant
	VariantFunc      func() Variant
	Color            s.Color
	ColorFunc        func() s.Color
	Borderless       bool
	BorderlessFunc   func() bool
	Icon             *ui.SVG
	IconFunc         func() *ui.SVG
	External         bool
	ExternalFunc     func() bool
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

type tagFaceColors struct {
	bg, fg, edge, hoverBg, pressBg s.Color
}

func resolveTagTone(tok theme.Tokens, accent s.Color, tone Tone, custom s.Color) theme.Tone {
	custom = resolveColorSeed(tok, custom)
	if custom.A != 0 {
		return tok.ToneFromSeed(custom)
	}
	switch tone {
	case TagBrand:
		return tok.Accent.Brand
	case TagProcessing:
		accent = resolveColorSeed(tok, accent)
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
	custom = resolveColorSeed(tok, custom)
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
	micro      bool
	minH       float32
	padY       float32
	padStart   float32
	padEnd     float32
	fontSize   float32
	fontWeight s.Weight
}

func resolveTagMetrics(tok theme.Tokens, sz Size, hasIcon, hasDot, closable bool) tagMetrics {
	m := tagMetrics{
		micro:      sz == TagMicro,
		minH:       tagHeight,
		padStart:   tagPadX,
		padEnd:     tagPadX,
		fontSize:   tok.Typography.Caption,
		fontWeight: s.Medium,
	}
	if hasIcon || hasDot {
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
		m.fontSize = tok.Typography.Micro
		m.fontWeight = s.Regular
		if closable {
			m.padEnd = 2
		}
	}
	return m
}

func tagLeadingIcon(
	readGlyph func() *ui.SVG,
	glyphDyn bool,
	initGlyph *ui.SVG,
	readSpin func() bool,
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	resolveInk func(tok theme.Tokens, disabled bool) s.Color,
	spinStaticFalse bool,
) {
	if spinStaticFalse {
		if glyphDyn {
			hasGlyph := ui.NewMemo(func() bool { return readGlyph() != nil })
			ui.Show(hasGlyph, func() {
				ui.Icon(readGlyph).
					Style(s.Size(s.Px(tagIconSize), s.Px(tagIconSize)), s.NoShrink(true)).
					AccessHidden(true)
			})
		} else if initGlyph != nil {
			ui.Icon(initGlyph).
				Style(s.Size(s.Px(tagIconSize), s.Px(tagIconSize)), s.NoShrink(true)).
				AccessHidden(true)
		}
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

		type spinEnv struct {
			glyph   *ui.SVG
			spin    bool
			reduced bool
			active  bool
			hidden  bool
			inView  bool
			pace    motion.FramePace
			tok     *theme.Tokens
		}
		initialized := false
		readers.WatchSnapshot(func() spinEnv {
			return spinEnv{
				glyph:   readGlyph(),
				spin:    readSpin(),
				reduced: reduced.Get(),
				active:  activeReader.Get(),
				hidden:  hiddenReader.Get(),
				inView:  inView.Get(),
				pace:    paceReader.Get(),
				tok:     tokens.Get(),
			}
		}, func(next, prev spinEnv) {
			if !alive {
				return
			}
			if !initialized {
				initialized = true
				return
			}
			// On Frame 1 settlement, inView transitions false -> true after
			// Draw already painted visibly and scheduled its cadence timer.
			onlyFirstInView := !prev.inView && next.inView && paintedVisibly &&
				next.glyph == prev.glyph &&
				next.spin == prev.spin &&
				next.reduced == prev.reduced &&
				next.active == prev.active &&
				next.hidden == prev.hidden &&
				next.pace == prev.pace &&
				next.tok == prev.tok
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

		icon.Draw(func(p *ui.Painter, r ui.Rect) {
			if !alive {
				return
			}
			stopTimer()
			glyph := ui.Untrack(readGlyph)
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

	if glyphDyn {
		hasGlyph := ui.NewMemo(func() bool { return readGlyph() != nil })
		ui.Show(hasGlyph, mountSpinBox)
	} else if initGlyph != nil {
		mountSpinBox()
	}
}

func tagLeadingDot(tokens ui.Reader[*theme.Tokens], readDotColor func(tok theme.Tokens) s.Color) {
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

// Tag renders a compact metadata chip. Set OnClose to add a keyboard-accessible
// dismiss button. Existing native disabled state is preserved when Options.Disabled
// and Options.DisabledFunc are unset.
func Tag[S ui.StringValue](label S, o Options) ui.Element {
	c := ui.Current()
	readLabel, labelDyn, initLabel := readers.MemoString(label)
	readTone, _, _ := readers.Initial(o.Tone, o.ToneFunc)
	readVariant, _, _ := readers.Initial(o.Variant, o.VariantFunc)
	readSize, _, _ := readers.Initial(o.Size, o.SizeFunc)
	readPill, _, _ := readers.InitialBool(o.Pill, o.PillFunc)
	readDot, _, _ := readers.InitialBool(o.Dot, o.DotFunc)
	readMono, _, _ := readers.InitialBool(o.Monospace, o.MonospaceFunc)
	readColor, _, _ := readers.Initial(o.Color, o.ColorFunc)
	readBorderless, _, _ := readers.InitialBool(o.Borderless, o.BorderlessFunc)
	readIcon, iconDyn, initIcon := readers.Initial(o.Icon, o.IconFunc)
	readSpin, spinDyn, initSpin := readers.InitialBool(o.Spin, o.SpinFunc)
	readCloseIcon, closeIconDyn, initCloseIcon := readers.Initial(o.CloseIcon, o.CloseIconFunc)
	readCloseLabel, closeLabelDyn, initCloseLabel := readers.Initial(o.CloseLabel, o.CloseLabelFunc)
	readDisabled, disDyn, initDis := readers.InitialBool(o.Disabled, o.DisabledFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	row := ui.Row().DimDisabled(false)
	if disDyn {
		row.Disabled(readDisabled)
	} else if initDis {
		row.Disabled(true)
	}
	probe := attachHostProbe(row, true)
	tokens := probe.Tokens()

	showDot := func() bool {
		return readDot() && readIcon() == nil && !readSpin()
	}

	resolveColors := func(tok theme.Tokens) (theme.Tone, tagFaceColors, tagFaceColors, Variant) {
		tk := readTone()
		vr := readVariant()
		custom := resolveColorSeed(tok, readColor())
		bl := readBorderless()
		tone := resolveTagTone(tok, tok.AccentSeed(), tk, custom)
		colors := resolveTagColors(tok, tone, tk, custom, vr, bl)
		disColors := disabledTagColors(tok, colors, vr)
		return tone, colors, disColors, vr
	}

	row.Style(s.Dynamic(func() s.Attr {
		tok := *tokens.Get()
		_, colors, disColors, _ := resolveColors(tok)
		pill := readPill()
		hasIcon := readIcon() != nil
		hasDot := !hasIcon && showDot()
		m := resolveTagMetrics(tok, readSize(), hasIcon, hasDot, o.OnClose != nil)
		radius := tagRadius(tok, pill)
		var clipAttr s.Attr
		if pill && o.OnClose == nil {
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
			spinStaticFalse := !spinDyn && !initSpin
			tagLeadingIcon(
				readIcon, iconDyn, initIcon,
				readSpin, reduced, tokens,
				func(tok theme.Tokens, disabled bool) s.Color {
					_, colors, disColors, _ := resolveColors(tok)
					if disabled {
						return disColors.fg
					}
					return colors.fg
				},
				spinStaticFalse,
			)

			if iconDyn || spinDyn || o.DotFunc != nil {
				hasDotMemo := ui.NewMemo(showDot)
				ui.Show(hasDotMemo, func() {
					tagLeadingDot(tokens, func(tok theme.Tokens) s.Color {
						tone, colors, _, vr := resolveColors(tok)
						if vr == Solid {
							return colors.fg
						}
						return tone.Mark
					})
				})
			} else if o.Dot && initIcon == nil && !initSpin {
				tagLeadingDot(tokens, func(tok theme.Tokens) s.Color {
					tone, colors, _, vr := resolveColors(tok)
					if vr == Solid {
						return colors.fg
					}
					return tone.Mark
				})
			}

			textStyle := s.Dynamic(func() s.Attr {
				tok := *tokens.Get()
				m := resolveTagMetrics(tok, readSize(), readIcon() != nil, showDot(), o.OnClose != nil)
				var fontAttr s.Attr
				if readMono() {
					fontAttr = s.Font(tok.Typography.MonoFont)
				}
				return s.Of(
					s.FontSize(m.fontSize),
					s.FontWeight(m.fontWeight),
					s.LineHeight(1.33),
					s.MinWidth(0),
					s.NoWrap(true),
					s.MaxLines(1),
					s.Ellipsis("…"),
					s.Shrink(1),
					fontAttr,
				)
			})
			if labelDyn {
				ui.Text(readLabel).Style(textStyle)
			} else {
				ui.Text(initLabel).Style(textStyle)
			}
		}

		if o.OnClose != nil {
			// Shrink the label group first so the close button stays reachable in narrow containers.
			ui.Row().
				Style(s.MinWidth(0), s.Shrink(1), s.Gap(tagGap), s.Align(s.Center), s.Overflow(s.ClipX)).
				Children(renderLabel)

			closeBtn := ui.ButtonBase().DimDisabled(false)
			if disDyn {
				closeBtn.Disabled(readDisabled)
			} else if initDis {
				closeBtn.Disabled(true)
			}
			closeGuard := mount.GuardRelease(closeBtn, func() bool {
				return ui.Untrack(readDisabled) || probe.DisabledPeek()
			})

			resolveCloseLabel := func() string {
				if lbl := readCloseLabel(); lbl != "" {
					return lbl
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "tagClose", map[string]any{"label": readLabel()})
			}
			if closeLabelDyn || labelDyn || initCloseLabel == "" {
				closeBtn.Label(resolveCloseLabel).Tooltip(resolveCloseLabel)
			} else {
				closeBtn.Label(initCloseLabel).Tooltip(initCloseLabel)
			}

			initTok := tokens.Peek()
			initTok.ConfigureFocusRing(closeBtn, false)
			ui.Watch(tokens.Get, func(next, _ *theme.Tokens) {
				if closeBtn.Valid() && next != nil {
					next.ConfigureFocusRing(closeBtn, false)
				}
			})

			closeBtn.Style(s.Dynamic(func() s.Attr {
				tok := *tokens.Get()
				_, colors, disColors, _ := resolveColors(tok)
				radius := tagRadius(tok, readPill())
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
				if closeIconDyn {
					ui.Icon(func() *ui.SVG {
						if g := readCloseIcon(); g != nil {
							return g
						}
						return icons.X()
					}).Style(s.Size(s.Px(tagCloseIconSize), s.Px(tagCloseIconSize))).AccessHidden(true)
				} else {
					glyph := initCloseIcon
					if glyph == nil {
						glyph = icons.X()
					}
					ui.Icon(glyph).Style(s.Size(s.Px(tagCloseIconSize), s.Px(tagCloseIconSize))).AccessHidden(true)
				}
			})

			closeFn := func() {
				if o.OnClose == nil || ui.Untrack(readDisabled) || closeGuard.ConsumeBlocked() {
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
// Passing an empty url disables the link safely.
func LinkTag[S ui.StringValue](label S, url string, o LinkTagOptions) ui.Element {
	c := ui.Current()
	readLabel, labelDyn, initLabel := readers.MemoString(label)
	readTone, _, _ := readers.Initial(o.Tone, o.ToneFunc)
	readVariant, _, _ := readers.Initial(o.Variant, o.VariantFunc)
	readColor, _, _ := readers.Initial(o.Color, o.ColorFunc)
	readBorderless, _, _ := readers.InitialBool(o.Borderless, o.BorderlessFunc)
	readIcon, _, _ := readers.Initial(o.Icon, o.IconFunc)
	readExternal, extDyn, initExt := readers.InitialBool(o.External, o.ExternalFunc)
	readDisabled, disDyn, initDis := readers.InitialBool(o.Disabled, o.DisabledFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	box := ui.Row().
		Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Align(s.Stretch)).
		DimDisabled(false)
	probe := attachHostProbe(box, true)
	tokens := probe.Tokens()
	dirReader := mount.WatchDirection(c, box)

	alive := true
	ui.OnCleanup(func() { alive = false })
	tempBlock := ui.NewSignal(false).OwnedWrite()

	resolveLinkColors := func(tok theme.Tokens) (tagFaceColors, tagFaceColors) {
		tk := readTone()
		vr := readVariant()
		custom := resolveColorSeed(tok, readColor())
		bl := readBorderless()
		tone := resolveTagTone(tok, tok.AccentSeed(), tk, custom)
		colors := resolveTagColors(tok, tone, tk, custom, vr, bl)
		disColors := disabledTagColors(tok, colors, vr)
		return colors, disColors
	}

	var obsEnabledRelease bool
	box.Children(func() {
		var link ui.Element
		if labelDyn {
			link = ui.Link(readLabel, url).Label(readLabel)
		} else {
			link = ui.Link(initLabel, url).Label(initLabel)
		}
		link.DimDisabled(false)
		if url == "" {
			link.Disabled(true)
		} else if disDyn {
			link.Disabled(func() bool { return readDisabled() || tempBlock.Get() })
		} else if initDis {
			link.Disabled(true)
		} else {
			link.Disabled(tempBlock)
		}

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

		initTok := tokens.Peek()
		initTok.ConfigureFocusRing(link, false)
		ui.Watch(tokens.Get, func(next, _ *theme.Tokens) {
			if link.Valid() && next != nil {
				next.ConfigureFocusRing(link, false)
			}
		})

		if extDyn {
			link.Description(func() string {
				if !readExternal() {
					return ""
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "linkExternal", nil)
			})
		} else if initExt {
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
			if readExternal() {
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

		// Paint leading and external icons over the native ui.Link so the link
		// retains RoleLink, keyboard Enter navigation, and Router/URL dispatch.
		link.DrawOver(func(p *ui.Painter, r ui.Rect) {
			startIcon := ui.Untrack(readIcon)
			ext := ui.Untrack(readExternal)
			if startIcon == nil && !ext {
				return
			}
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			pair := ui.Untrack(func() [2]tagFaceColors {
				c1, c2 := resolveLinkColors(*tok)
				return [2]tagFaceColors{c1, c2}
			})
			fg := pair[0].fg
			if p.Disabled() {
				fg = pair[1].fg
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
			if ext {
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
// Passing a nil or read-only ui.Reader[bool] renders disabled safely without panicking.
func CheckableTag[S ui.StringValue](checked ui.Reader[bool], label S, o Options) ui.Element {
	readLabel, labelDyn, initLabel := readers.MemoString(label)
	readTone, _, _ := readers.Initial(o.Tone, o.ToneFunc)
	readVariant, _, _ := readers.Initial(o.Variant, o.VariantFunc)
	readSize, _, _ := readers.Initial(o.Size, o.SizeFunc)
	readPill, _, _ := readers.InitialBool(o.Pill, o.PillFunc)
	readDot, _, _ := readers.InitialBool(o.Dot, o.DotFunc)
	readMono, _, _ := readers.InitialBool(o.Monospace, o.MonospaceFunc)
	readColor, _, _ := readers.Initial(o.Color, o.ColorFunc)
	readBorderless, _, _ := readers.InitialBool(o.Borderless, o.BorderlessFunc)
	readIcon, iconDyn, initIcon := readers.Initial(o.Icon, o.IconFunc)
	readSpin, spinDyn, initSpin := readers.InitialBool(o.Spin, o.SpinFunc)
	readDisabled, disDyn, initDis := readers.InitialBool(o.Disabled, o.DisabledFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	sig, writable := checked.(*ui.Signal[bool])
	writable = writable && sig != nil
	readChecked := readers.False
	if !readers.IsNil(checked) {
		readChecked = checked.Get
	}

	var probe *hostProbe
	var guard *mount.ReleaseGuard
	unavailable := readers.Func[bool](func() bool {
		if !writable || readDisabled() {
			return true
		}
		if guard != nil && guard.ConsumeBlocked() {
			return true
		}
		return false
	})

	cb := choiceinput.Checkbox(checked, unavailable).DimDisabled(false)
	if labelDyn {
		cb.Label(readLabel)
	} else {
		cb.Label(initLabel)
	}
	if !writable {
		cb.Disabled(true)
	} else if disDyn {
		cb.Disabled(readDisabled)
	} else if initDis {
		cb.Disabled(true)
	}

	probe = attachHostProbe(cb, true)
	tokens := probe.Tokens()
	if writable {
		guard = mount.GuardRelease(cb, func() bool {
			return ui.Untrack(readDisabled) || probe.DisabledPeek()
		})
	}

	initTok := tokens.Peek()
	initTok.ConfigureFocusRing(cb, false)
	ui.Watch(tokens.Get, func(next, _ *theme.Tokens) {
		if cb.Valid() && next != nil {
			next.ConfigureFocusRing(cb, false)
		}
	})

	showDot := func() bool {
		return readDot() && readIcon() == nil && !readSpin()
	}

	resolveCheckColors := func(tok theme.Tokens, on bool) (theme.Tone, tagFaceColors, tagFaceColors, s.Color, Variant) {
		tk := readTone()
		vr := readVariant()
		custom := resolveColorSeed(tok, readColor())
		bl := readBorderless()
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
		return tone, colors, disColors, hoverFg, vr
	}

	cb.Style(s.Dynamic(func() s.Attr {
		tok := *tokens.Get()
		on := readChecked()
		_, colors, disColors, hoverFg, _ := resolveCheckColors(tok, on)
		pill := readPill()
		hasIcon := readIcon() != nil
		hasDot := !hasIcon && showDot()
		m := resolveTagMetrics(tok, readSize(), hasIcon, hasDot, false)
		radius := tagRadius(tok, pill)
		red := reduced.Get()

		var shrinkAttr s.Attr
		if m.micro {
			shrinkAttr = s.NoShrink(true)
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
		spinStaticFalse := !spinDyn && !initSpin
		tagLeadingIcon(
			readIcon, iconDyn, initIcon,
			func() bool { return readSpin() && readChecked() },
			reduced, tokens,
			func(tok theme.Tokens, disabled bool) s.Color {
				on := ui.Untrack(readChecked)
				_, colors, disColors, _, _ := resolveCheckColors(tok, on)
				if disabled {
					return disColors.fg
				}
				return colors.fg
			},
			spinStaticFalse,
		)

		if iconDyn || spinDyn || o.DotFunc != nil {
			hasDotMemo := ui.NewMemo(showDot)
			ui.Show(hasDotMemo, func() {
				tagLeadingDot(tokens, func(tok theme.Tokens) s.Color {
					on := readChecked()
					tone, colors, _, _, vr := resolveCheckColors(tok, on)
					if on && vr == Solid {
						return colors.fg
					}
					return tone.Mark
				})
			})
		} else if o.Dot && initIcon == nil && !initSpin {
			tagLeadingDot(tokens, func(tok theme.Tokens) s.Color {
				on := readChecked()
				tone, colors, _, _, vr := resolveCheckColors(tok, on)
				if on && vr == Solid {
					return colors.fg
				}
				return tone.Mark
			})
		}

		textStyle := s.Dynamic(func() s.Attr {
			tok := *tokens.Get()
			m := resolveTagMetrics(tok, readSize(), readIcon() != nil, showDot(), false)
			var fontAttr s.Attr
			if readMono() {
				fontAttr = s.Font(tok.Typography.MonoFont)
			}
			return s.Of(
				s.FontSize(m.fontSize),
				s.FontWeight(m.fontWeight),
				s.LineHeight(1.33),
				s.MinWidth(0),
				s.NoWrap(true),
				s.MaxLines(1),
				s.Ellipsis("…"),
				s.Shrink(1),
				fontAttr,
			)
		})
		if labelDyn {
			ui.Text(readLabel).Style(textStyle).AccessHidden(true)
		} else {
			ui.Text(initLabel).Style(textStyle).AccessHidden(true)
		}
	})
	return cb
}
