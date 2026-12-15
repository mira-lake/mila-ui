package progressring_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestProgressRingZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("DiscreteAndContinuousSettleAndUnmount", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		completed := ui.NewSignal(2)
		largeDone := ui.NewSignal(10)

		h := testkit.New(t, func() {
			ui.Row().Style(s.Gap(16), s.Padding(16), s.Align(s.Center)).Children(func() {
				ui.Show(mounted, func() {
					ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
						progressring.Ring(5, completed.Get, progressring.Options{
							Size:   progressring.Large,
							Center: prop.Str("2"),
							Label:  prop.Str("Task checklist"),
						}).Key("progressring-discrete-idle")

						progressring.Ring(24, largeDone.Get, progressring.Options{
							Size:  progressring.XLarge,
							Label: prop.Str("Batch sync"),
						}).Key("progressring-continuous-idle")
					})
				})
			})
		}, testkit.WithSize(240, 120))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Advance progress counts, settle transition, and re-verify zero idle repaints.
		completed.Set(4)
		largeDone.Set(18)
		h.Frame()
		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Trigger another progress update and unmount mid-motion to verify clean teardown.
		completed.Set(5)
		largeDone.Set(24)
		h.SettleFrames(2)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("InProgressActiveUnmount", func(t *testing.T) {
		mounted := ui.NewSignal(true)

		h := testkit.New(t, func() {
			ui.Box().Style(s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					progressring.Ring(6, 2, progressring.Options{
						InProgress: func() int { return 2 },
						Size:       progressring.XLarge,
						Label:      prop.Str("Active tasks"),
					}).Key("progressring-inprogress-active")
				})
			})
		}, testkit.WithSize(160, 120))

		h.SettleFrames(8)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}
