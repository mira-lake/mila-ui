package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNotificationCenterLocaleAdoptionPreservesReadFacts(t *testing.T) {
	var d notificationCenterDemo
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Children(func() { d.render(c) })
	}, 640, 720)
	d.items[0].Read = true
	d.adopt()
	tt.SetLocale("zh-Hans")
	if d.items[0].Title != galleryText("zh-Hans", "ncIndex") || !d.items[0].Read || d.center.UnreadCount() != 2 {
		t.Fatal("locale adoption lost translated content or read facts")
	}
	tt.SetLocale("en")
	if d.items[0].Title != galleryText("en", "ncIndex") || !d.items[0].Read {
		t.Fatal("reverse locale adoption lost host facts")
	}
}

func TestNotificationCenterTaskUpdateSurvivesLocaleChange(t *testing.T) {
	var d notificationCenterDemo
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Children(func() { d.render(c) })
	}, 640, 720)
	tt.SetLocale("en")
	if err := tt.Click("Complete index task"); err != nil {
		t.Fatal(err)
	}
	if d.items[2].Preview != galleryText("en", "ncIndexPreview") || d.items[2].Read {
		t.Fatal("completed task retained failure preview or became read")
	}
	tt.SetLocale("zh-Hans")
	if d.items[2].Title != galleryText("zh-Hans", "ncRecovered") || d.items[2].Preview != galleryText("zh-Hans", "ncIndexPreview") {
		t.Fatal("locale adoption lost completion facts")
	}
}
