package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func (f *tableFamily) columnsDemo(preview, module bool) *tableDemo {
	target := &f.ColumnsForm
	if preview {
		target = &f.ColumnsPreview
	} else if module {
		target = &f.ColumnsModule
	}
	if *target == nil {
		*target = newTableDemo()
		(*target).Managed = true
	}
	return *target
}

func renderColumnMenu(d *tableDemo, catalog []ui.TableColumn) {
	c := ui.Current()
	checked := make(map[string]*ui.Signal[bool], len(catalog))
	items := make([]menu.Entry, 0, len(catalog))
	for _, col := range catalog {
		id := col.ID
		on := ui.NewSignal(!d.Hidden.PeekHas(id))
		ui.Watch(func() bool { return d.Hidden.Has(id) }, func(hidden, _ bool) { on.Set(!hidden) })
		checked[id] = on
		required := id == "selection" || id == "name"
		label := col.Title
		if id == "selection" {
			label = tableCopy(c.Locale(), "SelectionColumn")
		}
		description := ""
		if required {
			description = tableCopy(c.Locale(), "RequiredColumn")
		}
		items = append(items, menu.Entry{ID: id, Label: label, Description: description, Checked: on, Disabled: required, KeepOpen: true})
	}

	menu.DropdownMenu(d.ColumnsOpen, []menu.MenuGroup{{ID: "fields", Items: items}, {ID: "defaults", Items: []menu.Entry{{ID: "restore-default-columns", Label: tableCopy(c.Locale(), "RestoreColumns"), KeepOpen: true}}}}, menu.Options{
		Label: prop.Str(tableCopy(c.Locale(), "Columns")), Placement: menu.MenuBelowEnd,
		Trigger: button.Options{Style: button.Style{Size: button.Small}},
		OnAction: func(id string) {
			// Consume the menu's updated bool; do not toggle it again.
			if id == "restore-default-columns" {
				d.Hidden.Clear() // Host defaults: all six fields visible.
			} else if id != "selection" && id != "name" {
				d.Hidden.Set(id, !checked[id].Peek())
			}
		},
	})
}

func (s *State) tableColumnsSections() documentDetail {
	return s.tableSectionsFor(s.Tables.columnsDemo(false, s.Browser.ModuleStageOnly))
}

func tableColumnsCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 460, ID: "table-columns", Name: galleryText("zh-Hans", "catalog_table_columns_name"), ShortName: galleryText("zh-Hans", "catalog_table_columns_name"), Purpose: galleryText("zh-Hans", "catalog_table_columns_purpose"), NavigationGroup: "基础控件", NavigationModule: "表格", Category: "数据展示", Topic: "table", Guide: "table", sourceFile: "table_columns.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.tableColumnsSections(), size.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.tableColumnsSections() }}
}

// columnSettingsUsage shares the table builder with the plain presentation.
const columnSettingsUsage = `var columnLayout table.ColumnLayout
hidden := ui.NewSet[string]()
columnsOpen := ui.NewSignal(false)
catalog := columns[:]
checked := map[string]*ui.Signal[bool]{}
menuItems := []menu.Entry{}
for _, col := range catalog {
    on := ui.NewSignal(true)
    checked[col.ID] = on
    required := col.ID == "selection" || col.ID == "name"
    label, description := col.Title, ""
    if col.ID == "selection" { label = "Row selection" }
    if required { description = "Required, always visible" }
    menuItems = append(menuItems, menu.Entry{
        ID: col.ID, Label: label, Description: description,
        Checked: on, Disabled: required, KeepOpen: true,
    })
}

menu.DropdownMenu(columnsOpen, []menu.MenuGroup{
    {ID: "fields", Items: menuItems},
    {ID: "defaults", Items: []menu.Entry{{
        ID: "restore-default-columns", Label: "Restore default visible columns", KeepOpen: true,
    }}},
}, menu.Options{
    Label: prop.Str("Columns"), Placement: menu.MenuBelowEnd,
    Trigger: button.Options{Style: button.Style{Size: button.Small}},
    OnAction: func(id string) {
        if id == "restore-default-columns" {
            for _, on := range checked { on.Set(true) }
            hidden.Clear()
        } else if id != "selection" && id != "name" {
            hidden.Set(id, !checked[id].Peek())
        }
    },
})
ui.Show(func() bool { return sort.Get().Column != "" }, func() {
    ui.Text(func() string {
        order := sort.Get()
        label := order.Column
        for _, col := range catalog { if col.ID == order.Column { label = col.Title } }
        direction := "Ascending"
        if order.Descending { direction = "Descending" }
        if hidden.Has(order.Column) { label += " (hidden)" }
        return "Sorted by " + label + " · " + direction
    }).Role(ui.RoleStatus)
})
ui.WatchFunc(layout.Get, func(next, _ ui.TableLayout) {
    columnLayout.Project(&next, catalog, nil)
    layout.Set(next)
}, ui.TableLayout.Equal)
ui.DynamicOn(func() [len(columns)]bool {
    var mask [len(columns)]bool
    for i, col := range catalog { mask[i] = hidden.Has(col.ID) }
    return mask
}, func(mask [len(columns)]bool) {
    omit := map[string]bool{}
    for i, hide := range mask { if hide { omit[catalog[i].ID] = true } }
    current := layout.Peek()
    build(columnLayout.Project(&current, catalog, omit))
})`
