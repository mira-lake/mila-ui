package checkbox_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/theme"
	"image/color"
	"time"
)

func TestIconCheckboxTooltipInversePerimeter(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast}
			a := theme.NewAppearance(o)
			t.Run(fmt.Sprintf("%s/hc=%t", preset.Name, highContrast), func(t *testing.T) {
				tok := a.Tokens()
				const label = "Favorite"
				var checked bool
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, a)
					ui.Box(c).Fill().Background(tok.Surface.Canvas).Center().Children(func() {
						checkbox.IconCheckbox(c, &checked, checkbox.IconCheckboxOptions{Label: label})
					})
				}, 200, 144)
				r := checkboxAccess(t, tt, label).Bounds
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
				tt.Advance(time.Second)
				tip, ok := tt.AccessByRole(ui.RoleTooltip, label)
				if !ok {
					t.Fatal("hover did not show the tooltip")
				}
				edge, bounds := tok.Surface.Inverse, tip.Bounds
				px := tt.Image().RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y))
				want := color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: edge.A}
				if px != want || theme.ContrastRatio(edge, tok.Surface.Canvas) < theme.ContrastNonText {
					t.Errorf("tooltip edge pixel %v, want contrasting inverse face %v", px, want)
				}
			})
		}
	}
}
