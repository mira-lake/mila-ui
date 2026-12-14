package table_test

import (
	"fmt"
	"maps"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
)

func ExampleColumnLayout_columnsMenu() {
	type projectRow struct{ ID, Name, Owner, Score string }
	var layout table.ColumnLayout
	layoutSig := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	selected := ui.NewSet[string]()
	open := ui.NewSignal(false)
	defaults := map[string]bool{"score": true}
	hidden := maps.Clone(defaults)
	visVer := ui.NewSignal(0)
	rows := []projectRow{
		{"aurora", "Aurora", "Emma Collins", "92"},
		{"billing", "Billing", "Noah Williams", "86"},
	}
	catalog := []ui.TableColumn{
		{ID: "name", Title: "Project", Width: 180},
		{ID: "owner", Title: "Owner", Width: 140},
		{ID: "score", Title: "Score", Width: 90},
	}

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill), s.Gap(12)).Children(func() {
			parts := button.MenuButton(open, "Columns", button.Options{
				Style: button.Style{Size: button.Small},
			})
			parts.Popup(func(panel ui.Element) {
				for _, col := range catalog {
					colID := col.ID
					on := ui.NewSignal(!hidden[colID])
					item := parts.CheckItem(on).KeepOpen()
					if colID == "name" {
						item.Disabled(true)
					}
					item.OnClick(func() {
						if colID != "name" {
							hidden[colID] = !on.Peek()
							visVer.Set(visVer.Peek() + 1)
						}
					}).Children(func() {
						ui.Text(col.Title)
					})
				}
				parts.Item().KeepOpen().OnClick(func() {
					hidden = maps.Clone(defaults)
					visVer.Set(visVer.Peek() + 1)
				}).Children(func() {
					ui.Text("Restore default visible columns")
				})
			})

			ui.DynamicOn(visVer.Get, func(_ int) {
				lay := layoutSig.Peek()
				columns := layout.Project(&lay, catalog, hidden)
				table.Table(rows, func(r projectRow) string { return r.ID }, columns, func(project projectRow, col int) {
					switch columns[col].ID {
					case "name":
						ui.Text(project.Name)
					case "owner":
						ui.Text(project.Owner)
					case "score":
						ui.Text(project.Score)
					}
				}, table.Options{Label: prop.Str("Projects"), Layout: layoutSig}).
					SelectMany(selected).KeepOffset(true).Style(s.Height(200))
			})
		})
	}, 600, 420)
	defer tt.Close()

	_ = tt.Click("Aurora")
	_ = tt.Click("Columns")
	owner, _ := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Owner")
	tt.ClickAt(pt(owner.Bounds.X+20, owner.Bounds.Y+owner.Bounds.H/2))
	fmt.Println(hidden["owner"], open.Peek(), selected.PeekHas("aurora"))
	_ = tt.Click("Restore default visible columns")
	fmt.Println(hidden["owner"], hidden["score"], selected.PeekHas("aurora"))
	// Output:
	// true true true
	// false true true
}
