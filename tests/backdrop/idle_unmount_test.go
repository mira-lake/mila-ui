package backdrop_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/backdrop"
)

func TestBackdropZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("RestHoverAndDismissSettle", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		dismissed := ui.NewSignal(false)

		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Show(mounted, func() {
					backdrop.Hexagon(backdrop.HexagonOptions{
						CellSize:     64,
						CellGap:      3,
						Dismissed:    dismissed.Get,
						ExitStyle:    backdrop.HexagonExitRipple,
						ExitDuration: 240 * time.Millisecond,
					}, func() {
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
							ui.Text("Foreground content")
						})
					}).Key("backdrop-idle")
				})
			})
		}, testkit.WithSize(480, 360))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Trigger pointer hover trail, then leave and verify return to zero idle repaints.
		h.MoveTo(ui.Point{X: 200, Y: 160})
		h.SettleFrames(4)
		h.MoveTo(ui.Point{X: 260, Y: 180})
		h.SettleFrames(4)
		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Trigger exit transition and verify settled dismissed state has zero idle repaints.
		dismissed.Set(true)
		h.Frame()
		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("UnmountMidExitTransition", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		dismissed := ui.NewSignal(false)

		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Show(mounted, func() {
					backdrop.Hexagon(backdrop.HexagonOptions{
						CellSize:     64,
						CellGap:      3,
						Dismissed:    dismissed.Get,
						ExitStyle:    backdrop.HexagonExitSweep,
						ExitDuration: 320 * time.Millisecond,
					}, func() {
						ui.Text("Foreground")
					}).Key("backdrop-mid-exit")
				})
			})
		}, testkit.WithSize(480, 360))

		testkit.Settle(t, h, 120)
		dismissed.Set(true)
		h.SettleFrames(3)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}
