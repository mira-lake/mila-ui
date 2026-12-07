package gauge_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/gauge"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGaugeThresholdTicksRenderAcrossAppearances(t *testing.T) {
	thresholds := []gauge.GaugeThreshold{
		{From: 0, Tone: gauge.GaugeSuccess, Label: "Healthy"},
		{From: 70, Tone: gauge.GaugeWarning, Label: "Warning"},
		{From: 90, Tone: gauge.GaugeDanger, Label: "Critical"},
	}
	for _, tc := range []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"oled", theme.AppearanceBlack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			tok := app.Tokens()
			const size = float32(144)
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(16).Children(func() {
					gauge.Gauge(c, gauge.Options{
						Label:        "Disk",
						Value:        72,
						Thresholds:   thresholds,
						Size:         size,
						ReduceMotion: true,
					})
				})
			}, 240, 260)
			tt.Frame()
			meter, ok := tt.AccessByRole(ui.RoleMeter, "Disk")
			if !ok {
				t.Fatal("missing Disk meter")
			}
			// Dial is centered horizontally in meter and starts at meter.Bounds.Y.
			cx := meter.Bounds.X + meter.Bounds.W/2
			cy := meter.Bounds.Y + size/2
			radius := (size - 8) / 2
			stroke := float32(6)
			innerProbeR := radius - stroke/2 - 1.5
			img := tt.Image()

			checkTick := func(frac float64, want ui.Color, label string) {
				angle := -math.Pi/2 + 2*math.Pi*frac
				cosA, sinA := float32(math.Cos(angle)), float32(math.Sin(angle))
				px := cx + cosA*radius
				py := cy + sinA*radius
				found := false
				for dy := -2; dy <= 2; dy++ {
					for dx := -2; dx <= 2; dx++ {
						c := img.RGBAAt(int(math.Round(float64(px)))+dx, int(math.Round(float64(py)))+dy)
						if absDiffU8(c.R, want.R) <= 45 && absDiffU8(c.G, want.G) <= 45 && absDiffU8(c.B, want.B) <= 45 {
							found = true
						}
					}
				}
				if !found {
					t.Errorf("%s (%s): missing threshold tick on ring at (%.1f, %.1f), want tone %v", tc.name, label, px, py, want)
				}
				// Verify the tick is truly radial rather than flattened into an axis-aligned
				// bar: the inward radial tip must match the tick tone on all three RGB
				// channels, while points shifted tangentially ±4px outside the tick must
				// stay canvas.
				inR := radius - stroke/2 - 1.5
				tipX := cx + cosA*inR
				tipY := cy + sinA*inR
				tipFound := false
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						c := img.RGBAAt(int(math.Round(float64(tipX)))+dx, int(math.Round(float64(tipY)))+dy)
						if absDiffU8(c.R, want.R) <= 75 && absDiffU8(c.G, want.G) <= 75 && absDiffU8(c.B, want.B) <= 75 {
							tipFound = true
						}
					}
				}
				if !tipFound {
					t.Errorf("%s (%s): missing inward radial tick tone near (%.1f, %.1f), want %v", tc.name, label, tipX, tipY, want)
				}
				tanX, tanY := -sinA, cosA
				for _, sign := range []float32{-4, 4} {
					ox := int(math.Round(float64(tipX + tanX*sign)))
					oy := int(math.Round(float64(tipY + tanY*sign)))
					oc := img.RGBAAt(ox, oy)
					if absDiffU8(oc.R, tok.Surface.Canvas.R) > 12 || absDiffU8(oc.G, tok.Surface.Canvas.G) > 12 || absDiffU8(oc.B, tok.Surface.Canvas.B) > 12 {
						t.Errorf("%s (%s): unexpected off-tick pixel %v at tangential offset (%d,%d), want canvas %v",
							tc.name, label, oc, ox, oy, tok.Surface.Canvas)
					}
				}
			}
			// 70% threshold is inside the active warning arc (value=72); 90% is on the unfilled track.
			checkTick(0.70, tok.Status.Warning.Mark, "70%-warning")
			checkTick(0.90, tok.Status.Danger.Mark, "90%-danger")

			// From=0 boundary must NOT protrude an inward tick at 12 o'clock.
			topX := int(math.Round(float64(cx)))
			topY := int(math.Round(float64(cy - innerProbeR)))
			topPx := img.RGBAAt(topX, topY)
			if topPx.R != tok.Surface.Canvas.R || topPx.G != tok.Surface.Canvas.G || topPx.B != tok.Surface.Canvas.B {
				t.Errorf("%s: boundary threshold From=0 drew unexpected inward tick pixel %v at (%d,%d)", tc.name, topPx, topX, topY)
			}
		})
	}
}

func absDiffU8(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}
