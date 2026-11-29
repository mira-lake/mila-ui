package menubar_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menubar"
)

func TestMissingBindingRendersNoControl(t *testing.T) {
	ui.NewTester(func(c *ui.Context) {
		if menubar.MenuBar(c, nil, nil, menubar.Options{}).Valid() {
			t.Error("unexpected control for missing binding")
		}
	}, 200, 120)
}

func TestRemovingBindingRemovesLayoutSlot(t *testing.T) {
	id := ""
	binding := &id
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Gap(10).Children(func() {
			ui.Text(c, "Before")
			menubar.MenuBar(c.Key("menu"), binding, nil, menubar.Options{Label: "Commands"})
			ui.Text(c, "After")
		})
	}, 320, 200)
	if _, ok := tt.AccessByRole(ui.RoleMenuBar, "Commands"); !ok {
		t.Fatal("bound control is missing")
	}
	id = "file"
	binding = nil
	tt.Frame()
	if id != "" {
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
