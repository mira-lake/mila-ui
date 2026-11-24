package descriptions_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDescriptionsNonFiniteWidthOptionsFallback(t *testing.T) {
	items := []descriptions.DescriptionItem{
		{ID: "model", Label: "Model", Value: "Sol"},
		{ID: "region", Label: "Region", Value: "US West"},
	}
	badVals := []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), -40}
	for _, bordered := range []bool{false, true} {
		for _, bad := range badVals {
			var rootBounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Padding(16).Children(func() {
					rootBounds = descriptions.Descriptions(c, descriptions.Options{
						Items:          items,
						Bordered:       bordered,
						LabelWidth:     bad,
						MinColumnWidth: bad,
					}).Bounds()
				})
			}, 420, 300)
			tt.Frame()
			_ = tt.Image()
			if math.IsNaN(float64(rootBounds.W)) || math.IsInf(float64(rootBounds.W), 0) || rootBounds.W <= 0 ||
				math.IsNaN(float64(rootBounds.H)) || math.IsInf(float64(rootBounds.H), 0) || rootBounds.H <= 0 {
				t.Fatalf("bordered=%t bad=%v invalid root bounds %+v", bordered, bad, rootBounds)
			}
			for _, label := range []string{"Model", "Sol", "Region", "US West"} {
				r, ok := tt.Find(label)
				if !ok || math.IsNaN(float64(r.W)) || math.IsInf(float64(r.W), 0) || r.W <= 0 {
					t.Fatalf("bordered=%t bad=%v lost text %q: ok=%v rect=%+v", bordered, bad, label, ok, r)
				}
			}
		}
	}
}

func TestDescriptionsBorderedOLEDBracketsAndMidEdge(t *testing.T) {
	items := []descriptions.DescriptionItem{
		{ID: "model", Label: "Model", Value: "Sol"},
		{ID: "region", Label: "Region", Value: "US West"},
		{ID: "status", Label: "Status", Value: "Ready"},
		{ID: "owner", Label: "Owner", Value: "Core"},
	}
	for _, hc := range []bool{false, true} {
		for _, minCol := range []float32{0, 200} {
			t.Run(fmt.Sprintf("hc=%t/minCol=%.0f", hc, minCol), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: hc})
				tok := theme.TokensForAppearance(app)
				spec := tok.OLEDCornerSpec(false, theme.CornerBracketRest)
				host := theme.TokensForOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Surface.Base

				var rootBounds ui.Rect
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(app.Theme)
					ui.Column(c).Fill().Background(host).Padding(24).Children(func() {
						rootBounds = descriptions.Descriptions(c, descriptions.Options{
							Label:          "Details",
							Items:          items,
							Bordered:       true,
							MinColumnWidth: minCol,
						}).Bounds()
					})
				}, 520, 320)
				tt.Frame()
				img := tt.Image()

				midX := int(rootBounds.X + rootBounds.W/2)
				topY := int(rootBounds.Y)
				gotMid := img.RGBAAt(midX, topY)
				wantMid := color.RGBA{R: spec.MidBorder.R, G: spec.MidBorder.G, B: spec.MidBorder.B, A: spec.MidBorder.A}
				if gotMid != wantMid {
					t.Fatalf("top mid-edge pixel at (%d,%d) = %v, want %v", midX, topY, gotMid, wantMid)
				}

				// Top corner bracket arm spans RadiusCard..Arm (8..14 DIP from left edge).
				armX := int(rootBounds.X) + 10
				gotArm := img.RGBAAt(armX, topY)
				wantArm := color.RGBA{R: spec.Bracket.R, G: spec.Bracket.G, B: spec.Bracket.B, A: spec.Bracket.A}
				if gotArm != wantArm {
					t.Fatalf("top-left OLED corner bracket pixel at (%d,%d) = %v, want %v", armX, topY, gotArm, wantArm)
				}

				// Outside pixel below border must stay pure host color (no shadow bleed).
				belowY := int(rootBounds.Y+rootBounds.H) + 2
				gotOutside := img.RGBAAt(midX, belowY)
				wantOutside := color.RGBA{R: host.R, G: host.G, B: host.B, A: host.A}
				if gotOutside != wantOutside {
					t.Fatalf("OLED Bordered Descriptions leaked shadow outside frame at (%d,%d): got %v, want %v", midX, belowY, gotOutside, wantOutside)
				}
			})
		}
	}
}
