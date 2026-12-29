package recorder_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	r "github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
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

func TestRemovedRecorderLabelsAndMotion(t *testing.T) {
	for name, mode := range map[string]r.Expansion{"center": r.Centered, "slide": r.SlideRight, "inPlace": r.InPlace} {
		t.Run(name, func(t *testing.T) {
			phase := ui.NewSignal(r.Idle)
			session := ui.NewSignal("Session")
			signal := session
			label := func() string {
				if session == nil {
					t.Error("read released label")
					return ""
				}
				return session.Get()
			}
			var el ui.Element
			var ctx *ui.Context
			h := testkit.New(t, func() {
				ctx = ui.Current()
				el = r.Recorder(r.Options{
					Expansion: mode, Phase: phase.Get, StartLabel: label, CancelLabel: label, ConfirmLabel: label, BusyLabel: label,
					OnStart: func() {}, OnConfirm: func() {}, OnCancel: func() {},
				})
			}, testkit.WithSize(520, 120))
			phase.Set(r.Processing)
			h.Advance(110 * time.Millisecond)
			ctx.Post(func() { el.Remove(); phase.Set(r.Idle); session = nil })
			h.Frame()
			// Let the processing text's last scheduled repaint expire.
			h.Advance(50 * time.Millisecond)
			if frameActive(h) {
				t.Errorf("work after removal: anim=%v frame=%v timers=%d", h.Animating(), h.FrameRequested(), h.Timers())
			}
			signal.Set("Changed")
			h.SetMode(theme.AppearanceDark)
			h.SetWindowActive(false)
			h.Frame()
			h.SetWindowActive(true)
			h.SetLocale("en")
			h.Advance(time.Second)
		})
	}
}

func TestRemoveDuringRecorderSpring(t *testing.T) {
	phase := ui.NewSignal(r.Idle)
	var el ui.Element
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		el = r.Recorder(r.Options{Phase: phase.Get})
	})
	phase.Set(r.Recording)
	h.Advance(50 * time.Millisecond)
	if !h.Animating() {
		t.Fatal("strip did not start expanding")
	}
	ctx.Post(el.Remove)
	h.Advance(32 * time.Millisecond)
	if h.Animating() {
		t.Error("removed strip is still expanding")
	}
}

func TestRemovedRecorderRing(t *testing.T) {
	phase := ui.NewSignal(r.Idle)
	var el ui.Element
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		el = r.Recorder(r.Options{Expansion: r.SlideRight, Phase: phase.Get})
	}, testkit.WithSize(100, 120))
	phase.Set(r.Processing)
	h.Advance(110 * time.Millisecond)
	if due, ok := h.NextTimer(); !ok || due <= 16*time.Millisecond {
		t.Fatal("ring timer must extend beyond the removal frame")
	}
	ctx.Post(el.Remove)
	h.Frame()
	if h.Timers() != 0 {
		t.Errorf("ring timer survived removal")
	}
}
