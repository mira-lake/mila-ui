package notification_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/notification"
)

func TestAbsentNotificationState(t *testing.T) {
	var st *notification.State
	testkit.New(t, func() {
		if id := st.Show(notification.Options{}); id != "" {
			t.Error("missing state created toast")
		}
		st.Dismiss("absent")
		st.DismissAll()
		notification.NotificationViewport(st)
	}, testkit.WithSize(200, 120))
}
