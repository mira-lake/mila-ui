package recorder_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	r "github.com/mira-lake/mila-ui/ui/recorder"
)

func TestRemovedRecorder(t *testing.T) {
	for name, mode := range map[string]r.Expansion{"Centered": r.Centered, "SlideRight": r.SlideRight, "InPlace": r.InPlace} {
		t.Run(name, func(t *testing.T) {
			phase := ui.NewSignal(r.Recording)
			tick := ui.NewSignal(0)
			levels := ui.NewSignalFunc([]float32{.1}, nil)
			var el ui.Element
			var ctx *ui.Context
			var reads [4]int
			h := testkit.New(t, func() {
				ctx = ui.Current()
				el = r.Recorder(r.Options{
					Expansion:   mode,
					Phase:       func() r.Phase { reads[0]++; return phase.Get() },
					Elapsed:     func() time.Duration { reads[1]++; return time.Duration(tick.Get()) * time.Second },
					Samples:     func() []float32 { reads[2]++; return levels.Get() },
					SlideBounds: func() ui.Rect { reads[3]++; return ui.Rect{W: 500 - float32(tick.Get()), H: 120} },
					OnConfirm:   func() { phase.Set(r.Processing) },
				})
			}, testkit.WithSize(520, 120))
			h.Advance(time.Second)
			if !el.Valid() || reads[2] == 0 {
				t.Fatal("not mounted")
			}
			ctx.Post(el.Remove)
			h.Advance(time.Second)
			if el.Valid() {
				t.Fatal("still mounted")
			}
			reads = [4]int{}
			tick.Set(1)
			levels.Set([]float32{.5})
			h.Frame()
			if reads != [4]int{} {
				t.Errorf("host reads after removal (phase, elapsed, samples, bounds) = %v", reads)
			}
		})
	}
}

func TestRecorderCancelReleasesSamples(t *testing.T) {
	phase := ui.NewSignal(r.Recording)
	levels := ui.NewSignalFunc([]float32{.1}, nil)
	var el ui.Element
	h := testkit.New(t, func() {
		el = r.Recorder(r.Options{
			Expansion: r.InPlace, Phase: phase.Get,
			Samples: func() []float32 {
				if levels == nil {
					t.Error("read released samples")
					return nil
				}
				return levels.Get()
			},
			OnConfirm: func() { phase.Set(r.Processing) },
			OnCancel:  func() { el.Remove(); phase.Set(r.Idle); levels = nil },
		})
	}, testkit.WithSize(520, 120))
	h.Advance(time.Second)
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEscape)
	h.Advance(time.Second)
	if el.Valid() || levels != nil {
		t.Fatal("Escape did not release the recorder")
	}
}
