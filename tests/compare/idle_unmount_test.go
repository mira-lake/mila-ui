package compare_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/compare"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCompareAndWipeZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	position := ui.NewSignal(0.5)
	activePane := ui.NewSignal(compare.Before)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					compare.Compare(position, compare.Options{
						Label:       prop.Str("Before and after"),
						BeforeLabel: prop.Str("Before"),
						AfterLabel:  prop.Str("After"),
					}, func() {
						ui.Box().Style(s.Size(s.Fill)).Children(func() { ui.Text("Original frame") })
					}, func() {
						ui.Box().Style(s.Size(s.Fill)).Children(func() { ui.Text("Updated frame") })
					}).Style(s.Width(360), s.Height(140)).Key("compare-idle")

					compare.Wipe(activePane.Get, compare.WipeOptions{}, func() {
						ui.Box().Style(s.Size(s.Fill)).Children(func() { ui.Text("Pane A") })
					}, func() {
						ui.Box().Style(s.Size(s.Fill)).Children(func() { ui.Text("Pane B") })
					}).Style(s.Width(360), s.Height(120)).Key("wipe-idle")
				})
			})
		})
	}, testkit.WithSize(460, 360))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Shift divider position and trigger a Wipe transition, then verify both settle to zero idle repaints.
	position.Set(0.25)
	activePane.Set(compare.After)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
