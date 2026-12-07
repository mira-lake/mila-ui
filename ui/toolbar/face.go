package toolbar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func mapButtonVariant(item Item) button.Variant {
	if item.Danger || item.Variant == VariantDanger {
		return button.Danger
	}
	switch item.Variant {
	case VariantSubtle:
		return button.Neutral
	case VariantPrimary:
		return button.Primary
	default:
		return button.Quiet
	}
}

func applyInlineToolbarFace(c *ui.Context, elem ui.Element, item Item, iconOnly, toggled, open bool, o Options) ui.Color {
	tok := theme.TokensOf(c)
	disabled := item.unavailable()
	bStyle := button.Style{
		Variant:      mapButtonVariant(item),
		Size:         o.Size,
		IconOnly:     iconOnly,
		Selected:     toggled,
		Disabled:     item.Disabled,
		Busy:         item.Busy,
		ReduceMotion: o.ReduceMotion,
	}
	button.StyleButton(c, elem, bStyle).FocusRingOffset(1)

	restingCutout := tok.Surface.Canvas
	if o.Chrome {
		restingCutout = tok.Surface.Base
	}

	if item.Variant == VariantFilter && !item.Danger {
		styleFilter(tok, elem, toggled, open)
		return restingCutout
	}

	// Keep the shared disabled face and its cutout underneath corner badges.
	if item.Disabled {
		if toggled {
			elem.Background(tok.Disabled.Surface).Border(1, tok.Disabled.Border)
			return theme.Composite(tok.Disabled.Surface, restingCutout)
		}
		if bStyle.Variant == button.Quiet || iconOnly && bStyle.Variant != button.Primary {
			return restingCutout
		}
		return theme.Composite(tok.Disabled.Surface, restingCutout)
	}

	// Preserve subtle surface & hairline border even for icon-only VariantSubtle items.
	if item.Variant == VariantSubtle && !item.Danger && !toggled {
		bg := subtleToolbarFill(tok, o)
		base := restingCutout
		restingCutout = bg
		if !disabled {
			if open || elem.Pressed() {
				bg = tok.Surface.Pressed
				restingCutout = theme.Composite(tok.Surface.Pressed, base)
			} else if elem.Hovered() {
				bg = tok.Surface.Hover
				restingCutout = theme.Composite(tok.Surface.Hover, base)
			}
		}
		elem.Background(bg).Border(1, tok.Border.Subtle).TextColor(tok.Text.Primary)
		return restingCutout
	}

	if (item.Danger || item.Variant == VariantDanger) && iconOnly && !toggled {
		bg := ui.Transparent
		if !disabled {
			if open || elem.Pressed() {
				bg = tok.Action.DangerSurfacePressed
			} else if elem.Hovered() {
				bg = tok.Action.DangerSurfaceHover
			}
		}
		elem.Background(bg).Border(1, ui.Transparent).TextColor(tok.Action.DangerText)
		return theme.Composite(bg, restingCutout)
	}

	if toggled {
		fill, rim := tok.Selection.Surface, tok.Selection.Border
		if tok.Mode == theme.AppearanceBlack {
			fill, rim = tok.Selection.SurfaceHover, tok.Selection.Mark
		}
		if !disabled {
			switch {
			case elem.Pressed():
				fill = tok.Selection.SurfacePressed
			case elem.Hovered():
				fill = tok.Selection.SurfaceHover
				if tok.Mode == theme.AppearanceBlack {
					fill = tok.Selection.SurfacePressed
				}
			}
		}
		ink := tok.Selection.Text
		if disabled {
			ink, rim = tok.Disabled.Text, tok.Disabled.Border
		}
		elem.Background(fill).TextColor(ink).Border(1, rim)
		return theme.Composite(fill, restingCutout)
	}

	if open && !disabled {
		bg := tok.Surface.Pressed
		if bStyle.Variant == button.Primary {
			bg = tok.Action.PrimaryPressed
		}
		elem.Background(bg)
		return theme.Composite(bg, restingCutout)
	}
	if bStyle.Variant == button.Primary {
		if !disabled && elem.Pressed() {
			return tok.Action.PrimaryPressed
		}
		if !disabled && elem.Hovered() {
			return tok.Action.PrimaryHover
		}
		return tok.Action.Primary
	}
	if !disabled {
		if elem.Pressed() {
			return theme.Composite(tok.Surface.Pressed, restingCutout)
		}
		if elem.Hovered() {
			return theme.Composite(tok.Surface.Hover, restingCutout)
		}
	}
	return restingCutout
}

func subtleToolbarFill(tok theme.Tokens, o Options) ui.Color {
	if !o.Chrome {
		return tok.Surface.Base
	}
	if tok.Mode == theme.AppearanceDark {
		return tok.Surface.Raised
	}
	return tok.Surface.Canvas
}
