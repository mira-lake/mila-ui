package toolbar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func uiColorOps(tok *theme.Tokens) toolbarcore.ColorOps[ui.Color] {
	return toolbarcore.ColorOps[ui.Color]{
		Transparent:   ui.Transparent,
		Alpha:         func(c ui.Color) uint8 { return c.A },
		Composite:     theme.Composite,
		ContrastInk:   theme.ContrastInk,
		ContrastRatio: theme.ContrastRatio,
		OnFillFor:     func(seed ui.Color) ui.Color { return tok.ToneFromSeed(seed).OnFill },
	}
}

func inlineFacePalette(tok *theme.Tokens) toolbarcore.InlineFacePalette[ui.Color] {
	return toolbarcore.InlineFacePalette[ui.Color]{
		SurfaceCanvas: tok.Surface.Canvas, SurfaceBase: tok.Surface.Base, SurfaceRaised: tok.Surface.Raised,
		SurfaceHover: tok.Surface.Hover, SurfacePressed: tok.Surface.Pressed,
		BorderSubtle: tok.Border.Subtle, TextPrimary: tok.Text.Primary,
		DisabledSurface: tok.Disabled.Surface, DisabledBorder: tok.Disabled.Border, DisabledText: tok.Disabled.Text,
		DangerText: tok.Action.DangerText, DangerSurfaceHover: tok.Action.DangerSurfaceHover, DangerSurfacePressed: tok.Action.DangerSurfacePressed,
		SelectionSurface: tok.Selection.Surface, SelectionSurfaceHover: tok.Selection.SurfaceHover, SelectionSurfacePressed: tok.Selection.SurfacePressed,
		SelectionBorder: tok.Selection.Border, SelectionMark: tok.Selection.Mark, SelectionText: tok.Selection.Text,
		Primary: tok.Action.Primary, PrimaryHover: tok.Action.PrimaryHover, PrimaryPressed: tok.Action.PrimaryPressed,
	}
}

func mapButtonVariant(v toolbarcore.ButtonVariant) button.Variant {
	switch v {
	case toolbarcore.ButtonDanger:
		return button.Danger
	case toolbarcore.ButtonNeutral:
		return button.Neutral
	case toolbarcore.ButtonPrimary:
		return button.Primary
	default:
		return button.Quiet
	}
}

func applyInlineToolbarFace(c *ui.Context, elem ui.Element, item Item, iconOnly, toggled, open bool, o Options) ui.Color {
	tok := theme.TokensOf(c)
	meta := itemMeta(item)
	coreBtnVar := meta.ButtonVariant()
	button.StyleButton(c, elem, button.Style{
		Variant: mapButtonVariant(coreBtnVar), Size: o.Size, IconOnly: iconOnly,
		Selected: toggled, Disabled: item.Disabled, Busy: item.Busy, ReduceMotion: o.ReduceMotion,
	}).FocusRingOffset(1)

	res := toolbarcore.ResolveInlineFace(uiColorOps(&tok), inlineFacePalette(&tok), toolbarcore.InlineFaceInput{
		Variant: meta.Variant, ButtonVariant: coreBtnVar, Danger: item.Danger,
		Disabled: item.Disabled, Unavailable: meta.Unavailable(), IconOnly: iconOnly,
		Toggled: toggled, Open: open, Hovered: elem.Hovered(), Pressed: elem.Pressed(),
		Chrome: o.Chrome, DarkMode: tok.Mode == theme.AppearanceDark, StrokeElevation: tok.Traits.StrokeElevation,
	})
	if res.IsFilter {
		styleFilter(tok, elem, toggled, open)
		return res.Cutout
	}
	if res.ApplyBg {
		elem.Background(res.Background)
	}
	if res.ApplyBorder {
		elem.Border(1, res.Border)
	}
	if res.ApplyText {
		elem.TextColor(res.Text)
	}
	return res.Cutout
}
