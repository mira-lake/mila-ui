// Package sliderexamples contains canonical, compilable Mila UI slider usage examples.
package sliderexamples

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
)

// Model holds host-owned state for slider examples.
type Model struct {
	Value *ui.Signal[float64]
	Low   *ui.Signal[float64]
	High  *ui.Signal[float64]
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

// Slider02 demonstrates a continuous slider with endpoint icons and custom bubble formatting.
//
//mila:example Slider-02
func Slider02(model *Model) {
	// Initialize model.Value with ui.NewSignal(60.0) on the owning model.
	slider.Slider(model.Value, 0, 100, slider.Options{
		Label:        prop.Str("Volume"),
		FormatBubble: func(v float64) string { return fmt.Sprintf("%.0f%%", v) },
		StartIcon:    icons.Volume1(),
		EndIcon:      icons.Volume2(),
	})
}

// Slider03 demonstrates a stepped slider snapping to discrete increments.
//
//mila:example Slider-03
func Slider03(model *Model) {
	// Initialize model.Value with ui.NewSignal(60.0) on the owning model.
	slider.Slider(model.Value, 0, 100, slider.Options{
		Label: prop.Str("Volume"),
		Step:  10,
	})
}

// Slider04 demonstrates a stepped slider with labeled scale marks.
//
//mila:example Slider-04
func Slider04(model *Model) {
	// Initialize model.Value with ui.NewSignal(60.0) on the owning model.
	slider.Slider(model.Value, 0, 100, slider.Options{
		Label: prop.Str("Volume"),
		Step:  10,
		Marks: []slider.SliderMark{
			{Value: 0, Label: "0"},
			{Value: 50, Label: "50"},
			{Value: 100, Label: "100"},
		},
	})
}

// Slider05 demonstrates a dual-thumb range slider bound to low and high signals.
//
//mila:example Slider-05
func Slider05(model *Model) {
	// Initialize model.Low and model.High with ui.NewSignal(20.0) and ui.NewSignal(80.0).
	slider.RangeSlider(model.Low, model.High, 0, 100, slider.Options{
		Label: prop.Str("Usage range"),
		Step:  5,
	})
}

// Slider06 demonstrates a slider paired with a synchronized numeric input field.
//
//mila:example Slider-06
func Slider06(model *Model) {
	// Initialize model.Value with ui.NewSignal(60.0) on the owning model.
	slider.Input(model.Value, 0, 100, slider.SliderInputOptions{
		Options: slider.Options{
			Label:     prop.Str("Volume"),
			Step:      1,
			StartIcon: icons.Volume1(),
			EndIcon:   icons.Volume2(),
		},
		InputLabel: prop.Str("Volume value"),
	})
}

// Slider07 demonstrates a standard elastic segmented slider.
//
//mila:example Slider-07
func Slider07(model *Model) {
	// Initialize model.Value with ui.NewSignal(60.0) on the owning model.
	slider.ElasticSlider(model.Value, 0, 100, slider.ElasticSliderOptions{
		Label: prop.Str("Volume"),
	})
}

// Slider08 demonstrates a slim elastic segmented slider.
//
//mila:example Slider-08
func Slider08(model *Model) {
	// Initialize model.Value with ui.NewSignal(60.0) on the owning model.
	slider.ElasticSlider(model.Value, 0, 100, slider.ElasticSliderOptions{
		Label: prop.Str("Volume"),
		Slim:  true,
	})
}
