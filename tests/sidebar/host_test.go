package sidebar_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/sidebar"
)

func TestSidebarFixedGroupKeyIsIndependentOfDestinationID(t *testing.T) {
	nodes := []sidebar.SidebarNode{
		{ID: "group", Label: "Group", Fixed: true, Expanded: true, Children: []sidebar.SidebarNode{
			{ID: "child", Label: "Child"},
		}},
		{ID: "group:fixed", Label: "Sibling"},
	}
	selected := ""
	tt := ui.NewTester(func(c *ui.Context) {
		sidebar.Sidebar(c, nodes, sidebar.SidebarOptions{
			TreeGuides: true, SelectedID: selected, OnSelect: func(id string) { selected = id },
		}).Width(250).Height(260)
	}, 280, 270)
	if err := tt.Click("Child"); err != nil {
		t.Fatal(err)
	}
	if selected != "child" || !tt.Focused("Child") {
		t.Fatalf("child activation: selection=%q, focused=%v", selected, tt.Focused("Child"))
	}

	// The host changes disclosure policy and inserts a sibling before the
	// focused row. Its ID, selection and keyboard focus should stay together.
	nodes[0].Fixed = false
	nodes[0].Children = append([]sidebar.SidebarNode{{ID: "inserted", Label: "Inserted"}}, nodes[0].Children...)
	tt.Frame()
	child, ok := tt.AccessByRole(ui.RoleTreeItem, "Child")
	if !ok || !child.Selected || !child.Focused {
		t.Fatalf("host projection lost child focus or selection: %+v", child)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected != "group:fixed" {
		t.Fatalf("sibling lost its original ID: selection=%q", selected)
	}
}

func TestSidebarKeyboardSkipsDisabledSubtree(t *testing.T) {
	for _, guides := range []bool{false, true} {
		t.Run(fmt.Sprint(guides), func(t *testing.T) {
			open := true
			nodes := []sidebar.SidebarNode{
				{ID: "first", Label: "First"},
				{ID: "off", Label: "Off", Disabled: true, Open: &open, Children: []sidebar.SidebarNode{
					{ID: "child", Label: "Child"},
				}},
				{ID: "last", Label: "Last"},
			}
			selected := "first"
			var calls []string
			tt := ui.NewTester(func(c *ui.Context) {
				sidebar.Sidebar(c, nodes, sidebar.SidebarOptions{
					TreeGuides: guides, SelectedID: selected, SelectOnFocus: true,
					OnSelect: func(id string) { selected = id; calls = append(calls, id) },
				}).Width(250).Height(300)
				ui.Button(c, "After sidebar")
			}, 280, 350)
			for _, label := range []string{"Off", "Child"} {
				row, ok := tt.AccessByRole(ui.RoleTreeItem, label)
				if !ok || !row.Disabled || row.Focusable {
					t.Fatalf("%q did not remain a readable, disabled tree row: %+v", label, row)
				}
			}
			if err := tt.Click("First"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyDown)
			if !tt.Focused("Last") || selected != "last" {
				t.Fatalf("Down did not cross the disabled subtree: selection=%q", selected)
			}
			tt.Key(0, ui.KeyUp)
			if !tt.Focused("First") || selected != "first" || !open || !slices.Equal(calls, []string{"last", "first"}) {
				t.Fatalf("Up changed disclosure or lost focus: open=%v, calls=%v", open, calls)
			}

			nodes[1].Disabled = false
			tt.Frame()
			tt.Key(0, ui.KeyDown)
			if !tt.Focused("Off") {
				t.Fatal("host-enabled group did not rejoin native keyboard traversal")
			}
			tt.Key(0, ui.KeyRight)
			if !tt.Focused("Child") || selected != "child" {
				t.Fatal("host-enabled group lost native child navigation")
			}
			nodes[1].Disabled = true
			tt.Frame()
			if tt.Focused("Child") || !open || selected != "child" {
				t.Fatal("disabling the focused subtree lost selection, changed disclosure, or retained focus")
			}
		})
	}
}
