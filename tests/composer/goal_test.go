package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
)

func TestGoalPopoverHiddenWhenInactive(t *testing.T) {
	var state composer.GoalState
	state.Open = true

	tester := ui.NewTester(func(c *ui.Context) {
		composer.GoalPopover(c, &state, composer.GoalOptions{
			Status: composer.GoalInactive,
			Title:  "Should stay hidden",
		})
	}, 640, 480)
	tester.SetLocale("en")
	tester.Frame()

	if state.Open {
		t.Fatal("expected inactive GoalPopover to collapse Open")
	}
	if _, ok := tester.Find("Goal"); ok {
		t.Fatal("expected inactive GoalPopover to emit no trigger")
	}
}

func TestGoalPopoverPauseResumeCancelAndClear(t *testing.T) {
	var state composer.GoalState
	status := composer.GoalActive
	paused, resumed, canceled, cleared := 0, 0, 0, 0

	tester := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(24).Children(func() {
			c.Key("goal-trigger")
			composer.GoalPopover(c, &state, composer.GoalOptions{
				Status:      status,
				Title:       "Complete Composer-06 top utility rail",
				Summary:     "Align Todo, Goal, and Tasks triggers",
				Elapsed:     "4m 18s",
				Rounds:      "6 / 12",
				Usage:       "42.8k tokens",
				BudgetRatio: 0.45,
				OnPause: func() {
					paused++
					status = composer.GoalPaused
				},
				OnResume: func() {
					resumed++
					status = composer.GoalActive
				},
				OnCancel: func() {
					canceled++
					status = composer.GoalStopped
				},
				OnClear: func() {
					cleared++
					status = composer.GoalInactive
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
		t.Fatal("expected GoalPopover to open on click")
	}
	if !tester.HasText("Complete Composer-06 top utility rail") {
		t.Fatal("expected goal title inside open popover")
	}
	if err := tester.Click("Pause"); err != nil {
		t.Fatalf("click Pause: %v", err)
	}
	if paused != 1 || status != composer.GoalPaused {
		t.Fatalf("expected pause callback and paused state, got paused=%d status=%v", paused, status)
	}

	// Resume from paused state
	if err := tester.Click("Resume"); err != nil {
		t.Fatalf("click Resume: %v", err)
	}
	if resumed != 1 || status != composer.GoalActive {
		t.Fatalf("expected resume callback and active state, got resumed=%d status=%v", resumed, status)
	}

	// Cancel goal transitions to stopped and closes popover
	if err := tester.Click("Cancel goal"); err != nil {
		t.Fatalf("click Cancel goal: %v", err)
	}
	if canceled != 1 || status != composer.GoalStopped {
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
	if cleared != 1 || status != composer.GoalInactive {
		t.Fatalf("expected clear callback and inactive state, got cleared=%d status=%v", cleared, status)
	}
	if _, ok := tester.Find("Goal"); ok {
		t.Fatal("expected trigger to hide after clearing to GoalInactive")
	}
}

func TestGoalPopoverGapAboveTriggerAndEscapeDismiss(t *testing.T) {
	var state composer.GoalState

	tester := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().FillHeight().Padding(24).Justify(ui.End).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
				c.Key("goal-trigger")
				composer.GoalPopover(c, &state, composer.GoalOptions{
					Status: composer.GoalActive,
					Title:  "Verify upward gap and Escape dismiss",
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
		t.Fatal("expected GoalPopover open")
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
		t.Fatal("Escape did not close GoalPopover")
	}
}

func TestUnmountClosesReplacementStateAtStableKey(t *testing.T) {
	first := composer.GoalState{Open: true}
	next := composer.GoalState{Open: true}
	owner := &first
	mounted := true
	var triggerID uint64
	tt := ui.NewTester(func(c *ui.Context) {
		if mounted {
			triggerID = composer.GoalPopover(c.Key("trigger"), owner, composer.GoalOptions{Status: composer.GoalActive, ReduceMotion: true}).ID()
		}
	}, 640, 480)
	firstID := triggerID
	owner = &next
	tt.Frame()
	if firstID == 0 || triggerID != firstID || !next.Open {
		t.Fatal("replacement did not mount open at the original trigger identity")
	}
	if first.Open {
		t.Error("the replaced owner stayed open")
	}
	mounted = false
	tt.Frame()
	if next.Open {
		t.Fatal("the replacement owner stayed open after unmount")
	}
}

func TestGoalPopoverRetiresOpenStateOnHiddenRoute(t *testing.T) {
	state := composer.GoalState{Open: true}
	hidden := false
	tt := newComposerTester(640, 480, false, func(c *ui.Context) {
		ui.Column(c).Fill().Justify(ui.End).Hidden(hidden).Children(func() {
			composer.GoalPopover(c, &state, composer.GoalOptions{Status: composer.GoalActive})
		})
	})
	if !state.Open {
		t.Fatal("goal popup did not open")
	}
	hidden = true
	tt.Frame()
	if state.Open {
		t.Fatal("hidden route retained the goal popup")
	}
	hidden = false
	tt.Frame()
	if state.Open {
		t.Fatal("goal popup reopened when the route returned")
	}
}

func TestGoalPopoverBlocksReleaseAfterLateAncestorDisable(t *testing.T) {
	var state composer.GoalState
	disabled, pauses := false, 0
	tt := newComposerTester(640, 480, false, func(c *ui.Context) {
		parent := ui.Column(c).Fill().Justify(ui.End)
		parent.Children(func() {
			composer.GoalPopover(c, &state, composer.GoalOptions{
				Status: composer.GoalActive, ReduceMotion: true, OnPause: func() { pauses++ },
			})
		})
		parent.Disabled(disabled)
	})
	click(t, tt, "Goal")
	r, ok := tt.Find("Pause")
	if !state.Open || !ok {
		t.Fatal("goal popup did not expose Pause")
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(x, y)
	disabled = true
	tt.Release(x, y)
	tt.Frame()
	if pauses != 0 || state.Open {
		t.Fatalf("disabled goal popup left pauses=%d, open=%t", pauses, state.Open)
	}
}
