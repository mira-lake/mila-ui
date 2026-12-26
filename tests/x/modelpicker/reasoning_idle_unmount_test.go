package modelpicker_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestReasoningSliderContinuousMotionCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	effort := ui.NewSignal("max")
	levels := []modelpicker.Level{
		{ID: "low", Label: "Low"},
		{ID: "max", Label: "Max", Ultra: true},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				modelpicker.ReasoningSlider(effort, levels, modelpicker.ReasoningSliderOptions{
					Label: prop.Str("Peak effort"),
					Speed: func() modelpicker.Speed { return modelpicker.SpeedFast },
				}).Key("reasoning-active")
			})
		})
	}, testkit.WithSize(420, 180))

	// Step several frames so the continuous ultra/fast particle stream ticks, then unmount cleanly.
	h.SettleFrames(10)
	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestPickerIdleAndUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var state modelpicker.State
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			modelpicker.Picker(&state, modelpicker.Options{Models: testkit.Fixed(sampleExecutionModels()), ModelID: prop.Str("row-5.4")})
		})
	}, testkit.WithSize(640, 480))
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestReasoningSliderZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	effort := ui.NewSignal("medium")
	levels := []modelpicker.Level{
		{ID: "low", Label: "Low"},
		{ID: "medium", Label: "Medium"},
		{ID: "high", Label: "High"},
		{ID: "max", Label: "Max", Ultra: true},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(16), s.Gap(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
					modelpicker.ReasoningSlider(effort, levels, modelpicker.ReasoningSliderOptions{
						Label: prop.Str("Effort"),
						Speed: func() modelpicker.Speed { return modelpicker.SpeedStandard },
					}).Key("reasoning-idle")
				})
			})
		})
	}, testkit.WithSize(440, 420))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	effort.Set("high")
	h.Frame()
	testkit.Settle(t, h, 120)
	if effort.Peek() != "high" {
		t.Fatalf("reasoning slider effort = %q, want high", effort.Peek())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
