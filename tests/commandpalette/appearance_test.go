package commandpalette_test

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPaletteSemanticMaterialAndKeyboardSelection(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%v", mode, hc), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc, OverlayOpacity: .5})
				tok := theme.TokensForAppearance(app)
				s := commandpalette.State{Open: true}
				items := []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(app.Theme)
					ui.Box(c).Fill().Background(ui.RGB(210, 120, 40))
					commandpalette.Palette(c, &s, items, commandpalette.Options{Title: "Commands", Appearance: app})
				}, 700, 380)
				tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
				for _, label := range []string{"Alpha", "Beta"} {
					row, ok := tt.AccessByRole(ui.RoleOption, label)
					if !ok || !row.Selected {
						t.Fatalf("missing selected option %s", label)
					}
					img := tt.Image()
					r := row.Bounds
					fill := theme.Composite(tok.Selection.Surface, tok.Surface.Overlay)
					want := color.RGBA{R: fill.R, G: fill.G, B: fill.B, A: 255}
					got := img.RGBAAt(int(r.X+r.W-10), int(r.Y+r.H/2))
					if !pixelWithinRounding(got, want) {
						t.Errorf("%s selected fill = %v, want %v", label, got, want)
					}
					tt.Key(0, ui.KeyDown)
				}
			})
		}
	}
}

// The software renderer rounds source-over blending to 8-bit channels.
func pixelWithinRounding(got, want color.RGBA) bool {
	return got.A == want.A &&
		int(max(got.R, want.R))-int(min(got.R, want.R)) <= 1 &&
		int(max(got.G, want.G))-int(min(got.G, want.G)) <= 1 &&
		int(max(got.B, want.B))-int(min(got.B, want.B)) <= 1
}
