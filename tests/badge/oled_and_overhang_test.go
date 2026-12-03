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
			foundWhiteInk := false
			for y := int(badgeRect.Y); y < int(badgeRect.Y+badgeRect.H); y++ {
				for x := int(badgeRect.X); x < int(badgeRect.X+badgeRect.W); x++ {
					px := img.RGBAAt(x, y)
					if px.R > 210 && px.G > 210 && px.B > 210 {
						foundWhiteInk = true
						break
					}
				}
				if foundWhiteInk {
					break
				}
			}
			if !foundWhiteInk {
				t.Fatalf("mode=%s default BadgeAccent missing bright white ink (%v) in %+v", mode, wantInk, badgeRect)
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
