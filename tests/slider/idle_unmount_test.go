package slider_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
)

func TestSliderZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	val := ui.NewSignal(40.0)
	low := ui.NewSignal(20.0)
	high := ui.NewSignal(75.0)
	elasticVal := ui.NewSignal(50.0)
	effort := ui.NewSignal("medium")
	levels := []slider.ReasoningLevel{
		{ID: "low", Label: "Low"},
		{ID: "medium", Label: "Medium"},
		{ID: "high", Label: "High"},
		{ID: "max", Label: "Max", Ultra: true},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(16), s.Gap(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
					slider.Slider(val, 0, 100, slider.Options{
						Label: prop.Str("Volume"),
						Step:  5,
					}).Key("slider-idle")

					slider.RangeSlider(low, high, 0, 100, slider.Options{
						Label: prop.Str("Range"),
						Step:  5,
					}).Key("range-idle")

					slider.ElasticSlider(elasticVal, 0, 100, slider.ElasticSliderOptions{
						Label: prop.Str("Intensity"),
					}).Key("elastic-idle")

					slider.ReasoningSlider(effort, levels, slider.ReasoningSliderOptions{
						Label: prop.Str("Effort"),
						Speed: func() slider.ReasoningSpeed { return slider.ReasoningSpeedStandard },
					}).Key("reasoning-idle")
				})
			})
		})
	}, testkit.WithSize(440, 420))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Trigger value updates via keyboard and signal change, settle, and re-verify idle stability.
	h.MustFocus("Volume")
	h.Key(0, ui.KeyRight)
	effort.Set("high")
	h.Frame()
	testkit.Settle(t, h, 120)
	if val.Peek() <= 40.0 || effort.Peek() != "high" {
		t.Fatalf("slider interaction did not take effect: val=%v effort=%q", val.Peek(), effort.Peek())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestReasoningSliderContinuousMotionCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	effort := ui.NewSignal("max")
	levels := []slider.ReasoningLevel{
		{ID: "low", Label: "Low"},
		{ID: "max", Label: "Max", Ultra: true},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				slider.ReasoningSlider(effort, levels, slider.ReasoningSliderOptions{
					Label: prop.Str("Peak effort"),
					Speed: func() slider.ReasoningSpeed { return slider.ReasoningSpeedFast },
				}).Key("reasoning-active")
			})
		})
	}, testkit.WithSize(420, 180))

	// Step several frames so the continuous ultra/fast particle stream ticks, then unmount cleanly.
	h.SettleFrames(10)
	testkit.AssertCleanUnmount(t, h, mounted)
}
