package menubar_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menubar"
)

func TestMissingBindingRendersNoControl(t *testing.T) {
	testkit.New(t, func() {
		if menubar.MenuBar(nil, []menubar.MenuBarMenu(nil), menubar.Options{}).Valid() {
			t.Error("unexpected control for missing binding")
		}
	}, testkit.WithSize(200, 120))
}

func TestRemovingBindingRemovesLayoutSlot(t *testing.T) {
	id := ui.NewSignal("")
	binding := ui.NewSignal(id)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Gap(10)).Children(func() {
			ui.Text("Before")
			menubar.MenuBar(nil, []menubar.MenuBarMenu(nil), menubar.Options{
				OpenIDFunc: binding.Get,
				Label:      "Commands",
			})
			ui.Text("After")
		})
	}, testkit.WithSize(320, 200))
	tt := h.Tester
	if _, ok := tt.AccessByRole(ui.RoleMenuBar, "Commands"); !ok {
		t.Fatal("bound control is missing")
	}
	id.Set("file")
	binding.Set(nil)
	tt.Frame()
	if id.Peek() != "" {
		t.Error("removing binding did not retire open state")
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuBar, ""); ok {
		t.Error("unbound control remains accessible")
	}
	before, foundBefore := tt.Find("Before")
	after, foundAfter := tt.Find("After")
	if !foundBefore || !foundAfter || after.Y-before.Y-before.H != 10 {
		t.Fatalf("unbound control occupies space between %+v and %+v", before, after)
	}
}
