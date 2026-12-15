package colorpickerexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	colorpickerexamples "github.com/mira-lake/mila-ui/examples/colorpicker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestColorPicker01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &colorpickerexamples.Model{
		Accent: ui.NewSignal(style.Hex("#2563eb")),
		Swatches: ui.NewSignalFunc([]style.Color{
			style.Hex("#2867a8"),
			style.Hex("#a64e35"),
		}, nil),
	}
	var lastApplied style.Color
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
			colorpickerexamples.ColorPicker01(model, func(next style.Color) {
				lastApplied = next
			})
		})
	}, 420, 520)
	defer tt.Close()
	tt.SetLocale("en")

	if err := tt.Click("Accent"); err != nil {
		t.Fatalf("click Accent: %v", err)
	}
	tt.Frame()
	if !model.Picker.Open() {
		t.Fatal("color picker popup did not open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if model.Picker.Open() {
		t.Fatal("Escape did not close color picker")
	}
	_ = lastApplied
}
