package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/menu"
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

func renderColumnMenu(d *tableDemo, readCatalog func(string) []ui.TableColumn) {
	c := ui.Current()
	baseCatalog := readCatalog("en")
	checked := make(map[string]*ui.Signal[bool], len(baseCatalog))
	for _, col := range baseCatalog {
		id := col.ID
		on := ui.NewSignal(!d.Hidden.PeekHas(id))
		ui.Watch(func() bool { return d.Hidden.Has(id) }, func(hidden, _ bool) { on.Set(!hidden) })
		checked[id] = on
	}

	menu.DropdownMenu(d.ColumnsOpen, func() []menu.MenuGroup {
		locale := c.Locale()
		catalog := readCatalog(locale)
		items := make([]menu.Entry, 0, len(catalog))
		for _, col := range catalog {
			id := col.ID
			required := id == "selection" || id == "name"
			label := col.Title
			if id == "selection" {
				label = tableCopy(locale, "SelectionColumn")
			}
			description := ""
			if required {
				description = tableCopy(locale, "RequiredColumn")
			}
			items = append(items, menu.Entry{ID: id, Label: label, Description: description, Checked: checked[id], Disabled: required, KeepOpen: true})
		}
		return []menu.MenuGroup{
			{ID: "fields", Items: items},
			{ID: "defaults", Items: []menu.Entry{{ID: "restore-default-columns", Label: tableCopy(locale, "RestoreColumns"), KeepOpen: true}}},
		}
	}, menu.Options{
		Label: tableText("Columns"), Placement: menu.BelowStart,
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
		sections: func(s *State) documentDetail { return s.tableColumnsSections() }}
}
