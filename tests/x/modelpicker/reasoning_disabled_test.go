package modelpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestReasoningDisabledContracts(t *testing.T) {
	t.Run("ReasoningSlider", func(t *testing.T) {
		var sel *ui.Signal[string]
		var changes int
		levels := sampleReasoningLevels()
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				sel = ui.NewSignal("low")
				changes = 0
				return modelpicker.ReasoningSlider(sel, levels, modelpicker.ReasoningSliderOptions{
					Label:    prop.Str("Effort"),
					OnChange: func(string) { changes++ },
				})
			},
			ChurnInternal: func(*testkit.Harness) {
				sel.Set("medium")
			},
			Trigger: func(h *testkit.Harness) {
				a := h.MustAccessByRole(ui.RoleSlider, "Effort")
				h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W - 16, Y: a.Bounds.Y + a.Bounds.H/2})
			},
			Fires: func() int { return changes },
		})
	})

	t.Run("BasicSlider", func(t *testing.T) {
		var sel *ui.Signal[string]
		var changes int
		levels := sampleBasicReasoningLevels()
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				sel = ui.NewSignal("low")
				changes = 0
				return modelpicker.BasicSlider(sel, levels, modelpicker.BasicSliderOptions{
					Label:    prop.Str("Basic Effort"),
					OnChange: func(string) { changes++ },
				})
			},
			ChurnInternal: func(*testkit.Harness) {
				sel.Set("medium")
			},
			Trigger: func(h *testkit.Harness) {
				a := h.MustAccessByRole(ui.RoleSlider, "Basic Effort")
				h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W - 10, Y: a.Bounds.Y + a.Bounds.H/2})
			},
			Fires: func() int { return changes },
		})
	})
}
