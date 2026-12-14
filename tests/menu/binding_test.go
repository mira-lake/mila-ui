package menu_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMissingBindingRendersNoControl(t *testing.T) {
	testkit.New(t, func() {
		if menu.DropdownMenu(nil, []menu.MenuGroup(nil), menu.Options{}).Valid() {
			t.Error("unexpected control for missing binding")
		}
		if menu.ActionMenu(nil, menu.ActionMenuOptions{}, ui.Element{}).Valid() {
			t.Error("unexpected control for missing binding")
		}
		menu.ContextMenu(ui.Box(), nil, []menu.MenuGroup(nil), menu.ContextMenuOptions{})
	}, testkit.WithSize(200, 120))
}

func TestRemovingBindingRemovesLayoutSlot(t *testing.T) {
	open := ui.NewSignal(false)
	binding := ui.NewSignal(open)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Gap(10)).Children(func() {
			ui.Text("Before")
			ui.DynamicOn(binding.Get, func(op *ui.Signal[bool]) {
				menu.DropdownMenu(op, []menu.MenuGroup(nil), menu.Options{
					Label: prop.Str("Commands"),
				})
			})
			ui.Text("After")
		})
	}, testkit.WithSize(320, 200))
	tt := h.Tester
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "Commands"); !ok {
		t.Fatal("bound control is missing")
	}
	open.Set(true)
	binding.Set(nil)
	tt.Frame()
	if open.Peek() {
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
