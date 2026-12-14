package slider_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
)

func TestSliderDisabledContracts(t *testing.T) {
	t.Run("Slider", func(t *testing.T) {
		var val *ui.Signal[float64]
		var changes int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				val = ui.NewSignal(20.0)
				changes = 0
				return slider.Slider(val, 0, 100, slider.Options{
					Label:    prop.Str("Level"),
					Step:     10,
					OnChange: func() { changes++ },
				})
			},
			ChurnInternal: func(*testkit.Harness) {
				val.Set(30)
			},
			Trigger: func(h *testkit.Harness) {
				a := sliderAccess(t, h, ui.RoleSlider, "Level")
				x, y := sliderPoint(a, 0.8)
				clickXY(h, x, y)
			},
			Fires: func() int { return changes },
		})
	})

	t.Run("RangeSlider", func(t *testing.T) {
		var lo, hi *ui.Signal[float64]
		var changes int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				lo = ui.NewSignal(20.0)
				hi = ui.NewSignal(80.0)
				changes = 0
				return slider.RangeSlider(lo, hi, 0, 100, slider.Options{
					Label:    prop.Str("Budget"),
					Step:     5,
					OnChange: func() { changes++ },
				})
			},
			ChurnInternal: func(*testkit.Harness) {
				lo.Set(25)
			},
			Trigger: func(h *testkit.Harness) {
				a := sliderAccess(t, h, ui.RoleGroup, "Budget")
				x, y := sliderPoint(a, 0.9)
				clickXY(h, x, y)
			},
			Fires: func() int { return changes },
		})
	})

	t.Run("SliderInput", func(t *testing.T) {
		var val *ui.Signal[float64]
		var changes int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				val = ui.NewSignal(20.0)
				changes = 0
				return slider.SliderInput(val, 0, 100, slider.SliderInputOptions{
					Options: slider.Options{
						Label:    prop.Str("Volume"),
						Step:     5,
						OnChange: func() { changes++ },
					},
					InputLabel: prop.Str("Exact volume"),
				})
			},
			ChurnInternal: func(*testkit.Harness) {
				val.Set(30)
			},
			Trigger: func(h *testkit.Harness) {
				a := sliderAccess(t, h, ui.RoleSlider, "Volume")
				x, y := sliderPoint(a, 0.8)
				clickXY(h, x, y)
			},
			Fires: func() int { return changes },
		})
	})

	t.Run("ElasticSlider", func(t *testing.T) {
		var val *ui.Signal[float64]
		var changes int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				val = ui.NewSignal(20.0)
				changes = 0
				return slider.ElasticSlider(val, 0, 100, slider.ElasticSliderOptions{
					Label:    prop.Str("Intensity"),
					Step:     5,
					OnChange: func() { changes++ },
				})
			},
			ChurnInternal: func(*testkit.Harness) {
				val.Set(30)
			},
			Trigger: func(h *testkit.Harness) {
				a := sliderAccess(t, h, ui.RoleSlider, "Intensity")
				clickXY(h, a.Bounds.X+a.Bounds.W*0.8, a.Bounds.Y+a.Bounds.H/2)
			},
			Fires: func() int { return changes },
		})
	})

	t.Run("ReasoningSlider", func(t *testing.T) {
		var sel *ui.Signal[string]
		var changes int
		levels := sampleReasoningLevels()
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				sel = ui.NewSignal("low")
				changes = 0
				return slider.ReasoningSlider(sel, levels, slider.ReasoningSliderOptions{
					Label:    prop.Str("Effort"),
					OnChange: func(string) { changes++ },
				})
			},
			ChurnInternal: func(*testkit.Harness) {
				sel.Set("medium")
			},
			Trigger: func(h *testkit.Harness) {
				a := sliderAccess(t, h, ui.RoleSlider, "Effort")
				clickXY(h, a.Bounds.X+a.Bounds.W-16, a.Bounds.Y+a.Bounds.H/2)
			},
			Fires: func() int { return changes },
		})
	})

	t.Run("BasicReasoningSlider", func(t *testing.T) {
		var sel *ui.Signal[string]
		var changes int
		levels := sampleBasicReasoningLevels()
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				sel = ui.NewSignal("low")
				changes = 0
				return slider.BasicReasoningSlider(sel, levels, slider.BasicReasoningSliderOptions{
					Label:    prop.Str("Basic Effort"),
					OnChange: func(string) { changes++ },
				})
			},
			ChurnInternal: func(*testkit.Harness) {
				sel.Set("medium")
			},
			Trigger: func(h *testkit.Harness) {
				a := sliderAccess(t, h, ui.RoleSlider, "Basic Effort")
				clickXY(h, a.Bounds.X+a.Bounds.W-10, a.Bounds.Y+a.Bounds.H/2)
			},
			Fires: func() int { return changes },
		})
	})
}
