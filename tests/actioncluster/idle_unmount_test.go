package actioncluster_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestActionClusterZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("ClosedOpenAndUnmountWhileOpen", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		open := ui.NewSignal(false)
		items := []actioncluster.Item{
			{ID: "note", Label: "Quick note", Icon: icons.FileText()},
			{ID: "terminal", Label: "Open terminal", Icon: icons.Terminal(), Status: actioncluster.StatusSuccess},
			{ID: "search", Label: "Find files", Icon: icons.Search()},
		}

		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Show(mounted, func() {
					actioncluster.Cluster(open, items, actioncluster.Options{
						Label:      prop.Str("Quick actions"),
						CloseLabel: prop.Str("Close actions"),
						Layout:     actioncluster.LayoutFanUp,
					}).Key("actioncluster-idle")
				})
			})
		}, testkit.WithSize(480, 360))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		h.MustClick("Quick actions")
		testkit.Settle(t, h, 120)
		if !open.Peek() {
			t.Fatal("Cluster did not open on click")
		}
		if _, ok := h.AccessNamed("Quick note"); !ok {
			t.Fatal("Cluster item did not appear when open")
		}
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("PulsingItemReducedMotionAndActiveUnmount", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		open := ui.NewSignal(true)
		items := []actioncluster.Item{
			{ID: "sync", Label: "Sync status", Icon: icons.RefreshCw(), Status: actioncluster.StatusSuccess, Pulse: true},
			{ID: "note", Label: "Quick note", Icon: icons.FileText()},
		}

		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Show(mounted, func() {
					actioncluster.Cluster(open, items, actioncluster.Options{
						Label:  prop.Str("Quick actions"),
						Layout: actioncluster.LayoutFanUp,
					}).Key("actioncluster-pulse-reduced")
				})
			})
		}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)

		// Active pulse under normal motion must tick cleanly and stop completely on unmount.
		activeMounted := ui.NewSignal(true)
		activeOpen := ui.NewSignal(true)
		hActive := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Show(activeMounted, func() {
					actioncluster.Cluster(activeOpen, items, actioncluster.Options{
						Label:  prop.Str("Quick actions"),
						Layout: actioncluster.LayoutFanUp,
					}).Key("actioncluster-pulse-active")
				})
			})
		}, testkit.WithSize(480, 360))

		hActive.SettleFrames(8)
		testkit.AssertCleanUnmount(t, hActive, activeMounted)
	})
}

func unknownPulse(t testing.TB) *testkit.Harness {
	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(ui.NewSignal(true), []actioncluster.Item{
				{ID: "unknown", Label: "Unknown", Status: actioncluster.StatusTone(255), Pulse: true},
			}, actioncluster.Options{})
		})
	}, testkit.WithSize(480, 360))
	h.SettleFrames(120)
	return h
}

func TestClusterUnknownPulseIdle(t *testing.T) {
	unknownPulse(t).AssertZeroIdleRepaints(100)
}

func BenchmarkClusterUnknownPulse(b *testing.B) {
	h := unknownPulse(b)
	before := h.Stats().Painted
	for b.Loop() {
		h.Frame()
	}
	b.ReportMetric(float64(h.Stats().Painted-before)/float64(b.N), "paints/op")
}
