package tag

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveSelectedPillColors(tok theme.Tokens, accent ui.Color, item AnimatedItem, o AnimatedTagsOptions) tagFaceColors {
	tone := item.Tone
	if tone == TagNeutral && item.Color.A == 0 {
		tone = o.Tone
	}
	if tone != TagNeutral || item.Color.A != 0 {
		resolved := resolveTagTone(tok, accent, tone, item.Color)
		return resolveTagColors(tok, resolved, tone, item.Color, o.Variant, false)
	}
	if o.Variant == TagSolid {
		return resolveTagColors(tok, resolveTagTone(tok, accent, TagProcessing, ui.Color{}), TagProcessing, ui.Color{}, TagSolid, false)
	}
	if o.Variant == TagOutline {
		return tagFaceColors{
			bg:      ui.Transparent,
			fg:      outlineTagInk(tok, tok.Selection.Text, tok.Selection.SurfaceHover, tok.Selection.SurfacePressed),
			edge:    tok.Selection.Border,
			hoverBg: tok.Selection.SurfaceHover,
			pressBg: tok.Selection.SurfacePressed,
		}
	}
	return tagFaceColors{
		bg:      tok.Selection.Surface,
		fg:      tok.Selection.Text,
		edge:    tok.Selection.Border,
		hoverBg: tok.Selection.SurfaceHover,
		pressBg: tok.Selection.SurfacePressed,
	}
}

func animatedPillText(c *ui.Context, tok theme.Tokens, label string, fg ui.Color) ui.Element {
	return ui.Text(c, label).FontSize(tok.Typography.Label).FontWeight(500).LineHeight(1.33).
		TextColor(fg).MinWidth(0).SingleLine().Ellipsis("…").Shrink(1).AccessHidden(true)
}

func renderAnimatedSelectedPill(
	c *ui.Context,
	tok theme.Tokens,
	item AnimatedItem,
	o AnimatedTagsOptions,
	disabled, reduced bool,
	trans ui.ElementTransition,
	handle *ui.Handle,
) ui.Element {
	colors := resolveSelectedPillColors(tok, c.Theme().Accent, item, o)
	actionLabel := i18n.Text(c, "animatedTagRemove", map[string]any{"label": item.Label})
	padStart := animatedTagPadX
	if item.Icon != nil {
		padStart = animatedTagIconPad
	}

	// The full pill surface owns activation as its contents morph.
	btn := ui.ButtonBase(c).Bind(handle).
		MinWidth(0).MaxWidthPercent(100).MinHeight(animatedTagHeight).
		Padding(0, animatedTagPadX).PaddingStart(padStart).PaddingEnd(animatedTagRemovePad).
		Gap(animatedTagGap).AlignItems(ui.Center).
		Radius(tok.Radius.Control).
		Label(actionLabel).
		Disabled(disabled).DimDisabled(false).
		Transition(trans)
	tok.ConfigureFocusRing(btn, false)

	trayBackdrop := tok.Surface.Inset
	if tok.Mode == theme.AppearanceBlack {
		trayBackdrop = tok.Surface.Canvas
	}
	bg, fg, edge := colors.bg, colors.fg, colors.edge
	badgeBg := ui.Transparent
	badgeFg := fg
	switch {
	case btn.IsDisabled():
		dc := disabledTagColors(tok, colors, o.Variant)
		bg, fg, edge = dc.bg, dc.fg, dc.edge
		badgeFg = tok.Disabled.Icon
	case btn.Pressed():
		bg = colors.pressBg
		if o.Variant != TagOutline && bg.A > 0 && bg.A < 255 {
			bg = theme.Composite(bg, trayBackdrop)
		}
		badgeBg = bg.Mix(fg, 0.16)
		btn.Cursor(ui.CursorPointer)
	case btn.Hovered():
		bg = colors.hoverBg
		if o.Variant != TagOutline && bg.A > 0 && bg.A < 255 {
			bg = theme.Composite(bg, trayBackdrop)
		}
		badgeBg = bg.Mix(fg, 0.12)
		btn.Cursor(ui.CursorPointer)
	default:
		if o.Variant != TagOutline && bg.A > 0 && bg.A < 255 {
			// Composite translucent tint fills over the tray surface so sliding
			// pills remain opaque and never bleed text during multi-line reflow.
			bg = theme.Composite(bg, trayBackdrop)
		}
		backdrop := bg
		if backdrop.A == 0 {
			backdrop = trayBackdrop
		}
		badgeFg = fg.Mix(backdrop, 0.24)
		btn.Cursor(ui.CursorPointer)
	}
	btn.Background(bg).Border(theme.BorderWidthBase, edge)
	tagPressMotion(c, btn, reduced)

	btn.Children(func() {
		if item.Icon != nil {
			ui.Icon(c, item.Icon).Size(animatedTagGlyphSize, animatedTagGlyphSize).
				TextColor(fg).Shrink(0).AccessHidden(true)
		}
		animatedPillText(c, tok, item.Label, fg)
		ui.Row(c).Size(animatedTagBadgeSize, animatedTagBadgeSize).Shrink(0).
			AlignItems(ui.Center).Justify(ui.Center).
			Radius(theme.RadiusPill).Background(badgeBg).AccessHidden(true).
			Children(func() {
				ui.Icon(c, icons.X()).Size(animatedTagMicroIcon, animatedTagMicroIcon).
					TextColor(badgeFg).AccessHidden(true)
			})
	})
	return btn
}

func renderAnimatedAvailablePill(
	c *ui.Context,
	tok theme.Tokens,
	item AnimatedItem,
	disabled, reduced bool,
	trans ui.ElementTransition,
	handle *ui.Handle,
) ui.Element {
	actionLabel := i18n.Text(c, "animatedTagAdd", map[string]any{"label": item.Label})
	// The full pill surface owns activation as its contents morph.
	btn := ui.ButtonBase(c).Bind(handle).
		MinWidth(0).MaxWidthPercent(100).MinHeight(animatedTagHeight).
		Padding(0, animatedTagPadX).PaddingStart(animatedTagIconPad).
		Gap(animatedTagGap).AlignItems(ui.Center).
		Radius(tok.Radius.Control).
		Label(actionLabel).
		Disabled(disabled).DimDisabled(false).
		Transition(trans)
	tok.ConfigureFocusRing(btn, false)

	bg, edge, fg := tok.Surface.Base, tok.Border.Control, tok.Text.Primary
	glyphColor := tok.Text.Muted
	if tok.Mode == theme.AppearanceBlack {
		bg, edge = tok.Surface.Canvas, tok.Border.Base
	}
	switch {
	case btn.IsDisabled():
		bg, edge, fg = tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Text
		glyphColor = tok.Disabled.Icon
	case btn.Pressed():
		bg, edge = tok.Surface.Pressed, tok.Border.Strong
		if tok.Mode == theme.AppearanceBlack {
			edge = tok.Text.Primary
		}
		glyphColor = fg
		btn.Cursor(ui.CursorPointer)
	case btn.Hovered():
		bg, edge = tok.Surface.Hover, tok.Border.Strong
		glyphColor = fg
		btn.Cursor(ui.CursorPointer)
	default:
		btn.Cursor(ui.CursorPointer)
	}
	if bg.A > 0 && bg.A < 255 {
		bg = theme.Composite(bg, tok.Surface.Canvas)
	}
	btn.Background(bg).Border(theme.BorderWidthBase, edge)
	tagPressMotion(c, btn, reduced)

	btn.Children(func() {
		if item.Icon != nil {
			ui.Icon(c, item.Icon).Size(animatedTagGlyphSize, animatedTagGlyphSize).
				TextColor(glyphColor).Shrink(0).AccessHidden(true)
			animatedPillText(c, tok, item.Label, fg)
			ui.Icon(c, icons.Plus()).Size(animatedTagMicroIcon, animatedTagMicroIcon).
				TextColor(glyphColor).Shrink(0).AccessHidden(true)
		} else {
			ui.Icon(c, icons.Plus()).Size(animatedTagMicroIcon, animatedTagMicroIcon).
				TextColor(glyphColor).Shrink(0).AccessHidden(true)
			animatedPillText(c, tok, item.Label, fg)
		}
	})
	return btn
}
