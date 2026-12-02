package input_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFloatingUnderlinedFocusUsesActionInkAndFocusEdge(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			for _, accent := range []ui.Color{ui.Transparent, ui.Hex("#d928bc")} {
				o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast, Accent: accent}
				a := theme.NewAppearance(o)
				t.Run(fmt.Sprintf("%s/hc=%t/accent=%v", preset.Name, highContrast, accent), func(t *testing.T) {
					tok := a.Tokens()
					if ratio := theme.ContrastRatio(tok.Action.InlineText, tok.Surface.Canvas); ratio < theme.ContrastNormalText {
						t.Errorf("focused label contrast %.2f", ratio)
					}
					const label = "Endpoint"
					value := ""
					tt := ui.NewTester(func(c *ui.Context) {
						theme.Adopt(c, a)
						ui.Column(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
							input.FloatInput(c, &value, input.FloatOptions{
								Label: label, Icon: icons.Folder(), Style: input.FloatInside,
								Appearance: input.InputUnderlined, ReduceMotion: true,
							})
						})
					}, 290, 110)
					tt.Key(0, ui.KeyTab)
					field, ok := tt.AccessByRole(ui.RoleTextField, label)
					if !ok || !field.Focused {
						t.Fatal("native input did not take focus")
					}
					r := field.Bounds
					img := tt.Image()
					if !areaHasTint(img, ui.Rect{X: r.X, Y: r.Y + 2, W: 100, H: 19}, tok.Action.InlineText, tok.Surface.Canvas) {
						t.Error("floating label is missing the action ink")
					}
					if !areaHasTint(img, ui.Rect{X: r.X - 30, Y: r.Y + 10, W: 27, H: 25}, tok.Action.InlineText, tok.Surface.Canvas) {
						t.Error("leading icon is missing the action ink")
					}
					if !inputContainsColor(img, ui.Rect{X: r.X + 40, Y: r.Y + r.H, W: 50, H: 1}, tok.Focus.Ring) {
						t.Error("underline is missing the focus edge")
					}
				})
			}
		}
	}
}
