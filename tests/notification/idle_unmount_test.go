package notification_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/notification"
)

func TestNotificationZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("EmptyPersistentAndExpiringSettle", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		var state notification.State

		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Show(mounted, func() {
					notification.Viewport(&state, notification.NotificationViewportOptions{
						Placement: notification.TopEnd,
					}).Key("notification-viewport-idle")
				})
			})
		}, testkit.WithSize(640, 420))
		h.SetLocale("en")

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Show a persistent toast, settle entrance motion, and verify zero idle repaints while visible.
		state.Show(notification.Notice{
			ID:          "sync-ready",
			Title:       "Workspace ready",
			Description: "All indexes are up to date.",
			Tone:        notification.Success,
			Duration:    -1,
		})
		h.Frame()
		testkit.Settle(t, h, 120)
		if !h.HasText("Workspace ready") {
			t.Fatal("Persistent notification did not render")
		}
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Show a finite countdown toast, advance until it expires and exits, and verify return to zero idle repaints.
		state.Show(notification.Notice{
			ID:           "temp-toast",
			Title:        "Draft saved",
			Duration:     400 * time.Millisecond,
			ShowProgress: true,
		})
		h.Frame()
		h.Advance(800 * time.Millisecond)
		testkit.Settle(t, h, 120)
		if h.HasText("Draft saved") {
			t.Fatal("Timed notification did not expire")
		}
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Unmount while the persistent toast is still visible.
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("UnmountWhileCountdownTicking", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		var state notification.State

		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Show(mounted, func() {
					notification.Viewport(&state, notification.NotificationViewportOptions{
						Placement: notification.TopEnd,
					}).Key("notification-ticking-unmount")
				})
			})
		}, testkit.WithSize(640, 420))
		h.SetLocale("en")

		state.Show(notification.Notice{
			ID:           "active-countdown",
			Title:        "Uploading artifact",
			Duration:     3 * time.Second,
			ShowProgress: true,
		})
		h.SettleFrames(8)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}
