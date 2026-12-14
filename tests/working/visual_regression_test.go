package working_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestParticleRingDimensionalBandThicknessAcrossAppearances(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	const size = 144
	cx, cy := float64(size)/2, float64(size)/2
	for _, mode := range modes {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tt := newWindow(t, func() {
				ui.Current().SetTheme(app.Theme)
				working.ParticleRing(true, working.ParticleRingOptions{
					Size:  size,
					Phase: phaseOf(working.OrbWorking),
				})
			}, size, size, testkit.WithReduceMotion(true))
			tt.Frame()
			img := tt.Image()
			bg := img.RGBAAt(0, 0)
			minR, maxR := float64(size), 0.0
			for y := range size {
				for x := range size {
					if img.RGBAAt(x, y) != bg {
						r := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
						minR = min(minR, r)
						maxR = max(maxR, r)
					}
				}
			}
			bandWidth := maxR - minR
			if bandWidth < 7.0 {
				t.Fatalf("mode=%s: particle ring radial band too thin (%.2f DIP; minR=%.2f maxR=%.2f)", mode, bandWidth, minR, maxR)
			}
			if minR < 34.0 {
				t.Fatalf("mode=%s: particle ring encroached into open center (minR=%.2f)", mode, minR)
			}
		})
	}
}
