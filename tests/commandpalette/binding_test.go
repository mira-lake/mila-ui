package commandpalette_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
)

func TestMissingBindingRendersNoControl(t *testing.T) {
	ui.NewTester(func(c *ui.Context) {
		if commandpalette.Palette(c, nil, nil, commandpalette.Options{}).Valid() {
			t.Error("unexpected control for missing binding")
		}
	}, 200, 120)
}
