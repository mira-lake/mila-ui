package tag

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
type Options struct {
	Tone         Tone
	Variant      Variant
	Size         Size
	Pill         bool
	Dot          bool
	Monospace    bool
	Color        ui.Color
	Borderless   bool
	Icon         *ui.SVG
	Spin         bool
	OnClose      func()
	CloseIcon    *ui.SVG
	CloseLabel   string
	Disabled     bool
	ReduceMotion bool
}

// LinkTagOptions configures a navigable tag backed by native ui.Link.
// External announces an off-app destination without forcing browser tabs or
// bypassing the host's URL service.
type LinkTagOptions struct {
	Tone         Tone
	Variant      Variant
	Color        ui.Color
	Borderless   bool
	Icon         *ui.SVG
	External     bool
	Disabled     bool
	ReduceMotion bool
}

type tagFaceColors struct {
	bg, fg, edge, hoverBg, pressBg ui.Color
}

func resolveTagTone(tok theme.Tokens, accent ui.Color, tone Tone, custom ui.Color) theme.Tone {
	if custom.A != 0 {
		return tok.ToneFromSeed(custom)
	}
	switch tone {
	case TagBrand:
		return tok.Accent.Brand
	case TagProcessing:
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

func resolveTagColors(tok theme.Tokens, tone theme.Tone, toneKind Tone, custom ui.Color, variant Variant, borderless bool) tagFaceColors {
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
		colors.bg = ui.Transparent
		colors.fg = outlineTagInk(tok, colors.fg, colors.hoverBg, colors.pressBg)
	}
	if borderless && variant != Outline {
		colors.edge = ui.Transparent
	}
	return colors
}

func outlineTagInk(tok theme.Tokens, ink ui.Color, hover, press ui.Color) ui.Color {
	// An outline tag can sit inside an interactive parent. Check its own
	// states on the parent surfaces as well as on the resting canvas.
	s := tok.Surface
	rawBackdrops := [...]ui.Color{s.Canvas, s.Base, s.Inset, s.Raised, s.Hover, s.Pressed}
	var backdrops [6]ui.Color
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

	var fills [3]ui.Color
	fills[0] = ui.Transparent
	nFills := 1
	if hover != ui.Transparent {
		fills[nFills] = hover
		nFills++
	}
	if press != ui.Transparent && press != hover {
		fills[nFills] = press
		nFills++
	}

	candidates := [...]ui.Color{ink, tok.Text.Secondary, tok.Text.Primary, tok.Text.OnAccent}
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
		colors.fg = outlineTagInk(tok, colors.fg, ui.Transparent, ui.Transparent)
	} else {
		colors.bg = tok.Disabled.Surface
	}
	if colors.edge.A != 0 {
		colors.edge = tok.Disabled.Border
	}
	return colors
}

func tagPressMotion(c *ui.Context, e ui.Element, reduceMotion bool) {
	if motion.Reduced(c, reduceMotion) || c.WindowHidden() || !c.WindowActive() || !e.InView() {
		e.Jump("mila-tag-press", 1)
		return
	}
	target := float32(1)
	anim := ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationRelease, Bounce: .12}}
	if e.Pressed() && !e.IsDisabled() {
		target = .975
		anim = ui.Animation{Duration: theme.DurationPress}
	}
	scale := e.AnimateTo("mila-tag-press", target, anim)
	e.Scale(scale, scale)
}

func tagLeadingIcon(c *ui.Context, glyph *ui.SVG, color ui.Color, spin bool) {
	if glyph == nil {
		return
	}
	c.Key("tag-icon")
	if !spin {
		ui.Icon(c, glyph).Size(tagIconSize, tagIconSize).TextColor(color).Shrink(0).AccessHidden(true)
		return
	}
	icon := ui.Box(c).Size(tagIconSize, tagIconSize).Shrink(0).AccessHidden(true)
	watch := paintutil.BindDisabledWatch(c, icon)
	lastDisabled := ui.Local(icon, "tag-icon-disabled", func() bool { return false })
	pace := motion.PaceOf(c, motion.CadenceAmbient)
	icon.Draw(func(p *ui.Painter, r ui.Rect) {
		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			return
		}
		if disabled, _ := watch.Sample(c, lastDisabled); disabled || !paintutil.PaintActive(c, r, clip) {
			p.Icon(glyph, r, color)
			return
		}
		const turn = 1200 * time.Millisecond
		const step = turn / 24
		now := p.Now()
		sample := now.Truncate(step)
		if fps := pace.EffectiveFPS(p.Accelerated()); fps > 0 && float64(fps) < 1/step.Seconds() {
			if delay := float64(time.Second) / float64(fps); delay < 1<<63 {
				p.After(time.Duration(delay))
			}
		} else {
			p.After(sample.Add(step).Sub(now))
		}
		angle := float32(360 * paintutil.CyclePhase(sample, turn))
		p.Transform(ui.Rotation(angle), r.X+r.W/2, r.Y+r.H/2, func() {
			p.Icon(glyph, r, color)
		})
	})
}

func tagShowsDot(o Options) bool {
	return o.Dot && o.Icon == nil && !o.Spin
}

func tagLeadingDot(c *ui.Context, color ui.Color) {
	c.Key("tag-dot")
	ui.Box(c).Size(6, 6).Shrink(0).Radius(theme.RadiusPill).Background(color).AccessHidden(true)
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
	fontWeight int
}

func resolveTagMetrics(tok theme.Tokens, o Options, closable bool) tagMetrics {
	m := tagMetrics{
		micro:      o.Size == TagMicro,
		minH:       tagHeight,
		padStart:   tagPadX,
		padEnd:     tagPadX,
		fontSize:   tok.Typography.Caption,
		fontWeight: 500,
	}
	if o.Icon != nil || tagShowsDot(o) {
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
		m.fontWeight = 400
		if closable {
			m.padEnd = 2
		}
	}
	return m
}

// Tag renders a compact metadata chip. Set OnClose to add a keyboard-accessible
// dismiss button. Set c.Key before construction when rendering dynamic lists.
// Returned elements expire after this build pass.
func Tag(c *ui.Context, label string, o Options) ui.Element {
	tok := theme.TokensOf(c)
	tone := resolveTagTone(tok, c.Theme().Accent, o.Tone, o.Color)
	colors := resolveTagColors(tok, tone, o.Tone, o.Color, o.Variant, o.Borderless)
	m := resolveTagMetrics(tok, o, o.OnClose != nil)
	radius := tagRadius(tok, o.Pill)
	row := ui.Row(c).MinWidth(0).MaxWidthPercent(100).MinHeight(m.minH).
		Padding(m.padY, m.padStart).PaddingStart(m.padStart).PaddingEnd(m.padEnd).
		Gap(tagGap).AlignItems(ui.Center).Radius(radius).Disabled(o.Disabled).DimDisabled(false)
	if o.Pill && o.OnClose == nil {
		row.Clip()
	}
	if m.micro {
		row.Shrink(0)
	}
	if row.IsDisabled() {
		colors = disabledTagColors(tok, colors, o.Variant)
	}
	dotColor := tone.Mark
	if o.Variant == Solid {
		dotColor = colors.fg
	}
	if row.IsDisabled() {
		dotColor = tok.Disabled.Icon
	}
	row.Background(colors.bg).Border(theme.BorderWidthBase, colors.edge)

	row.Children(func() {
		hasDot := tagShowsDot(o)
		renderLabel := func() {
			spin := o.Spin && !row.IsDisabled() && !motion.Reduced(c, o.ReduceMotion)
			if o.Icon != nil {
				tagLeadingIcon(c, o.Icon, colors.fg, spin)
			} else if hasDot {
				tagLeadingDot(c, dotColor)
			}
			txt := ui.Text(c, label).FontSize(m.fontSize).FontWeight(m.fontWeight).LineHeight(1.33).
				TextColor(colors.fg).MinWidth(0).SingleLine().Ellipsis("…").Shrink(1)
			if o.Monospace {
				txt.Font(tok.Typography.MonoFont)
			}
		}
		if (o.Icon != nil || hasDot) && o.OnClose != nil {
			// Shrink the label group first to keep the close button reachable.
			ui.Row(c).MinWidth(0).Shrink(1).Gap(tagGap).AlignItems(ui.Center).ClipX().Children(renderLabel)
		} else {
			renderLabel()
		}
		if o.OnClose != nil {
			closeLabel := o.CloseLabel
			if closeLabel == "" {
				closeLabel = i18n.Text(c, "tagClose", map[string]any{"label": label})
			}
			closeGlyph := o.CloseIcon
			if closeGlyph == nil {
				closeGlyph = icons.X()
			}
			closeFn := func() {
				if o.OnClose != nil && !o.Disabled {
					o.OnClose()
				}
			}
			// The nested target shares the tag palette and fits inside the compact row.
			c.Key("close")
			btn := ui.ButtonBase(c).Size(tagCloseSize, tagCloseSize).Shrink(0).Radius(theme.NestedRadius(radius, 2)).
				Label(closeLabel).Tooltip(closeLabel).Disabled(o.Disabled)
			tok.ConfigureFocusRing(btn, false)
			if !btn.IsDisabled() {
				btn.Cursor(ui.CursorPointer)
				if btn.Pressed() {
					btn.Background(colors.pressBg)
				} else if btn.Hovered() {
					btn.Background(colors.hoverBg)
				}
			}
			btn.Children(func() {
				ui.Icon(c, closeGlyph).Size(tagCloseIconSize, tagCloseIconSize).TextColor(colors.fg).AccessHidden(true)
			})
			btn.OnClick(closeFn)
			btn.OnShortcut(0, ui.KeyDelete, closeFn)
			btn.OnShortcut(0, ui.KeyBackspace, closeFn)
		}
	})
	return row
}

// LinkTag renders a compact tag backed by native ui.Link navigation.
// Relative paths push to an enclosing Router; full URLs open via host services.
// Click and Enter activate; Space retains native page scrolling.
func LinkTag(c *ui.Context, label, url string, o LinkTagOptions) ui.Element {
	disabled := o.Disabled || url == ""
	tok := theme.TokensOf(c)
	tone := resolveTagTone(tok, c.Theme().Accent, o.Tone, o.Color)
	colors := resolveTagColors(tok, tone, o.Tone, o.Color, o.Variant, o.Borderless)
	link := ui.Link(c, label, url).Label(label).Disabled(disabled).DimDisabled(false).
		MinWidth(0).MaxWidthPercent(100).MinHeight(tagHeight).
		Padding(3, tagPadX).Radius(tok.Radius.Small).
		FontSize(tok.Typography.Caption).FontWeight(500).LineHeight(1.34).
		SingleLine().Ellipsis("…")

	bg, fg, edge := colors.bg, colors.fg, colors.edge
	switch {
	case link.IsDisabled():
		disabledColors := disabledTagColors(tok, colors, o.Variant)
		bg, fg, edge = disabledColors.bg, disabledColors.fg, disabledColors.edge
		link.Cursor(ui.CursorDefault)
	case link.Pressed():
		bg = colors.pressBg
	case link.Hovered():
		bg = colors.hoverBg
	}
	tok.ConfigureFocusRing(link, false)
	link.Background(bg).TextColor(fg).Border(theme.BorderWidthBase, edge)
	if o.External {
		link.Description(i18n.Text(c, "linkExternal", nil))
	}
	tagPressMotion(c, link, o.ReduceMotion)

	if o.Icon == nil && !o.External {
		return link
	}
	if o.Icon != nil {
		link.PaddingStart(tagIconPad + tagIconSize + tagGap)
	}
	if o.External {
		link.PaddingEnd(tagIconPad + tagCloseIconSize + tagGap)
	}
	rtl := c.Direction() == ui.RightToLeft
	startIcon := o.Icon
	var endIcon *ui.SVG
	if o.External {
		endIcon = icons.ExternalLink()
	}
	// Paint decorations over the native Link so the single link node retains
	// focus, accessible naming, disabled semantics and URL/Router dispatch.
	link.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if startIcon != nil {
			x := r.X + tagIconPad
			if rtl {
				x = r.X + r.W - tagIconPad - tagIconSize
			}
			p.Icon(startIcon, ui.Rect{X: x, Y: r.Y + (r.H-tagIconSize)/2, W: tagIconSize, H: tagIconSize}, fg)
		}
		if endIcon != nil {
			x := r.X + r.W - tagIconPad - tagCloseIconSize
			if rtl {
				x = r.X + tagIconPad
			}
			p.Icon(endIcon, ui.Rect{X: x, Y: r.Y + (r.H-tagCloseIconSize)/2, W: tagCloseIconSize, H: tagCloseIconSize}, fg)
		}
	})
	return link
}

// CheckableTag edits a boolean filter or category selection with native checkbox
// semantics (RoleCheckBox, Space and pointer toggle, Changed/OnChange notices).
// Unchecked tags rest in a quiet neutral state; checked tags adopt Tone or Color
// (defaulting to TagProcessing when Tone is TagNeutral and Color is unset).
func CheckableTag(c *ui.Context, checked *bool, label string, o Options) ui.Element {
	fallback := false
	disabled := o.Disabled
	if checked == nil {
		checked = &fallback
		disabled = true
	}
	on := *checked
	activeTone := o.Tone
	if activeTone == TagNeutral && o.Color.A == 0 {
		activeTone = TagProcessing
	}
	tok := theme.TokensOf(c)
	tone := tok.Status.Neutral
	var colors tagFaceColors
	if on {
		tone = resolveTagTone(tok, c.Theme().Accent, activeTone, o.Color)
		colors = resolveTagColors(tok, tone, activeTone, o.Color, o.Variant, o.Borderless)
		if tok.Mode == theme.AppearanceBlack && o.Variant == Subtle {
			// Elevate selected OLED checkable tags above resting black pills so
			// selected state stays clearly crisper and brighter than unselected.
			colors.bg = tone.SurfacePressed
			colors.fg = tone.Text.Mix(tok.Text.Primary, .28)
			colors.hoverBg = tone.SurfacePressed.Mix(tone.Mark, .14)
			colors.pressBg = tone.SurfacePressed.Mix(tone.Mark, .24)
			if !o.Borderless {
				colors.edge = tone.Border.Mix(tone.Text, .45)
			}
		}
	} else {
		// Unchecked tags use the same quiet face regardless of solid emphasis.
		variant := Subtle
		if o.Variant == Outline {
			variant = Outline
		}
		colors = resolveTagColors(tok, tone, TagNeutral, ui.Color{}, variant, o.Borderless)
		if tok.Mode == theme.AppearanceBlack && variant != Outline {
			colors.fg = tok.Text.Secondary
			if colors.edge.A != 0 {
				colors.edge = tok.Border.Subtle
			}
		} else if colors.edge.A != 0 {
			colors.edge = tok.Border.Control
		}
	}

	m := resolveTagMetrics(tok, o, false)
	radius := tagRadius(tok, o.Pill)
	cb := choiceinput.Checkbox(c, checked, disabled).Label(label).Disabled(disabled).DimDisabled(false).
		MinWidth(0).MaxWidthPercent(100).MinHeight(m.minH).
		Gap(tagGap).AlignItems(ui.Center).Radius(radius)
	if m.micro {
		cb.Shrink(0)
	}
	tok.ConfigureFocusRing(cb, false)
	cb.Padding(m.padY, m.padEnd).PaddingStart(m.padStart).PaddingEnd(m.padEnd)

	bg, fg, edge := colors.bg, colors.fg, colors.edge
	switch {
	case cb.IsDisabled():
		disabledColors := disabledTagColors(tok, colors, o.Variant)
		bg, fg, edge = disabledColors.bg, disabledColors.fg, disabledColors.edge
	case cb.Pressed():
		bg = colors.pressBg
	case cb.Hovered():
		bg = colors.hoverBg
		if !on {
			fg = tok.Text.Primary
			if o.Variant == Outline {
				fg = outlineTagInk(tok, fg, colors.hoverBg, colors.pressBg)
			}
		}
	}
	dotColor := tone.Mark
	if on && o.Variant == Solid {
		dotColor = fg
	}
	if cb.IsDisabled() {
		dotColor = tok.Disabled.Icon
	}
	cb.Background(bg).Border(theme.BorderWidthBase, edge)
	tagPressMotion(c, cb, o.ReduceMotion)

	cb.Children(func() {
		spin := o.Spin && on && !cb.IsDisabled() && !motion.Reduced(c, o.ReduceMotion)
		if o.Icon != nil {
			tagLeadingIcon(c, o.Icon, fg, spin)
		} else if tagShowsDot(o) {
			tagLeadingDot(c, dotColor)
		}
		txt := ui.Text(c, label).FontSize(m.fontSize).FontWeight(m.fontWeight).LineHeight(1.33).
			TextColor(fg).MinWidth(0).SingleLine().Ellipsis("…").Shrink(1).AccessHidden(true)
		if o.Monospace {
			txt.Font(tok.Typography.MonoFont)
		}
	})
	return cb
}
