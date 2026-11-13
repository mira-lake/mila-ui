package sidebar_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestSidebarHiddenDisclosureComposesIndependentRowActions(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(map[bool]string{false: "ltr", true: "rtl"}[rtl], func(t *testing.T) {
			nodes := []sidebar.SidebarNode{{ID: "project", Label: "Project", Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "a", Label: "Conversation A"}, {ID: "b", Label: "Conversation B"},
			}}}
			selected, disabled := "a", false
			var calls []string
			menus := map[string]*menu.ActionMenuState{"project": {}, "a": {}, "b": {}}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Children(func() {
					ui.Button(c, "Before")
					sidebar.Sidebar(c, nodes, sidebar.SidebarOptions{
						TreeGuides: true, HideDisclosure: true, SelectedID: selected, Disabled: disabled,
						OnSelect: func(id string) { selected = id },
						Trailing: func(c *ui.Context, id string, row ui.Element) {
							label, icon := "New Project", icons.Plus()
							if id != "project" {
								label, icon = "Archive "+id, icons.Archive()
								name := map[string]string{"a": "Conversation A", "b": "Conversation B"}[id]
								row.Label(name + " · Running")
							}
							ui.Row(c).Width(48).Height(28).Shrink(0).Gap(8).AlignItems(ui.Center).Justify(ui.End).Children(func() {
								if id != "project" {
									status.SessionStatusDot(c, status.SessionStatusOptions{Tone: status.SessionRunning, ReduceMotion: true, Label: "Status " + id})
								}
								c.Key("primary")
								sidebar.RowAction(c, row, label, icon).OnClick(func() { calls = append(calls, id) })
							})
							c.Key("context")
							menu.ActionMenu(c, menus[id], menu.ActionMenuOptions{ObjectID: id, ContextOnly: true,
								Actions: []menu.ActionItem{{ID: "rename", Label: "Rename " + id, Invoke: func(original string) { calls = append(calls, "rename:"+original) }}},
							}, row)
						},
					}).Width(320).Height(310)
					ui.Button(c, "After")
				})
			}, 340, 410)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			if err := tt.Click("Conversation A · Running"); err != nil {
				t.Fatal(err)
			}
			tt.Move(338, 408)
			tt.Key(0, ui.KeyDown)
			if !tt.Focused("Conversation B · Running") {
				t.Fatal("native tree navigation did not move keyboard focus")
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Archive b") {
				t.Fatal("keyboard focus did not reveal and enter the row action")
			}
			tt.Key(ui.Shift, ui.KeyTab)
			if !tt.Focused("Conversation B · Running") {
				t.Fatal("reverse Tab did not return to the row")
			}
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			if !slices.Equal(calls, []string{"b"}) || selected != "a" {
				t.Fatal("keyboard action also navigated")
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("After") {
				t.Fatal("Tab could not leave the action and tree")
			}

			calls = nil
			newAction, ok := tt.Find("New Project")
			if !ok {
				t.Fatal("project action missing at rest")
			}
			project, _ := tt.AccessByRole(ui.RoleTreeItem, "Project")
			tt.Move(project.Bounds.X+project.Bounds.W/2, project.Bounds.Y+project.Bounds.H/2)
			shown, ok := tt.Find("New Project")
			if !ok || newAction != shown || len(calls) != 0 {
				t.Fatal("hover moved the action slot or executed it")
			}
			if err := tt.Click("New Project"); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(calls, []string{"project"}) || !nodes[0].Expanded || selected != "a" {
				t.Fatal("project action also folded or selected its row")
			}
			b, ok := tt.AccessByRole(ui.RoleTreeItem, "Conversation B · Running")
			if !ok {
				t.Fatal("tree item does not announce its title and status")
			}
			markerX := b.Bounds.X + b.Bounds.W - 58
			if rtl {
				markerX = b.Bounds.X + 58
			}
			markerY := b.Bounds.Y + b.Bounds.H/2
			marker := tt.Image().RGBAAt(int(markerX), int(markerY))
			tt.Move(b.Bounds.X+b.Bounds.W/2, b.Bounds.Y+b.Bounds.H/2)
			if err := tt.Click("Archive b"); err != nil {
				t.Fatal(err)
			}
			if marker != tt.Image().RGBAAt(int(markerX), int(markerY)) || selected != "a" || !slices.Equal(calls, []string{"project", "b"}) {
				t.Fatalf("archive moved or obscured the marker, or changed selection: selected=%q calls=%v", selected, calls)
			}
			if err := tt.RightClick("Conversation B · Running"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Rename b"); err != nil {
				t.Fatal(err)
			}
			if calls[len(calls)-1] != "rename:b" || selected != "a" {
				t.Fatal("context menu lost the original row or selected it")
			}
			for range 6 {
				if err := tt.Click("Project"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				if nodes[0].Expanded || tt.HasText("Conversation A") || selected != "a" {
					t.Fatal("arrowless folding lost selection or reopened the group")
				}
				if err := tt.Click("Project"); err != nil {
					t.Fatal(err)
				}
			}
			disabled = true
			tt.Frame()
			before := len(calls)
			tt.ClickAt(shown.X+14, shown.Y+14)
			if len(calls) != before || !nodes[0].Expanded {
				t.Fatal("disabled navigation accepted a row action")
			}
		})
	}
}
