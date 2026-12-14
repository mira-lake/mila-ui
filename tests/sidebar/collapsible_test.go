package sidebar_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCollapsibleMenuRepeatedPointerFoldsKeepSelectedChild(t *testing.T) {
	for _, width := range []int{280, 360} {
		for _, dark := range []bool{false, true} {
			for _, rtl := range []bool{false, true} {
				t.Run(fmt.Sprintf("%d/dark=%t/rtl=%t", width, dark, rtl), func(t *testing.T) {
					nodes := []sidebar.SidebarNode{
						{ID: "home", Label: "Home"},
						{ID: "workspace", Label: "Workspace", Expanded: true, Children: []sidebar.SidebarNode{
							{ID: "alpha", Label: "Alpha"}, {ID: "beta", Label: "Beta"},
						}},
						{ID: "reference", Label: "Reference", Children: []sidebar.SidebarNode{{ID: "docs", Label: "Docs"}}},
					}
					selected, changes := "alpha", 0
					var data hostChanges
					tt := testkit.New(t, func() {
						ui.Current().SetTheme(theme.Theme(dark))
						sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
							data.track()
							return nodes
						}, sidebar.Options{
							TreeGuides: true,
							SelectedID: func() string { data.track(); return selected },
							OnSelect:   func(id string) { defer data.refresh(); selected = id; changes++ },
						}).Style(style.Width(float32(width))).Style(style.Height(340))
					}, testkit.WithoutTheme(), testkit.WithSize(float32(width), 360)).Tester
					if rtl {
						tt.SetDirection(ui.RightToLeft)
					}
					press := func(label string, fraction float32) {
						t.Helper()
						row, ok := tt.AccessByRole(ui.RoleTreeItem, label)
						if !ok {
							t.Fatalf("missing row %q", label)
						}
						tt.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W*fraction, Y: row.Bounds.Y + row.Bounds.H/2})
						tt.Frame()
						tt.Frame()
					}
					// Hit the title, whitespace and both ends, including the chevron
					// in each direction. A selected child must never force reopening.
					for cycle := 0; cycle < 8; cycle++ {
						fraction := []float32{.2, .5, .95, .05}[cycle%4]
						press("Workspace", fraction)
						if nodes[1].Expanded || tt.HasText("Alpha") || selected != "alpha" || changes != 0 {
							t.Fatalf("cycle %d did not stay folded with the original selection", cycle)
						}
						press("Reference", .5)
						if !nodes[2].Expanded || !tt.HasText("Docs") || nodes[1].Expanded {
							t.Fatal("opening another group changed the closed group")
						}
						press("Reference", .5)
						press("Workspace", fraction)
						row, ok := tt.AccessByRole(ui.RoleTreeItem, "Alpha")
						if !nodes[1].Expanded || !ok || !(row.Selected || row.Checked) || selected != "alpha" || changes != 0 {
							t.Fatalf("cycle %d did not restore the selected child", cycle)
						}
					}
					press("Beta", .5)
					if selected != "beta" || changes != 1 || !nodes[1].Expanded {
						t.Fatal("leaf click did not select exactly once")
					}
					press("Beta", .5)
					if changes != 1 {
						t.Fatal("clicking the selected leaf dispatched navigation again")
					}
				})
			}
		}
	}
}

func TestCollapsibleMenuKeyboardAndDisabledDisclosure(t *testing.T) {
	nodes := []sidebar.SidebarNode{{ID: "group", Label: "Group", Expanded: true, Children: []sidebar.SidebarNode{
		{ID: "child", Label: "Child"},
	}}}
	selected, disabled := "child", false
	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return nodes
		}, sidebar.Options{
			TreeGuides: true,
			SelectedID: func() string { data.track(); return selected },
		}).Disabled(func() bool { data.track(); return disabled }).Style(style.Width(280)).Style(style.Height(240))
	}, testkit.WithoutTheme(), testkit.WithSize(300, 260)).Tester
	if err := tt.Click("Child"); err != nil {
		t.Fatal(err)
	}
	for cycle := 0; cycle < 6; cycle++ {
		tt.Key(0, ui.KeyLeft)
		tt.Key(0, ui.KeyLeft)
		tt.Frame()
		if nodes[0].Expanded || tt.HasText("Child") || selected != "child" {
			t.Fatal("keyboard fold lost selection or reopened its group")
		}
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyRight)
		if !nodes[0].Expanded || !tt.Focused("Child") {
			t.Fatal("keyboard reopen failed to reach the child")
		}
	}
	disabled = true
	data.publish()
	tt.Frame()
	row, _ := tt.AccessByRole(ui.RoleTreeItem, "Group")
	tt.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
	if !nodes[0].Expanded || selected != "child" {
		t.Fatal("disabled menu accepted disclosure input")
	}
}
