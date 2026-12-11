package slider_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSliderNaNAndStepConsistency(t *testing.T) {
	low := ui.NewSignal(math.NaN())
	high := ui.NewSignal(80.0)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
			slider.RangeSlider(low, high, 0, 100, slider.Options{
				Label:    "Budget",
				Step:     10,
				OnChange: func() { changes++ },
			})
		})
	}, testkit.WithSize(420, 140), testkit.WithMode(theme.AppearanceLight))
	h.Frame()

	// Keyboard step on low thumb recovers cleanly from NaN and snaps to step grid within [0, high].
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyRight)
	lo, hi := low.Peek(), high.Peek()
	if math.IsNaN(lo) || lo < 0 || lo > hi || math.Mod(lo, 10) != 0 {
		t.Fatalf("RangeSlider after NaN + KeyRight gave low=%v high=%v, want finite step-aligned in [0,%v]", lo, hi, hi)
	}
	if changes != 1 {
		t.Fatalf("changes = %d, want 1", changes)
	}
}
