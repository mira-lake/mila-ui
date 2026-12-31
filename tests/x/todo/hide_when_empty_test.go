package todo_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/goal"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
	"github.com/mira-lake/mila-ui/x/todo"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestPopoverHideWhenEmpty(t *testing.T) {
	st := todo.NewState()
	st.SetOpen(true)
	items := ui.NewSignalFunc([]todo.Item(nil), nil)
	loading := ui.NewSignal(false)
	hidden, disabled := ui.NewSignal(false), ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("Before")
			todo.Popover(st, items, todo.Options{HideWhenEmpty: true, Loading: loading.Get}).
				Style(s.Margin(3)).Hidden(hidden).Disabled(disabled)
			ui.Button("After")
		})
	}, testkit.WithSize(560, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	checkHidden := func() {
		t.Helper()
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleButton, "Todos"); ok || st.IsOpen() {
			t.Fatal("hidden plan retained its trigger or popup")
		}
		before := h.MustAccessByRole(ui.RoleButton, "Before").Bounds
		after := h.MustAccessByRole(ui.RoleButton, "After").Bounds
		if gap := after.X - before.X - before.W; gap != 8 {
			t.Fatalf("hidden plan left a gap of %v, want 8", gap)
		}
	}
	checkHidden()
	st.SetOpen(true)
	checkHidden()
	loading.Set(true)
	checkHidden()
	plan := []todo.Item{{ID: "step", Title: "Check layout", Status: todo.InProgress}}
	items.Set(plan)
	h.Frame()
	if st.IsOpen() {
		t.Fatal("opening an empty plan queued a popup for the next update")
	}
	h.MustClickRole(ui.RoleButton, "Todos")
	h.MustAccessByRole(ui.RolePopup, "Todos")
	if !h.HasText("Updating plan…") {
		t.Fatal("loading plan lost its update announcement")
	}
	loading.Set(false)
	items.Set([]todo.Item{{ID: "step", Title: "Check layout", Status: todo.Completed}})
	h.Frame()
	h.MustAccessByRole(ui.RoleButton, "All done")
	h.MustAccessByRole(ui.RolePopup, "All done")
	h.MustFocus("Close todos")
	items.Set(nil)
	checkHidden()
	if _, ok := h.AccessByRole(ui.RolePopup, "All done"); ok {
		t.Fatal("clearing a completed plan left its panel visible")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Before") && !h.Focused("After") {
		t.Fatal("focus stayed inside the cleared plan")
	}
	items.Set(plan)
	h.Frame()
	h.MustFocus("Todos")
	if st.IsOpen() {
		t.Fatal("restoring items reopened the popup")
	}
	items.Set(nil)
	checkHidden()
	h.Key(0, ui.KeyTab)
	if !h.Focused("Before") && !h.Focused("After") {
		t.Fatal("focus stayed on the hidden trigger")
	}

	disabled.Set(true)
	hidden.Set(true)
	items.Set(plan)
	checkHidden()
	hidden.Set(false)
	h.Frame()
	trigger := h.MustAccessByRole(ui.RoleButton, "Todos")
	h.ClickAt(trigger.Bounds.Center())
	if !trigger.Disabled || st.IsOpen() {
		t.Fatal("a plan that appeared while disabled allowed interaction")
	}
}

func TestPopoverWorkingBarLayout(t *testing.T) {
	var plan todo.State
	var target goal.State
	var tasks taskmonitor.State
	items := ui.NewSignalFunc([]todo.Item(nil), nil)
	const status = "Working · 12s"
	data := working.BarData{Visible: true, Status: status, Snapshot: working.MetricsSnapshot{
		Metrics: []working.Metric{{ID: working.MetricIDTotal, Label: "Total", Value: "24.8k", Known: true}},
	}}
	h := testkit.New(t, func() {
		working.Bar(func() working.BarData { return data }, working.BarOptions{
			Trailing: func() {
				todo.Popover(&plan, items, todo.Options{HideCount: true, HideWhenEmpty: true})
				goal.Popover(&target, goal.Options{Status: func() goal.Status { return goal.Active }})
				taskmonitor.Popover(&tasks, []taskmonitor.Task{
					{ID: "build", Title: "Build", Status: taskmonitor.TaskRunning},
				}, taskmonitor.Options{Title: prop.Str("Tasks"), HideWhenEmpty: true})
				button.IconButton("Stop", icons.Square(), button.Style{Size: button.Compact})
			},
		})
	}, testkit.WithSize(720, 200), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	positions := func() [4]ui.Rect {
		h.SettleFrames(5)
		return [4]ui.Rect{
			h.MustAccessByRole(ui.RoleStatus, status).Bounds,
			h.MustAccessByRole(ui.RoleButton, "Goal").Bounds,
			h.MustAccessByRole(ui.RoleButton, "Tasks").Bounds,
			h.MustAccessByRole(ui.RoleButton, "Stop").Bounds,
		}
	}
	before := positions()
	if _, ok := h.AccessByRole(ui.RoleButton, "Todos"); ok {
		t.Fatal("empty plan appeared in the status bar")
	}
	metric := h.MustFind("24.8k")
	items.Set([]todo.Item{{ID: "step", Title: "Check layout"}})
	withPlan := positions()
	trigger := h.MustAccessByRole(ui.RoleButton, "Todos").Bounds
	if trigger.W != 24 || trigger.X+trigger.W > before[1].X {
		t.Fatalf("expected a compact plan before the goal, got %v", trigger)
	}
	// The metric strip is right-aligned against the first trailing control.
	// It can reflow by the added control and gap, but must stay readable.
	if r := h.MustFind("24.8k"); r.W != metric.W || r.Y != metric.Y || r.X < metric.X-(before[1].X-trigger.X) {
		t.Errorf("metric moved beyond the inserted control: %v -> %v", metric, r)
	}
	items.Set(nil)
	after := positions()
	if r := h.MustFind("24.8k"); r != metric {
		t.Errorf("removing the plan did not restore the metric: %v -> %v", metric, r)
	}
	for i, name := range []string{"status", "goal", "tasks", "stop"} {
		if before[i] != withPlan[i] || before[i] != after[i] {
			t.Errorf("%s moved: %v -> %v -> %v", name, before[i], withPlan[i], after[i])
		}
	}
}
