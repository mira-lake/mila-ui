package meter_test

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func colorDistance(px [3]uint8, want ui.Color) int {
	d := 0
	for i, v := range [3]uint8{want.R, want.G, want.B} {
		diff := int(px[i]) - int(v)
		d += diff * diff
	}
	return d
}

func nearestTo(img *image.RGBA, r ui.Rect, want ui.Color) int {
	best := 1 << 30
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := img.RGBAAt(x, y)
			best = min(best, colorDistance([3]uint8{p.R, p.G, p.B}, want))
		}
	}
	return best
}

// The compacting sweep must not reuse the ring's occupancy hue: a small ring
// would otherwise hide its own activity.
func TestCompactingRingSweepContrastsWithOccupancyTone(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			s := meter.NewContextCapacityState(meter.ContextSnapshot{
				Used:   meter.ContextAmount{Known: true, Amount: 150000},
				Window: meter.ContextAmount{Known: true, Amount: 200000},
			})
			var bounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(20).Children(func() {
					bounds = meter.ContextCapacityWith(c, s, meter.ContextCapacityOptions{
						Compact:      true,
						ReduceMotion: true,
						Compaction:   meter.ContextCompaction{Phase: meter.ContextCompactionRunning},
					}).Bounds()
				})
			}, 120, 80)
			tt.Frame()
			if bounds.W <= 0 {
				t.Fatal("missing capacity trigger")
			}
			sweep := nearestTo(tt.Image(), bounds, tok.Accent.Blue.Text)
			if sweep > 40*40 {
				t.Fatalf("compacting ring shows no sweep ink near %v (nearest distance² %d)", tok.Accent.Blue.Text, sweep)
			}
			if d := colorDistance([3]uint8{tok.Accent.Blue.Text.R, tok.Accent.Blue.Text.G, tok.Accent.Blue.Text.B}, tok.Status.Warning.Mark); d < 90*90 {
				t.Fatalf("sweep ink %v too close to occupancy tone %v", tok.Accent.Blue.Text, tok.Status.Warning.Mark)
			}
		})
	}
}
