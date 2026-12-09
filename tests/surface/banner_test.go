package surface_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBannerTonesBorderlessAndActions(t *testing.T) {
	clicked := 0
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Column(c).Fill().Padding(16).Gap(10).Children(func() {
					c.Key("warn")
					surface.Banner(c, surface.BannerOptions{
						Tone:    surface.BannerWarning,
						Message: "Branch differs across nodes",
						Actions: func() {
							c.Key("switch")
							button.Button(c, "Switch node", button.Options{
								Style: button.Style{Variant: button.Quiet, Size: button.Compact, ReduceMotion: true},
							}).OnClick(func() { clicked++ })
						},
					})
					c.Key("danger")
					surface.Banner(c, surface.BannerOptions{
						Tone:    surface.BannerDanger,
						Title:   "Validation error",
						Message: "Path cannot be empty",
					}).Label("Validation error")
					c.Key("quiet")
					surface.Banner(c, surface.BannerOptions{
						Tone:       surface.BannerNeutral,
						Icon:       icons.Globe(),
						Message:    "First launch auto-clones repository",
						Borderless: true,
					})
				})
			}, 640, 320)

			if !tt.HasText("Branch differs across nodes") || !tt.HasText("Path cannot be empty") || !tt.HasText("First launch auto-clones repository") {
				t.Fatalf("missing banner texts: %v", tt.Texts())
			}
			if _, ok := tt.AccessByRole(ui.RoleAlert, "Validation error"); !ok {
				t.Fatal("danger banner must expose RoleAlert in accessibility tree")
			}
			before := clicked
			if err := tt.Click("Switch node"); err != nil {
				t.Fatalf("click banner action: %v", err)
			}
			if clicked != before+1 {
				t.Fatalf("banner action did not fire: clicked=%d", clicked)
			}
		})
	}
}
