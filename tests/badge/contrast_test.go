package badge_test

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCustomBadgeDotReadsOnHostSurface(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast}
			tok := theme.ResolveOptions(o, false)
			t.Run(fmt.Sprintf("%s/hc=%t", preset.Name, highContrast), func(t *testing.T) {
				for _, host := range []s.Color{tok.Surface.Canvas, tok.Surface.Overlay, s.RGB(255, 255, 255)} {
					for _, seed := range []s.Color{s.RGB(0, 0, 0), s.RGB(255, 255, 255)} {
						const label = "Status"
						h := testkit.New(t, func() {
							ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
								badge.Badge(badge.Options{
									Dot:         true,
									Label:       prop.Str(label),
									Color:       func() s.Color { return seed },
									CutoutColor: func() s.Color { return host },
								})
							})
						}, testkit.WithSize(64, 48), testkit.WithAppearanceOptions(o))
						dot := h.MustAccessByRole(ui.RoleStatus, label)
						r := dot.Bounds
						px := h.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
						if ratio := theme.ContrastRatio(s.RGB(px.R, px.G, px.B), host); ratio < theme.ContrastNonText {
							t.Errorf("dot seeded with %v on %v has %.2f contrast", seed, host, ratio)
						}
					}
				}
			})
		}
	}
}
