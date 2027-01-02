package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MenuCheckboxBorder fits an unchecked outline to the active floating row.
func MenuCheckboxBorder(tok *theme.Tokens, pressed bool) s.Color {
	if tok == nil {
		return s.Color{}
	}
	bg := tok.MenuRowSurface(false, true, pressed)
	if bg == tok.InteractiveSurface(false, true, pressed) {
		return tok.Border.Strong
	}
	return FitInk(tok.Border.Strong, bg, theme.ContrastNonText, tok.Text.Primary)
}

func MenuGlyphOpacity(tok *theme.Tokens, highlighted bool) float32 {
	if tok == nil {
		return 0
	}
	opacity, draw := menucore.ResolveGlyphHaloOpacity(highlighted, tok.Shadow.Subtle.Color.A == 0, tok.Mode == theme.AppearanceDark)
	if !draw {
		return 0
	}
	return opacity
}

func menuColor(c colorcore.RGBA8) s.Color {
	if c == (colorcore.RGBA8{}) {
		return s.Transparent
	}
	return theme.SRGBA8(c.R, c.G, c.B, c.A)
}

var clearMenuBorder = s.Of(s.BorderWidth(0), s.BorderColor(s.Transparent))

type MenuItemPlan struct {
	Fill, Ink s.Color
	Border    s.Attr
}

func MenuItem(tok *theme.Tokens, pal menucore.ItemStylePalette, selected, highlighted, pressed, disabled bool) MenuItemPlan {
	if tok == nil {
		return MenuItemPlan{}
	}
	pal.FlatRestingSurface = tok.Traits.FlatRestingSurfaces
	style := menucore.ResolveItemStyle(&pal, selected, highlighted, pressed, disabled)
	plan := MenuItemPlan{Fill: menuColor(style.Fill), Ink: menuColor(style.TextColor)}
	if style.ClearBorder {
		plan.Border = clearMenuBorder
	}
	return plan
}

func MenuFooterInk(tok *theme.Tokens, pal menucore.ItemStylePalette, highlighted, pressed, disabled bool) colorcore.RGBA8 {
	if tok == nil {
		return colorcore.RGBA8{}
	}
	pal.FlatRestingSurface = tok.Traits.FlatRestingSurfaces
	style := menucore.ResolveItemStyle(&pal, false, highlighted, pressed, disabled)
	return menucore.ResolveFooterIconInk(&pal, style.Cutout, highlighted, disabled)
}

func MenuHold(tok *theme.Tokens, pal menucore.HoldPalette, hSpec menucore.HoldColorSpec) menucore.HoldColors {
	if tok == nil {
		return menucore.HoldColors{}
	}
	pal.FlatRestingSurface = tok.Traits.FlatRestingSurfaces
	return menucore.ResolveHoldColors(&pal, hSpec, func(seed colorcore.RGBA8) colorcore.RGBA8 {
		c := tok.ToneFromSeed(menuColor(seed)).FillPressed
		return colorcore.RGBA8{R: c.R, G: c.G, B: c.B, A: c.A}
	})
}

// MenuHoldPrefix keeps a command prefix readable across the advancing wash.
func MenuHoldPrefix(tok *theme.Tokens, ink, fill s.Color, pressed bool) s.Color {
	if tok == nil {
		return s.Color{}
	}
	panel := theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)
	row := theme.Composite(tok.MenuRowSurface(false, true, pressed), panel)
	return FitInk(ink, theme.Composite(fill, row), theme.ContrastNormalText, tok.Text.Primary)
}

type MenuEntryPlan struct {
	Background                                                      s.Attr
	Cutout, Foreground, Secondary, Description, IconColor, CheckInk s.Color
}

// MenuEntry restores the original color space when the core retains a custom highlight.
func MenuEntry(tok *theme.Tokens, pal menucore.EntryVisualPalette, visIn menucore.EntryVisualInput, rawHBg, rawHText s.Color) (MenuEntryPlan, menucore.InkBackdrop) {
	if tok == nil {
		return MenuEntryPlan{}, menucore.InkBackdrop{}
	}
	pal.FlatRestingSurface = tok.Traits.FlatRestingSurfaces
	st := menucore.ResolveItemStyle(&pal.ItemStylePalette, visIn.Selected, visIn.Highlighted, visIn.Pressed, visIn.Disabled)
	snapshot := menucore.ResolveEntryVisuals(&pal, st, visIn)
	out := MenuEntryPlan{
		Cutout:      menuColor(snapshot.Cutout),
		Foreground:  menuColor(snapshot.Foreground),
		Secondary:   menuColor(snapshot.Secondary),
		Description: menuColor(snapshot.Description),
		IconColor:   menuColor(snapshot.IconColor),
		CheckInk:    menuColor(snapshot.CheckInk),
	}
	if snapshot.SetBackground {
		fill := menuColor(snapshot.Fill)
		if snapshot.UseRawHighlightBg {
			fill = rawHBg
		}
		out.Background = s.Background(fill)
	}
	if snapshot.UseRawHighlightText {
		out.Foreground = rawHText
		if snapshot.Secondary == visIn.HighlightText {
			out.Secondary = rawHText
		}
		if snapshot.Description == visIn.HighlightText {
			out.Description = rawHText
		}
		if snapshot.IconColor == visIn.HighlightText {
			out.IconColor = rawHText
		}
		if snapshot.CheckInk == visIn.HighlightText {
			out.CheckInk = rawHText
		}
	}

	return out, snapshot.Backdrop
}
