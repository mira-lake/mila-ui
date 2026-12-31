// Package selectiontoolbarexamples contains canonical, compilable Mila UI selection toolbar usage examples.
package selectiontoolbarexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
)

// Model holds host-owned selection state for selection toolbar examples.
type Model struct {
	Total     *ui.Signal[int]
	Selection *ui.Set[string]
}

// SelectionToolbar01 demonstrates embedded and floating selection bars driven by host-owned selection state.
//
//mila:example SelectionBar-01
func SelectionToolbar01(
	model *Model,
	tableFocus *ui.Element,
	allReviewed func() bool,
	archiveSelected, markReviewed, deleteSelected, renderTable func(),
) {
	// Initialize model.Total and model.Selection on the owning model.
	selectedCount := ui.NewSignal(ui.Untrack(model.Selection.Len))
	ui.Watch(model.Selection.Len, func(n, _ int) { selectedCount.Set(n) })
	actions := func() []selectionbar.Action {
		return []selectionbar.Action{
			{ID: "archive", Label: "Archive", Icon: icons.Archive(), OnClick: archiveSelected},
			{ID: "review", Label: "Mark reviewed", Icon: icons.CheckCheck(), Disabled: allReviewed(), OnClick: markReviewed},
			{ID: "delete", Label: "Delete", Icon: icons.Trash2(), Destructive: true, OnClick: deleteSelected},
		}
	}
	options := selectionbar.Options{
		Total:       model.Total.Get,
		Noun:        prop.Str("project"),
		NounPlural:  prop.Str("projects"),
		OnClear:     func() { model.Selection.Clear() },
		ReturnFocus: tableFocus,
	}

	// Embedded selection bar: place after the table; takes no space while nothing is selected.
	selectionbar.Bar(selectedCount, actions, options)

	// Keep the scrolling table above the floating actions so a second
	// click on a row cannot land on a newly visible action.
	floatingOptions := options
	floatingOptions.Floating = true
	ui.Column().Style(style.Width(style.Fill), style.MinHeight(296), style.Padding(12), style.Gap(12)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(216)).Children(renderTable)
		ui.Column().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
			selectionbar.Bar(selectedCount, actions, floatingOptions).Key("floating-selection-bar")
		})
	})
}
