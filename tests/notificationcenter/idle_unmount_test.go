package notificationcenter_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
)

func TestNotificationCenterZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	st := notificationcenter.NewState()
	if err := st.SetItems([]notificationcenter.Item{
		{ID: "n1", Title: "Build completed", Preview: "All targets compiled cleanly"},
		{ID: "n2", Title: "Review ready", Preview: "Two comments pending", Read: true},
	}); err != nil {
		t.Fatal(err)
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				notificationcenter.Center(st, notificationcenter.Options{
					OnIntent: func(notificationcenter.Intent) {},
					OnAction: func(string) {},
				}).Key("notification-center-idle")
			})
		})
	}, testkit.WithSize(560, 480))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open the notification popover, toggle the unread filter, settle, verify zero idle repaints, then unmount while open.
	st.SetOpen(true)
	h.Frame()
	testkit.Settle(t, h, 120)
	if !h.HasText("Build completed") {
		t.Fatalf("NotificationCenter popover did not open: texts=%v", h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	st.SetUnreadOnly(true)
	h.Frame()
	testkit.Settle(t, h, 120)
	if h.HasText("Review ready") || !h.HasText("Build completed") {
		t.Fatalf("Unread filter did not update rows: texts=%v", h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
}
