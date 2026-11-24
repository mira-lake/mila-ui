package quotapool_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDetailCardOLEDCornerBracketsAndFloatingSurface(t *testing.T) {
	pool := samplePools()[0]
	for _, hc := range []bool{false, true} {
		t.Run(fmt.Sprintf("oled/hc=%t", hc), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: hc})
			tok := theme.TokensForAppearance(app)
			spec := tok.OLEDCornerSpec(true, theme.CornerBracketRest)
			host := theme.TokensForOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Surface.Base

			var bounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Column(c).Fill().Background(host).Padding(24).Children(func() {
					bounds = quotapool.DetailCard(c, pool, quotapool.DetailCardOptions{
						Width:        316,
						ReduceMotion: true,
					}).Bounds()
				})
			}, 420, 420)
			tt.Frame()
			img := tt.Image()

			midX := int(bounds.X + bounds.W/2)
			topY := int(bounds.Y)
			gotMid := img.RGBAAt(midX, topY)
			wantMid := color.RGBA{R: spec.MidBorder.R, G: spec.MidBorder.G, B: spec.MidBorder.B, A: spec.MidBorder.A}
			if gotMid != wantMid {
				t.Fatalf("OLED DetailCard top mid-edge at (%d,%d) = %v, want %v", midX, topY, gotMid, wantMid)
			}

			// Floating panel bracket arm is 18 DIP; RadiusPanel is 10 DIP -> sample at left+13.
			armX := int(bounds.X) + 13
			gotArm := img.RGBAAt(armX, topY)
			wantArm := color.RGBA{R: spec.Bracket.R, G: spec.Bracket.G, B: spec.Bracket.B, A: spec.Bracket.A}
			if gotArm != wantArm {
				t.Fatalf("OLED DetailCard corner bracket at (%d,%d) = %v, want %v", armX, topY, gotArm, wantArm)
			}

			// Interior padding pixel near bottom-right should be pure OLED black.
			faceX, faceY := int(bounds.X+bounds.W)-8, int(bounds.Y+bounds.H)-8
			if gotFace := img.RGBAAt(faceX, faceY); gotFace != (color.RGBA{A: 255}) {
				t.Fatalf("OLED DetailCard face at (%d,%d) = %v, want opaque #000000", faceX, faceY, gotFace)
			}

			// No drop shadow outside card bounds in OLED Pure Black.
			outsideY := int(bounds.Y+bounds.H) + 3
			wantHost := color.RGBA{R: host.R, G: host.G, B: host.B, A: host.A}
			if gotOutside := img.RGBAAt(midX, outsideY); gotOutside != wantHost {
				t.Fatalf("OLED DetailCard painted shadow outside bounds at (%d,%d): got %v, want %v", midX, outsideY, gotOutside, wantHost)
			}
		})
	}
}

func TestQuotaPoolDisabledSettlesIndicatorAndDetailCard(t *testing.T) {
	for _, viaAncestor := range []bool{false, true} {
		mode := "pool-disabled"
		if viaAncestor {
			mode = "ancestor-disabled"
		}

		t.Run("DetailCard/"+mode, func(t *testing.T) {
			pool := samplePools()[0]
			pool.Refreshing = true
			disabled := false
			refreshes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				p := pool
				if !viaAncestor {
					p.Disabled = disabled
				}
				ui.Column(c).Fill().Padding(16).Disabled(viaAncestor && disabled).Children(func() {
					quotapool.DetailCard(c, p, quotapool.DetailCardOptions{
						OnRefresh: func() { refreshes++ },
					})
				})
			}, 400, 420)
			tt.SetLocale("en")
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("expected refreshing DetailCard to animate while enabled")
			}

			disabled = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("DetailCard (%s) kept scheduling frames while disabled", mode)
			}
			if !tt.HasText("Ultra · Refreshing…") {
				t.Fatalf("disabled refreshing DetailCard lost refreshing status text: %v", tt.Texts())
			}
			snap := bytes.Clone(tt.Image().Pix)
			tt.Advance(250 * time.Millisecond)
			if tt.FramePending() || !bytes.Equal(snap, tt.Image().Pix) {
				t.Fatalf("DetailCard (%s) continued painting while disabled", mode)
			}
			_ = tt.Click("Refresh quota")
			if refreshes != 0 {
				t.Fatalf("disabled DetailCard refresh button fired OnRefresh (%d)", refreshes)
			}
		})

		t.Run("Indicator/"+mode, func(t *testing.T) {
			pool := quotapool.Pool{
				ID:           "agy",
				Label:        "Antigravity",
				Icon:         brands.Gemini(),
				Primary:      74,
				HasSecondary: true,
				Secondary:    62,
			}
			disabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				p := pool
				if !viaAncestor {
					p.Disabled = disabled
				}
				ui.Column(c).Fill().Padding(16).Disabled(viaAncestor && disabled).Children(func() {
					quotapool.Indicator(c, p, quotapool.IndicatorOptions{
						Variant:     quotapool.VariantCornerBadge,
						Size:        44,
						Interactive: true,
					})
				})
			}, 140, 140)
			tt.Advance(time.Second)

			// Trigger level + ripple animation.
			pool.Primary = 28
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("expected Indicator to animate after telemetry change")
			}

			disabled = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("Indicator (%s) kept scheduling frames while disabled", mode)
			}
			snap := bytes.Clone(tt.Image().Pix)
			tt.Advance(250 * time.Millisecond)
			if tt.FramePending() || !bytes.Equal(snap, tt.Image().Pix) {
				t.Fatalf("Indicator (%s) continued painting while disabled", mode)
			}

			// Further telemetry updates while disabled also snap without scheduling frames.
			pool.Primary = 52
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("Indicator (%s) started animating on update while disabled", mode)
			}
		})
	}
}
