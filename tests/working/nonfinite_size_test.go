package working_test

import (
	"bytes"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestParticleOrbAndRingNonFiniteSizeFallback(t *testing.T) {
	badSizes := []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), 0, -32}

	for _, ring := range []bool{false, true} {
		name := "orb"
		if ring {
			name = "ring"
		}
		render := func(size float32) (ui.Rect, []byte) {
			var element ui.Element
			tt := newWindow(t, func() {
				opts := working.ParticleOrbOptions{Size: size, Phase: phaseOf(working.OrbResting)}
				if ring {
					element = working.ParticleRing(false, opts)
				} else {
					element = working.ParticleOrb(false, opts)
				}
			}, 200, 200, testkit.WithReduceMotion(true))
			tt.Frame()
			return element.Bounds(), bytes.Clone(tt.Image().Pix)
		}
		wantBounds, wantPix := render(144)
		if wantBounds.W != 144 || wantBounds.H != 144 {
			t.Fatalf("unexpected default %s bounds %+v", name, wantBounds)
		}
		for _, bad := range badSizes {
			gotBounds, gotPix := render(bad)
			if gotBounds != wantBounds {
				t.Fatalf("%s Size=%v bounds=%+v, want %+v", name, bad, gotBounds, wantBounds)
			}
			if !bytes.Equal(wantPix, gotPix) {
				t.Fatalf("%s Size=%v pixels differed from default 144 DIP render", name, bad)
			}
		}
	}
}
