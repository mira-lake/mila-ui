package descriptions_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDescriptionsNonFiniteWidthOptionsFallback(t *testing.T) {
	items := []descriptions.DescriptionItem{
		{ID: "model", Label: prop.Str("Model"), Value: prop.Str("Sol")},
		{ID: "region", Label: prop.Str("Region"), Value: prop.Str("US West")},
	}
	badVals := []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), -40}
	for _, bordered := range []bool{false, true} {
		for _, bad := range badVals {
			var root ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					root = descriptions.Descriptions(items, descriptions.Options{
						Bordered:       bordered,
						LabelWidth:     bad,
						MinColumnWidth: bad,
					})
				})
			}, testkit.WithSize(420, 300), testkit.WithMode(theme.AppearanceLight))

			h.Frame()
			_ = h.Image()
			rootBounds := root.Bounds()
			if math.IsNaN(float64(rootBounds.W)) || math.IsInf(float64(rootBounds.W), 0) || rootBounds.W <= 0 ||
				math.IsNaN(float64(rootBounds.H)) || math.IsInf(float64(rootBounds.H), 0) || rootBounds.H <= 0 {
				t.Fatalf("bordered=%t bad=%v invalid root bounds %+v", bordered, bad, rootBounds)
			}
			for _, label := range []string{"Model", "Sol", "Region", "US West"} {
				r, ok := h.Find(label)
				if !ok || math.IsNaN(float64(r.W)) || math.IsInf(float64(r.W), 0) || r.W <= 0 {
					t.Fatalf("bordered=%t bad=%v lost text %q: ok=%v rect=%+v", bordered, bad, label, ok, r)
				}
			}
		}
	}
}

func TestDescriptionsBorderedOLEDFrame(t *testing.T) {
	items := []descriptions.DescriptionItem{
		{ID: "model", Label: prop.Str("Model"), Value: prop.Str("Sol")},
		{ID: "region", Label: prop.Str("Region"), Value: prop.Str("US West")},
		{ID: "status", Label: prop.Str("Status"), Value: prop.Str("Ready")},
		{ID: "owner", Label: prop.Str("Owner"), Value: prop.Str("Core")},
	}
	for _, hc := range []bool{false, true} {
		for _, minCol := range []float32{0, 200} {
			t.Run(fmt.Sprintf("hc=%t/minCol=%.0f", hc, minCol), func(t *testing.T) {
				tok := theme.Resolve(theme.AppearanceBlack, hc)
				edge := tok.OLEDFrameBorder(theme.OLEDFrameRest)
				host := theme.Resolve(theme.AppearanceDark, false).Surface.Base

				var root ui.Element
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(24)).Children(func() {
						root = descriptions.Descriptions(items, descriptions.Options{
							Label:          prop.Str("Details"),
							Bordered:       true,
							MinColumnWidth: minCol,
						})
					})
				}, testkit.WithSize(520, 320), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: hc}))

				h.Frame()
				img := h.Image()
				rootBounds := root.Bounds()

				midX := int(rootBounds.X + rootBounds.W/2)
				topY := int(rootBounds.Y)
				gotMid := img.RGBAAt(midX, topY)
				wantEdge := color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: edge.A}
				if gotMid != wantEdge {
					t.Fatalf("top mid-edge pixel at (%d,%d) = %v, want %v", midX, topY, gotMid, wantEdge)
				}

				// Near-corner edge shares the same uniform OLED hairline without bright brackets.
				cornerX := int(rootBounds.X) + 10
				gotCorner := img.RGBAAt(cornerX, topY)
				if gotCorner != wantEdge {
					t.Fatalf("top-left OLED edge pixel at (%d,%d) = %v, want %v", cornerX, topY, gotCorner, wantEdge)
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
