package gallery

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNotificationCenterModuleIdentityAndLocaleGroups(t *testing.T) {
	entry, ok := LookupCatalogCode("NotificationCenter-01")
	if !ok || entry.ID != "notification-center" || entry.Index != 708 || entry.NavigationGroup != "反馈与状态" || entry.NavigationModule != "通知中心" {
		t.Fatalf("unexpected catalog placement: %+v", entry)
	}
	state := New()
	defer state.Close()
	wantCode := compiledExample("NotificationCenter-01")
	for _, locale := range []string{"zh-Hans", "en"} {
		state.locale = locale
		detail := entry.sections(state)
		if detail.BuildCode != nil || detail.resolveCode() != wantCode {
			t.Fatalf("NotificationCenter-01 expected static compiled example in %s: dynamic=%v", locale, detail.BuildCode != nil)
		}
	}

	var d notificationCenterDemo
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { d.render() })
	}, 640, 720)
	items := slices.Clone(*d.items.Peek())
	items[0].Read = true
	d.adopt(items)
	tt.SetLocale("zh-Hans")
	if (*d.items.Peek())[0].Title != galleryText("zh-Hans", "ncIndex") || (*d.items.Peek())[0].Group != galleryText("zh-Hans", "ncToday") || (*d.items.Peek())[3].Group != galleryText("zh-Hans", "ncEarlier") || !(*d.items.Peek())[0].Read || d.center.UnreadCount() != 2 {
		t.Fatal("locale adoption lost translated content, groups or read facts")
	}
	tt.SetLocale("en")
	if (*d.items.Peek())[0].Title != galleryText("en", "ncIndex") || (*d.items.Peek())[0].Group != galleryText("en", "ncToday") || (*d.items.Peek())[3].Group != galleryText("en", "ncEarlier") || !(*d.items.Peek())[0].Read {
		t.Fatal("reverse locale adoption lost host facts")
	}

	for range 4 {
		mustClick(t, tt, "Add update")
	}
	first, latest := (*d.items.Peek())[3], (*d.items.Peek())[0]
	if first.ID == latest.ID || first.Title == latest.Title || first.Preview == items[0].Preview || first.Title == (*d.items.Peek())[2].Title {
		t.Fatal("new updates must have distinct identities and content")
	}
	mustClick(t, tt, "Notification center, 6 Unread")
	row, ok := tt.AccessByRole(ui.RoleButton, latest.Title)
	if !ok {
		t.Fatal("newest update is not accessible by its title")
	}
	tt.MoveTo(row.Bounds.Center())
	mustClick(t, tt, "View result")
	if d.selected.Peek() != latest.ID || !tt.HasText(latest.Title) {
		t.Fatal("viewing a repeated topic did not select the correct document")
	}
	mustClick(t, tt, "Notification center, 6 Unread")
	mustClick(t, tt, "Clear read")
	tt.Key(0, ui.KeyEscape)
	unknown := items[0]
	unknown.ID = "external"
	d.adopt(append(*d.items.Peek(), unknown))
	tt.SetLocale("zh-Hans")
	got := *d.items.Peek()
	if len(got) != 7 || got[6] != unknown || d.selected.Peek() != latest.ID || !tt.HasText("会议纪要 · 2026-11-30") {
		t.Fatal("clearing read items or translating changed the selection or an unrelated item")
	}
	if got := got[3]; got.ID != first.ID || got.Title != "会议纪要 · 2026-12-07" || got.Detail != galleryText("zh-Hans", "ncMinutesDetail") {
		t.Fatalf("locale change lost the earlier update: %+v", got)
	}
}

func TestNotificationCenterTaskUpdateSurvivesLocaleChange(t *testing.T) {
	var d notificationCenterDemo
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { d.render() })
	}, 640, 720)
	tt.SetLocale("en")
	if err := tt.Click("Complete index task"); err != nil {
		t.Fatal(err)
	}
	if (*d.items.Peek())[2].Preview != galleryText("en", "ncIndexPreview") || (*d.items.Peek())[2].Read {
		t.Fatal("completed task retained failure preview or became read")
	}
	tt.SetLocale("zh-Hans")
	if (*d.items.Peek())[2].Title != galleryText("zh-Hans", "ncRecovered") || (*d.items.Peek())[2].Preview != galleryText("zh-Hans", "ncIndexPreview") {
		t.Fatal("locale adoption lost completion facts")
	}
}

func TestNotificationCenterDetailHostOwnsIntentsAndRefresh(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/NotificationCenter-01")
	tt := newGalleryTester(t, s.View, 1440, 1000)
	tt.SetLocale("en")
	d := &s.NotificationCenter[0]

	mustClick(t, tt, "Hold state changes")
	mustClick(t, tt, "Notification center, 3 Unread")
	if !tt.HasText("Today") || !tt.HasText("Earlier") {
		t.Fatal("opened gallery center missed Today/Earlier groups")
	}
	mustClick(t, tt, "Mark all read")
	if !d.center.Open.Peek() || d.center.UnreadCount() != 3 {
		t.Fatal("held bulk change altered accepted host facts")
	}
	tt.Key(0, ui.KeyEscape)
	mustClick(t, tt, "Hold state changes")
	mustClick(t, tt, "Add update")
	mustClick(t, tt, "Notification center, 4 Unread")
	mustClick(t, tt, "Mark all read")
	if d.center.UnreadCount() != 0 || len(*d.items.Peek()) != 5 {
		t.Fatal("accepted batch did not mark all current arrivals read")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.HasText("5 read") {
		t.Fatal("workspace summary must show the number of read items after closing the center")
	}
	mustClick(t, tt, "Complete index task")
	mustClick(t, tt, "Notification center, 1 Unread")
	mustClick(t, tt, "Unread")
	tt.Advance(time.Second)
	if tt.HasText("Earlier") {
		t.Fatal("read-only Earlier group remained visible in Unread filter")
	}
	row, ok := tt.AccessByRole(ui.RoleButton, "Index task completed")
	if !ok {
		t.Fatal("same-ID refresh did not appear in Unread")
	}
	tt.MoveTo(ui.Point{X: row.Bounds.X + 12, Y: row.Bounds.Y + row.Bounds.H/2})
	mustClick(t, tt, "View result")
	if d.center.Open.Peek() || d.selected.Peek() != "task" || d.center.UnreadCount() != 1 || !tt.HasText("Index task completed") {
		t.Fatal("object navigation changed accepted read facts or missed its stable ID")
	}

	mustClick(t, tt, "Notification center, 1 Unread")
	mustClick(t, tt, "Clear read")
	if len(*d.items.Peek()) != 1 || (*d.items.Peek())[0].ID != "task" {
		t.Fatal("Clear read removed the refreshed unread item")
	}
	mustClick(t, tt, "Mark all read")
	tt.Key(0, ui.KeyEscape)
	complete, ok := tt.AccessByRole(ui.RoleButton, "Complete index task")
	if !ok {
		t.Fatal("missing completion action")
	}
	tt.ClickAt(ui.Point{X: complete.Bounds.X + complete.Bounds.W/2, Y: complete.Bounds.Y + complete.Bounds.H/2})
	if d.center.UnreadCount() != 0 {
		t.Fatal("repeating completion restored a read notification to Unread")
	}
	if !complete.Disabled {
		t.Fatal("already completed action is still available")
	}

	mustClick(t, tt, "Notification center, 0 Unread")
	s.RestoreBrowserLocation("#components/module/notification-center")
	tt.Frame()
	tt.Advance(time.Second)
	if d.center.Open.Peek() || s.Mode != "module" {
		t.Fatal("navigating to the module left the detail overlay open")
	}
	s.RestoreBrowserLocation("#components/NotificationCenter-01")
	tt.Frame()
	if d.center.Open.Peek() || len(*d.items.Peek()) != 1 || !(*d.items.Peek())[0].Read || d.selected.Peek() != "task" {
		t.Fatal("return to detail reset host facts or reopened the overlay")
	}
}
