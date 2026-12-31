package goal_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/goal"
)

func TestInactiveRejectsOpenRequests(t *testing.T) {
	for _, name := range []string{"hidden", "placeholder"} {
		t.Run(name, func(t *testing.T) {
			show := name == "placeholder"
			var state goal.State
			status := ui.NewSignal(goal.Inactive)
			tt := testkit.NewDeferred(t, func() {
				goal.Popover(&state, goal.Options{Status: status.Get, ShowWhenInactive: show})
			}, 640, 480)
			tt.Frame()
			if show && !tt.MustAccessByRole(ui.RoleButton, "Goal").Disabled {
				t.Error("inactive placeholder exposes an enabled button")
			}
			for _, refresh := range []bool{false, true} {
				if refresh {
					state.Open = true
					state.Refresh()
				} else {
					state.SetOpen(true)
				}
				tt.Frame()
				if state.Open {
					t.Errorf("inactive retained request (refresh=%t)", refresh)
				}
				status.Set(goal.Active)
				tt.Frame()
				tt.Frame()
				if _, ok := tt.AccessByRole(ui.RoleDialog, "Goal"); ok || state.Open {
					t.Errorf("opened on activation (refresh=%t)", refresh)
				}
				status.Set(goal.Inactive)
				tt.Frame()
			}
		})
	}
}

func TestGoalActionsFitAfterResize(t *testing.T) {
	for _, action := range []string{"Pause", "Resume"} {
		t.Run(action, func(t *testing.T) {
			status := goal.Active
			if action == "Resume" {
				status = goal.Paused
			}
			var state goal.State
			calls, cancels := 0, 0
			tt := testkit.NewDeferred(t, func() {
				goal.Popover(&state, goal.Options{
					Status: testkit.Fixed(status), Usage: prop.Str("1k"),
					OnPause: func() { calls++ }, OnResume: func() { calls++ },
					OnCancel: func() {
						if state.Open {
							t.Error("cancel called before dismissal")
						}
						cancels++
					},
				})
			}, 260, 480, testkit.WithReduceMotion(true))
			tt.MustClick("Goal")
			for _, w := range []float32{640, 180, 150} {
				tt.Resize(w, 480)
				tt.Frame()
				tt.Frame()
				panel := testkit.Bounds(t, tt, ui.RoleDialog, "Goal")
				for _, name := range []string{action, "Cancel goal"} {
					r, ok := tt.Find(name)
					if !ok || r.W <= 0 || r.X < panel.X || r.X+r.W > panel.X+panel.W {
						t.Errorf("%s outside dialog: button=%v panel=%v", name, r, panel)
					}
				}
			}
			before := strings.Count(strings.Join(tt.Texts(), "\n"), "Cancel goal")
			tt.MustHover("Cancel goal")
			tt.Advance(time.Second)
			if strings.Count(strings.Join(tt.Texts(), "\n"), "Cancel goal") != before+1 {
				t.Errorf("missing full cancel tooltip: %q", tt.Texts())
			}
			tt.MustClick(action)
			tt.MustClick("Cancel goal")
			if calls != 1 || cancels != 1 || state.Open {
				t.Errorf("actions=%d cancels=%d open=%t", calls, cancels, state.Open)
			}
		})
	}
}

func TestGoalCloseTooltipFollowsLocale(t *testing.T) {
	var state goal.State
	tt := testkit.NewDeferred(t, func() {
		goal.Popover(&state, goal.Options{Status: testkit.Fixed(goal.Active)})
	}, 640, 480)
	tt.MustClick("Goal")
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.MustHover("关闭目标面板")
	tt.Advance(time.Second)
	if tt.HasText("Close goal panel") || strings.Count(strings.Join(tt.Texts(), "\n"), "关闭目标面板") != 2 {
		t.Errorf("close tooltip after locale change: %q", tt.Texts())
	}
}

func TestGoalLongMetric(t *testing.T) {
	var state goal.State
	usage := strings.Repeat("W", 70)
	tt := testkit.NewDeferred(t, func() {
		goal.Popover(&state, goal.Options{Status: testkit.Fixed(goal.Active), Elapsed: prop.Str("1s"), Rounds: prop.Str("3"), Usage: prop.Str(usage)})
	}, 640, 480)
	tt.MustClick("Goal")
	for _, w := range []float32{640, 260} {
		tt.Resize(w, 480)
		tt.Frame()
		tt.Frame()
		panel := testkit.Bounds(t, tt, ui.RoleDialog, "Goal")
		r, ok := tt.Find(usage)
		if !ok || r.W <= 0 || r.X+r.W > panel.X+panel.W {
			t.Errorf("usage outside dialog: value=%v panel=%v", r, panel)
		}
		tt.MoveTo(r.Center())
		tt.Advance(time.Second)
		if strings.Count(strings.Join(tt.Texts(), "\n"), usage) != 2 {
			t.Errorf("missing full usage tooltip: %q", tt.Texts())
		}
		tt.MoveTo(ui.Point{})
	}
}

func TestGoalPhaseChangeDuringPress(t *testing.T) {
	var state goal.State
	status := ui.NewSignal(goal.Active)
	calls := 0
	tt := testkit.NewDeferred(t, func() {
		goal.Popover(&state, goal.Options{Status: status.Get, OnPause: func() { calls++ }, OnResume: func() { calls++ }})
	}, 640, 480)
	tt.MustClick("Goal")
	p := testkit.Bounds(t, tt, ui.RoleButton, "Pause").Center()
	tt.Press(p, 0)
	status.Set(goal.Paused)
	tt.Release(p)
	if calls != 0 {
		t.Fatal("phase change activated an action")
	}
}

func TestBlockedGoal(t *testing.T) {
	var state goal.State
	status := ui.NewSignal(goal.Active)
	const reason = "Usage limit reached"
	h := testkit.NewDeferred(t, func() {
		goal.Popover(&state, goal.Options{
			Status: status.Get, Title: prop.Str("Review"),
			Summary: func() string {
				if status.Get() == goal.Blocked {
					return reason
				}
				return ""
			},
			BudgetRatio: testkit.Fixed(1.0),
			OnPause:     func() { status.Set(goal.Paused) },
			OnResume:    func() { status.Set(goal.Active) },
			OnCancel:    func() { status.Set(goal.Inactive) },
		})
	}, 640, 480)
	trigger := h.MustAccessByRole(ui.RoleButton, "Goal")
	if !strings.Contains(trigger.Description, "Active · Review") {
		t.Fatalf("budget overrode host status: %q", trigger.Description)
	}
	status.Set(goal.Blocked)
	h.SettleFrames(16)
	got := h.MustAccessByRole(ui.RoleButton, "Goal")
	if got.ID != trigger.ID || got.Bounds != trigger.Bounds || !strings.Contains(got.Description, "Blocked · Review") {
		t.Fatalf("blocked trigger: %d %v %q", got.ID, got.Bounds, got.Description)
	}
	h.MustHover("Goal")
	h.Advance(time.Second)
	if !h.HasText("Goal · Blocked · Review") {
		t.Fatalf("missing blocked tooltip: %q", h.Texts())
	}
	h.MustClick("Goal")
	if !h.HasText("Blocked") || !h.HasText(reason) || !h.HasText("100%") || h.HasText("Pause") {
		t.Fatalf("blocked panel: %q", h.Texts())
	}
	testkit.AssertButtonOrder(t, ui.LeftToRight, h.MustFind("Cancel goal"), h.MustFind("Resume"))
	h.MustClick("Resume")
	if status.Peek() != goal.Active || !h.HasText("Pause") || h.HasText(reason) {
		t.Fatalf("after resume: %q", h.Texts())
	}
	status.Set(goal.Blocked)
	h.Frame()
	// Both phases expose Resume. A press must belong to just one phase.
	p := h.MustFind("Resume").Center()
	h.Press(p, 0)
	status.Set(goal.Paused)
	h.Release(p)
	if status.Peek() != goal.Paused {
		t.Fatal("stale resume crossed phases")
	}
	status.Set(goal.Blocked)
	h.Frame()
	h.MustClick("Cancel goal")
	if state.Open || status.Peek() != goal.Inactive {
		t.Fatal("blocked goal did not cancel")
	}
}

func TestBlockedGoalWithoutActions(t *testing.T) {
	var state goal.State
	h := testkit.NewDeferred(t, func() {
		goal.Popover(&state, goal.Options{Status: testkit.Fixed(goal.Blocked)})
	}, 640, 480)
	h.MustClick("Goal")
	if !h.HasText("Blocked") || h.HasText("Resume") || h.HasText("Cancel goal") {
		t.Fatalf("read-only goal exposed actions: %q", h.Texts())
	}
}

func TestGoalKeyboardAfterPause(t *testing.T) {
	var state goal.State
	status := ui.NewSignal(goal.Active)
	tt := testkit.NewDeferred(t, func() {
		goal.Popover(&state, goal.Options{Status: status.Get, OnPause: func() { status.Set(goal.Paused) }, OnResume: func() { status.Set(goal.Active) }})
	}, 640, 480)
	tt.MustClick("Goal")
	tt.MustFocus("Pause")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Close goal panel") && !tt.Focused("Resume") {
		t.Error("Tab left the dialog after pause")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if state.Open || !tt.Focused("Goal") {
		t.Error("Escape did not restore trigger focus")
	}
}

func BenchmarkGoalAction(b *testing.B) {
	var state goal.State
	reads, calls := 0, 0
	tt := testkit.NewDeferred(b, func() {
		goal.Popover(&state, goal.Options{Status: func() goal.Status { reads++; return goal.Active }, OnPause: func() { calls++ }})
	}, 640, 480, testkit.WithReduceMotion(true))
	tt.MustClick("Goal")
	p := tt.MustAccessByRole(ui.RoleButton, "Pause").Bounds.Center()
	reads = 0
	for b.Loop() {
		tt.Press(p, 0)
		tt.Release(p)
	}
	if calls != b.N {
		b.Fatalf("got %d activations, want %d", calls, b.N)
	}
	b.ReportMetric(float64(reads)/float64(b.N), "reads/op")
}

func TestGoalKeyboardCancelRestoresFocus(t *testing.T) {
	var state goal.State
	status := ui.NewSignal(goal.Active)
	tt := testkit.NewDeferred(t, func() {
		goal.Popover(&state, goal.Options{Status: status.Get, OnCancel: func() { status.Set(goal.Stopped) }})
	}, 640, 480)
	tt.MustClick("Goal")
	tt.MustFocus("Cancel goal")
	tt.KeyPress(0, ui.KeyEnter)
	tt.Frame()
	if state.Open || status.Peek() != goal.Stopped || !tt.Focused("Goal") {
		t.Fatal("cancel did not return focus to the stopped goal")
	}
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	tt.SettleFrames(3)
	if state.Open {
		t.Fatal("held Enter reopened the stopped goal")
	}
	tt.Key(0, ui.KeyEnter)
	if !state.Open {
		t.Fatal("fresh Enter did not open the stopped goal")
	}
}

func TestGoalPendingMemoCannotCancel(t *testing.T) {
	for _, action := range []string{"cancel", "escape", "close"} {
		t.Run(action, func(t *testing.T) {
			var state goal.State
			var next *ui.AsyncSource[goal.Status]
			var replace func()
			calls := 0
			h := testkit.NewDeferred(t, func() {
				first, source := ui.NewAsyncSource[goal.Status]()
				source.Resolve(goal.Active)
				second, supply := ui.NewAsyncSource[goal.Status]()
				next = supply
				current := ui.NewSignal(first)
				replace = func() { current.Set(second) }
				status := ui.NewMemo(func() goal.Status { return current.Get().Get() })
				goal.Popover(&state, goal.Options{Status: status.Get, OnCancel: func() { calls++ }})
			}, 640, 480)
			h.MustClick("Goal")
			replace()
			h.Frame()
			switch action {
			case "escape":
				h.Key(0, ui.KeyEscape)
			case "close":
				h.MustClick("Close goal panel")
			case "cancel":
				h.MustClick("Cancel goal")
			}
			if state.Open != (action == "cancel") {
				t.Fatalf("open=%t during reload", state.Open)
			}
			if calls != 0 {
				t.Fatal("cancelled previous goal")
			}
			next.Resolve(goal.Active)
			h.Frame()
			if action != "cancel" {
				h.MustClick("Goal")
			}
			h.MustClick("Cancel goal")
			if calls != 1 || state.Open {
				t.Fatalf("after reload calls=%d open=%t", calls, state.Open)
			}
		})
	}
}

func TestGoalStatusKeepsTriggerAndTransitions(t *testing.T) {
	status := ui.NewSignal(goal.Active)
	var state goal.State
	h := testkit.New(t, func() {
		ui.Row().Children(func() { goal.Popover(&state, goal.Options{Status: status.Get}) })
	})
	h.SetLocale("en")
	first := h.MustAccessByRole(ui.RoleButton, "Goal")
	sample := func() [2]uint32 {
		r := first.Bounds
		img := h.Image()
		var sum [2]uint32
		for y := int(r.Y) + 3; y < int(r.Y+r.H)-3; y++ {
			for x := int(r.X) + 3; x < int(r.X+r.W)-3; x++ {
				col := img.RGBAAt(x, y)
				i := 0
				if x > int(r.X)+5 && x < int(r.X+r.W)-5 {
					i = 1
				}
				sum[i] += uint32(col.R) + uint32(col.G) + uint32(col.B)
			}
		}
		return sum
	}
	before := sample()
	for _, next := range []goal.Status{goal.Paused, goal.Blocked} {
		h.SetReduceMotion(false)
		status.Set(next)
		h.SettleFrames(3)
		mid := sample()
		h.SettleFrames(16)
		after := sample()
		if h.MustAccessByRole(ui.RoleButton, "Goal").ID != first.ID {
			t.Fatal("status replaced the trigger")
		}
		for i := range mid {
			if mid[i] == before[i] || mid[i] == after[i] {
				t.Fatalf("abrupt status change %v -> %v -> %v", before, mid, after)
			}
		}
		if next == goal.Blocked && !h.AreaHasColor(first.Bounds, h.Tokens().Peek().Status.Warning.Text, 3) {
			t.Fatal("blocked goal missing warning icon")
		}
		h.AssertIdle()
		h.SetReduceMotion(true)
		status.Set(goal.Active)
		h.Frame()
		if sample() != before {
			t.Fatal("reduced motion did not snap to active")
		}
	}
}

func TestGoalTriggerRejectsStalePress(t *testing.T) {
	var state goal.State
	status := ui.NewSignal(goal.Active)
	h := testkit.New(t, func() {
		goal.Popover(&state, goal.Options{Status: status.Get})
	})
	h.SetLocale("en")
	p := h.MustAccessByRole(ui.RoleButton, "Goal").Bounds.Center()
	for _, phases := range [][]goal.Status{{goal.Paused}, {goal.Paused, goal.Active}, {goal.Blocked, goal.Active}} {
		status.Set(goal.Active)
		h.Frame()
		h.Press(p, 0)
		for _, phase := range phases {
			status.Set(phase)
			h.Frame()
		}
		h.Release(p)
		if state.Open {
			t.Fatalf("press survived phase changes %v", phases)
		}
	}
}

func TestGoalHiddenStatusSettles(t *testing.T) {
	var state goal.State
	status := ui.NewSignal(goal.Active)
	h := testkit.New(t, func() { goal.Popover(&state, goal.Options{Status: status.Get}) })
	h.SetLocale("en")
	h.SetWindowHidden(true)
	status.Set(goal.Blocked)
	ui.Flush()
	if h.Animating() {
		t.Error("hidden goal kept animating")
	}
	h.SetWindowHidden(false)
	h.Frame()
	r := h.MustFind("Goal")
	if !h.AreaHasColor(r, h.Tokens().Peek().Status.Warning.Text, 3) {
		t.Fatal("restored goal did not show the current status immediately")
	}
}

func TestGoalPendingPauseRejectsKeyRepeat(t *testing.T) {
	var state goal.State
	calls := 0
	h := testkit.NewDeferred(t, func() {
		goal.Popover(&state, goal.Options{Status: testkit.Fixed(goal.Active), OnPause: func() { calls++ }})
	}, 640, 480)
	h.MustClick("Goal")
	h.MustFocus("Pause")
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatalf("held Enter issued %d pause requests", calls)
	}
}

func TestGoalActionClickOwnership(t *testing.T) {
	phases := []struct {
		status       goal.Status
		name, action string
	}{
		{goal.Active, "active", "Pause"},
		{goal.Paused, "paused", "Resume"},
		{goal.Blocked, "blocked", "Resume"},
		{goal.Completed, "completed", "Clear"},
	}
	for _, from := range phases {
		for _, to := range phases {
			if from.status == to.status {
				continue
			}
			t.Run(from.name+" to "+to.name, func(t *testing.T) {
				var state goal.State
				status := ui.NewSignal(from.status)
				calls := 0
				run := func() { calls++; status.Set(to.status) }
				h := testkit.NewDeferred(t, func() {
					goal.Popover(&state, goal.Options{
						Status: status.Get, OnPause: run, OnResume: run, OnCancel: run, OnClear: run,
					})
				}, 640, 480)
				h.MustClick("Goal")
				p := h.MustFind(from.action).Center()
				h.ClickAt(p)
				if from.status == goal.Completed {
					if state.Open {
						t.Fatal("clear did not dismiss the panel")
					}
				} else if !h.MustFind(to.action).Contains(p) {
					t.Fatal("replacement outside the click location")
				}
				h.ClickCount(p, 2)
				if calls != 1 {
					t.Fatalf("repeat activated the replacement, calls=%d", calls)
				}
				if !state.Open {
					h.MustClick("Goal")
				}
				h.MustClick(to.action)
				if calls != 2 {
					t.Fatal("fresh click rejected")
				}
			})
		}
	}
}

func TestGoalPauseRepeatDoesNotCancel(t *testing.T) {
	var state goal.State
	status := ui.NewSignal(goal.Active)
	canceled := false
	h := testkit.NewDeferred(t, func() {
		goal.Popover(&state, goal.Options{
			Status: status.Get, OnPause: func() { status.Set(goal.Paused) }, OnCancel: func() { canceled = true },
		})
	}, 640, 480)
	h.MustClick("Goal")
	p := h.MustFind("Pause").Center()
	h.ClickAt(p)
	if !h.MustFind("Cancel goal").Contains(p) {
		t.Fatal("cancel did not move into the pause slot")
	}
	h.ClickCount(p, 2)
	if canceled || !state.Open {
		t.Fatal("repeat canceled the paused goal")
	}
	h.ClickAt(p)
	if !canceled {
		t.Fatal("fresh click did not cancel the goal")
	}
}
