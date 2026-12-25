package split_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/split"
)

func TestSplitZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	sideWidth := ui.NewSignal[float32](240)
	mode := ui.NewSignal(split.Both)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(mounted, func() {
				split.Layout(split.Options{
					Width:     720,
					SideWidth: sideWidth,
					Reset:     240,
					Mode:      mode.Get,
				}, func() {
					ui.Box().Style(s.Size(s.Fill), s.Padding(12)).Children(func() { ui.Text("Main pane") })
				}, func() {
					ui.Box().Style(s.Size(s.Fill), s.Padding(12)).Children(func() { ui.Text("Side pane") })
				}).Key("split-layout-idle")
			})
		})
	}, testkit.WithSize(720, 420))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Resize side pane and toggle split mode, verifying zero idle repaints after settling.
	sideWidth.Set(280)
	mode.Set(split.Main)
	h.Frame()
	testkit.Settle(t, h, 120)
	mode.Set(split.Both)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
