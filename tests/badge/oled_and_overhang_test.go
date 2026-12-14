package badge_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBadgeAccentDarkAndOLEDUseSaturatedInfoFillAndWhiteInk(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			var el ui.Element
			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					el = badge.Text("12", badge.Options{
						Label: prop.Str("Unread"),
						Tone:  func() badge.Tone { return badge.BadgeAccent },
					})
				})
			}, testkit.WithSize(160, 80), testkit.WithMode(mode))
			h.Frame()
			tok := h.Tokens().Peek()
			badgeRect := el.Bounds()
			img := h.Image()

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
			customAccent := s.RGB(0xf5, 0x9e, 0x0b)
			customTheme := *customApp.Theme
			customTheme.Accent = customAccent
			customApp.Theme = &customTheme
			customTok := customApp.Tokens()
			wantCustomTone := customTok.ToneFromSeed(customAccent)
			wantCustomFill := color.RGBA{R: wantCustomTone.Fill.R, G: wantCustomTone.Fill.G, B: wantCustomTone.Fill.B, A: 255}
			if wantCustomFill == wantFill {
				t.Fatalf("test setup error: custom tone fill %v collided with default info fill %v", wantCustomFill, wantFill)
			}

			var customEl ui.Element
			hCustom := testkit.New(t, func() {
				theme.AdoptAppearance(customApp)
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					customEl = badge.Text("12", badge.Options{
						Label: prop.Str("CustomAccent"),
						Tone:  func() badge.Tone { return badge.BadgeAccent },
					})
				})
			}, testkit.WithSize(160, 80), testkit.WithoutTheme())
			hCustom.Frame()
			customRect := customEl.Bounds()
			gotCustomFill := hCustom.Image().RGBAAt(int(customRect.X+3), int(customRect.Y+customRect.H/2))
			if gotCustomFill != wantCustomFill {
				t.Fatalf("mode=%s custom window accent BadgeAccent fill = %v, want ToneFromSeed fill %v", mode, gotCustomFill, wantCustomFill)
			}
		})
	}
}

func TestBadgeBoxSmallRectangularReducesOverhang(t *testing.T) {
	var targetEl ui.Element
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(32), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			badge.BadgeBox(3, badge.Options{
				Label:   prop.Str("Inbox"),
				Size:    badge.BadgeSmall,
				Overlap: badge.BadgeRectangular,
			}, func() {
				targetEl = ui.Icon(icons.Inbox()).Style(s.Width(16), s.Height(16))
			})
		})
	}, testkit.WithSize(160, 120), testkit.WithMode(theme.AppearanceLight))
	h.Frame()

	targetRect := targetEl.Bounds()
	badgeText := h.MustFind("3")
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
	h := testkit.New(t, func() {
		tokens := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
		).Children(func() {
			badge.Badge(badge.Options{
				Presence:    func() badge.BadgePresence { return badge.PresenceOffline },
				Dot:         true,
				Label:       prop.Str("Offline"),
				CutoutColor: func() s.Color { return tokens.Get().Surface.Canvas },
			})
		})
	}, testkit.WithSize(80, 80), testkit.WithMode(theme.AppearanceBlack))
	tok := h.Tokens().Peek()
	node := h.MustAccessByRole(ui.RoleStatus, "Offline")
	px := h.Image().RGBAAt(int(node.Bounds.X+node.Bounds.W/2), int(node.Bounds.Y+node.Bounds.H/2))
	ratio := theme.ContrastRatio(s.RGB(px.R, px.G, px.B), tok.Surface.Canvas)
	if ratio < 8.0 {
		t.Fatalf("OLED offline dot %v contrast on #000000 = %.2f, want >= 8.0", px, ratio)
	}
}
