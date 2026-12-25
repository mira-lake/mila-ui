package statusbar_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
)

func TestStatusBarZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	segs := ui.NewSignalFunc([]statusbar.Segment{
		{ID: "d1", Label: "09-01", Status: statusbar.Operational},
		{ID: "d2", Label: "09-02", Status: statusbar.Degraded, Description: "Elevated latency"},
	}, nil)
	var insp statusbar.Inspection

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					statusbar.Bar(segs, statusbar.Options{
						Label:      prop.Str("API Gateway"),
						ShowLegend: true,
						ShowCounts: true,
						Inspection: &insp,
					}).Key("statusbar-idle")

					statusbar.Legend(statusbar.DefaultStatuses(), statusbar.LegendOptions{
						Inspection: &insp,
					}).Key("statusbar-legend-idle")
				})
			})
		})
	}, testkit.WithSize(460, 240))

	testkit.Settle(t, h, 240)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Transition a segment in place, settle, and re-verify zero idle repaints.
	segs.Set([]statusbar.Segment{
		{ID: "d1", Label: "09-01", Status: statusbar.Operational},
		{ID: "d2", Label: "09-02", Status: statusbar.Operational},
	})
	h.Frame()
	testkit.Settle(t, h, 300)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
}
