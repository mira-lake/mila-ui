package table_test

import (
	"fmt"
	"maps"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/table"
)

func ExampleColumnLayout_columnsMenu() {
	// All model fields belong to this table/window, outside its view.
	var list ui.ListState
	var layout table.ColumnLayout
	var selected ui.Selection[string]
	open := false
	defaults := map[string]bool{"score": true}
	hidden := maps.Clone(defaults)
	rows := []struct{ ID, Name, Owner, Score string }{
		{"aurora", "Aurora", "Emma Collins", "92"},
		{"billing", "Billing", "Noah Williams", "86"},
	}
	catalog := []ui.TableColumn{
		{ID: "name", Title: "Project", Width: 180},
		{ID: "owner", Title: "Owner", Width: 140},
		{ID: "score", Title: "Score", Width: 90},
	}
	view := func(c *ui.Context) {
		list.Key = func(row int) any { return rows[row].ID }
		list.Selection, list.KeepOffset = &selected, true
		columns := layout.Project(&list.Columns, catalog, hidden)
		ui.Column(c).Fill().Gap(12).Children(func() {
			checked := map[string]*bool{}
			items := []menu.MenuEntry{}
			for _, col := range catalog {
				on := !hidden[col.ID]
				checked[col.ID] = &on
				description := ""
				if col.ID == "name" {
					description = "Required, always visible"
				}
				items = append(items, menu.MenuEntry{
					ID: col.ID, Label: col.Title, Description: description,
					Checked: &on, Disabled: col.ID == "name", KeepOpen: true,
				})
			}
			c.Key("columns")
			menu.DropdownMenu(c, &open, []menu.MenuGroup{
				{ID: "fields", Items: items},
				{ID: "defaults", Items: []menu.MenuEntry{{ID: "restore", Label: "Restore default visible columns", KeepOpen: true}}},
			}, menu.MenuOptions{
				Label: "Columns", Trigger: button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}},
				OnAction: func(id string) {
					if id == "restore" {
						hidden = maps.Clone(defaults)
					} else if id != "name" {
						hidden[id] = !*checked[id]
					}
				},
			})
			c.Key("projects")
			table.Table(c, &list, columns, len(rows), func(row, col int) {
				project := rows[row]
				switch columns[col].ID {
				case "name":
					ui.Text(c, project.Name)
				case "owner":
					ui.Text(c, project.Owner)
				case "score":
					ui.Text(c, project.Score)
				}
			}, table.TableOptions{Label: "Projects"}).Height(200)
		})
	}
	tt := ui.NewTester(view, 600, 420)
	_ = tt.Click("Aurora")
	_ = tt.Click("Columns")
	owner, _ := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Owner")
	tt.ClickAt(owner.Bounds.X+20, owner.Bounds.Y+owner.Bounds.H/2)
	fmt.Println(hidden["owner"], open, selected.Has("aurora"))
	_ = tt.Click("Restore default visible columns")
	fmt.Println(hidden["owner"], hidden["score"], selected.Has("aurora"))
	// Output:
	// true true true
	// false true true
}
