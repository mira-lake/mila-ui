// Package colorpickerexamples contains canonical, compilable Mila UI color picker usage examples.
package colorpickerexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Model holds host-owned state for color picker examples.
type Model struct {
	Picker   colorpicker.State
	Accent   *ui.Signal[style.Color]
	Swatches *ui.Signal[[]style.Color]
}

// ColorPicker01 demonstrates a color picker with backdrop contrast readout and saved swatches.
//
//mila:example ColorPicker-01
func ColorPicker01(model *Model, applyAccent func(style.Color)) {
	// Initialize model.Accent with ui.NewSignal(style.Hex("#2563eb")) and
	// model.Swatches with ui.NewSignalFunc([]style.Color{}, nil) on the owning model;
	// call model.Picker.Close() when permanently retiring the owning window.
	colorpicker.ColorPicker(&model.Picker, model.Accent, colorpicker.Options{
		Label:            prop.Str("Accent"),
		Background:       func() style.Color { return style.Hex("#ffffff") },
		ShowContrast:     true,
		Swatches:         model.Swatches.Get,
		MaxSwatches:      7,
		OnChange:         applyAccent,
		OnSwatchesChange: model.Swatches.Set,
	})
}
