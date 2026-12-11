package progressring_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/progressring"
)

func TestProgressRingDisabledAncestorStopsBreathingAndTransitions(t *testing.T) {
	disabled := ui.NewSignal(false)
	completed := ui.NewSignal(1)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Disabled(disabled).Children(func() {
			progressring.Ring(progressring.Options{
				Total:         4,
				CompletedFunc: completed.Get,
				InProgress:    1,
				Size:          progressring.Large,
				Center:        "1",
				Label:         "Steps",
			})
		})
	}, testkit.WithSize(120, 120))
	if !ringScheduled(h) {
		t.Fatal("expected enabled in-progress ring to schedule breathing frames")
	}

	disabled.Set(true)
	h.Frame()
	assertRingSettled(t, h)

	// State update while disabled snaps cleanly with zero frames.
	completed.Set(2)
	h.Frame()
	if ringScheduled(h) {
		t.Fatal("disabled progress ring animated segment transition")
	}

	// Re-enabling resumes normal breathing.
	disabled.Set(false)
	h.Frame()
	if !ringScheduled(h) {
		t.Fatal("re-enabled in-progress ring did not resume breathing")
	}
}

func TestProgressRingLateDisabledAndResume(t *testing.T) {
	for _, ancestor := range []bool{false, true} {
		t.Run(fmt.Sprintf("ancestor=%t", ancestor), func(t *testing.T) {
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				col := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ring := progressring.Ring(progressring.Options{Total: 4, Completed: 1, InProgress: 1, Label: "Steps"})
					if !ancestor {
						ring.Disabled(disabled)
					}
				})
				if ancestor {
					col.Disabled(disabled)
				}
			}, testkit.WithSize(120, 120))

			disabled.Set(true)
			h.Frame()
			drainRingPacer(h)
			if ringScheduled(h) {
				t.Errorf("late disabled (ancestor=%t) scheduled breathing", ancestor)
			}
			disabled.Set(false)
			h.Frame()
			if !ringScheduled(h) {
				t.Fatal("enabled ring did not resume breathing")
			}
			h.Advance(100 * time.Millisecond)
		})
	}
}
