package progressring_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestProgressRingDisabledAncestorStopsBreathingAndTransitions(t *testing.T) {
	disabled := ui.NewSignal(false)
	completed := ui.NewSignal(1)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Disabled(disabled).Children(func() {
			progressring.Ring(4, completed.Get, progressring.Options{
				InProgress: func() int { return 1 },
				Size:       progressring.Large,
				Center:     prop.Str("1"),
				Label:      prop.Str("Steps"),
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
					ring := progressring.Ring(4, 1, progressring.Options{
						InProgress: func() int { return 1 },
						Label:      prop.Str("Steps"),
					})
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

func TestProgressRingPacedPaintLifecycle(t *testing.T) {
	policy := ui.NewSignal(motion.Policy{MaxFPS: 2})
	hidden := ui.NewSignal(false)
	mounted := ui.NewSignal(true)
	left := ui.NewSignal(float32(0))
	done := ui.NewSignal(1)
	h := testkit.New(t, func() {
		motion.Adopt(policy)
		ui.Box().Style(s.Width(40), s.Height(40), s.Overflow(s.Clip)).Hidden(hidden).Children(func() {
			ui.Show(mounted, func() {
				progressring.Ring(5, done.Get, progressring.Options{
					InProgress: func() int { return 1 },
				}).Style(s.Position(s.Absolute), s.Left(left), s.Top(0))
			})
		})
	}, testkit.WithSize(100, 100))

	checkTimer := func(t *testing.T, want time.Duration) {
		t.Helper()
		if got, ok := h.NextTimer(); !ok || got != want || h.Timers() != 1 || h.FrameRequested() || h.Animating() {
			t.Fatalf("got %d timers, next in %v, requested=%t, animating=%t, want one in %v",
				h.Timers(), got, h.FrameRequested(), h.Animating(), want)
		}
	}
	const period = time.Second / 2
	checkTimer(t, period)
	h.AssertBudget("between breaths", testkit.Budget{Painted: testkit.Zero}, func() {
		h.Advance(200 * time.Millisecond)
	})
	h.SetWindowHidden(true)
	assertRingSettled(t, h)
	h.SetWindowHidden(false)
	checkTimer(t, period)

	// The layout may cull the entire subtree without painting the canvas.
	for _, tc := range []struct {
		name string
		set  func(bool)
	}{
		{"hidden", hidden.Set},
		{"clipped", func(stop bool) {
			if stop {
				left.Set(200)
			} else {
				left.Set(20)
			}
		}},
		{"unmounted", func(stop bool) { mounted.Set(!stop) }},
		{"reduced", func(stop bool) { policy.Set(motion.Policy{MaxFPS: 2, ReduceMotion: stop}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.set(true)
			h.Frame()
			assertRingSettled(t, h)
			tc.set(false)
			h.Frame()
			checkTimer(t, period)
		})
	}

	policy.Set(motion.Policy{})
	h.Frame()
	checkTimer(t, time.Second/30)
	done.Set(2)
	h.Frame()
	checkTimer(t, time.Second/60)
	policy.Set(motion.Policy{MaxFPS: 2})
	h.Frame()
	checkTimer(t, period)
	h.SetWindowActive(false)
	assertRingSettled(t, h)
	h.SetWindowActive(true)
	checkTimer(t, period)
}
