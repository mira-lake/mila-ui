package badge_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBadgeAccentDarkAndOLEDUseSaturatedInfoFillAndWhiteInk(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			var badgeRect ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Box(c).Fill().Padding(20).Center().Children(func() {
					badgeRect = badge.Badge(c, badge.Options{
						Text:  "12",
						Label: "Unread",
						Tone:  badge.BadgeAccent,
					}).Bounds()
				})
			}, 160, 80)
			tt.Frame()
			img := tt.Image()

			wantFill := color.RGBA{R: tok.Status.Info.Fill.R, G: tok.Status.Info.Fill.G, B: tok.Status.Info.Fill.B, A: 255}
			wantInk := color.RGBA{R: tok.Status.Info.OnFill.R, G: tok.Status.Info.OnFill.G, B: tok.Status.Info.OnFill.B, A: 255}

			if got := img.RGBAAt(int(badgeRect.X+3), int(badgeRect.Y+badgeRect.H/2)); got != wantFill {
				t.Fatalf("mode=%s default BadgeAccent fill = %v, want saturated info %v", mode, got, wantFill)
			}
			foundExactInk := false
			for y := int(badgeRect.Y); y < int(badgeRect.Y+badgeRect.H); y++ {
				for x := int(badgeRect.X); x < int(badgeRect.X+badgeRect.W); x++ {
					if img.RGBAAt(x, y) == wantInk {
						foundExactInk = true
						break
					}
				}
				if foundExactInk {
					break
				}
			}
			if !foundExactInk {
				t.Fatalf("mode=%s default BadgeAccent missing exact solid ink pixel %v in %+v", mode, wantInk, badgeRect)
			}

			// Negative case: a custom non-default window accent must still resolve via
			// tok.ToneFromSeed instead of being overridden by tok.Status.Info.
			customApp := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			customAccent := ui.RGB(0xf5, 0x9e, 0x0b)
			customTheme := *customApp.Theme
			customTheme.Accent = customAccent
			customApp.Theme = &customTheme
			customTok := customApp.Tokens()
			wantCustomTone := customTok.ToneFromSeed(customAccent)
			wantCustomFill := color.RGBA{R: wantCustomTone.Fill.R, G: wantCustomTone.Fill.G, B: wantCustomTone.Fill.B, A: 255}
			if wantCustomFill == wantFill {
				t.Fatalf("test setup error: custom tone fill %v collided with default info fill %v", wantCustomFill, wantFill)
			}

			var customRect ui.Rect
			ttCustom := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, customApp)
				ui.Box(c).Fill().Padding(20).Center().Children(func() {
					customRect = badge.Badge(c, badge.Options{
						Text:  "12",
						Label: "CustomAccent",
						Tone:  badge.BadgeAccent,
					}).Bounds()
				})
			}, 160, 80)
			ttCustom.Frame()
			gotCustomFill := ttCustom.Image().RGBAAt(int(customRect.X+3), int(customRect.Y+customRect.H/2))
			if gotCustomFill != wantCustomFill {
				t.Fatalf("mode=%s custom window accent BadgeAccent fill = %v, want ToneFromSeed fill %v", mode, gotCustomFill, wantCustomFill)
			}
		})
	}
}

func TestBadgeBoxSmallRectangularReducesOverhang(t *testing.T) {
	var targetRect ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Box(c).Fill().Padding(32).Center().Children(func() {
			badge.BadgeBox(c, badge.Options{
				Count:   3,
				Label:   "Inbox",
				Size:    badge.BadgeSmall,
				Overlap: badge.BadgeRectangular,
			}, func() {
				targetRect = ui.Icon(c, icons.Inbox()).Size(16, 16).Bounds()
			})
		})
	}, 160, 120)
	tt.Frame()

	badgeText, ok := tt.Find("3")
	if !ok {
		t.Fatal("missing Inbox badge text")
	}
	// BadgeSmall pill is 15 DIP tall; check its overhang relative to the 16x16 target.
	pillTop := badgeText.Y + badgeText.H/2 - 7.5
	pillRight := badgeText.X + badgeText.W/2 + 7.5
	topOverhang := targetRect.Y - pillTop
	rightOverhang := pillRight - (targetRect.X + targetRect.W)
	if topOverhang >= 15*0.45 {
		t.Fatalf("small rectangular badge top overhang %.1f too large (target=%+v text=%+v)", topOverhang, targetRect, badgeText)
	}
	if rightOverhang >= 15*0.45 {
		t.Fatalf("small rectangular badge right overhang %.1f too large (target=%+v text=%+v)", rightOverhang, targetRect, badgeText)
	}
}

func TestOLEDOfflinePresenceDotRemainsVisibleOnBlack(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Box(c).Fill().Center().Background(tok.Surface.Canvas).Children(func() {
			badge.Badge(c, badge.Options{
				Presence:    badge.PresenceOffline,
				Dot:         true,
				Label:       "Offline",
				CutoutColor: tok.Surface.Canvas,
			})
		})
	}, 80, 80)
	node, ok := tt.AccessByRole(ui.RoleStatus, "Offline")
	if !ok {
		t.Fatal("missing offline dot")
	}
	px := tt.Image().RGBAAt(int(node.Bounds.X+node.Bounds.W/2), int(node.Bounds.Y+node.Bounds.H/2))
	ratio := theme.ContrastRatio(ui.RGB(px.R, px.G, px.B), tok.Surface.Canvas)
	if ratio < 8.0 {
		t.Fatalf("OLED offline dot %v contrast on #000000 = %.2f, want >= 8.0", px, ratio)
	}
}
