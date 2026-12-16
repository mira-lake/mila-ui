// Package todoexamples contains canonical, compilable Mila UI AI todo popover usage examples.
package todoexamples

import (
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// TodoList01 demonstrates an AI todo popover bound to host-owned checklist state.
//
//mila:example TodoList-01
func TodoList01(todoPopup *checklist.TodoState) {
	// Keep todoPopup (*checklist.TodoState) on the window model and call todoPopup.Dismiss() to close the popover.
	checklist.TodoPopover(todoPopup, []checklist.TodoItem{
		{ID: "inspect", Title: "Inspect the current interface", ActiveTitle: "Inspecting the current interface", Status: checklist.TodoCompleted},
		{ID: "layout", Title: "Adjust layout and spacing", ActiveTitle: "Adjusting layout and spacing", Status: checklist.TodoInProgress},
		{ID: "keyboard", Title: "Verify keyboard interactions", ActiveTitle: "Verifying keyboard interactions", Status: checklist.TodoPending},
		{ID: "verify", Title: "Run regression checks", ActiveTitle: "Running regression checks", Status: checklist.TodoPending},
		{ID: "deliver", Title: "Prepare delivery notes", ActiveTitle: "Preparing delivery notes", Status: checklist.TodoPending},
	}, checklist.TodoOptions{Loading: prop.Flag(false)})
}
