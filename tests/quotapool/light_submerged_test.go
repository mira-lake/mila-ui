package quotapool_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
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
				Icon:    brands.Claude(),
				Primary: pct,
			}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(lightTheme)
				ui.Row(c).Padding(12).Children(func() {
					quotapool.Indicator(c.Key("pool"), pool, quotapool.IndicatorOptions{
						Variant:      quotapool.VariantSubmergedLogo,
						Size:         72,
						ReduceMotion: true,
					})
				})
			}, 120, 120)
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
