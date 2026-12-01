package theme_test

import (
	"bytes"
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestScopedFloatingRecipes(t *testing.T) {
	for _, apply := range []func(theme.Tokens, ui.Element) ui.Element{theme.Tokens.ApplyFloating, theme.Tokens.ApplyFloatingMaterial} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			render := func(material theme.PanelMaterial, reduce bool) *image.RGBA {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, PanelMaterial: material})
				tt := ui.NewTesterWith(func(c *ui.Context) {
					theme.Adopt(c, app)
					ui.Box(c).Fill().Background(ui.RGB(20, 70, 150)).Center().Children(func() { apply(theme.TokensOf(c), ui.Box(c).Size(80, 60)) })
				}, 140, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceTransparency: reduce}})
				return tt.Image()
			}
			solid := render(theme.PanelSolid, false)
			if got := render(theme.PanelTranslucent, true); !bytes.Equal(got.Pix, solid.Pix) {
				t.Errorf("%s reduced transparency differs from solid", mode)
			}
			glass := render(theme.PanelTranslucent, false)
			if bytes.Equal(glass.Pix, solid.Pix) != (mode == theme.AppearanceBlack) {
				t.Errorf("%s floating material mismatch", mode)
			}
		}
	}
}
