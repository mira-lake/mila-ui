// Package todoexamples contains canonical, compilable Mila UI AI todo popover usage examples.
package todoexamples

import (
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/todo"
)

// TodoList01 demonstrates an AI todo popover bound to host-owned plan state.
//
//mila:example TodoList-01
func TodoList01(todoPopup *todo.State) {
	// Keep todoPopup (*todo.State) on the window model and call todoPopup.Dismiss() to close the popover.
	todo.Popover(todoPopup, []todo.Item{
		{ID: "inspect", Title: "Inspect the current interface", ActiveTitle: "Inspecting the current interface", Status: todo.Completed},
		{ID: "layout", Title: "Adjust layout and spacing", ActiveTitle: "Adjusting layout and spacing", Status: todo.InProgress},
		{ID: "keyboard", Title: "Verify keyboard interactions", ActiveTitle: "Verifying keyboard interactions", Status: todo.Pending},
		{ID: "verify", Title: "Run regression checks", ActiveTitle: "Running regression checks", Status: todo.Pending},
		{ID: "deliver", Title: "Prepare delivery notes", ActiveTitle: "Preparing delivery notes", Status: todo.Pending},
	}, todo.Options{Loading: prop.Flag(false)})
}
