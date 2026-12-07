package slider_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSliderNaNAndStepConsistency(t *testing.T) {
	low, high := math.NaN(), 80.0
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(24).Children(func() {
			slider.RangeSlider(c, &low, &high, 0, 100, slider.Options{
				Label:    "Budget",
				Step:     10,
				OnChange: func() { changes++ },
			})
		})
	}, 420, 140)
	tt.Frame()

	// Keyboard step on low thumb recovers cleanly from NaN and snaps to step grid within [0, high].
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if math.IsNaN(low) || low < 0 || low > high || math.Mod(low, 10) != 0 {
		t.Fatalf("RangeSlider after NaN + KeyRight gave low=%v high=%v, want finite step-aligned in [0,%v]", low, high, high)
	}
	if changes != 1 {
		t.Fatalf("changes = %d, want 1", changes)
	}
}
