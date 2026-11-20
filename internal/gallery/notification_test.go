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
		wantIndex := 203 + i
		if i == 6 {
			wantIndex = 640
		}
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.ID != id || entry.Index != wantIndex || entry.NavigationModule != "通知提醒" {
			t.Fatalf("bad notification registration for %s: %+v", code, entry)
		}
		for _, width := range []int{390, 1280} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := ui.NewTester(s.View, width, 900)
			if !tt.HasText(code) {
				t.Fatalf("missing identity %s at %d", code, width)
			}
			source := s.NoticeFamily.Forms[i].source(i, "zh-Hans", false)
			if !strings.Contains(source, "NotificationViewport") || !strings.Contains(source, "notices.Show") {
				t.Fatal("usage omits public viewport or event wiring")
			}
			if i == 5 && (!strings.Contains(source, "NoPauseOnHover: true") || !strings.Contains(source, "ShowProgress: true")) {
				t.Fatal("countdown usage omits either hover policy")
			}
			if i == 2 && !strings.Contains(source, "Duration: -1") {
				t.Fatal("persistent demo differs from code")
			}
			if i == 6 && (!strings.Contains(source, "NotificationViewportWithOptions") || !strings.Contains(source, "NotificationStackCollapsible")) {
				t.Fatal("collapsible stack usage omits NotificationViewportWithOptions or NotificationStackCollapsible")
			}
			if allocs := testing.AllocsPerRun(20, func() { s.NoticeFamily.Forms[i].source(i, "zh-Hans", false) }); allocs != 0 {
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

func TestNotificationGalleryStackClearStaysClickable(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, locale := range []string{"zh-Hans", "en"} {
			t.Run(fmt.Sprintf("%s/%d", locale, width), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/Notification-05")
				tt := ui.NewTester(s.View, width, 900)
				tt.SetLocale(locale)
				stackTitle := noticeCopy(locale, "StackTitle")
				if err := tt.Click(noticeCopy(locale, "OpenStack")); err != nil {
					t.Fatal(err)
				}
				if _, ok := tt.Find(fmt.Sprintf("%s 4", stackTitle)); !ok {
					t.Fatal("stack trigger did not show the latest notice")
				}
				title, ok := tt.Find(fmt.Sprintf("%s 2", stackTitle))
				if !ok || title.Y < browserToolbarHeight {
					t.Fatalf("oldest visible notification overlapped the toolbar: %+v", title)
				}
				dark := s.Dark
				themeAction := "shellDark"
				if dark {
					themeAction = "shellLight"
				}
				mustClick(t, tt, galleryText(locale, "shellAppearance"))
				if err := tt.Click(galleryText(locale, themeAction)); err != nil || s.Dark == dark {
					t.Fatalf("stack blocked the toolbar's theme action: %v", err)
				}
				if err := tt.Click(noticeCopy(locale, "Clear")); err != nil {
					t.Fatal(err)
				}
				for i := 1; i <= 4; i++ {
					if _, ok := tt.Find(fmt.Sprintf("%s %d", stackTitle, i)); ok {
						t.Fatalf("notice %d remained after Clear", i)
					}
				}
			})
		}
	}
}

func TestNotificationCollapsibleGalleryStageAndMorph(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Notification-07")
	tt := ui.NewTester(s.View, 1280, 900)
	if err := tt.Click(noticeCopy("zh-Hans", "FoldedOpenBatch")); err != nil {
		t.Fatal(err)
	}
	tt.Move(20, 20)
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText(noticeCopy("zh-Hans", "FoldedBillingTitle")) {
		t.Fatal("collapsible batch did not open front notice")
	}
	// Tucked back notice controls remain hidden while folded; hovering expands them.
	front, ok := tt.Find(noticeCopy("zh-Hans", "FoldedBillingTitle"))
	if !ok {
		t.Fatal("missing front notice")
	}
	tt.Move(front.X+20, front.Y+8)
	tt.Advance(450 * time.Millisecond)
	if !tt.HasText(noticeCopy("zh-Hans", "FoldedMemberTitle")) || !tt.HasText(noticeCopy("zh-Hans", "FoldedStorageTitle")) {
		t.Fatal("hovering collapsible stack did not reveal older notices")
	}
	// Same-ID sync morph updates in place and survives navigation to another page.
	if err := tt.Click(noticeCopy("zh-Hans", "FoldedSyncStart")); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(noticeCopy("zh-Hans", "FoldedSyncFinish")); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText(noticeCopy("zh-Hans", "FoldedSyncDoneTitle")) {
		t.Fatal("same-ID morph did not update collapsible stack notice")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	if !s.NoticeFamily.Collapsible || !tt.HasText(noticeCopy("zh-Hans", "FoldedSyncDoneTitle")) {
		t.Fatal("collapsible mode or active stack lost on page navigation")
	}
}

func TestNotificationCollapsibleBillingExpiresAcrossPages(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Notification-07")
	tt := ui.NewTester(s.View, 1280, 900)
	if err := tt.Click(noticeCopy("zh-Hans", "FoldedOpenBatch")); err != nil {
		t.Fatal(err)
	}
	s.RestoreBrowserLocation("#components/Notification-06")
	tt.Frame()
	tt.Move(1, 20)
	tt.Advance(15 * time.Second)
	if !tt.HasText(noticeCopy("zh-Hans", "FoldedBillingTitle")) {
		t.Fatal("billing notice should keep its longer lifetime across navigation")
	}
	tt.Advance(11 * time.Second)
	if tt.HasText(noticeCopy("zh-Hans", "FoldedBillingTitle")) {
		t.Fatal("billing notice must expire across navigation")
	}
	if !strings.Contains(s.NoticeFamily.Forms[6].source(6, "en", false), "Duration: -1") {
		t.Fatal("usage should retain persistent action example")
	}
}
