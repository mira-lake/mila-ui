package tag

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	tagHeight        float32 = 24
	tagRadius        float32 = 5
	tagCloseSize     float32 = 18
	tagCloseRadius   float32 = 3
	tagIconSize      float32 = 13
	tagCloseIconSize float32 = 12
	tagPadX          float32 = 8
	tagIconPad       float32 = 6
	tagClosePad      float32 = 3
	tagGap           float32 = 4

	solidMinContrast = 4.5
	solidHoverMix    = .10
	solidPressMix    = .18
)

// TagVariant selects a tag's surface treatment without changing its behavior.
type TagVariant uint8

const (
	// TagSubtle pairs a soft semantic tint with a quiet matching border.
	TagSubtle TagVariant = iota
	// TagSolid fills the tag with a high-contrast semantic or custom color.
	TagSolid
	// TagOutline uses a transparent face with a 1-DIP semantic border.
	TagOutline
)

// TagTone selects a semantic role from the active Mila appearance.
type TagTone uint8

const (
	TagNeutral TagTone = iota
	TagBrand
	TagProcessing
	TagSuccess
	TagWarning
	TagDanger
)

// TagOptions configures a compact metadata, status, removable or checkable tag.
// OnClose adds a trailing native remove button on Tag; the consuming host owns
// the collection and may approve, defer or reject removal (preventing default).
// Spin continuously rotates Icon during painting without rebuilding the view;
// system and instance ReduceMotion keep the glyph static.
type TagOptions struct {
	Tone         TagTone
	Variant      TagVariant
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
	Tone         TagTone
	Variant      TagVariant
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

func tagContrastInk(fill ui.Color) ui.Color {
	lum := theme.RelativeLuminance(fill)
	if (lum+.05)/.05 < 1.05/(lum+.05) {
		return ui.RGB(255, 255, 255)
	}
	inset := theme.Colors(true).Inset
	// The black/white crossover guarantees 4.5:1 with black, but the warmer
	// inset can fall short on fills around that crossover.
	if (lum+.05)/(theme.RelativeLuminance(inset)+.05) < solidMinContrast {
		return ui.RGB(0, 0, 0)
	}
	return inset
}

func tagReadableForeground(base ui.Color, dark bool) ui.Color {
	lum := theme.RelativeLuminance(base)
	if dark && lum < .22 {
		return base.Mix(ui.RGB(255, 255, 255), .38)
	}
	if !dark && lum > .42 {
		return base.Mix(ui.RGB(0, 0, 0), .38)
	}
	return base
}

func resolveTagColors(c *ui.Context, tone TagTone, variant TagVariant, custom ui.Color, borderless bool) tagFaceColors {
	t := c.Theme()
	p := theme.Colors(t.Dark)
	var out tagFaceColors

	if custom.A != 0 {
		base := custom.Alpha(1)
		fg := tagReadableForeground(base, t.Dark)
		switch variant {
		case TagSolid:
			ink := tagContrastInk(base)
			out = tagFaceColors{
				bg:      base,
				fg:      ink,
				edge:    base,
				hoverBg: base.Mix(ink, solidHoverMix),
				pressBg: base.Mix(ink, solidPressMix),
			}
		case TagOutline:
			out = tagFaceColors{
				bg:      ui.Transparent,
				fg:      fg,
				edge:    fg.Alpha(.48),
				hoverBg: base.Alpha(.10),
				pressBg: base.Alpha(.18),
			}
		default:
			tintAlpha := float32(.11)
			if t.Dark {
				tintAlpha = .16
			}
			out = tagFaceColors{
				bg:      base.Alpha(tintAlpha),
				fg:      fg,
				edge:    fg.Alpha(.34),
				hoverBg: base.Alpha(tintAlpha + .07),
				pressBg: base.Alpha(tintAlpha + .13),
			}
		}
		if borderless && variant != TagOutline {
			out.edge = ui.Transparent
		}
		return out
	}

	switch variant {
	case TagSolid:
		switch tone {
		case TagBrand:
			fill := p.Brand
			if t.Dark {
				fill = ui.Hex("#b85537")
			}
			out = tagFaceColors{bg: fill, fg: ui.Hex("#ffffff"), edge: fill}
		case TagProcessing:
			out = tagFaceColors{bg: t.Accent, fg: t.AccentText, edge: t.Accent}
		case TagSuccess:
			fill := ui.Hex("#2c704b")
			if t.Dark {
				fill = ui.Hex("#2e7a52")
			}
			out = tagFaceColors{bg: fill, fg: ui.Hex("#ffffff"), edge: fill}
		case TagWarning:
			fill := ui.Hex("#9c5f00")
			if t.Dark {
				fill = ui.Hex("#a66705")
			}
			out = tagFaceColors{bg: fill, fg: ui.Hex("#ffffff"), edge: fill}
		case TagDanger:
			fill := p.DestructiveFill
			if t.Dark {
				fill = ui.Hex("#c23b47")
			}
			out = tagFaceColors{bg: fill, fg: p.OnDestructive, edge: fill}
		default:
			ink := ui.Hex("#fcfbf9")
			if t.Dark {
				ink = p.Inset
			}
			out = tagFaceColors{bg: t.Text, fg: ink, edge: t.Text}
		}
		out.hoverBg = out.bg.Mix(out.fg, solidHoverMix)
		out.pressBg = out.bg.Mix(out.fg, solidPressMix)

	case TagOutline:
		fg, edge := p.Secondary, t.Border
		switch tone {
		case TagBrand:
			fg, edge = p.Brand, p.Brand.Alpha(.48)
		case TagProcessing:
			fg = theme.EmphasisColor(c, ui.Color{})
			edge = fg.Alpha(.48)
		case TagSuccess:
			fg, edge = t.Success, t.Success.Alpha(.48)
		case TagWarning:
			fg, edge = t.Warning, t.Warning.Alpha(.48)
		case TagDanger:
			fg, edge = t.Danger, t.Danger.Alpha(.48)
		}
		out = tagFaceColors{
			bg:      ui.Transparent,
			fg:      fg,
			edge:    edge,
			hoverBg: fg.Alpha(.09),
			pressBg: fg.Alpha(.16),
		}

	default:
		tintAlpha := float32(.10)
		if t.Dark {
			tintAlpha = .15
		}
		switch tone {
		case TagBrand:
			out = tagFaceColors{bg: p.Brand.Alpha(tintAlpha), fg: p.Brand, edge: p.Brand.Alpha(.34)}
		case TagProcessing:
			fg := t.Accent
			bg := t.Accent.Alpha(.10)
			if t.Dark {
				fg = t.Focus
				bg = t.Accent.Alpha(.20)
			}
			out = tagFaceColors{bg: bg, fg: fg, edge: fg.Alpha(.34)}
		case TagSuccess:
			out = tagFaceColors{bg: t.Success.Alpha(tintAlpha), fg: t.Success, edge: t.Success.Alpha(.34)}
		case TagWarning:
			out = tagFaceColors{bg: t.Warning.Alpha(tintAlpha), fg: t.Warning, edge: t.Warning.Alpha(.34)}
		case TagDanger:
			out = tagFaceColors{bg: t.Danger.Alpha(tintAlpha), fg: t.Danger, edge: t.Danger.Alpha(.34)}
		default:
			out = tagFaceColors{
				bg:      t.Surface,
				fg:      t.Text,
				edge:    t.Border,
				hoverBg: t.SurfaceHover,
				pressBg: t.SurfacePressed,
			}
		}
		if tone != TagNeutral {
			out.hoverBg = out.bg.Mix(out.fg, .09)
			out.pressBg = out.bg.Mix(out.fg, .16)
		}
	}

	if borderless && variant != TagOutline {
		out.edge = ui.Transparent
	}
	return out
}

func applyTagDisabled(t *ui.Theme, colors tagFaceColors) tagFaceColors {
	// Keep the metadata readable against the softened fill, including solid
	// tags whose enabled ink was chosen for an opaque semantic color.
	colors.fg = t.TextMuted.Mix(t.Text, .4)
	colors.bg = colors.bg.Alpha(min(float32(colors.bg.A)/255, .12))
	colors.edge = theme.ScaleAlpha(colors.edge, .55)
	return colors
}

func tagInteractionFill(colors tagFaceColors, solid, pressed bool) ui.Color {
	fill, amount := colors.hoverBg, float32(solidHoverMix)
	if pressed {
		fill, amount = colors.pressBg, solidPressMix
	}
	if !solid {
		return fill
	}
	ink := theme.RelativeLuminance(colors.fg) + .05
	press := theme.RelativeLuminance(colors.pressBg) + .05
	if max(ink, press) >= solidMinContrast*min(ink, press) {
		return fill
	}
	// Move both feedback fills away from the ink when blending toward it
	// would make the pressed label fail contrast.
	toward := ui.RGB(0, 0, 0)
	if ink < theme.RelativeLuminance(colors.bg)+.05 {
		toward = ui.RGB(255, 255, 255)
	}
	return colors.bg.Mix(toward, amount)
}

func tagPressMotion(c *ui.Context, e ui.Element, reduceMotion bool) {
	if reduceMotion || c.Preferences().ReduceMotion {
		return
	}
	target := float32(1)
	anim := ui.Animation{Spring: ui.SpringOptions{Duration: 450 * time.Millisecond, Bounce: .12}}
	if e.Pressed() && !e.IsDisabled() {
		target = .975
		anim = ui.Animation{Duration: 60 * time.Millisecond}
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
	// Paint-driven rotation advances only while visible on screen and never
	// triggers a view rebuild or blocks idle settlement.
	ui.Box(c).Size(tagIconSize, tagIconSize).Shrink(0).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		const steps, turn = 24, 1200
		ms := int(p.Now().UnixMilli() % turn)
		if ms < 0 {
			ms += turn
		}
		step := ms * steps / turn
		p.After(time.Duration((step+1)*turn/steps-ms) * time.Millisecond)
		angle := float32(step) * (360.0 / steps)
		p.Transform(ui.Rotation(angle), r.X+r.W/2, r.Y+r.H/2, func() {
			p.Icon(glyph, r, color)
		})
	})
}

// Tag renders a compact metadata, semantic status or host-removable pill.
// Set c.Key before construction when rendering dynamic lists. Returned elements
// expire after this build pass.
func Tag(c *ui.Context, label string, o TagOptions) ui.Element {
	colors := resolveTagColors(c, o.Tone, o.Variant, o.Color, o.Borderless)
	padStart := tagPadX
	if o.Icon != nil {
		padStart = tagIconPad
	}
	padEnd := tagPadX
	if o.OnClose != nil {
		padEnd = tagClosePad
	}
	row := ui.Row(c).MinWidth(0).MaxWidthPercent(100).MinHeight(tagHeight).
		Padding(0, tagPadX).PaddingStart(padStart).PaddingEnd(padEnd).
		Gap(tagGap).AlignItems(ui.Center).Radius(tagRadius).Disabled(o.Disabled).DimDisabled(false)
	if row.IsDisabled() {
		colors = applyTagDisabled(c.Theme(), colors)
	}
	row.Background(colors.bg).Border(1, colors.edge)

	row.Children(func() {
		renderLabel := func() {
			spin := o.Spin && !row.IsDisabled() && !o.ReduceMotion && !c.Preferences().ReduceMotion
			tagLeadingIcon(c, o.Icon, colors.fg, spin)
			ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(500).LineHeight(1.33).
				TextColor(colors.fg).MinWidth(0).SingleLine().Ellipsis("…").Shrink(1)
		}
		if o.Icon != nil && o.OnClose != nil {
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
			c.Key("close")
			btn := ui.ButtonBase(c).Size(tagCloseSize, tagCloseSize).Shrink(0).Radius(tagCloseRadius).
				Label(closeLabel).Tooltip(closeLabel).Disabled(o.Disabled)
			iconTone := theme.ScaleAlpha(colors.fg, .78)
			if !btn.IsDisabled() {
				btn.Cursor(ui.CursorPointer)
				if btn.Pressed() {
					btn.Background(colors.fg.Alpha(.22))
					iconTone = colors.fg
				} else if btn.Hovered() {
					btn.Background(colors.fg.Alpha(.14))
					iconTone = colors.fg
				}
			}
			btn.Children(func() {
				ui.Icon(c, closeGlyph).Size(tagCloseIconSize, tagCloseIconSize).TextColor(iconTone).AccessHidden(true)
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
	colors := resolveTagColors(c, o.Tone, o.Variant, o.Color, o.Borderless)
	link := ui.Link(c, label, url).Label(label).Disabled(disabled).DimDisabled(false).
		MinWidth(0).MaxWidthPercent(100).MinHeight(tagHeight).
		Padding(3, tagPadX).Radius(tagRadius).
		FontSize(theme.FontCaption).FontWeight(500).LineHeight(1.34).
		SingleLine().Ellipsis("…")

	bg, fg, edge := colors.bg, colors.fg, colors.edge
	switch {
	case link.IsDisabled():
		disabledColors := applyTagDisabled(c.Theme(), colors)
		bg, fg, edge = disabledColors.bg, disabledColors.fg, disabledColors.edge
		link.Cursor(ui.CursorDefault)
	case link.Pressed():
		bg = tagInteractionFill(colors, o.Variant == TagSolid, true)
	case link.Hovered():
		bg = tagInteractionFill(colors, o.Variant == TagSolid, false)
	}
	link.Background(bg).TextColor(fg).Border(1, edge)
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
			p.Icon(endIcon, ui.Rect{X: x, Y: r.Y + (r.H-tagCloseIconSize)/2, W: tagCloseIconSize, H: tagCloseIconSize}, theme.ScaleAlpha(fg, .82))
		}
	})
	return link
}

// CheckableTag edits a boolean filter or category selection with native checkbox
// semantics (RoleCheckBox, Space and pointer toggle, Changed/OnChange notices).
// Unchecked tags rest in a quiet neutral state; checked tags adopt Tone or Color
// (defaulting to TagProcessing when Tone is TagNeutral and Color is unset).
func CheckableTag(c *ui.Context, checked *bool, label string, o TagOptions) ui.Element {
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
	var colors tagFaceColors
	if on {
		colors = resolveTagColors(c, activeTone, o.Variant, o.Color, o.Borderless)
	} else {
		t := c.Theme()
		p := theme.Colors(t.Dark)
		edge := t.Border
		bg := ui.Transparent
		if o.Variant != TagOutline {
			bg = t.Surface.Alpha(.65)
		}
		if o.Borderless && o.Variant != TagOutline {
			edge = ui.Transparent
		}
		colors = tagFaceColors{
			bg:      bg,
			fg:      p.Secondary,
			edge:    edge,
			hoverBg: t.SurfaceHover,
			pressBg: t.SurfacePressed,
		}
	}

	cb := ui.CheckboxBase(c, checked).Label(label).Disabled(disabled).DimDisabled(false).
		MinWidth(0).MaxWidthPercent(100).MinHeight(tagHeight).
		Gap(tagGap).AlignItems(ui.Center).Radius(tagRadius)

	padStart := tagPadX
	if o.Icon != nil {
		padStart = tagIconPad
	}
	cb.Padding(0, tagPadX).PaddingStart(padStart)

	bg, fg, edge := colors.bg, colors.fg, colors.edge
	switch {
	case cb.IsDisabled():
		disabledColors := applyTagDisabled(c.Theme(), colors)
		bg, fg, edge = disabledColors.bg, disabledColors.fg, disabledColors.edge
	case cb.Pressed():
		bg = tagInteractionFill(colors, on && o.Variant == TagSolid, true)
	case cb.Hovered():
		bg = tagInteractionFill(colors, on && o.Variant == TagSolid, false)
		if !on {
			fg = c.Theme().Text
		}
	}
	cb.Background(bg).Border(1, edge)
	tagPressMotion(c, cb, o.ReduceMotion)

	cb.Children(func() {
		spin := o.Spin && on && !cb.IsDisabled() && !o.ReduceMotion && !c.Preferences().ReduceMotion
		tagLeadingIcon(c, o.Icon, fg, spin)
		ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(500).LineHeight(1.33).
			TextColor(fg).MinWidth(0).SingleLine().Ellipsis("…").Shrink(1).AccessHidden(true)
	})
	return cb
}
