package mount

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func TestFramePacerKeepsEarliestDeadlineAndCancelsOnUnmount(t *testing.T) {
	var pacer *FramePacer
	t.Cleanup(func() {
		if pacer.Pending() {
			t.Fatal("unmount left a repaint scheduled")
		}
	})
	tt := newTester(t, func() {
		pacer = NewFramePacer(ui.Current(), ui.Box())
	})
	pace := motion.FramePace{FPS: 10}
	check := func(want time.Duration) {
		t.Helper()
		if delay, ok := tt.NextTimer(); !ok || delay != want || tt.Timers() != 1 || !pacer.Pending() {
			t.Fatalf("wanted one pending repaint in %v, got %v in %v", want, tt.Timers(), delay)
		}
	}

	pacer.Schedule(pace, true, 0)
	check(time.Second / 10)
	pacer.Schedule(pace, true, time.Second/25)
	pacer.Schedule(pace, true, 0)
	check(time.Second / 25)
	tt.Advance(time.Second / 25)
	if pacer.Pending() || tt.Timers() != 0 {
		t.Fatal("a completed repaint must release the timer")
	}
	pacer.Schedule(pace, true, 0)
	pacer.Cancel()
	if pacer.Pending() || tt.Timers() != 0 {
		t.Fatal("cancel did not stop the timer")
	}
	pacer.Schedule(pace, true, 0)
	check(time.Second / 10)
}
