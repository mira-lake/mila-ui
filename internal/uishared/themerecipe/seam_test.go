package themerecipe_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// seamInk returns the resting stroke between adjoining panes.
func seamInk(tok *theme.Tokens) s.Color {
	if tok.Mode == theme.AppearanceLight {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
}

// activeSeamInk returns the hover or drag stroke between adjoining panes.
func activeSeamInk(tok *theme.Tokens) s.Color {
	if tok.Traits.StrokeElevation {
		return tok.Border.Strong
	}
	return tok.Action.Primary
}

func TestPaneSeamInks(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceLight, false)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack, ""} {
		tok.Mode = mode
		for _, stroke := range []bool{false, true} {
			tok.Traits.StrokeElevation = stroke
			if seamdivider.SeamColor(tok) != seamInk(&tok) || seamdivider.HoverColor(tok) != activeSeamInk(&tok) {
				t.Errorf("pane seam mismatch in %q, stroke elevation=%t", mode, stroke)
			}
		}
	}
}
