package spinner_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spinner"
)

func TestSpinnerZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("PausedWindowZeroIdleAndActiveUnmount", func(t *testing.T) {
		mounted := ui.NewSignal(true)

		h := testkit.New(t, func() {
			ui.Box().Style(s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					spinner.Spinner(spinner.Options{
						Size:  spinner.Large,
						Label: prop.Str("Syncing workspace"),
					}).Key("spinner-idle")
				})
			})
		}, testkit.WithSize(160, 120))

		// Let the spinner tick while active.
		h.SettleFrames(8)

		// Pause via inactive window and verify zero idle repaints while paused.
		h.SetWindowActive(false)
		h.Frame()
		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Resume active animation, tick frames, and verify clean unmount stops all timers/frames.
		h.SetWindowActive(true)
		h.SettleFrames(8)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("ReducedMotionActiveCleanUnmount", func(t *testing.T) {
		mounted := ui.NewSignal(true)

		h := testkit.New(t, func() {
			ui.Box().Style(s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					spinner.Spinner(spinner.Options{
						Size:  spinner.XLarge,
						Label: prop.Str("Loading"),
					}).Key("spinner-reduced-active")
				})
			})
		}, testkit.WithSize(160, 120), testkit.WithReduceMotion(true))

		h.SettleFrames(10)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}
