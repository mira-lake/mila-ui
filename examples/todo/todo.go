// Package todoexamples shows how to mount status bar entries together.
package todoexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/x/goal"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
	"github.com/mira-lake/mila-ui/x/todo"
	"github.com/mira-lake/mila-ui/x/working"
)

// TodoList01 demonstrates independent plan, goal and background task entries.
//
//mila:example StatusEntry-01
func TodoList01(todoPopup *todo.State) {
	// Keep todoPopup (*todo.State) and the other popup states on the window model.
	var target goal.State
	var monitor taskmonitor.State
	status := ui.NewSignal(goal.Active)
	clear := func() { status.Set(goal.Inactive) }
	plan := ui.NewSignalFunc([]todo.Item{
		{ID: "inspect", Title: "Inspect the current interface", Status: todo.Completed},
		{ID: "layout", Title: "Adjust layout and spacing", ActiveTitle: "Adjusting layout and spacing", Status: todo.InProgress},
		{ID: "verify", Title: "Verify keyboard interactions", Status: todo.Pending},
	}, nil)
	jobs := ui.NewSignalFunc([]taskmonitor.Task{{ID: "build", Title: "Build preview", Status: taskmonitor.TaskRunning}}, nil)
	phase := ui.NewSignal(working.ExecutionWorking)
	working.Bar(func() working.BarData {
		return working.BarData{Visible: true, Execution: phase.Get(), Snapshot: working.MetricsSnapshot{Metrics: []working.Metric{
			{ID: working.MetricIDElapsed, Label: "Elapsed", Value: "12s", Known: true},
			{ID: working.MetricIDTotal, Label: "Total", Value: "24.8k", Known: true},
		}}}
	}, working.BarOptions{Trailing: func() {
		todo.Popover(todoPopup, plan, todo.Options{HideCount: true, HideWhenEmpty: true})
		goal.Popover(&target, goal.Options{
			Status: status.Get, OnPause: func() { status.Set(goal.Paused) },
			OnResume: func() { status.Set(goal.Active) }, OnCancel: clear, OnClear: clear,
		})
		taskmonitor.Popover(&monitor, jobs, taskmonitor.Options{HideWhenEmpty: true})
		button.IconButton("Stop", icons.Square(), button.Style{Size: button.Compact, Variant: button.Quiet}).
			Disabled(func() bool { return phase.Get() == working.ExecutionStopped }).
			OnClick(func() { phase.Set(working.ExecutionStopped) })
	}})
}
