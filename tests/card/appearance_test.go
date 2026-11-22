package card_test

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestExpandableCardSemanticSurfaces(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/highContrast=%t", mode, highContrast), func(t *testing.T) {
				appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
				tok := theme.TokensForAppearance(appearance)
				host := tok.Surface.Canvas
				if mode == theme.AppearanceBlack {
					// A nonblack host exposes a shadow that would disappear on the OLED canvas.
					host = theme.TokensForOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Surface.Base
				}
				open, flatOpen := false, false
				var frame, strip, body ui.Rect
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					ui.Column(c).Fill().Background(host).Padding(16).Gap(16).Children(func() {
						frame = card.ExpandableCard(c.Key("framed"), &open, card.ExpandableCardOptions{
							Title: "Resources", OverviewStyle: card.OverviewStrip,
							Overview: func() { strip = ui.Box(c).FillWidth().Height(20).Bounds() },
						}, func() { body = ui.Box(c).FillWidth().Height(24).Bounds() }).Bounds()
						card.ExpandableCard(c.Key("flat"), &flatOpen, card.ExpandableCardOptions{Title: "Flat", Flat: true}, func() {
							ui.Text(c, "Flat details")
						})
					})
				}, 320, 270, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.Frame()
				disclosure, ok := tt.AccessByRole(ui.RoleDisclosure, "Resources")
				if !ok {
					t.Fatal("missing framed disclosure")
				}
				flat, ok := tt.AccessByRole(ui.RoleDisclosure, "Flat")
				if !ok {
					t.Fatal("missing flat disclosure")
				}
				midX := int(frame.X + frame.W/2)
				headerY := int(disclosure.Bounds.Y + disclosure.Bounds.H/2)
				assertPixel := func(layer string, x, y int, ink ui.Color) {
					t.Helper()
					if got, want := tt.Image().RGBAAt(x, y), cardPixel(ink); got != want {
						t.Errorf("%s pixel at (%d,%d) = %v, want %v", layer, x, y, got, want)
					}
				}
				wantFrame := tok.Surface.Base
				if mode == theme.AppearanceLight {
					wantFrame = tok.Surface.Raised
				}
				assertPixel("frame face", midX, headerY, wantFrame)
				assertPixel("overview well", midX, int(strip.Y+strip.H/2), tok.Surface.Inset)
				assertPixel("flat section", midX, int(flat.Bounds.Y+flat.Bounds.H/2), host)
				if mode == theme.AppearanceBlack {
					assertPixel("outside frame", midX, int(frame.Y+frame.H+1), host)
					if got := tt.Image().RGBAAt(midX, headerY); got != (color.RGBA{A: 255}) {
						t.Errorf("OLED frame must be opaque black, got %v", got)
					}
				}
				if highContrast {
					assertPixel("high-contrast frame edge", midX, int(frame.Y), tok.Border.Base)
				}

				tt.Move(float32(midX), float32(headerY))
				tt.Advance(time.Second)
				assertPixel("hovered disclosure", midX, headerY, tok.Surface.Hover)
				assertPixel("independent overview", midX, int(strip.Y+strip.H/2), tok.Surface.Inset)
				tt.Move(1, 1)
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Resources") {
					t.Fatal("Tab did not focus the disclosure")
				}
				img, top := tt.Image(), int(disclosure.Bounds.Y)
				var ringPixels int
				for y := top; y < top+8; y++ {
					if img.RGBAAt(midX, y) == cardPixel(tok.Focus.Ring) {
						ringPixels++
					}
				}
				if ringPixels != int(tok.Focus.Width) {
					t.Errorf("native focus ring painted %d pixels, want %v", ringPixels, tok.Focus.Width)
				}
				tt.Key(0, ui.KeySpace)
				tt.Frame()
				if !open || body.H == 0 {
					t.Fatal("keyboard disclosure did not reveal the details")
				}
				assertPixel("detail face", midX, int(body.Y+body.H/2), tok.Surface.Subtle)

				// In Moon Light and Moon Dark, the three regions must maintain a clear
				// Header > Details > OverviewStrip luminance ladder so the persistent
				// summary trough reads unmistakably on both themes.
				if mode != theme.AppearanceBlack {
					headerLum := theme.RelativeLuminance(wantFrame)
					detailLum := theme.RelativeLuminance(tok.Surface.Subtle)
					stripLum := theme.RelativeLuminance(tok.Surface.Inset)
					if !(headerLum > detailLum && detailLum > stripLum) {
						t.Errorf("three-tier ladder violated (Header > Details > Strip): header=%.4f detail=%.4f strip=%.4f", headerLum, detailLum, stripLum)
					}
				}
			})
		}
	}
}

func cardPixel(c ui.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }

func TestExpandableCardLightSurfaceScopedToNonNilStrip(t *testing.T) {
	for _, hc := range []bool{false, true} {
		t.Run(fmt.Sprintf("highContrast=%t", hc), func(t *testing.T) {
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: hc})
			tok := theme.TokensForAppearance(appearance)
			openEmpty, openInline, openStrip := false, false, false
			var rEmpty, rInline, rStrip ui.Rect
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(appearance.Theme)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(12).Gap(12).Children(func() {
					rEmpty = card.ExpandableCard(c.Key("empty-strip"), &openEmpty, card.ExpandableCardOptions{
						Title: "EmptyStrip", OverviewStyle: card.OverviewStrip,
					}, func() { ui.Text(c, "Details") }).Bounds()
					rInline = card.ExpandableCard(c.Key("inline"), &openInline, card.ExpandableCardOptions{
						Title: "Inline", OverviewStyle: card.OverviewInline,
						Overview: func() { ui.Box(c).FillWidth().Height(14) },
					}, func() { ui.Text(c, "Details") }).Bounds()
					rStrip = card.ExpandableCard(c.Key("strip"), &openStrip, card.ExpandableCardOptions{
						Title: "WithStrip", OverviewStyle: card.OverviewStrip,
						Overview: func() { ui.Box(c).FillWidth().Height(14) },
					}, func() { ui.Text(c, "Details") }).Bounds()
				})
			}, 320, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			check := func(name string, r ui.Rect, want ui.Color) {
				t.Helper()
				got := tt.Image().RGBAAt(int(r.X+r.W-12), int(r.Y+12))
				if got != cardPixel(want) {
					t.Errorf("%s header pixel = %v, want %v", name, got, cardPixel(want))
				}
			}
			check("Overview==nil with OverviewStrip", rEmpty, tok.Surface.Base)
			check("Overview!=nil with OverviewInline", rInline, tok.Surface.Base)
			check("Overview!=nil with OverviewStrip", rStrip, tok.Surface.Raised)
		})
	}
}
