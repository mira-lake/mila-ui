package contextmeter_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func colorDistance(px [3]uint8, want s.Color) int {
	d := 0
	for i, v := range [3]uint8{want.R, want.G, want.B} {
		diff := int(px[i]) - int(v)
		d += diff * diff
	}
	return d
}

func nearestTo(img *image.RGBA, r ui.Rect, want s.Color) int {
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
			st := contextmeter.NewContextCapacityState(contextmeter.ContextSnapshot{
				Used:       contextmeter.ContextAmount{Known: true, Amount: 150000},
				Window:     contextmeter.ContextAmount{Known: true, Amount: 200000},
				Compaction: contextmeter.ContextCompaction{Phase: contextmeter.ContextCompactionRunning},
			})
			var el ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(20)).Children(func() {
					el = contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{
						Compact: true,
					})
				})
			}, testkit.WithSize(120, 80), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.Frame()
			bounds := el.Bounds()
			if bounds.W <= 0 {
				t.Fatal("missing capacity trigger")
			}
			sweep := nearestTo(h.Image(), bounds, tok.Accent.Blue.Text)
			if sweep > 40*40 {
				t.Fatalf("compacting ring shows no sweep ink near %v (nearest distance² %d)", tok.Accent.Blue.Text, sweep)
			}
			if d := colorDistance([3]uint8{tok.Accent.Blue.Text.R, tok.Accent.Blue.Text.G, tok.Accent.Blue.Text.B}, tok.Status.Warning.Mark); d < 90*90 {
				t.Fatalf("sweep ink %v too close to occupancy tone %v", tok.Accent.Blue.Text, tok.Status.Warning.Mark)
			}
		})
	}
}
