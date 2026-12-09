package surface_test

import (
	"image/color"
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

func TestBannerHideIconWrapAndFlush(t *testing.T) {
	const longMsg = "A deliberately long borderless hint message that wraps across multiple lines when Wrap is enabled"
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			actions := 0
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(12).Gap(10).Children(func() {
					c.Key("with-icon")
					surface.Banner(c, surface.BannerOptions{
						Tone:    surface.BannerDanger,
						Icon:    icons.Globe(),
						Message: "With icon",
					}).Label("Alert with icon")
					c.Key("hide-icon")
					surface.Banner(c, surface.BannerOptions{
						Tone:     surface.BannerDanger,
						Icon:     icons.Globe(),
						HideIcon: true,
						Message:  "No icon",
					}).Label("Alert without icon")
					c.Key("status-no-icon")
					surface.Banner(c, surface.BannerOptions{
						Tone:     surface.BannerInfo,
						HideIcon: true,
						Message:  "Status no icon",
					}).Label("Status without icon")
					ui.Column(c).Width(180).Gap(6).Children(func() {
						c.Key("borderless-single")
						surface.Banner(c, surface.BannerOptions{
							Tone:       surface.BannerNeutral,
							HideIcon:   true,
							Borderless: true,
							Message:    longMsg,
						}).Label("Borderless single")
						c.Key("borderless-wrap")
						surface.Banner(c, surface.BannerOptions{
							Tone:       surface.BannerNeutral,
							HideIcon:   true,
							Borderless: true,
							Wrap:       true,
							Message:    longMsg,
						}).Label("Borderless wrap")
					})
					c.Key("flush")
					surface.Banner(c, surface.BannerOptions{
						Tone:    surface.BannerInfo,
						Flush:   true,
						Message: "Flush strip",
						Actions: func() {
							c.Key("retry")
							button.Button(c, "Retry", button.Options{
								Style: button.Style{Variant: button.Quiet, Size: button.Compact, ReduceMotion: true},
							}).OnClick(func() { actions++ })
						},
					}).Label("Flush banner")
				})
			}, 420, 380)

			// HideIcon suppresses both default and custom icons without leaving a leading gap,
			// while preserving RoleAlert (Danger) and RoleStatus (Info).
			if _, ok := tt.AccessByRole(ui.RoleAlert, "Alert without icon"); !ok {
				t.Fatal("HideIcon danger banner lost RoleAlert")
			}
			if _, ok := tt.AccessByRole(ui.RoleStatus, "Status without icon"); !ok {
				t.Fatal("HideIcon info banner lost RoleStatus")
			}
			withText, ok1 := tt.Find("With icon")
			noIconText, ok2 := tt.Find("No icon")
			if !ok1 || !ok2 {
				t.Fatalf("missing HideIcon texts: with=%v without=%v", ok1, ok2)
			}
			if noIconText.X >= withText.X-8 {
				t.Fatalf("HideIcon left icon placeholder gap: withText.X=%.1f noIconText.X=%.1f", withText.X, noIconText.X)
			}

			// Borderless+Wrap allows multi-line wrapping unlike single-line borderless.
			singleBox, ok1 := tt.AccessByRole(ui.RoleStatus, "Borderless single")
			wrapBox, ok2 := tt.AccessByRole(ui.RoleStatus, "Borderless wrap")
			if !ok1 || !ok2 {
				t.Fatalf("missing borderless banners: single=%v wrap=%v", ok1, ok2)
			}
			if wrapBox.Bounds.H <= singleBox.Bounds.H*1.5 {
				t.Fatalf("Borderless+Wrap did not wrap: singleH=%.1f wrapH=%.1f", singleBox.Bounds.H, wrapBox.Bounds.H)
			}

			// Flush removes rounded outer corners/top border and keeps semantic fill,
			// bottom 1px Border.Subtle hairline, and interactive Actions.
			flushBox, ok := tt.AccessByRole(ui.RoleStatus, "Flush banner")
			if !ok {
				t.Fatal("missing flush banner")
			}
			img := tt.Image()
			wantBg := theme.Composite(tok.Status.Info.Surface, tok.Surface.Canvas)
			wantBgRGBA := color.RGBA{R: wantBg.R, G: wantBg.G, B: wantBg.B, A: 255}
			wantBottom := theme.Composite(tok.Border.Subtle, wantBg)
			wantBottomRGBA := color.RGBA{R: wantBottom.R, G: wantBottom.G, B: wantBottom.B, A: 255}
			within1 := func(a, b color.RGBA) bool {
				return a.A == b.A &&
					int(max(a.R, b.R))-int(min(a.R, b.R)) <= 1 &&
					int(max(a.G, b.G))-int(min(a.G, b.G)) <= 1 &&
					int(max(a.B, b.B))-int(min(a.B, b.B)) <= 1
			}
			topLeft := img.RGBAAt(int(flushBox.Bounds.X), int(flushBox.Bounds.Y))
			if !within1(topLeft, wantBgRGBA) {
				t.Fatalf("flush top-left corner = %v, want semantic bg %v (zero radius, no top/left border)", topLeft, wantBgRGBA)
			}
			bottomMid := img.RGBAAt(int(flushBox.Bounds.X+flushBox.Bounds.W/2), int(flushBox.Bounds.Y+flushBox.Bounds.H)-1)
			if !within1(bottomMid, wantBottomRGBA) {
				t.Fatalf("flush bottom edge = %v, want Border.Subtle %v", bottomMid, wantBottomRGBA)
			}
			if err := tt.Click("Retry"); err != nil {
				t.Fatalf("click flush banner action: %v", err)
			}
			if actions != 1 {
				t.Fatalf("flush banner action count = %d, want 1", actions)
			}
		})
	}
}
