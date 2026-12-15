package timer_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func TestTimerZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	base := time.Date(2026, time.November, 12, 12, 0, 0, 0, time.UTC)

	t.Run("IdleControlledTickAndSettled", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		dur := ui.NewSignal(45 * time.Second)
		st := ui.NewSignal(timer.Idle)
		event := ui.NewSignal(base.Add(-3 * time.Minute))
		now := ui.NewSignal(base)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(360), s.Gap(12), s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					ui.Column().Style(s.Gap(12)).Children(func() {
						timer.Timer(dur.Get, timer.Options{
							Label:  prop.Str("Build elapsed"),
							Format: timer.Clock,
							Status: st.Get,
						}).Key("timer-readout-idle")

						timer.Controls(dur.Get, timer.Options{
							Label:  prop.Str("Session timer"),
							Format: timer.Clock,
							Status: st.Get,
						}, timer.ControlOptions{
							OnStart: func() { st.Set(timer.Running) },
							OnPause: func() { st.Set(timer.Paused) },
							OnReset: func() { st.Set(timer.Idle); dur.Set(0) },
						}).Key("timer-controls-idle")

						timer.RelativeTime(event.Get, now.Get, timer.RelativeTimeOptions{
							Label: prop.Str("Last synced"),
						}).Key("timer-relative-idle")
					})
				})
			})
		}, testkit.WithSize(420, 260), testkit.WithNow(base))
		h.SetLocale("en")

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Advance host-owned duration and status, pause, settle, and re-verify zero idle repaints.
		st.Set(timer.Running)
		dur.Set(46 * time.Second)
		now.Set(base.Add(2 * time.Minute))
		h.Frame()
		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		st.Set(timer.Paused)
		h.Frame()
		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("ActiveRunningAndPopoverCleanUnmount", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		dur := ui.NewSignal(15 * time.Second)
		st := ui.NewSignal(timer.Ending)
		event := ui.NewSignal(base.Add(-20 * time.Second))
		now := ui.NewSignal(base)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(360), s.Gap(12), s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					ui.Column().Style(s.Gap(12)).Children(func() {
						timer.Controls(dur.Get, timer.Options{
							Label:     prop.Str("Countdown"),
							Countdown: true,
							Status:    st.Get,
						}, timer.ControlOptions{
							OnStart: func() {},
							OnPause: func() {},
							OnReset: func() {},
						}).Key("timer-ending-active")

						timer.RelativeTime(event.Get, now.Get, timer.RelativeTimeOptions{
							Label: prop.Str("Updated"),
						}).Key("timer-relative-active")
					})
				})
			})
		}, testkit.WithSize(420, 260), testkit.WithNow(base))
		h.SetLocale("en")

		// Open RelativeTime detail popover while timer is in Ending status, step frames, then unmount cleanly.
		h.MustClick("Updated")
		h.SettleFrames(8)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}
