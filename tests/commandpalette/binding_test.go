package commandpalette_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/ui/commandpalette"
)

func TestMissingBindingRendersNoControl(t *testing.T) {
	tester(t, func() {
		if commandpalette.Palette(nil, []commandpalette.Item(nil), commandpalette.Options{}).Valid() {
			t.Error("unexpected control for missing binding")
		}
	}, 200, 120)
}
