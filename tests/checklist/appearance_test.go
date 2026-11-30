package checklist_test

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTodoPopoverSemanticSurface(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/highContrast=%t", mode, highContrast), func(t *testing.T) {
				appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
				tok := theme.TokensForAppearance(appearance)
				host := ui.RGB(93, 87, 80)
				state := checklist.TodoState{Open: true}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					ui.Column(c).Fill().Background(host).Padding(16).Justify(ui.End).Children(func() {
						checklist.TodoPopover(c, &state, checklist.TodoOptions{Appearance: appearance, ReduceMotion: true})
					})
				}, 440, 440)
				tt.SetLocale("en")
				panel, ok := tt.AccessByRole(ui.RolePopup, "Todos")
				if !ok {
					t.Fatal("missing Todo popover")
				}
				r := panel.Bounds
				x, y := int(r.X+r.W/2), int(r.Y)
				img := tt.Image()
				assertPixel := func(layer string, y int, ink ui.Color) {
					t.Helper()
					if got, want := img.RGBAAt(x, y), (color.RGBA{R: ink.R, G: ink.G, B: ink.B, A: ink.A}); got != want {
						t.Errorf("%s = %v, want %v", layer, got, want)
					}
				}
				assertPixel("popover interior", y+6, tok.Surface.Overlay)
				if highContrast {
					edge := tok.Border.Floating
					if mode == theme.AppearanceBlack {
						edge = tok.OLEDCornerSpec(true, theme.CornerBracketRest).MidBorder
					}
					assertPixel("high-contrast popover border", y, edge)
				}
				if mode == theme.AppearanceBlack {
					assertPixel("outside OLED popover", y-2, host)
				}
			})
		}
	}
}
