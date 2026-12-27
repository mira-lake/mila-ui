package todo_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/todo"
)

func TestRailCadence(t *testing.T) {
	policy := ui.NewSignal(motion.Policy{})
	status := ui.NewSignal(todo.Pending)
	mounted := ui.NewSignal(true)
	hidden := ui.NewSignal(false)
	h := testkit.New(t, func() {
		motion.Adopt(policy)
		ui.Column().Style(s.Width(200)).Hidden(hidden).Children(func() {
			ui.Show(mounted, func() {
				todo.Rail(func() []todo.Item {
					return []todo.Item{{ID: "item", Status: status.Get()}}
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
		if testkit.MotionPending(h) {
			t.Fatalf("still scheduled: timers=%d, frame=%t, animating=%t", h.Timers(), h.FrameRequested(), h.Animating())
		}
	}

	h.Frame()
	checkIdle()
	status.Set(todo.InProgress)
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

	status.Set(todo.Completed)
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
	status.Set(todo.InProgress)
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

func TestRailSharesTicks(t *testing.T) {
	items := make([]todo.Item, 100)
	for i := range items {
		items[i] = todo.Item{ID: fmt.Sprint(i), Status: todo.InProgress}
	}
	src := ui.NewSignalFunc(items, nil)
	hidden, disabled, mounted := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(480)).Hidden(hidden).Disabled(disabled).Children(func() {
			ui.Show(mounted, func() { todo.Rail(src) })
		})
	}, testkit.WithSize(500, 80))
	check := func(want int) {
		t.Helper()
		h.Frame()
		h.Frame()
		if h.Timers() != want || want == 0 && testkit.MotionPending(h) {
			t.Fatalf("timers=%d want %d, frame=%v", h.Timers(), want, h.FrameRequested())
		}
	}
	h.Advance(time.Second)
	check(1)
	items = items[:50]
	src.Set(items)
	check(1)
	hidden.Set(true)
	check(0)
	hidden.Set(false)
	check(1)
	disabled.Set(true)
	check(0)
	disabled.Set(false)
	check(1)
	for i := range items {
		items[i].Status = todo.Completed
	}
	src.Set(items)
	check(1)
	h.Advance(time.Second)
	check(0)
	src.Set([]todo.Item{{ID: "live", Status: todo.InProgress}})
	check(1)
	mounted.Set(false)
	check(0)
}
