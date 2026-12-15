// Package sliderexamples contains canonical, compilable Mila UI slider usage examples.
package sliderexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
)

// Model holds host-owned state for slider examples.
type Model struct {
	Value *ui.Signal[float64]
}

// Slider01 demonstrates a continuous precision slider bound to a host signal.
//
//mila:example Slider-01
func Slider01(model *Model) {
	// Initialize model.Value with ui.NewSignal(60.0) on the owning model.
	slider.Slider(model.Value, 0, 100, slider.Options{
		Label: prop.Str("Volume"),
	})
}
