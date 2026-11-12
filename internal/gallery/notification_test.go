package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestNotificationGalleryRegistrationAndUsage(t *testing.T) {
	for i, id := range notificationIDs {
		code := fmt.Sprintf("Notification-%02d", i+1)
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.ID != id || entry.Index != 203+i || entry.NavigationModule != "通知提醒" {
			t.Fatalf("bad notification registration: %+v", entry)
		}
		for _, width := range []int{390, 1280} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := ui.NewTester(s.View, width, 900)
			if !tt.HasText(code) {
				t.Fatalf("missing identity %s at %d", code, width)
			}
			source := s.NoticeFamily.Forms[i].source(i, "zh-Hans")
			if !strings.Contains(source, "NotificationViewport") || !strings.Contains(source, "notices.Show") {
				t.Fatal("usage omits public viewport or event wiring")
			}
			if i == 5 && (!strings.Contains(source, "NoPauseOnHover: true") || !strings.Contains(source, "ShowProgress: true")) {
				t.Fatal("countdown usage omits either hover policy")
			}
			if i == 2 && !strings.Contains(source, "Duration: -1") {
				t.Fatal("persistent demo differs from code")
			}
			if allocs := testing.AllocsPerRun(20, func() { s.NoticeFamily.Forms[i].source(i, "zh-Hans") }); allocs != 0 {
				t.Fatalf("cached source allocated: %v", allocs)
			}
			s.Close()
		}
	}
}

func TestNotificationGalleryGlobalViewportAndPageChange(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Notification-06")
	tt := ui.NewTester(s.View, 1280, 900)
	if err := tt.Click("悬停时暂停"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText(noticeCopy("zh-Hans", "PauseBody")) {
		t.Fatal("trigger did not open the actual global notification")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	tt.Move(1, 890)
	tt.Advance(9 * time.Second)
	if tt.HasText(noticeCopy("zh-Hans", "PauseBody")) {
		t.Fatal("originating page change prevented expiration")
	}

}
