package shortcut_test

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestKeycapUsesSemanticSurfaceAndEdge(t *testing.T) {
	pixel := func(c ui.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%v", mode, hc), func(t *testing.T) {
				a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				tok := theme.TokensForAppearance(a)
				pressed := false
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(a.Theme)
					ui.Row(c).Padding(12).Children(func() {
						shortcut.Kbd(c, "Space", shortcut.KbdOptions{SpokenLabel: "Space key", Pressed: pressed})
					})
				}, 180, 80)
				for _, down := range []bool{false, true} {
					pressed = down
					tt.Frame()
					key, ok := tt.AccessByRole(ui.RoleGroup, "Space key")
					if !ok {
						t.Fatal("missing keycap")
					}
					r := key.Bounds
					bg, edge := tok.Surface.Inset, tok.Border.Control
					if down {
						bg, edge = theme.Composite(tok.Selection.SurfacePressed, tok.Surface.Canvas), tok.Selection.Border
					}
					img := tt.Image()
					if got := img.RGBAAt(int(r.X+r.W/2), int(r.Y)); got != pixel(edge) {
						t.Errorf("pressed=%v edge = %v, want %v", down, got, pixel(edge))
					}
					got := img.RGBAAt(int(r.X)+3, int(r.Y+r.H/2))
					if !pixelWithinRounding(got, pixel(bg)) {
						t.Errorf("pressed=%v surface = %v, want %v", down, got, pixel(bg))
					}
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
