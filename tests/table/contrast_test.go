package table_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestValueBarAccentUsesPrimaryTone(t *testing.T) {
	presets := slices.Concat(
		theme.PresetsFor(theme.AppearanceLight),
		theme.PresetsFor(theme.AppearanceDark),
		[]theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}},
	)
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			for _, accent := range []s.Color{s.Color{}, s.Hex("#d928bc")} {
				o := theme.AppearanceOptions{
					Mode:         preset.Mode,
					LightPreset:  preset.ID,
					DarkPreset:   preset.ID,
					HighContrast: highContrast,
					Accent:       accent,
				}
				t.Run(fmt.Sprintf("%s/hc=%t/accent=%v", preset.Name, highContrast, accent), func(t *testing.T) {
					tok := theme.ResolveOptions(o, false)
					tones := map[table.ValueBarTone]theme.Tone{
						table.ValueBarAccent:  tok.ToneFromSeed(tok.Action.Primary),
						table.ValueBarBrand:   tok.Accent.Brand,
						table.ValueBarSuccess: tok.Status.Success,
						table.ValueBarWarning: tok.Status.Warning,
						table.ValueBarDanger:  tok.Status.Danger,
					}
					for role, tone := range tones {
						want := tone.SurfaceHover
						if tok.Mode == theme.AppearanceBlack {
							want = tone.SurfacePressed
						}
						h := testkit.New(t, func() {
							ui.Box().Style(s.Size(s.Fill), s.Background(tok.Surface.Base)).Children(func() {
								table.ValueBarCell(1, table.ValueBarOptions{
									Scale: func() float64 { return 1 }, Text: prop.Str("1"), Tone: role,
								}).Style(s.Width(120), s.Height(30))
							})
						}, testkit.WithSize(120, 30), testkit.WithAppearanceOptions(o), testkit.WithReduceMotion(true))
						wantComp := theme.Composite(want, tok.Surface.Base)
						got := h.Image().RGBAAt(50, 15)
						if pixelRGBDiff(got, color.RGBA{R: wantComp.R, G: wantComp.G, B: wantComp.B, A: 255}) > 3 {
							t.Errorf("tone %v fill = %v, want %v", role, got, wantComp)
						}
					}
				})
			}
		}
	}
}
