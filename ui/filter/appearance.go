package filter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	filterControlHeight float32 = 28
	filterChipRadius            = theme.RadiusSmall
	filterRemoveRadius          = theme.RadiusSmall
	filterRowHeight     float32 = 30
	filterRowRadius             = theme.RadiusControl
	filterPopoverPad    float32 = 6
)

// styleFilterRow keeps the native menu or list in charge of input. The
// existing check glyph remains the selection mark.
func styleFilterRow(tok theme.Tokens, row ui.Element, selected, highlighted, disabled bool) {
	bg := ui.Transparent
	if tok.Mode == theme.AppearanceBlack {
		bg = tok.Surface.Canvas
	}
	pressed := row.Pressed() && !disabled
	switch {
	case selected && pressed:
		bg = tok.Selection.SurfacePressed
	case selected && highlighted:
		bg = tok.Selection.SurfaceHover
	case selected:
		bg = tok.Selection.Surface
	case pressed:
		bg = tok.Surface.Pressed
	case highlighted:
		bg = tok.Surface.Hover
	}
	row.Background(bg).TextColor(tok.Text.Primary)
	if highlighted && (tok.Mode == theme.AppearanceBlack || tok.HighContrast) {
		row.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(r, tok.Focus.Ring, filterRowRadius, theme.BorderWidthBase)
		})
	}
}
