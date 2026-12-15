package status_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	statusui "github.com/mira-lake/mila-ui/ui/status"
)

func TestStatusZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	indState := ui.NewSignal(statusui.Pending)
	tone := ui.NewSignal(statusui.SessionIdle)
	saveState := ui.NewSignal(statusui.Confirmed)
	message := ui.NewSignal("Synced")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					statusui.Indicator(indState.Get, statusui.StatusIndicatorOptions{
						Label: prop.Str("Build"),
					}).Key("indicator-idle")

					statusui.TaskMarker(indState.Get, statusui.TaskMarkerOptions{
						Text: prop.Str("1"),
					}).Key("marker-idle")

					statusui.SessionStatusDot(tone.Get, statusui.SessionStatusOptions{}).Key("session-dot-idle")

					statusui.SaveFeedback(saveState.Get, message).Key("save-feedback-idle")

					statusui.LocalFeedback(message, statusui.LocalFeedbackOptions{}).Key("local-feedback-idle")
				})
			})
		})
	}, testkit.WithSize(420, 320))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Transition settled states, settle, and re-verify zero idle repaints.
	indState.Set(statusui.Done)
	tone.Set(statusui.SessionUnread)
	message.Set("Updated")
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestStatusPulsingReducedAndActiveCleanUnmount(t *testing.T) {
	t.Run("reduced-motion-zero-idle", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(16), s.Gap(12)).Children(func() {
				ui.Show(mounted, func() {
					statusui.Indicator(func() statusui.State { return statusui.Running }, statusui.StatusIndicatorOptions{
						Label: prop.Str("Sync"),
					}).Key("ind-running-reduced")
					statusui.SessionStatusDot(func() statusui.SessionTone { return statusui.SessionRunning }, statusui.SessionStatusOptions{}).Key("dot-running-reduced")
				})
			})
		}, testkit.WithSize(320, 180), testkit.WithReduceMotion(true))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("active-pulsing-unmount-stops-timers", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(16), s.Gap(12)).Children(func() {
				ui.Show(mounted, func() {
					statusui.Indicator(func() statusui.State { return statusui.Running }, statusui.StatusIndicatorOptions{
						Label: prop.Str("Sync"),
					}).Key("ind-running-active")
					statusui.SessionStatusDot(func() statusui.SessionTone { return statusui.SessionRunning }, statusui.SessionStatusOptions{}).Key("dot-running-active")
				})
			})
		}, testkit.WithSize(320, 180))

		// Step several frames while pulsing/spinning, then verify clean unmount stops all timers/frames.
		h.SettleFrames(10)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}
