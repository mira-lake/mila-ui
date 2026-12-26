package todo_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/todo"
)

func TestTodoZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	todos := ui.NewSignalFunc([]todo.Item{
		{ID: "td1", Title: "Review specs", Status: todo.Completed},
		{ID: "td2", Title: "Publish notes", Status: todo.Pending},
	}, nil)
	todoState := todo.NewState()
	t.Cleanup(todoState.Dismiss)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					todo.List(todos, todo.Options{
						Title: prop.Str("Plan"),
					}).Key("todo-list-idle")

					todo.Rail(todos).Key("todo-rail-idle")

					todo.Popover(todoState, todos, todo.Options{
						Title: prop.Str("Tasks"),
					}).Key("todo-popover-idle")
				})
			})
		})
	}, testkit.WithSize(500, 540))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open popover, update state, settle, and re-verify zero idle repaints.
	todoState.SetOpen(true)
	todos.Set([]todo.Item{
		{ID: "td1", Title: "Review specs", Status: todo.Completed},
		{ID: "td2", Title: "Publish notes", Status: todo.Completed},
	})
	h.Frame()
	testkit.Settle(t, h, 120)
	if !todoState.IsOpen() || !h.HasText("2 / 2") {
		t.Fatalf("todo interaction failed: open=%t texts=%v", todoState.IsOpen(), h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Unmount while popover is open.
	testkit.AssertCleanUnmount(t, h, mounted)
	todoState.Dismiss()
}

func TestTodoInProgressCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	todos := ui.NewSignalFunc([]todo.Item{
		{ID: "td1", Title: "Sync", ActiveTitle: "Syncing", Status: todo.InProgress},
	}, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				todo.List(todos, todo.Options{
					Title: prop.Str("Active todos"),
				}).Key("active-todos")
			})
		})
	}, testkit.WithSize(420, 240))

	// Step several frames while running markers animate, then unmount cleanly.
	h.SettleFrames(10)
	testkit.AssertCleanUnmount(t, h, mounted)
}
