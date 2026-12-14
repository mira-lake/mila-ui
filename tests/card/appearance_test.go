package card_test

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestExpandableCardSemanticSurfaces(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/highContrast=%t", mode, highContrast), func(t *testing.T) {
				opts := theme.AppearanceOptions{Mode: mode, HighContrast: highContrast}
				appearance := theme.NewAppearance(opts)
				tok := appearance.Tokens()
				host := tok.Surface.Canvas
				if mode == theme.AppearanceBlack {
					// A nonblack host exposes a shadow that would disappear on the OLED canvas.
					host = theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens().Surface.Base
				}
				open := ui.NewSignal(false)
				flatOpen := ui.NewSignal(false)
				var frameEl, stripEl, bodyEl ui.Element
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16), s.Gap(16)).Children(func() {
						frameEl = card.ExpandableCard(open, card.ExpandableCardOptions{
							Title: prop.Str("Resources"), OverviewStyle: card.OverviewStrip,
							Overview: func() { stripEl = ui.Box().Style(s.Width(s.Fill), s.Height(20)) },
						}, func() { bodyEl = ui.Box().Style(s.Width(s.Fill), s.Height(24)) })
						card.ExpandableCard(flatOpen, card.ExpandableCardOptions{Title: prop.Str("Flat"), Flat: true}, func() {
							ui.Text("Flat details")
						})
					})
				}, testkit.WithSize(320, 270), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
				tt := h.Tester
				tt.Frame()
				frame := frameEl.Bounds()
				strip := stripEl.Bounds()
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
				assertPixel := func(layer string, x, y int, ink s.Color) {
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

				tt.MoveTo(ui.Point{X: float32(midX), Y: float32(headerY)})
				tt.Advance(time.Second)
				assertPixel("hovered disclosure", midX, headerY, tok.Surface.Hover)
				assertPixel("independent overview", midX, int(strip.Y+strip.H/2), tok.Surface.Inset)
				tt.MoveTo(ui.Point{X: 1, Y: 1})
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
				body := bodyEl.Bounds()
				if !open.Peek() || body.H == 0 {
					t.Fatal("keyboard disclosure did not reveal the details")
				}
				assertPixel("detail face", midX, int(body.Y+body.H/2), tok.Surface.Subtle)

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

func cardPixel(c s.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }

func TestExpandableCardLightSurfaceScopedToNonNilStrip(t *testing.T) {
	for _, hc := range []bool{false, true} {
		t.Run(fmt.Sprintf("highContrast=%t", hc), func(t *testing.T) {
			opts := theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: hc}
			appearance := theme.NewAppearance(opts)
			tok := appearance.Tokens()
			openEmpty := ui.NewSignal(false)
			openInline := ui.NewSignal(false)
			openStrip := ui.NewSignal(false)
			var elEmpty, elInline, elStrip ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(12), s.Gap(12)).Children(func() {
					elEmpty = card.ExpandableCard(openEmpty, card.ExpandableCardOptions{
						Title: prop.Str("EmptyStrip"), OverviewStyle: card.OverviewStrip,
					}, func() { ui.Text("Details") })
					elInline = card.ExpandableCard(openInline, card.ExpandableCardOptions{
						Title: prop.Str("Inline"), OverviewStyle: card.OverviewInline,
						Overview: func() { ui.Box().Style(s.Width(s.Fill), s.Height(14)) },
					}, func() { ui.Text("Details") })
					elStrip = card.ExpandableCard(openStrip, card.ExpandableCardOptions{
						Title: prop.Str("WithStrip"), OverviewStyle: card.OverviewStrip,
						Overview: func() { ui.Box().Style(s.Width(s.Fill), s.Height(14)) },
					}, func() { ui.Text("Details") })
				})
			}, testkit.WithSize(320, 320), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
			h.Frame()
			check := func(name string, r ui.Rect, want s.Color) {
				t.Helper()
				got := h.Image().RGBAAt(int(r.X+r.W-12), int(r.Y+12))
				if got != cardPixel(want) {
					t.Errorf("%s header pixel = %v, want %v", name, got, cardPixel(want))
				}
			}
			check("Overview==nil with OverviewStrip", elEmpty.Bounds(), tok.Surface.Base)
			check("Overview!=nil with OverviewInline", elInline.Bounds(), tok.Surface.Base)
			check("Overview!=nil with OverviewStrip", elStrip.Bounds(), tok.Surface.Raised)
		})
	}
}
