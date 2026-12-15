package gauge_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/gauge"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestGaugeZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	value := ui.NewSignal(42.0)
	thresholds := []gauge.GaugeThreshold{
		{From: 0, Label: "Normal"},
		{From: 75, Label: "High", Tone: gauge.Warning},
		{From: 90, Label: "Critical", Tone: gauge.Danger},
	}

	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Show(mounted, func() {
				gauge.Gauge(value, gauge.Options{
					Label:      prop.Str("CPU utilization"),
					Thresholds: func() []gauge.GaugeThreshold { return thresholds },
				}).Key("gauge-idle")
			})
		})
	}, testkit.WithSize(280, 280))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Retarget value across threshold bands and verify it settles back to zero idle repaints.
	value.Set(84.0)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Retarget again and unmount mid-motion to verify clean animation teardown.
	value.Set(18.0)
	h.SettleFrames(3)
	testkit.AssertCleanUnmount(t, h, mounted)
}
