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

func TestDarkGlassContrastOnBrightHost(t *testing.T) {
	for _, hc := range []bool{false, true} {
		app := theme.NewAppearance(theme.AppearanceOptions{
			Mode: theme.AppearanceDark, PanelMaterial: theme.PanelTranslucent,
			HighContrast: hc, Accent: ui.Hex("#ffffff"),
		})
		tok := app.Tokens()
		tone := tok.ToneFromSeed(ui.Hex("#242f3d"))
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			ui.Box(c).Fill().Background(ui.Hex("#ffffff")).Center().Children(func() {
				panel := ui.Row(c).Size(120, 48)
				theme.TokensOf(c).ApplyFloatingMaterial(panel)
				panel.Children(func() {
					ui.Box(c).Size(40, 48)
					ui.Box(c).Size(40, 48).Background(tok.Selection.SurfacePressed)
					ui.Box(c).Size(40, 48).Background(tone.SurfacePressed)
				})
			})
		}, 160, 80)
		img := tt.Image()
		for _, sample := range []struct {
			x   int
			ink ui.Color
		}{{40, tok.Text.Muted}, {80, tok.Selection.Text}, {120, tone.Text}} {
			px := img.RGBAAt(sample.x, 40)
			checkInk(t, "painted dark panel", sample.ink, ui.RGB(px.R, px.G, px.B), theme.ContrastNormalText)
		}
	}
}
