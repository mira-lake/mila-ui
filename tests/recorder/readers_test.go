package recorder_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/recorder"
)

func TestRecorderStripReadsOnlyActiveInputs(t *testing.T) {
	phase := ui.NewSignal(recorder.Idle)
	elapsed := ui.NewSignal(time.Duration(0))
	samples := ui.NewSignalFunc([]float32{.2}, nil)
	var clock, levels, bounds int
	h := testkit.New(t, func() {
		recorder.Recorder(recorder.Options{Phase: phase.Get,
			Elapsed:     func() time.Duration { clock++; return elapsed.Get() },
			Samples:     func() []float32 { levels++; return samples.Get() },
			SlideBounds: func() ui.Rect { bounds++; return ui.Rect{} },
		})
	}, testkit.WithSize(360, 100))
	if clock+levels+bounds != 0 {
		t.Errorf("idle reads clock=%d levels=%d bounds=%d", clock, levels, bounds)
	}
	phase.Set(recorder.Recording)
	h.Frame()
	clock, levels = 0, 0
	h.Advance(time.Second)
	if clock+levels != 0 {
		t.Errorf("expansion read clock=%d levels=%d", clock, levels)
	}
	clock, levels = 0, 0
	elapsed.Set(time.Second)
	h.Frame()
	if clock != 1 || levels != 0 {
		t.Errorf("elapsed update read clock=%d levels=%d", clock, levels)
	}
	clock, levels = 0, 0
	samples.Set([]float32{.6})
	h.Frame()
	if clock != 0 || levels != 1 {
		t.Errorf("sample update read clock=%d levels=%d", clock, levels)
	}
	phase.Set(recorder.Processing)
	h.Frame()
	levels = 0
	samples.Set([]float32{.9})
	h.Frame()
	if levels+bounds != 0 {
		t.Errorf("unrelated reads: processing samples=%d centered bounds=%d", levels, bounds)
	}
}

func TestRecorderInPlaceSharesReading(t *testing.T) {
	phase := ui.NewSignal(recorder.Recording)
	elapsed := ui.NewSignal(time.Duration(0))
	label := ui.NewSignal("Confirm")
	var clock, labels int
	h := testkit.New(t, func() {
		recorder.Recorder(recorder.Options{Phase: phase.Get, Expansion: recorder.InPlace,
			Elapsed:      func() time.Duration { clock++; return elapsed.Get() },
			ConfirmLabel: func() string { labels++; return label.Get() },
			OnConfirm:    func() {},
		})
	}, testkit.WithSize(160, 100), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for _, ph := range []recorder.Phase{recorder.Recording, recorder.Processing} {
		phase.Set(ph)
		h.Frame()
		clock, labels = 0, 0
		for i := range 20 {
			elapsed.Set(elapsed.Peek() + time.Duration(i+1)*time.Millisecond)
			h.Frame()
		}
		if clock > 20 || labels != 0 {
			t.Errorf("phase %d clock=%d labels=%d", ph, clock, labels)
		}
	}
	phase.Set(recorder.Recording)
	elapsed.Set(time.Second)
	label.Set("Finish now")
	h.Frame()
	b, ok := h.AccessByRole(ui.RoleButton, "Finish now")
	if !ok || b.Value != "0:01" {
		t.Fatalf("stale label or reading: %+v", b)
	}
	label.Set("")
	h.SetLocale("zh-Hans")
	h.Frame()
	if _, ok := h.Find("完成录音"); !ok {
		t.Fatal("did not update localized label")
	}
}

func BenchmarkRecorderClockUpdate(b *testing.B) {
	for _, mode := range []recorder.Expansion{recorder.Centered, recorder.InPlace} {
		b.Run(fmt.Sprint(mode), func(b *testing.B) {
			elapsed := ui.NewSignal(time.Duration(0))
			var clock, levels, labels, bounds int
			h := testkit.New(b, func() {
				recorder.Recorder(recorder.Options{Phase: constPhase(recorder.Recording), Expansion: mode,
					Elapsed:      func() time.Duration { clock++; return elapsed.Get() },
					Samples:      func() []float32 { levels++; return []float32{.2} },
					SlideBounds:  func() ui.Rect { bounds++; return ui.Rect{} },
					ConfirmLabel: func() string { labels++; return "Confirm" },
				})
			}, testkit.WithSize(360, 100), testkit.WithReduceMotion(true))
			clock, levels, labels, bounds = 0, 0, 0, 0
			for b.Loop() {
				elapsed.Set(elapsed.Peek() + time.Millisecond)
				h.Frame()
			}
			for name, count := range map[string]int{"clock": clock, "samples": levels, "labels": labels, "bounds": bounds} {
				b.ReportMetric(float64(count)/float64(b.N), name+"/op")
			}
		})
	}
}
