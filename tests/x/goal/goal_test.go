package goal_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/goal"
)

func TestGoalControlHiddenWhenInactive(t *testing.T) {
	var state goal.State
	state.Open = true

	tester := testkit.NewDeferred(t, func() {
		goal.Popover(&state, goal.Options{
			Status: testkit.Fixed(goal.Inactive),
			Title:  prop.Str("Should stay hidden"),
		})
	}, 640, 480)
	tester.SetLocale("en")
	tester.Frame()

	if state.Open {
		t.Fatal("expected inactive goal.Popover to collapse Open")
	}
	if _, ok := tester.Find("Goal"); ok {
		t.Fatal("expected inactive goal.Popover to emit no trigger")
	}
}

func TestGoalControlPauseResumeCancelAndClear(t *testing.T) {
	var state goal.State
	status := goal.Active
	rev := ui.NewSignal(0)
	paused, resumed, canceled, cleared := 0, 0, 0, 0

	tester := testkit.NewDeferred(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {

			goal.Popover(&state, goal.Options{
				Status:      func() goal.Status { rev.Get(); return status },
				Title:       prop.Str("Complete Composer-06 top utility rail"),
				Summary:     prop.Str("Align Todo, Goal, and Tasks triggers"),
				Elapsed:     prop.Str("4m 18s"),
				Rounds:      prop.Str("6 / 12"),
				Usage:       prop.Str("42.8k tokens"),
				BudgetRatio: testkit.Fixed(0.45),
				OnPause: func() {
					paused++
					status = goal.Paused
					rev.Set(rev.Peek() + 1)
				},
				OnResume: func() {
					resumed++
					status = goal.Active
					rev.Set(rev.Peek() + 1)
				},
				OnCancel: func() {
					canceled++
					status = goal.Stopped
					rev.Set(rev.Peek() + 1)
				},
				OnClear: func() {
					cleared++
					status = goal.Inactive
					rev.Set(rev.Peek() + 1)
				},
			})
		})
	}, 640, 480)
	tester.SetLocale("en")
	tester.Frame()

	rect, ok := tester.Find("Goal")
	if !ok {
		t.Fatal("expected active Goal trigger")
	}
	if rect.H < 24 || rect.H > 28 {
		t.Fatalf("expected trigger height 24..28 DIP, got %.1f", rect.H)
	}

	// Open popover and pause
	if err := tester.Click("Goal"); err != nil {
		t.Fatalf("click Goal: %v", err)
	}
	if !state.Open {
		t.Fatal("expected goal.Popover to open on click")
	}
	if !tester.HasText("Complete Composer-06 top utility rail") {
		t.Fatal("expected goal title inside open popover")
	}
	checkOrder := func(name string) {
		t.Helper()
		testkit.AssertButtonOrder(t, ui.LeftToRight, tester.MustFind("Cancel goal"), tester.MustFind(name))
	}
	checkOrder("Pause")
	if err := tester.Click("Pause"); err != nil {
		t.Fatalf("click Pause: %v", err)
	}
	if paused != 1 || status != goal.Paused {
		t.Fatalf("expected pause callback and paused state, got paused=%d status=%v", paused, status)
	}

	// Resume from paused state
	checkOrder("Resume")
	if err := tester.Click("Resume"); err != nil {
		t.Fatalf("click Resume: %v", err)
	}
	if resumed != 1 || status != goal.Active {
		t.Fatalf("expected resume callback and active state, got resumed=%d status=%v", resumed, status)
	}

	// Cancel goal transitions to stopped and closes popover
	if err := tester.Click("Cancel goal"); err != nil {
		t.Fatalf("click Cancel goal: %v", err)
	}
	if canceled != 1 || status != goal.Stopped {
		t.Fatalf("expected cancel callback and stopped state, got canceled=%d status=%v", canceled, status)
	}
	if state.Open {
		t.Fatal("expected Cancel goal to close popover")
	}

	// Reopen in stopped state and clear to inactive
	if err := tester.Click("Goal"); err != nil {
		t.Fatalf("reopen Goal: %v", err)
	}
	if err := tester.Click("Clear"); err != nil {
		t.Fatalf("click Clear: %v", err)
	}
	if cleared != 1 || status != goal.Inactive {
		t.Fatalf("expected clear callback and inactive state, got cleared=%d status=%v", cleared, status)
	}
	if _, ok := tester.AccessByRole(ui.RoleButton, "Goal"); ok || state.Open {
		t.Fatal("cleared goal still available")
	}
	tester.SettleFrames(16)
	if _, ok := tester.Find("Goal"); ok {
		t.Fatal("expected trigger to hide after clearing to goal.Inactive")
	}
}

func TestGoalControlGapAboveTriggerAndEscapeDismiss(t *testing.T) {
	var state goal.State

	tester := testkit.NewDeferred(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Justify(s.End)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				goal.Popover(&state, goal.Options{
					Status: testkit.Fixed(goal.Active),
					Title:  prop.Str("Verify upward gap and Escape dismiss"),
				})
			})
		})
	}, 640, 480)
	tester.SetLocale("en")
	tester.Frame()

	triggerRect, ok := tester.Find("Goal")
	if !ok {
		t.Fatal("missing Goal trigger")
	}
	if err := tester.Click("Goal"); err != nil {
		t.Fatalf("click Goal: %v", err)
	}
	tester.Frame()
	if !state.Open {
		t.Fatal("expected goal.Popover open")
	}
	panel, ok := tester.AccessByRole(ui.RoleDialog, "Goal")
	if !ok {
		t.Fatal("missing Goal dialog popover")
	}
	if gap := triggerRect.Y - (panel.Bounds.Y + panel.Bounds.H); gap < 2 {
		t.Fatalf("expected positive vertical gap above trigger, got gap=%.1f (panel=%+v trigger=%+v)", gap, panel.Bounds, triggerRect)
	}

	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if state.Open {
		t.Fatal("Escape did not close goal.Popover")
	}
}

func TestUnmountClosesReplacementStateAtStableKey(t *testing.T) {
	first := goal.State{Open: true}
	next := goal.State{Open: true}
	owner := ui.NewSignal(&first)
	mounted := ui.NewSignal(true)
	var triggerID uint64
	tt := testkit.NewDeferred(t, func() {
		ui.Show(mounted.Get, func() {
			ui.DynamicOn(owner.Get, func(st *goal.State) {
				triggerID = goal.Popover(st, goal.Options{Status: testkit.Fixed(goal.Active)}).ID()
			})
		})
	}, 640, 480, testkit.WithReduceMotion(true))
	firstID := triggerID
	owner.Set(&next)
	tt.Frame()
	if firstID == 0 || triggerID == 0 || !next.Open {
		t.Fatal("replacement did not mount open cleanly")
	}
	if first.Open {
		t.Error("the replaced owner stayed open")
	}
	mounted.Set(false)
	tt.Frame()
	if next.Open {
		t.Fatal("the replacement owner stayed open after unmount")
	}
}

func TestGoalControlRetiresOpenStateOnHiddenRoute(t *testing.T) {
	state := goal.State{Open: true}
	hidden := ui.NewSignal(false)
	tt := testkit.NewToolbar(t, 640, 480, false, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End)).Hidden(hidden).Children(func() {
			goal.Popover(&state, goal.Options{Status: testkit.Fixed(goal.Active)})
		})
	})
	if !state.Open {
		t.Fatal("goal popup did not open")
	}
	hidden.Set(true)
	tt.Frame()
	if state.Open {
		t.Fatal("hidden route retained the goal popup")
	}
	hidden.Set(false)
	tt.Frame()
	if state.Open {
		t.Fatal("goal popup reopened when the route returned")
	}
}

func TestGoalControlBlocksReleaseAfterLateAncestorDisable(t *testing.T) {
	var state goal.State
	disabled, pauses := ui.NewSignal(false), 0
	tt := testkit.NewToolbar(t, 640, 480, false, func() {
		parent := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End))
		parent.Children(func() {
			testkit.WithReducedMotion(func() {
				goal.Popover(&state, goal.Options{
					Status: testkit.Fixed(goal.Active), OnPause: func() { pauses++ },
				})
			})
		})
		parent.Disabled(disabled)
	})
	tt.MustClick("Goal")
	r, ok := tt.Find("Pause")
	if !state.Open || !ok {
		t.Fatal("goal popup did not expose Pause")
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	disabled.Set(true)
	tt.Release(ui.Point{X: x, Y: y})
	tt.Frame()
	if pauses != 0 || state.Open {
		t.Fatalf("disabled goal popup left pauses=%d, open=%t", pauses, state.Open)
	}
}

func TestGoalProgressKeepsHeldActionAndUsesCurrentCallback(t *testing.T) {
	var state goal.State
	t.Cleanup(state.Dismiss)
	progress := ui.NewSignal(10)
	paused := 0
	tt := testkit.NewToolbar(t, 640, 440, false, func() {
		testkit.WithReducedMotion(func() {
			goal.Popover(&state, goal.Options{
				Status:      testkit.Fixed(goal.Active),
				Title:       prop.Str("Active task"),
				Elapsed:     prop.Str("1 min"),
				BudgetRatio: func() float64 { return float64(progress.Get()) / 100 },
				OnPause:     func() { paused = progress.Peek() },
			})
		})
	})
	tt.MustClick("Goal")
	pause, ok := tt.Find("Pause")
	if !ok {
		t.Fatal("missing Pause")
	}
	pt := ui.Point{X: pause.X + pause.W/2, Y: pause.Y + pause.H/2}
	tt.Press(pt, 0)
	progress.Set(80)
	tt.Frame()
	if !tt.HasText("80%") {
		t.Fatal("budget did not update during press")
	}
	tt.Release(pt)
	if paused != 80 {
		t.Fatalf("pause saw %d, want current budget 80", paused)
	}
}
