package working_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestOrbAtLowFrameRate(t *testing.T) {
	for _, variant := range []working.ActivityVariant{working.ActivityOrb, working.ActivityParticles, working.ActivityParticleRing} {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			tt := newWindow(t, func() {
				motion.Adopt(motion.Policy{MaxFPS: 2})
				working.Activity(true, working.ActivityOptions{Variant: variant})
			}, 28, 28)
			initial := bytes.Clone(tt.Image().Pix)
			tt.Advance(time.Second - refresh)
			if bytes.Equal(initial, tt.Image().Pix) {
				t.Error("no visible movement at two frames per second")
			}
		})
	}
}

func TestUnchangedOrbMaterialStopsPainting(t *testing.T) {
	for _, variant := range []working.ActivityVariant{working.ActivityOrb, working.ActivityParticleRing} {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			active := ui.NewSignal(true)
			paints := 0
			tt := newWindow(t, func() {
				working.Activity(active, working.ActivityOptions{Variant: variant}).DrawOver(func(*ui.Painter, ui.Rect) { paints++ })
			}, 28, 28)
			tt.Advance(time.Second - refresh)
			active.Set(false)
			tt.Frame()
			stopped := paints
			held := bytes.Clone(tt.Image().Pix)
			tt.Advance(400*time.Millisecond - refresh)
			if paints != stopped || pending(tt) || !bytes.Equal(held, tt.Image().Pix) {
				t.Errorf("extra paints %d, pending %v, changed pixels %v", paints-stopped, pending(tt), !bytes.Equal(held, tt.Image().Pix))
			}
		})
	}
}

func BenchmarkOrbStop(b *testing.B) {
	for _, variant := range []working.ActivityVariant{working.ActivityOrb, working.ActivityParticleRing} {
		b.Run(fmt.Sprint(variant), func(b *testing.B) {
			active := ui.NewSignal(false)
			paints := 0
			tt := newWindow(b, func() {
				working.Activity(active, working.ActivityOptions{Variant: variant}).DrawOver(func(*ui.Painter, ui.Rect) { paints++ })
			}, 28, 28)
			extra := 0
			for b.Loop() {
				active.Set(true)
				tt.Frame()
				active.Set(false)
				tt.Frame()
				stopped := paints
				tt.Advance(400*time.Millisecond - refresh)
				extra += paints - stopped
			}
			b.ReportMetric(float64(extra)/float64(b.N), "extra-paints/op")
		})
	}
}

func TestParticleRingResumeOpacity(t *testing.T) {
	phase := ui.NewSignal(working.OrbPaused)
	tt := newWindow(t, func() {
		working.ParticleRing(true, working.ParticleRingOptions{Size: 144, Phase: phase.Get})
	}, 144, 144)
	held := bytes.Clone(tt.Image().Pix)
	phase.Set(working.OrbWorking)
	tt.Frame()
	if !bytes.Equal(held, tt.Image().Pix) {
		delta := 0
		for i, v := range tt.Image().Pix {
			delta = max(delta, int(v)-int(held[i]), int(held[i])-int(v))
		}
		t.Fatalf("first frame changed a channel by %d", delta)
	}
}
