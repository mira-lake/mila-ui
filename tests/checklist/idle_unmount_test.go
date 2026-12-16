package checklist_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestChecklistZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	tasks := ui.NewSignalFunc([]checklist.TaskChecklistItem{
		{ID: "t1", Title: "Prepare build", State: status.Done},
		{ID: "t2", Title: "Verify artifacts", Detail: "Check hashes", ActionLabel: "Inspect", State: status.Pending},
	}, nil)
	todos := ui.NewSignalFunc([]checklist.TodoItem{
		{ID: "td1", Title: "Review specs", Status: checklist.TodoCompleted},
		{ID: "td2", Title: "Publish notes", Status: checklist.TodoPending},
	}, nil)
	todoState := checklist.NewTodoState()
	t.Cleanup(todoState.Dismiss)

	actionHits := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					checklist.TaskChecklist(tasks, checklist.TaskChecklistOptions{
						Title:       prop.Str("Release checklist"),
						ShowSummary: true,
						OnAction:    func(string) { actionHits++ },
					}).Key("task-checklist-idle")

					checklist.TodoList(todos, checklist.TodoOptions{
						Title: prop.Str("Plan"),
					}).Key("todo-list-idle")

					checklist.TodoRail(todos).Key("todo-rail-idle")

					checklist.TodoPopover(todoState, todos, checklist.TodoOptions{
						Title: prop.Str("Tasks"),
					}).Key("todo-popover-idle")
				})
			})
		})
	}, testkit.WithSize(500, 540))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Trigger item action, open TodoPopover, update state, settle, and re-verify zero idle repaints.
	h.MustClick("Inspect")
	todoState.SetOpen(true)
	todos.Set([]checklist.TodoItem{
		{ID: "td1", Title: "Review specs", Status: checklist.TodoCompleted},
		{ID: "td2", Title: "Publish notes", Status: checklist.TodoCompleted},
	})
	h.Frame()
	testkit.Settle(t, h, 120)
	if actionHits != 1 || !todoState.IsOpen() || !h.HasText("2 / 2") {
		t.Fatalf("checklist interaction failed: hits=%d open=%t texts=%v", actionHits, todoState.IsOpen(), h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Unmount while TodoPopover is open.
	testkit.AssertCleanUnmount(t, h, mounted)
	todoState.Dismiss()
}

func TestChecklistInProgressCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	todos := ui.NewSignalFunc([]checklist.TodoItem{
		{ID: "td1", Title: "Sync", ActiveTitle: "Syncing", Status: checklist.TodoInProgress},
	}, nil)
	tasks := ui.NewSignalFunc([]checklist.TaskChecklistItem{
		{ID: "t1", Title: "Running step", State: status.Running},
	}, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				checklist.TaskChecklist(tasks, checklist.TaskChecklistOptions{
					Title: prop.Str("Active tasks"),
				}).Key("active-checklist")
				checklist.TodoList(todos, checklist.TodoOptions{
					Title: prop.Str("Active todos"),
				}).Key("active-todos")
			})
		})
	}, testkit.WithSize(420, 320))

	// Step several frames while running markers animate, then unmount cleanly.
	h.SettleFrames(10)
	testkit.AssertCleanUnmount(t, h, mounted)
}
