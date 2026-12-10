// Package navrow supplies shared navigation row styling and inline actions.
package navrow

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Gap is the space between navigation row contents.
const Gap = 8

// StyleNavigationRow gives navigation destinations and tree rows a shared 34-DIP
// full-width hit/hover/selection geometry. Apply before adding row content.
func StyleNavigationRow(c *ui.Context, row ui.Element, depth int, selected bool) ui.Element {
	StyleIndented(row, 16*float32(depth), selected, theme.TokensOf(c))
	return row
}

// StyleIndented styles a row at a resolved indentation and returns its background.
func StyleIndented(row ui.Element, indent float32, selected bool, tok theme.Tokens) ui.Color {
	radius := tok.Radius.Control
	interactive := !row.IsDisabled()
	row.FillWidth().MinWidth(0).Height(34).Shrink(0).AlignItems(ui.Center).Padding(0, 8).PaddingStart(8 + indent).Gap(Gap).Radius(radius).Selected(selected).FocusRing(false)
	fill := Fill(tok, selected, interactive && row.Hovered(), interactive && row.Pressed())
	row.Background(fill)
	if selected {
		row.TextColor(tok.Selection.Text)
	}
	if tok.Mode == theme.AppearanceBlack {
		StyleBlack(row, tok, radius, selected)
	} else if row.FocusVisible() {
		PaintFocus(row, tok, radius)
	}
	return fill
}

// Fill returns the row background for its current interaction state.
func Fill(tok theme.Tokens, selected, hovered, pressed bool) ui.Color {
	if tok.Mode == theme.AppearanceBlack {
		switch {
		case selected && pressed:
			return tok.Selection.SurfacePressed
		case selected && hovered:
			return tok.Selection.SurfaceHover
		case selected:
			return tok.Selection.Surface
		case pressed:
			return tok.Selection.Surface.Mix(tok.Surface.Canvas, 0.25)
		case hovered:
			return tok.Selection.Surface.Mix(tok.Surface.Canvas, 0.50)
		default:
			return tok.Surface.Canvas
		}
	}
	switch {
	case selected && pressed:
		return tok.Selection.SurfacePressed
	case selected && hovered:
		return tok.Selection.SurfaceHover
	case selected:
		return tok.Selection.Surface
	case pressed:
		return tok.Surface.Pressed
	case hovered:
		return tok.Surface.Hover
	default:
		return ui.Transparent
	}
}

// PaintFocus draws the navigation row focus outline.
func PaintFocus(row ui.Element, tok theme.Tokens, radius float32) {
	ring := tok.Focus
	row.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, ring.Ring, radius, ring.Width) })
}

// StyleBlack draws the focus or high-contrast selection outline on a black surface.
func StyleBlack(row ui.Element, tok theme.Tokens, radius float32, selected bool) {
	if row.FocusVisible() {
		PaintFocus(row, tok, radius)
		return
	}
	if tok.HighContrast && selected {
		edge := tok.Selection.Border
		row.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, edge, radius, 1) })
	}
}
