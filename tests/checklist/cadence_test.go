package checklist_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTodoRailCadence(t *testing.T) {
	policy := ui.NewSignal(motion.Policy{})
	status := ui.NewSignal(checklist.TodoPending)
	mounted := ui.NewSignal(true)
	hidden := ui.NewSignal(false)
	h := testkit.New(t, func() {
		motion.Adopt(policy)
		ui.Column().Style(s.Width(200)).Hidden(hidden).Children(func() {
			ui.Show(mounted, func() {
				checklist.TodoRail(checklist.TodoOptions{
					ItemsFunc: func() []checklist.TodoItem {
						return []checklist.TodoItem{{ID: "item", Status: status.Get()}}
					},
				})
			})
		})
	}, testkit.WithSize(240, 80))

	checkTimer := func(want time.Duration) {
		t.Helper()
		got, ok := h.NextTimer()
		if !ok || got != want || h.Timers() != 1 || h.FrameRequested() || h.Animating() {
			t.Fatalf("got %d timers, next in %v, frame=%t, animating=%t, want one in %v",
				h.Timers(), got, h.FrameRequested(), h.Animating(), want)
		}
	}
	checkIdle := func() {
		t.Helper()
		if motionPending(h) {
			t.Fatalf("still scheduled: timers=%d, frame=%t, animating=%t", h.Timers(), h.FrameRequested(), h.Animating())
		}
	}

	h.Frame()
	checkIdle()
	status.Set(checklist.TodoInProgress)
	h.Frame()
	checkTimer(time.Second / 60)
	h.AssertBudget("rail transition", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero}, func() {
		h.Advance(theme.DurationNormal)
	})
	// The first ambient tick follows the frame that completed the transition.
	policy.Set(motion.Policy{MaxFPS: 4})
	h.Frame()
	checkTimer(time.Second / 4)
	policy.Set(motion.Policy{})
	h.Frame()
	checkTimer(time.Second / 30)

	status.Set(checklist.TodoCompleted)
	policy.Set(motion.Policy{MaxFPS: 2})
	h.Frame()
	checkTimer(time.Second / 2)
	h.AssertBudget("capped transition", testkit.Budget{Painted: testkit.Zero}, func() {
		h.Advance(80 * time.Millisecond)
	})
	policy.Set(motion.Policy{ReduceMotion: true})
	h.Frame()
	checkIdle()

	policy.Set(motion.Policy{MaxFPS: 4})
	status.Set(checklist.TodoInProgress)
	h.Frame()
	checkTimer(time.Second / 4)
	hidden.Set(true)
	h.Frame()
	checkIdle()
	hidden.Set(false)
	h.Frame()
	checkTimer(time.Second / 4)
	mounted.Set(false)
	h.Frame()
	checkIdle()
}
