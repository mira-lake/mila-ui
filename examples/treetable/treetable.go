// Package treetableexamples contains canonical, compilable Mila UI tree table usage examples.
package treetableexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

// TreeTable01 demonstrates a sortable hierarchical resource tree table.
//
//mila:example TreeTable-01
func TreeTable01(
	model *treetable.State,
	renderResourceCell func(id string, col int),
	compareResourceValues func(column, leftID, rightID string) int,
) {
	// Initialize model once per owning window with treetable.NewTreeTableState(rows),
	// expand initial branches via model.SetExpanded("platform", true), and call
	// model.Close() on permanent disposal.
	columns := []ui.TableColumn{
		{ID: "name", Title: "Name", MinWidth: 300, Sortable: true},
		{ID: "owner", Title: "Owner", Width: 140, Sortable: true},
		{ID: "resources", Title: "Resources", Width: 110, Align: style.End, Sortable: true},
		{ID: "monthly", Title: "Monthly", Width: 130, Align: style.End, Sortable: true},
	}
	treetable.TreeTable(model, columns, renderResourceCell, treetable.Options{
		Label:   prop.Str("Resources"),
		Compare: compareResourceValues, // column ID, left row ID, right row ID; ascending
	}).Style(style.Height(480))
	// When data used by Compare changes, call model.ReplaceRows(currentKnownHierarchy).
	// Restore supplied sibling order with model.SetSort(ui.SortOrder{}).
}

// TreeTable02 demonstrates a hierarchical tree table with cascading branch and leaf checkboxes.
//
//mila:example TreeTable-02
func TreeTable02(
	model *treetable.State,
	renderResourceCell func(id string, col int),
	compareResourceValues func(column, leftID, rightID string) int,
) {
	// Initialize model once per owning window with treetable.NewTreeTableState(rows),
	// expand initial branches via model.SetExpanded("platform", true), and call
	// model.Close() on permanent disposal.
	columns := []ui.TableColumn{
		{ID: "name", Title: "Name", MinWidth: 300, Sortable: true},
		{ID: "owner", Title: "Owner", Width: 140, Sortable: true},
		{ID: "resources", Title: "Resources", Width: 110, Align: style.End, Sortable: true},
		{ID: "monthly", Title: "Monthly", Width: 130, Align: style.End, Sortable: true},
	}
	treetable.TreeTable(model, columns, renderResourceCell, treetable.Options{
		Label:      prop.Str("Resources"),
		Selectable: prop.True, // CheckState / SetChecked / SetAllChecked use original IDs
		Compare:    compareResourceValues,
	}).Style(style.Height(480))
	// Use model.CheckedLeafIDs() for exact leaf totals; restore order via model.SetSort(ui.SortOrder{}).
}

// TreeTable03 demonstrates a selectable tree table that loads branch children asynchronously via OnLoad.
//
//mila:example TreeTable-03
func TreeTable03(
	model *treetable.State,
	renderResourceCell func(id string, col int),
	compareResourceValues func(column, leftID, rightID string) int,
	loadChildren func(treetable.TreeTableRequest),
) {
	// Initialize model once per owning window with treetable.NewTreeTableState(rows),
	// mark unloaded branches with HasChildren: true, and call model.Close() on permanent disposal.
	columns := []ui.TableColumn{
		{ID: "name", Title: "Name", MinWidth: 300, Sortable: true},
		{ID: "owner", Title: "Owner", Width: 140, Sortable: true},
		{ID: "resources", Title: "Resources", Width: 110, Align: style.End, Sortable: true},
		{ID: "monthly", Title: "Monthly", Width: 130, Align: style.End, Sortable: true},
	}
	treetable.TreeTable(model, columns, renderResourceCell, treetable.Options{
		Label:      prop.Str("Resources"),
		Selectable: prop.True,
		OnLoad:     loadChildren, // publish reply via model.ReceiveChildren on Window.Update
		Compare:    compareResourceValues,
	}).Style(style.Height(480))
	// Use model.CheckedLeafIDs() for known totals and model.PendingBranchIDs() to disclose unloaded branches.
}
