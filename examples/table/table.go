// Package tableexamples contains canonical, compilable Mila UI data table usage examples.
package tableexamples

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
)

// Project is one host-owned row for sortable and column-visibility table examples.
type Project struct {
	ID, Name, Owner, Status string
	Due, Score              int
}

// Model holds host-owned state for sortable and column-visibility table examples.
type Model struct {
	Selected     *ui.Set[string]
	Sort         *ui.Signal[ui.SortOrder]
	Layout       *ui.Signal[ui.TableLayout]
	Hidden       *ui.Set[string]
	ColumnsOpen  *ui.Signal[bool]
	ColumnLayout table.ColumnLayout
}

// Table01 demonstrates a sortable multi-select data table with tri-state header and row checkboxes.
//
//mila:example Table-01
func Table01(
	model *Model,
	sourceRows []Project,
	compareProjects func(a, b Project, order ui.SortOrder) int,
	renderProjectCellByID func(row Project, columnID string),
) {
	// Retain model.Selected, model.Sort, and model.Layout on the owning model.
	// To restore the supplied row order, call model.Sort.Set(ui.SortOrder{}).
	items := ui.NewMemoFunc(func() []Project {
		order := model.Sort.Get()
		rows := slices.Clone(sourceRows)
		if order.Column != "" {
			slices.SortStableFunc(rows, func(a, b Project) int {
				return compareProjects(a, b, order)
			})
		}
		return rows
	}, nil)
	columns := []ui.TableColumn{
		{ID: "selection", Width: 48, Fixed: true},
		{ID: "name", Title: "Project", MinWidth: 168, Sortable: true},
		{ID: "owner", Title: "Owner", Width: 140, Sortable: true},
		{ID: "status", Title: "Status", Width: 96},
		{ID: "due", Title: "Due", Width: 88, Sortable: true},
		{ID: "score", Title: "Score", Width: 76, Align: style.End, Sortable: true},
	}
	headerCell := func(_ ui.Element, col int) {
		if columns[col].ID != "selection" {
			return
		}
		all := ui.NewMemo(func() ui.CheckState {
			rows := items.Get()
			checked := 0
			for _, row := range rows {
				if model.Selected.Has(row.ID) {
					checked++
				}
			}
			if checked == 0 {
				return ui.CheckOff
			}
			if checked == len(rows) {
				return ui.CheckOn
			}
			return ui.CheckMixed
		})
		allState := ui.NewSignal(ui.Untrack(all.Get)).OwnedWrite()
		ui.Watch(all.Get, func(v, _ ui.CheckState) { allState.Set(v) })
		checkbox.TriState(allState, checkbox.Options{
			Label:     prop.Str("Select all projects"),
			HideLabel: true,
		}).Disabled(func() bool { return len(items.Get()) == 0 }).Style(style.Height(28)).OnClick(func() {
			on := all.Peek() != ui.CheckOn
			for _, row := range items.Peek() {
				model.Selected.Set(row.ID, on)
			}
		})
	}
	table.Table(items.Get, func(row Project) string { return row.ID }, columns, func(row Project, col int) {
		if columns[col].ID == "selection" {
			checked := ui.NewMemo(func() ui.CheckState {
				if model.Selected.Has(row.ID) {
					return ui.CheckOn
				}
				return ui.CheckOff
			})
			rowState := ui.NewSignal(ui.Untrack(checked.Get)).OwnedWrite()
			ui.Watch(checked.Get, func(v, _ ui.CheckState) { rowState.Set(v) })
			checkbox.TriState(rowState, checkbox.Options{
				Label:     prop.Str("Select " + row.Name),
				HideLabel: true,
			}).OnClick(func() { model.Selected.Toggle(row.ID) })
			return
		}
		renderProjectCellByID(row, columns[col].ID)
	}, table.Options{
		HeaderCell:      headerCell,
		Sort:            model.Sort,
		Layout:          model.Layout,
		Label:           prop.Str("Project health"),
		SubtleSelection: prop.True,
	}).RowLabel(func(row Project) string { return row.Name }).SelectMany(model.Selected).KeepOffset(true).Style(style.Height(336))
}

// Table02 demonstrates a sortable data table with column visibility toggles projected through table.ColumnLayout.
//
//mila:example Table-02
func Table02(
	model *Model,
	sourceRows []Project,
	compareProjects func(a, b Project, order ui.SortOrder) int,
	renderProjectCellByID func(row Project, columnID string),
) {
	// Retain model.Selected, model.Sort, model.Layout, model.Hidden, model.ColumnsOpen,
	// and model.ColumnLayout on the owning model.
	items := ui.NewMemoFunc(func() []Project {
		order := model.Sort.Get()
		rows := slices.Clone(sourceRows)
		if order.Column != "" {
			slices.SortStableFunc(rows, func(a, b Project) int {
				return compareProjects(a, b, order)
			})
		}
		return rows
	}, nil)
	columns := [...]ui.TableColumn{
		{ID: "selection", Width: 48, Fixed: true},
		{ID: "name", Title: "Project", MinWidth: 168, Sortable: true},
		{ID: "owner", Title: "Owner", Width: 140, Sortable: true},
		{ID: "status", Title: "Status", Width: 96},
		{ID: "due", Title: "Due", Width: 88, Sortable: true},
		{ID: "score", Title: "Score", Width: 76, Align: style.End, Sortable: true},
	}
	catalog := columns[:]
	build := func(visible []ui.TableColumn) {
		headerCell := func(_ ui.Element, col int) {
			if visible[col].ID != "selection" {
				return
			}
			all := ui.NewMemo(func() ui.CheckState {
				rows := items.Get()
				checked := 0
				for _, row := range rows {
					if model.Selected.Has(row.ID) {
						checked++
					}
				}
				if checked == 0 {
					return ui.CheckOff
				}
				if checked == len(rows) {
					return ui.CheckOn
				}
				return ui.CheckMixed
			})
			allState := ui.NewSignal(ui.Untrack(all.Get)).OwnedWrite()
			ui.Watch(all.Get, func(v, _ ui.CheckState) { allState.Set(v) })
			checkbox.TriState(allState, checkbox.Options{
				Label:     prop.Str("Select all projects"),
				HideLabel: true,
			}).Disabled(func() bool { return len(items.Get()) == 0 }).Style(style.Height(28)).OnClick(func() {
				on := all.Peek() != ui.CheckOn
				for _, row := range items.Peek() {
					model.Selected.Set(row.ID, on)
				}
			})
		}
		table.Table(items.Get, func(row Project) string { return row.ID }, visible, func(row Project, col int) {
			if visible[col].ID == "selection" {
				checked := ui.NewMemo(func() ui.CheckState {
					if model.Selected.Has(row.ID) {
						return ui.CheckOn
					}
					return ui.CheckOff
				})
				rowState := ui.NewSignal(ui.Untrack(checked.Get)).OwnedWrite()
				ui.Watch(checked.Get, func(v, _ ui.CheckState) { rowState.Set(v) })
				checkbox.TriState(rowState, checkbox.Options{
					Label:     prop.Str("Select " + row.Name),
					HideLabel: true,
				}).OnClick(func() { model.Selected.Toggle(row.ID) })
				return
			}
			renderProjectCellByID(row, visible[col].ID)
		}, table.Options{
			HeaderCell:      headerCell,
			Sort:            model.Sort,
			Layout:          model.Layout,
			Label:           prop.Str("Project health"),
			SubtleSelection: prop.True,
		}).RowLabel(func(row Project) string { return row.Name }).SelectMany(model.Selected).KeepOffset(true).Style(style.Height(336))
	}

	checked := make(map[string]*ui.Signal[bool], len(catalog))
	menuItems := make([]menu.Entry, 0, len(catalog))
	for _, col := range catalog {
		id := col.ID
		on := ui.NewSignal(!model.Hidden.PeekHas(id))
		ui.Watch(func() bool { return model.Hidden.Has(id) }, func(hide, _ bool) { on.Set(!hide) })
		checked[id] = on
		required := id == "selection" || id == "name"
		label, description := col.Title, ""
		if id == "selection" {
			label = "Row selection"
		}
		if required {
			description = "Required, always visible"
		}
		menuItems = append(menuItems, menu.Entry{
			ID: id, Label: label, Description: description,
			Checked: on, Disabled: required, KeepOpen: true,
		})
	}
	menu.DropdownMenu(model.ColumnsOpen, []menu.MenuGroup{
		{ID: "fields", Items: menuItems},
		{ID: "defaults", Items: []menu.Entry{{
			ID: "restore-default-columns", Label: "Restore default visible columns", KeepOpen: true,
		}}},
	}, menu.Options{
		Label:     prop.Str("Columns"),
		Placement: menu.BelowEnd,
		Trigger:   button.Options{Style: button.Style{Size: button.Small}},
		OnAction: func(id string) {
			if id == "restore-default-columns" {
				model.Hidden.Clear()
			} else if id != "selection" && id != "name" {
				model.Hidden.Set(id, !checked[id].Peek())
			}
		},
	})
	ui.Show(func() bool { return model.Sort.Get().Column != "" }, func() {
		ui.Text(func() string {
			order := model.Sort.Get()
			label := order.Column
			for _, col := range catalog {
				if col.ID == order.Column {
					label = col.Title
				}
			}
			direction := "Ascending"
			if order.Descending {
				direction = "Descending"
			}
			if model.Hidden.Has(order.Column) {
				label += " (hidden)"
			}
			return "Sorted by " + label + " · " + direction
		}).Role(ui.RoleStatus)
	})
	ui.WatchFunc(model.Layout.Get, func(next, _ ui.TableLayout) {
		model.ColumnLayout.Project(&next, catalog, nil)
		model.Layout.Set(next)
	}, ui.TableLayout.Equal)
	ui.DynamicOn(func() [len(columns)]bool {
		var mask [len(columns)]bool
		for i, col := range catalog {
			mask[i] = model.Hidden.Has(col.ID)
		}
		return mask
	}, func(mask [len(columns)]bool) {
		omit := map[string]bool{}
		for i, hide := range mask {
			if hide {
				omit[catalog[i].ID] = true
			}
		}
		current := model.Layout.Peek()
		build(model.ColumnLayout.Project(&current, catalog, omit))
	})
}
