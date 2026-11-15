package gallery

import (
	"strings"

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
		(*target).Hidden = map[string]bool{}
	}
	return *target
}

func renderColumnMenu(c *ui.Context, d *tableDemo, catalog []ui.TableColumn) {
	checked := make(map[string]*bool, len(catalog))
	items := make([]menu.MenuEntry, 0, len(catalog))
	for _, col := range catalog {
		id := col.ID
		on := !d.Hidden[id]
		checked[id] = &on
		required := id == "selection" || id == "name"
		label := col.Title
		if id == "selection" {
			label = tableCopy(c.Locale(), "SelectionColumn")
		}
		description := ""
		if required {
			description = tableCopy(c.Locale(), "RequiredColumn")
		}
		items = append(items, menu.MenuEntry{ID: id, Label: label, Description: description, Checked: &on, Disabled: required, KeepOpen: true})
	}
	c.Key("column-menu")
	menu.DropdownMenu(c, &d.ColumnsOpen, []menu.MenuGroup{{ID: "fields", Items: items}, {ID: "defaults", Items: []menu.MenuEntry{{ID: "restore-default-columns", Label: tableCopy(c.Locale(), "RestoreColumns"), KeepOpen: true}}}}, menu.MenuOptions{
		Label: tableCopy(c.Locale(), "Columns"), Placement: menu.MenuBelowEnd,
		Trigger: button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}},
		OnAction: func(id string) {
			// Consume the menu's updated bool; do not toggle it again.
			if id == "restore-default-columns" {
				d.Hidden = map[string]bool{} // Host defaults: all six fields visible.
			} else if id != "selection" && id != "name" {
				d.Hidden[id] = !*checked[id]
			}
		},
	})
}

func (s *State) tableColumnsSections() []documentSection {
	return s.tableSectionsFor(s.Tables.columnsDemo(false, s.Browser.ModuleStageOnly))
}

func tableColumnsCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 460, ID: "table-columns", Name: galleryText("zh-Hans", "catalog_table_columns_name"), ShortName: galleryText("zh-Hans", "catalog_table_columns_name"), Purpose: galleryText("zh-Hans", "catalog_table_columns_purpose"), NavigationGroup: "基础控件", NavigationModule: "表格", Category: "数据展示", Doc: "docs/components/table.md", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.tableColumnsSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() { section.Body(c, size.ContentWidth) })
			}
		}, sections: func(s *State) []documentSection { return s.tableColumnsSections() }}
}

func tableColumnsCode(d *tableDemo) string {
	return d.code.get(tableCodeKey{d.Reduced, d.Empty}, func() string { return buildTableColumnsCode(d) })
}

func buildTableColumnsCode(d *tableDemo) string {
	// Derive the full table example so headers, row selection and cell content
	// stay identical to the consumer behind this form.
	copy := tableDemo{Reduced: d.Reduced, Empty: d.Empty}
	code := tableCode(&copy)
	code = strings.Replace(code, "// Build the header checkbox", `// Retain one table.ColumnLayout and hidden map[string]bool per table/window.
// Initialize hidden once from host defaults, never on every render.
catalog := columns
columns = columnLayout.Project(&list.Columns, catalog, hidden)
checked := map[string]*bool{}
items := []menu.MenuEntry{}
for _, col := range catalog {
    on := !hidden[col.ID]
    checked[col.ID] = &on
    required := col.ID == "selection" || col.ID == "name"
    label, description := col.Title, ""
    if col.ID == "selection" { label = "Row selection" }
    if required { description = "Required, always visible" }
    items = append(items, menu.MenuEntry{
        ID: col.ID, Label: label, Description: description,
        Checked: &on, Disabled: required, KeepOpen: true,
    })
}
c.Key("column-menu")
menu.DropdownMenu(c, &columnsOpen, []menu.MenuGroup{
    {ID: "fields", Items: items},
    {ID: "defaults", Items: []menu.MenuEntry{{
        ID: "restore-default-columns", Label: "Restore default visible columns", KeepOpen: true,
    }}},
}, menu.MenuOptions{
    Label: "Columns", Placement: menu.MenuBelowEnd,
    Trigger: button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}},
    OnAction: func(id string) {
        if id == "restore-default-columns" {
            hidden = maps.Clone(defaultHidden) // Host defaults; empty means all visible.
            if hidden == nil { hidden = map[string]bool{} }
        } else if id != "selection" && id != "name" {
            hidden[id] = !*checked[id] // Consume the menu's edit, once.
        }
    },
})
if sort.Column != "" {
    label := sort.Column
    for _, col := range catalog { if col.ID == sort.Column { label = col.Title } }
    direction := "Ascending"; if sort.Descending { direction = "Descending" }
    if hidden[sort.Column] { label += " (hidden)" }
    ui.Text(c, "Sorted by " + label + " · " + direction).Role(ui.RoleStatus)
}
// Keep the existing Restore supplied order action available for hidden sorts.
// Build the header checkbox`, 1)
	code = strings.Replace(code, "if col != 0 { return }", `if columns[col].ID != "selection" { return }`, 1)
	code = strings.Replace(code, "if col == 0 {", `if columns[col].ID == "selection" {`, 1)
	code = strings.Replace(code, "renderProjectCell(row, col-1) // Name, owner, status tag, date and score.", "renderProjectCellByID(row, columns[col].ID) // Switch on name/owner/status/due/score.", 1)
	return code
}
