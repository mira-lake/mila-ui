package surface_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestMissingBindingRendersNoControl(t *testing.T) {
	ui.NewTester(func(c *ui.Context) {
		if surface.Surface(c, nil, surface.Options{}, nil, nil, nil, nil).Valid() {
			t.Error("unexpected control for missing binding")
		}
		if surface.Dialog(c, nil, surface.DialogOptions{}, nil, nil, nil).Valid() {
			t.Error("unexpected control for missing binding")
		}
		if surface.AlertDialog(c, nil, surface.DialogOptions{}, nil, nil, nil).Valid() {
			t.Error("unexpected control for missing binding")
		}
		if surface.Drawer(c, nil, surface.DrawerOptions{}, nil, nil, nil).Valid() {
			t.Error("unexpected control for missing binding")
		}
		if surface.Popover(c, ui.Element{}, nil, nil).Valid() {
			t.Error("unexpected control for missing binding")
		}
	}, 200, 120)
}
