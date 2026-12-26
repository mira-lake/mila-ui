package meter_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMeterZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	segments := []meter.UsageSegment{
		{ID: "code", Label: "Code", Value: 42},
		{ID: "docs", Label: "Docs", Value: 18},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				meter.UsageMeter(60.0, 100.0, meter.UsageMeterOptions{
					Label:    prop.Str("Storage usage"),
					Unit:     prop.Str("GB"),
					Segments: func() []meter.UsageSegment { return segments },
				}).Key("usage-meter-idle")
			})
		})
	}, testkit.WithSize(520, 480))
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
