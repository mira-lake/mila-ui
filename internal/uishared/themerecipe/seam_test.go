package themerecipe_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPaneSeamInks(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceLight, false)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack, ""} {
		tok.Mode = mode
		for _, stroke := range []bool{false, true} {
			tok.Traits.StrokeElevation = stroke
			rest, active := tok.Border.Hairline, tok.Action.Primary
			if mode == theme.AppearanceLight {
				rest = tok.Border.Subtle
			}
			if stroke {
				active = tok.Border.Strong
			}
			if seamdivider.SeamColor(tok) != rest || seamdivider.HoverColor(tok) != active {
				t.Errorf("pane seam mismatch in %q, stroke elevation=%t", mode, stroke)
			}
		}
	}
}
