package badge_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCustomBadgeDotReadsOnHostSurface(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast}
			a := theme.NewAppearance(o)
			t.Run(fmt.Sprintf("%s/hc=%t", preset.Name, highContrast), func(t *testing.T) {
				tok := a.Tokens()
				for _, host := range []ui.Color{tok.Surface.Canvas, tok.Surface.Overlay, ui.RGB(255, 255, 255)} {
					for _, seed := range []ui.Color{ui.RGB(0, 0, 0), ui.RGB(255, 255, 255)} {
						const label = "Status"
						tt := ui.NewTester(func(c *ui.Context) {
							theme.Adopt(c, a)
							ui.Box(c).Fill().Background(host).Center().Children(func() {
								badge.Badge(c, badge.Options{Dot: true, Label: label, Color: seed, CutoutColor: host})
							})
						}, 64, 48)
						dot, ok := tt.AccessByRole(ui.RoleStatus, label)
						if !ok {
							t.Fatal("custom dot is missing")
						}
						r := dot.Bounds
						px := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
						if ratio := theme.ContrastRatio(ui.RGB(px.R, px.G, px.B), host); ratio < theme.ContrastNonText {
							t.Errorf("dot seeded with %v on %v has %.2f contrast", seed, host, ratio)
						}
					}
				}
			})
		}
	}
}
