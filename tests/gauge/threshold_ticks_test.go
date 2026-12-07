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
				px := cx + float32(math.Cos(angle))*radius
				py := cy + float32(math.Sin(angle))*radius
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
