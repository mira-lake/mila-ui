package table_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
	"image/color"
)

func TestValueBarAccentUsesPrimaryTone(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			for _, accent := range []ui.Color{ui.Transparent, ui.Hex("#d928bc")} {
				o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast, Accent: accent}
				a := theme.NewAppearance(o)
				t.Run(fmt.Sprintf("%s/hc=%t/accent=%v", preset.Name, highContrast, accent), func(t *testing.T) {
					tok := a.Tokens()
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
						tt := ui.NewTester(func(c *ui.Context) {
							theme.Adopt(c, a)
							ui.Box(c).Fill().Background(tok.Surface.Base).Children(func() {
								table.ValueBarCell(c, table.ValueBarOptions{Value: 1, Scale: 1, Text: "1", Tone: role, ReduceMotion: true}).Size(120, 30)
							})
						}, 120, 30)
						want = theme.Composite(want, tok.Surface.Base)
						got := tt.Image().RGBAAt(50, 15)
						if pixelRGBDiff(got, color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) > 3 {
							t.Errorf("tone %v fill = %v, want %v", role, got, want)
						}
					}
				})
			}
		}
	}
}
