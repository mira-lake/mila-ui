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
//mila:example SelectionToolbar-01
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

	// Floating selection bar inside a bounded scrollable container.
	floatingOptions := options
	floatingOptions.Floating = true
	barHeight := ui.NewSignal(float32(0))
	bottomInset := func() float32 {
		h := barHeight.Get()
		if model.Selection.Len() > 0 || h > 0 {
			return 12 + max(h, 40) + 16
		}
		return 12
	}
	ui.Box().Style(style.Width(style.Fill), style.Height(386), style.Overflow(style.Clip)).Children(func() {
		ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Padding(12), style.PaddingBottom(bottomInset)).Children(renderTable)
		})
		ui.Box().Style(style.Position(style.Absolute), style.Left(12), style.Right(12), style.Bottom(12), style.Align(style.Center)).
			Children(func() {
				size := selectionbar.Bar(selectedCount, actions, floatingOptions).Key("floating-selection-bar").Size()
				ui.Watch(size.Get, func(next, _ ui.Size) { barHeight.Set(next.Height) })
			})
	})
}
