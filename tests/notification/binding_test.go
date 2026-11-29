package notification_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/notification"
)

func TestAbsentNotificationState(t *testing.T) {
	var s *notification.State
	ui.NewTester(func(c *ui.Context) {
		if id := s.Show(c, notification.Options{}); id != "" {
			t.Error("missing state created toast")
		}
		s.Dismiss(c, "absent")
		s.DismissAll(c)
	}, 200, 120)
}
