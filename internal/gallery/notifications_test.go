package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestG08NotificationConsumer(t *testing.T) {
	d := newNotificationInboxDemo()
	d.State.Selected = "failed"
	d.read("failed")
	d.State.DeliveryOpen = map[string]bool{"failed": true}
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(false)); d.View(c) }, 700, 1100)
	if len(d.Intents) != 0 {
		t.Fatal("reading delivered")
	}
	mustClick(t, tt, "标记已读")
	if len(d.Intents) != 1 || d.Intents[0].Action != "mark-read" {
		t.Fatal("mark read executed another intent")
	}
	mustClick(t, tt, "仅重试失败出口")
	v := d.Intents[1]
	if v.Action != "retry-exits" || len(v.Exits) != 1 || v.Exits[0] != "bark" {
		t.Fatal("retried success or unknown")
	}
	shot(t, tt, "g08-notification-detail")
}
