package quotapool_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestQuotaPoolLightSubmergedWaterVisibility(t *testing.T) {
	lightTheme := theme.Theme(false)
	tok := theme.TokensFor(lightTheme)
	basinSum := int(tok.Surface.Inset.R) + int(tok.Surface.Inset.G) + int(tok.Surface.Inset.B)

	for _, pct := range []float64{64, 85, 100} {
		t.Run(fmt.Sprintf("%.0f%%", pct), func(t *testing.T) {
			pool := quotapool.Pool{
				ID:      "p",
				Label:   "Demo",
				Icon:    icons.Flower(),
				Primary: pct,
			}
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(lightTheme)
				ui.Row().Style(s.Padding(12)).Children(func() {
					quotapool.Indicator(staticPool(pool), quotapool.IndicatorOptions{
						Variant: quotapool.VariantSubmergedLogo,
						Size:    72,
					})
				})
			}, testkit.WithSize(120, 120), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			tt.Frame()
			img := tt.Image()
			// Sample lower-side liquid fill inside the basin away from the centered icon.
			px := img.RGBAAt(12+16, 12+52)
			pxSum := int(px.R) + int(px.G) + int(px.B)
			if basinSum-pxSum < 18 {
				t.Fatalf("light submerged pool at %.0f%% lacks liquid contrast against basin: pixel=%v (sum=%d) basin=%v (sum=%d)",
					pct, px, pxSum, tok.Surface.Inset, basinSum)
			}
		})
	}
}

func TestQuotaPoolOuterRingProgressVsTrackContrast(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, m := range modes {
		t.Run(m.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode})
			tok := app.Tokens()
			pool := quotapool.Pool{
				ID:           "inactive",
				Label:        "Provider",
				Icon:         icons.Flower(),
				Primary:      60,
				HasSecondary: true,
				Secondary:    50,
				Active:       false,
			}
			const pad = 12
			const size = 64
			tt := testkit.New(t, func() {
				theme.AdoptAppearance(app)
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(pad)).Children(func() {
					quotapool.Indicator(staticPool(pool), quotapool.IndicatorOptions{
						Variant: quotapool.VariantSubmergedLogo,
						Size:    size,
					})
				})
			}, testkit.WithSize(100, 100), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			tt.MoveTo(ui.Point{X: 95, Y: 95})
			tt.Frame()
			img := tt.Image()

			// At Secondary=50% starting from 12 o'clock clockwise, 3 o'clock (right)
			// lies on the filled progress arc while 9 o'clock (left) lies on the empty track.
			cy := pad + size/2
			filled := img.RGBAAt(pad+size-2, cy)
			empty := img.RGBAAt(pad+2, cy)
			filledSum := int(filled.R) + int(filled.G) + int(filled.B)
			emptySum := int(empty.R) + int(empty.G) + int(empty.B)
			diff := filledSum - emptySum
			if diff < 0 {
				diff = -diff
			}
			if diff < 120 {
				t.Fatalf("resting inactive 7d outer ring lacks contrast between progress and track: filled=%+v (sum=%d) empty=%+v (sum=%d) diff=%d",
					filled, filledSum, empty, emptySum, diff)
			}
		})
	}
}
