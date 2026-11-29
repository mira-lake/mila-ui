package menu_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menu"
)

func TestMissingBindingRendersNoControl(t *testing.T) {
	ui.NewTester(func(c *ui.Context) {
		if menu.DropdownMenu(c, nil, nil, menu.Options{}).Valid() {
			t.Error("unexpected control for missing binding")
		}
		if menu.ActionMenu(c, nil, menu.ActionMenuOptions{}, ui.Element{}).Valid() {
			t.Error("unexpected control for missing binding")
		}
		menu.ContextMenu(c, ui.Box(c), nil, nil, menu.ContextMenuOptions{})
	}, 200, 120)
}

func TestRemovingBindingRemovesLayoutSlot(t *testing.T) {
	open := false
	binding := &open
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Gap(10).Children(func() {
			ui.Text(c, "Before")
			menu.DropdownMenu(c.Key("menu"), binding, nil, menu.Options{Label: "Commands"})
			ui.Text(c, "After")
		})
	}, 320, 200)
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "Commands"); !ok {
		t.Fatal("bound control is missing")
	}
	open = true
	binding = nil
	tt.Frame()
	if open {
		t.Error("removing binding did not retire open state")
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "Commands"); ok {
		t.Error("unbound control remains accessible")
	}
	before, foundBefore := tt.Find("Before")
	after, foundAfter := tt.Find("After")
	if !foundBefore || !foundAfter || after.Y-before.Y-before.H != 10 {
		t.Fatalf("unbound control occupies space between %+v and %+v", before, after)
	}
}
