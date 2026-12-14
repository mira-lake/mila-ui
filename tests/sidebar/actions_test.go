package sidebar_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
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
			var data hostChanges
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Button("Before")
					sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
						data.track()
						return nodes
					}, sidebar.Options{
						TreeGuides: true, HideDisclosure: true,
						SelectedID: func() string { data.track(); return selected },
						OnSelect:   func(id string) { defer data.refresh(); selected = id },
						Trailing: func(id string, row ui.Element) {
							label, icon := "New Project", icons.Plus()
							if id != "project" {
								label, icon = "Archive "+id, icons.Archive()
								name := map[string]string{"a": "Conversation A", "b": "Conversation B"}[id]
								row.Label(name + " · Running")
							}
							ui.Row().Style(s.Width(48), s.Height(28), s.NoShrink(true), s.Gap(8), s.Align(s.Center), s.Justify(s.End)).Children(func() {
								if id != "project" {
									status.SessionStatusDot(func() status.SessionTone { return status.SessionRunning }, status.SessionStatusOptions{Label: prop.Str("Status " + id)})
								}

								sidebar.RowAction(row, label, icon).OnClick(func() { calls = append(calls, id) })
							})

							menu.ActionMenu(menus[id], menu.ActionMenuOptions{ObjectID: prop.Str(id), ContextOnly: true,
								Actions: func() []menu.ActionItem {
									return []menu.ActionItem{{ID: "rename", Label: "Rename " + id, OnInvoke: func(original string) { calls = append(calls, "rename:"+original) }}}
								},
							}, row)
						},
					}).Disabled(func() bool { data.track(); return disabled }).Style(s.Width(320)).Style(s.Height(310))
					ui.Button("After")
				})
			}, testkit.WithoutTheme(), testkit.WithSize(340, 410), testkit.WithReduceMotion(true)).Tester
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			if err := tt.Click("Conversation A · Running"); err != nil {
				t.Fatal(err)
			}
			tt.MoveTo(ui.Point{X: 338, Y: 408})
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
			tt.MoveTo(ui.Point{X: project.Bounds.X + project.Bounds.W/2, Y: project.Bounds.Y + project.Bounds.H/2})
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
			tt.MoveTo(ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2})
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
			data.publish()
			tt.Frame()
			before := len(calls)
			tt.ClickAt(ui.Point{X: shown.X + 14, Y: shown.Y + 14})
			if len(calls) != before || !nodes[0].Expanded {
				t.Fatal("disabled navigation accepted a row action")
			}
		})
	}
}

func TestRowActionsShareHoverAndKeepTheirOwnTargets(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(map[bool]string{true: "rtl", false: "ltr"}[rtl], func(t *testing.T) {
			var calls []string
			tt := testkit.New(t, func() {
				row := ui.Row().Style(s.Width(320), s.Height(36)).Focusable().Label("Workspace")
				row.OnClick(func() { calls = append(calls, "row") }).Children(func() {
					ui.Text("Branch").Style(s.Grow(1))
					sidebar.RowAction(row, "Open", icons.AppWindow()).OnClick(func() { calls = append(calls, "Open") })
					sidebar.RowAction(row, "New", icons.Plus()).OnClick(func() { calls = append(calls, "New") })
				})
			}, testkit.WithSize(360, 120)).Tester
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			b, _ := tt.Find("Open")
			tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
			for _, target := range []string{"Open", "New", "Open"} {
				b, ok := tt.Find(target)
				if !ok || b.W <= 0 || b.H <= 0 {
					t.Fatalf("%s has no layout slot", target)
				}
				tt.MoveTo(ui.Point{X: 160, Y: 18})
				tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
			}
			if !slices.Equal(calls, []string{"row", "Open", "New", "Open"}) {
				t.Fatalf("row actions misrouted clicks: %v", calls)
			}
		})
	}
}
