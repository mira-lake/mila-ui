package sidebar_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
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
									session.StatusDot(func() session.Tone { return session.Running }, session.StatusOptions{Label: prop.Str("Status " + id)})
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

func TestRowActionHoverAcrossBorderAndContent(t *testing.T) {
	for _, workspace := range []bool{false, true} {
		t.Run(map[bool]string{false: "plain", true: "workspace"}[workspace], func(t *testing.T) {
			var enters, leaves, clicks, selections int
			held := ui.NewSignal(false)
			tail := func(row ui.Element) {
				action := button.IconButton("Archive", icons.Archive(), button.Style{Variant: button.Quiet, Size: button.Small})
				action.Style(s.BorderWidth(2)).OnClick(func() { clicks++ }).OnHover(func(in bool) {
					if in {
						enters++
					} else {
						leaves++
					}
					// A second entry without a pointer move used to repeat forever.
					if enters > 1 {
						held.Set(true)
					}
				})
				action.Children(func() {
					ui.Box().Style(s.Position(s.Absolute), s.Insets(4)).OnHover(func(bool) {})
				})
				sidebar.StyleRowAction(row, action, held)
			}
			tt := testkit.New(t, func() {
				if workspace {
					projects := []sidebar.WorkspaceProject{{
						ID: "project", Label: "Project", Expanded: true,
						Sessions: []sidebar.WorkspaceSession{{ID: "session", Title: "Session"}},
					}}
					sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject { return projects }, sidebar.WorkspaceTreeOptions{
						OnSessionTail: func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, _ sidebar.WorkspaceSession, row ui.Element) bool {
							tail(row)
							return false
						},
						OnSelectSession: func(_, _, _ string) { selections++ },
					}).Style(s.Width(320), s.Height(140))
					return
				}
				row := ui.Row().Style(s.Width(320), s.Height(36), s.Align(s.Center)).OnClick(func() { selections++ })
				row.Children(func() {
					ui.Text("Session").Style(s.Grow(1))
					tail(row)
				})
			}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true)).Tester
			b, ok := tt.Find("Archive")
			if !ok || b.W <= 0 || b.H <= 0 {
				t.Fatal("missing action")
			}
			c := b.Center()
			for _, p := range []ui.Point{
				{X: b.X + 0.5, Y: c.Y}, {X: c.X, Y: b.Y + 1.5}, c,
				{X: b.X + b.W - 0.5, Y: c.Y}, {X: c.X, Y: b.Y + b.H - 0.5},
			} {
				tt.MoveTo(p)
				if enters != 1 || leaves != 0 {
					t.Fatalf("at %v, got %d entries and %d exits", p, enters, leaves)
				}
			}
			tt.ClickAt(ui.Point{X: b.X + 0.5, Y: c.Y})
			tt.MoveTo(ui.Point{X: 345, Y: 150})
			if clicks != 1 || selections != 0 || leaves != 1 {
				t.Fatalf("clicks=%d selections=%d exits=%d", clicks, selections, leaves)
			}
		})
	}
}

func TestRowActionConcealedPressStaysWithRow(t *testing.T) {
	for _, scenario := range []string{"active-on-hover", "restore-row", "restore-window"} {
		t.Run(scenario, func(t *testing.T) {
			var selections, actions int
			hidden, active := ui.NewSignal(false), ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Hidden(hidden).Children(func() {
					row := ui.Row().Style(s.Width(260), s.Height(38)).OnClick(func() { selections++ })
					if scenario == "active-on-hover" {
						row.OnHover(active.Set)
					}
					row.Children(func() {
						ui.Text("Item").Style(s.Grow(1))
						sidebar.StyleRowAction(row, ui.Button("Archive"), active).OnClick(func() { actions++ })
					})
				})
			}, testkit.WithSize(320, 110), testkit.WithReduceMotion(true)).Tester
			b, ok := tt.Find("Archive")
			if !ok {
				t.Fatal("missing action")
			}
			outside := ui.Point{X: 310, Y: 80}
			switch scenario {
			case "restore-row":
				tt.MoveTo(b.Center())
				hidden.Set(true)
				tt.Frame()
				tt.MoveTo(outside)
				hidden.Set(false)
			case "restore-window":
				tt.MoveTo(b.Center())
				tt.SetWindowHidden(true)
				tt.MoveTo(outside)
				tt.SetWindowHidden(false)
			}
			// Move and press before the newly revealed action has painted.
			tt.ClickAt(b.Center())
			if selections != 1 || actions != 0 {
				t.Fatalf("concealed: selections=%d actions=%d", selections, actions)
			}
			tt.MoveTo(outside)
			tt.MoveTo(b.Center())
			tt.ClickAt(b.Center())
			if selections != 1 || actions != 1 {
				t.Fatalf("revealed: selections=%d actions=%d", selections, actions)
			}
		})
	}
}

func TestRowActionReverseTabAfterLastActionUnmounts(t *testing.T) {
	last := ui.NewSignal(true)
	focus := ui.NewSignal("")
	tt := testkit.New(t, func() {
		ui.Column().FocusGroup(ui.Vertical).Children(func() {
			row := ui.Row().Label("Row").FocusBind(focus, "Row")
			row.Children(func() {
				sidebar.RowAction(row, "Open", icons.AppWindow()).FocusBind(focus, "Open")
				ui.Show(last.Get, func() {
					sidebar.RowAction(row, "New", icons.Plus()).FocusBind(focus, "New")
				})
			})
		})
		ui.Button("After").FocusBind(focus, "After")
	}, testkit.WithSize(320, 140), testkit.WithReduceMotion(true)).Tester
	tab := func(mods ui.Modifiers, want string) {
		t.Helper()
		tt.Key(mods, ui.KeyTab)
		if !tt.Focused(want) || focus.Peek() != want {
			t.Fatalf("want %q focused, focused=%v binding=%q", want, tt.Focused(want), focus.Peek())
		}
	}
	for _, want := range []string{"Row", "Open", "New", "After"} {
		tab(0, want)
	}
	last.Set(false)
	tt.Frame()
	tab(ui.Shift, "Open")
	tab(0, "After")
	tab(ui.Shift, "Open")
	tab(ui.Shift, "Row")
}
