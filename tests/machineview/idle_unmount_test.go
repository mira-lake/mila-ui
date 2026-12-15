package machineview_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/machineview"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMachineViewZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var st machineview.State
	machines := ui.NewSignalFunc(sampleMachines(), nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ui.Show(mounted, func() {
				machineview.View(&st, machines, machineview.Options{
					Title:      prop.Str("Cluster health"),
					Subtitle:   prop.Str("Last 30 minutes"),
					StartLabel: prop.Str("10:00"),
					EndLabel:   prop.Str("10:30"),
				}).Key("machineview-idle")
			})
		})
	}, testkit.WithSize(780, 560))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Collapse healthy machines and toggle expansion on the primary node, then verify zero idle repaints.
	st.CollapseAll(machines.Peek())
	h.Frame()
	testkit.Settle(t, h, 120)
	st.SetExpanded("node-alpha", true)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
