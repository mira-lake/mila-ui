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
	pressed := row.Pressed() && !disabled
	row.Background(tok.InteractiveSurface(selected, highlighted, pressed)).TextColor(tok.Text.Primary)
	if highlighted && (tok.Mode == theme.AppearanceBlack || tok.HighContrast) {
		row.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(r, tok.Focus.Ring, filterRowRadius, theme.BorderWidthBase)
		})
	}
}
