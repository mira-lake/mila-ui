package meter_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCapacityRailFamilyCornersAndReference(t *testing.T) {
	for _, scale := range []float32{1, 1.25, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			ref := 50.0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Width(400).Padding(8).Gap(20).Children(func() {
					meter.UsageMeter(c, meter.UsageMeterOptions{Label: "Usage", Used: 100, Limit: 50})
					meter.CapacityBar(c, meter.CapacityBarOptions{Label: "Bare", Value: 100, Capacity: 100, Reference: &ref})
					meter.ReadingRow(c, meter.ReadingRowOptions{Label: "Row", ValueText: "100", Bar: meter.CapacityBarOptions{Value: 100, Capacity: 100, Reference: &ref}})
					meter.CapacityReading(c, meter.CapacityReadingOptions{Label: "Reading", ValueText: "100", Bar: meter.CapacityBarOptions{Value: 100, Capacity: 100, Reference: &ref}})
				})
			}, 420, 500)
			tt.SetScale(scale)
			tt.Move(415, 495)
			tt.Advance(time.Second)
			img := tt.Image()
			matches := func(x, y float32, color ui.Color) bool {
				r, g, b, _ := img.At(int(math.Round(float64(x*scale))), int(math.Round(float64(y*scale)))).RGBA()
				return uint8(r>>8) == color.R && uint8(g>>8) == color.G && uint8(b>>8) == color.B
			}
			for _, tc := range []struct {
				label string
				top   float32
			}{
				{"Usage · 200.0% · 超出额度 50.0 · 竖线为额度上限", 0},
				{"Bare · 100.0%", 6},
				{"Row · 100.0% · 100", 6},
				{"Reading · 100.0% · 100", 6},
			} {
				info, ok := tt.AccessByRole(ui.RoleMeter, tc.label)
				if !ok {
					t.Fatalf("missing public consumer %q", tc.label)
				}
				b := info.Bounds
				y := b.Y + tc.top
				if matches(b.X, y, theme.Theme(false).Accent) || !matches(b.X+5, y+1, theme.Theme(false).Accent) || !matches(b.X, y+8, theme.Theme(false).Accent) {
					t.Fatalf("%q has a different outer corner or rail height", tc.label)
				}
				x := float32(math.Round(float64((b.X+b.W/2)*scale))) / scale
				if !matches(x, y-2, theme.Theme(false).Text) || !matches(x, y+18, theme.Theme(false).Text) {
					t.Fatalf("%q clips its projecting reference", tc.label)
				}
				if !matches(x-2, y+8, theme.Theme(false).Accent) || !matches(x+2, y+8, theme.Theme(false).Accent) || matches(x-1, y+8, theme.Theme(false).Accent) {
					t.Fatalf("%q lost reference clearance or changed measured fill", tc.label)
				}
			}
		})
	}
}

func TestReadingRowDefaultFitsOverageAndCompactRemainsAvailable(t *testing.T) {
	for _, size := range []meter.CapacityBarSize{meter.CapacityBarDefault, meter.CapacityBarCompact} {
		fontSize := float32(14)
		if size == meter.CapacityBarCompact {
			fontSize = 12
		}
		var naturalWidth float32
		tt := ui.NewTester(func(c *ui.Context) {
			naturalWidth, _ = c.MeasureText(0, ui.Span{Text: "112 / 100 GB", Size: fontSize, Features: "tnum"})
			meter.ReadingRow(c, meter.ReadingRowOptions{Label: "Media", ValueText: "112 / 100 GB", Bar: meter.CapacityBarOptions{Value: 112, Capacity: 100, Size: size}})
		}, 460, 100)
		value, ok := tt.Find("112 / 100 GB")
		if !ok || value.W < naturalWidth {
			t.Fatalf("size %d truncates an ordinary overage reading: slot %g, text %g", size, value.W, naturalWidth)
		}
	}
}
