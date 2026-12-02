package tabs_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPluckedCustomAccentHoverStrokeContrast(t *testing.T) {
	for _, opts := range contrastAppearances() {
		app := theme.NewAppearance(opts)
		tok := app.Tokens()
		t.Run(fmt.Sprintf("%s/%s", opts.Mode, opts.LightPreset), func(t *testing.T) {
			selected := "a"
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(16).Children(func() {
					tabs.Tabs(c, &selected, []tabs.TabItem{{ID: "a", Label: "Overview"}, {ID: "b", Label: "History"}},
						tabs.Options{Variant: tabs.TabsPlucked, Accent: ui.Hex("#B88CFF")})
				})
			}, 320, 120)
			tt.SetScale(3)
			tab, ok := tt.AccessByRole(ui.RoleTab, "History")
			if !ok {
				t.Fatal("missing inactive tab")
			}
			r := tab.Bounds
			tt.Move(r.X+r.W*.35, r.Y+r.H*.4)
			tt.Advance(360 * time.Millisecond)
			img := tt.Image()
			peak := 1.0
			for y := int(3 * (r.Y + r.H - 9)); y < int(3*(r.Y+r.H-2)); y++ {
				for x := int(3 * (r.X + 12)); x < int(3*(r.X+r.W-12)); x++ {
					p := img.RGBAAt(x, y)
					peak = max(peak, theme.ContrastRatio(ui.RGB(p.R, p.G, p.B), tok.Surface.Canvas))
				}
			}
			if peak < theme.ContrastNonText {
				t.Errorf("hover stroke contrast %.4f", peak)
			}
		})
	}
}

func contrastAppearances() []theme.AppearanceOptions {
	options := []theme.AppearanceOptions{{Mode: theme.AppearanceBlack}}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, preset := range theme.PresetsFor(mode) {
			options = append(options, theme.AppearanceOptions{Mode: mode, LightPreset: preset.ID, DarkPreset: preset.ID})
		}
	}
	return options
}
