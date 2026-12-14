package meter_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCapacityRailFamilyCornersAndReference(t *testing.T) {
	for _, scale := range []float32{1, 1.25, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			ref := 50.0
			refFn := func() *float64 { return &ref }
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(400), s.Padding(8), s.Gap(20)).Children(func() {
					meter.UsageMeter(100.0, 50.0, meter.UsageMeterOptions{Label: prop.Str("Usage")})
					meter.CapacityBar(100.0, 100.0, meter.CapacityBarOptions{Label: prop.Str("Bare"), Reference: refFn})
					meter.ReadingRow(100.0, 100.0, meter.ReadingRowOptions{Label: prop.Str("Row"), ValueText: prop.Str("100"), Bar: meter.CapacityBarOptions{Reference: refFn}})
					meter.CapacityReading(100.0, 100.0, meter.CapacityReadingOptions{Label: prop.Str("Reading"), ValueText: prop.Str("100"), Bar: meter.CapacityBarOptions{Reference: refFn}})
				})
			}, testkit.WithSize(420, 500), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			tt.SetScale(scale)
			tt.MoveTo(ui.Point{X: 415, Y: 495})
			tt.Advance(time.Second)
			img := tt.Image()
			matches := func(x, y float32, color s.Color) bool {
				r, g, b, _ := img.At(int(math.Round(float64(x*scale))), int(math.Round(float64(y*scale)))).RGBA()
				return uint8(r>>8) == color.R && uint8(g>>8) == color.G && uint8(b>>8) == color.B
			}
			light := theme.Theme(false)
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
				if matches(b.X, y, light.Accent) || !matches(b.X+5, y+1, light.Accent) || !matches(b.X, y+8, light.Accent) {
					t.Fatalf("%q has a different outer corner or rail height", tc.label)
				}
				x := float32(math.Round(float64((b.X+b.W/2)*scale))) / scale
				if !matches(x, y-2, light.Text) || !matches(x, y+18, light.Text) {
					t.Fatalf("%q clips its projecting reference", tc.label)
				}
				if !matches(x-2, y+8, light.Accent) || !matches(x+2, y+8, light.Accent) || matches(x-1, y+8, light.Accent) {
					t.Fatalf("%q lost reference clearance or changed measured fill", tc.label)
				}
			}
		})
	}
}

func TestReadingRowDefaultFitsOverageAndCompactRemainsAvailable(t *testing.T) {
	const reading = "112 / 100 GB"
	for _, size := range []meter.CapacityBarSize{meter.CapacityBarDefault, meter.CapacityBarCompact} {
		var naturalWidth float32
		h := testkit.New(t, func() {
			c := ui.Current()
			typ := theme.TokensOf().Peek().Typography
			fontSize := typ.Body
			if size == meter.CapacityBarCompact {
				fontSize = typ.Caption
			}
			font := ui.Untrack(c.Theme).Font
			width := func(weight s.Weight) float32 {
				return c.ShapeText(reading, s.Of(
					s.Font(font), s.FontSize(fontSize), s.FontWeight(weight), s.FontFeatures("tnum"),
				), 0).Width
			}
			// Keep the regular-width minimum even when the rendered medium face is narrower.
			naturalWidth = max(width(s.Regular), width(s.Medium))
			meter.ReadingRow(112.0, 100.0, meter.ReadingRowOptions{
				Label:     prop.Str("Media"),
				ValueText: prop.Str(reading),
				Bar:       meter.CapacityBarOptions{Size: size},
			})
		}, testkit.WithSize(460, 100), testkit.WithMode(theme.AppearanceLight))
		value, ok := h.Find(reading)
		if !ok || value.W < naturalWidth {
			t.Fatalf("size %d truncates an ordinary overage reading: slot %g, text %g", size, value.W, naturalWidth)
		}
	}
}
