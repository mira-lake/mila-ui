package gallery

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestParticleRingCallersSeparateReadyDriftFromQuietExecution(t *testing.T) {
	for _, sample := range []struct {
		code, label string
		index       int
		drift       bool
	}{{"ActivityIndicator-02", "Resting", 12, true}, {"Working-10", "Waiting", 11, false}} {
		t.Run(sample.code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + sample.code)
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 1000)
			mustClick(t, tt, workCopy("zh-Hans", sample.label))
			tt.Advance(400 * time.Millisecond)
			d := &s.WorkingBars.Forms[sample.index]
			if d.Mode != 2 || !strings.Contains(d.source(sample.index, "zh-Hans"), "working.OrbResting") {
				t.Fatal("ring caller and displayed usage lost the selected resting material")
			}
			before, count, tick := append([]byte(nil), tt.Image().Pix...), builds, d.Tick
			tt.Advance(time.Second)
			if changed := !bytes.Equal(before, tt.Image().Pix); changed != sample.drift {
				t.Fatalf("Ready drift=%v, got changed=%v", sample.drift, changed)
			}
			if builds != count || d.Tick != tick {
				t.Fatal("decorative ring changed host builds or observation readings")
			}
			d.Reduced = true
			tt.Frame()
			before, count = append(before[:0], tt.Image().Pix...), builds
			tt.Advance(time.Second)
			if !bytes.Equal(before, tt.Image().Pix) || builds != count || tt.FramePending() {
				t.Fatal("reduced-motion ring caller did not settle")
			}
		})
	}
}
