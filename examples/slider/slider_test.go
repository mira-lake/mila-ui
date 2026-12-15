package sliderexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	sliderexamples "github.com/mira-lake/mila-ui/examples/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSlider01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &sliderexamples.Model{Value: ui.NewSignal(60.0)}
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(320), style.Padding(theme.SpaceGroup)).Children(func() {
			sliderexamples.Slider01(model)
		})
	}, 400, 160)
	defer tt.Close()

	if _, ok := tt.AccessByRole(ui.RoleSlider, "Volume"); !ok {
		t.Fatal("missing Volume slider")
	}
}
