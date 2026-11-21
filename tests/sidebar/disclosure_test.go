package sidebar_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/sidebar"
)

func TestSidebarBranchDisclosureOptionDoesNotChangeLeafActivation(t *testing.T) {
	nodes := []sidebar.SidebarNode{
		{ID: "items", Label: "Items", Selectable: true, Children: []sidebar.SidebarNode{{ID: "child", Label: "Child"}}},
	}
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		sidebar.Sidebar(c, nodes, sidebar.SidebarOptions{
			SeparateBranchDisclosure: true, SelectedID: "items", OnSelect: func(string) { calls++ },
		}).Width(260).Height(320)
	}, 300, 340)
	if err := tt.Click("Items"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("selectable branch did not notify on repeat activation: %d calls", calls)
	}
	nodes[0].Children = nil
	tt.Frame()
	if err := tt.Click("Items"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("branch-only repeat activation survived the change to a leaf: %d calls", calls)
	}
}

func TestSidebarDisabledRowActionDoesNotTrapTab(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		sidebar.Sidebar(c, []sidebar.SidebarNode{{ID: "item", Label: "Item"}}, sidebar.SidebarOptions{
			Label: "Navigation", SelectedID: "item",
			Trailing: func(c *ui.Context, _ string, row ui.Element) {
				sidebar.StyleRowAction(row, ui.Button(c, "Unavailable action").Disabled(true), false)
			},
		}).Width(260).Height(240)
		ui.Button(c, "After sidebar")
	}, 300, 340)
	if err := tt.Click("Item"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After sidebar") {
		t.Fatal("disabled trailing action intercepted Tab from the row")
	}
}

func TestSidebarTabRevealsActionAfterPointerLeavesFocusedRow(t *testing.T) {
	var actionFocused bool
	tt := ui.NewTester(func(c *ui.Context) {
		sidebar.Sidebar(c, []sidebar.SidebarNode{{ID: "item", Label: "Item"}}, sidebar.SidebarOptions{
			Label: "Navigation", SelectedID: "item",
			Trailing: func(c *ui.Context, _ string, row ui.Element) {
				action := sidebar.StyleRowAction(row, ui.Button(c, "Item action"), false)
				actionFocused = action.Focused()
			},
		}).Width(260).Height(240)
		ui.Button(c, "After sidebar")
	}, 300, 340)
	if err := tt.Click("Item"); err != nil {
		t.Fatal(err)
	}
	tt.Move(290, 320)
	tt.Key(0, ui.KeyTab)
	if !actionFocused {
		t.Fatal("Tab could not reveal the action after pointer exit")
	}
}
