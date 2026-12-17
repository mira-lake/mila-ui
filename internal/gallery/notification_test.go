package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/notification"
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
			tt := newGalleryTester(t, s.View, float32(width), 900)
			if !tt.HasText(code) {
				t.Fatalf("missing identity %s at %d", code, width)
			}
			detail := s.notificationSections(i)
			want := compiledExample(code)
			source := detail.resolveCode()
			if detail.BuildCode != nil || source != want {
				t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
			}
			if !strings.Contains(source, "notification.Viewport") || !strings.Contains(source, "notices.Show") {
				t.Fatal("usage omits public viewport or event wiring")
			}
			if i == 5 && (!strings.Contains(source, "NoPauseOnHover: true") || !strings.Contains(source, "ShowProgress: true")) {
				t.Fatal("countdown usage omits either hover policy")
			}
			if i == 2 && !strings.Contains(source, "Duration:    -1") {
				t.Fatal("persistent demo differs from code")
			}
			if i == 6 && (!strings.Contains(source, "notification.Viewport(notices, notification.NotificationViewportOptions{") || !strings.Contains(source, "notification.StackCollapsible")) {
				t.Fatal("collapsible stack usage omits notification.Viewport options or notification.StackCollapsible")
			}
			s.locale = "en"
			if got := s.notificationSections(i).resolveCode(); got != want {
				t.Fatalf("%s snippet changed under English locale", code)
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
	tt := newGalleryTester(t, s.View, 1280, 900)
	if err := tt.Click("悬停时暂停"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText(noticeCopy("zh-Hans", "PauseBody")) {
		t.Fatal("trigger did not open the actual global notification")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	tt.MoveTo(ui.Point{X: 1, Y: 890})
	tt.Advance(9 * time.Second)
	if tt.HasText(noticeCopy("zh-Hans", "PauseBody")) {
		t.Fatal("originating page change prevented expiration")
	}
}

func TestNotificationGalleryStackClearStaysClickable(t *testing.T) {
	for _, width := range []int{390, 480, 560, 600, 1280} {
		for _, locale := range []string{"zh-Hans", "en"} {
			t.Run(fmt.Sprintf("%s/%d", locale, width), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/Notification-05")
				tt := newGalleryTester(t, s.View, float32(width), 900)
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
				if err := tt.Click(galleryText(locale, themeAction)); err != nil || s.Dark == dark {
					t.Fatalf("stack blocked the toolbar's theme action: %v", err)
				}
				open, haveOpen := tt.Find(noticeCopy(locale, "OpenStack"))
				clearButton, haveClear := tt.Find(noticeCopy(locale, "Clear"))
				if !haveOpen || !haveClear || (width >= 1200 && open.Y != clearButton.Y) {
					t.Fatalf("notification actions separated: %v %v", open, clearButton)
				}
				for i := 2; i <= 4; i++ {
					card, ok := tt.AccessNamed(fmt.Sprintf("%s %d", stackTitle, i))
					if !ok || card.Bounds.Empty() || !card.Bounds.Intersect(clearButton).Empty() || !card.Bounds.Intersect(open).Empty() {
						t.Fatalf("notice %d (%v) must leave both actions clear: open=%v clear=%v", i, card.Bounds, open, clearButton)
					}
				}
				if !tt.HasText(noticeCopy(locale, "StackShort")) || !tt.HasText(noticeCopy(locale, "StackBody")) {
					t.Fatal("stack must show different sample messages")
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
	tt := newGalleryTester(t, s.View, 1280, 900)
	if err := tt.Click(noticeCopy("zh-Hans", "FoldedOpenBatch")); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 20, Y: 20})
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText(noticeCopy("zh-Hans", "FoldedBillingTitle")) {
		t.Fatal("collapsible batch did not open front notice")
	}
	checkControls := func(want int) {
		t.Helper()
		var closeButtons []ui.Rect
		for _, node := range tt.AccessAll() {
			if node.Role != ui.RoleButton || node.Name != "关闭通知" {
				continue
			}
			if node.Offscreen || node.Bounds.Empty() {
				t.Fatalf("close button not visible: %+v", node)
			}
			for _, b := range closeButtons {
				if !b.Intersect(node.Bounds).Empty() {
					t.Fatalf("overlapping close buttons: %v and %v", b, node.Bounds)
				}
			}
			closeButtons = append(closeButtons, node.Bounds)
		}
		if len(closeButtons) != want {
			t.Fatalf("want %d visible close buttons, got %v", want, closeButtons)
		}
	}
	checkControls(1)
	// Tucked back notice controls remain hidden while folded; hovering expands them.
	front, ok := tt.Find(noticeCopy("zh-Hans", "FoldedBillingTitle"))
	if !ok {
		t.Fatal("missing front notice")
	}
	tt.MoveTo(ui.Point{X: front.X + 20, Y: front.Y + 8})
	tt.Advance(450 * time.Millisecond)
	if !tt.HasText(noticeCopy("zh-Hans", "FoldedMemberTitle")) || !tt.HasText(noticeCopy("zh-Hans", "FoldedStorageTitle")) {
		t.Fatal("hovering collapsible stack did not reveal older notices")
	}
	checkControls(3)
	tt.MoveTo(ui.Point{X: 20, Y: 20})
	tt.Advance(450 * time.Millisecond)
	checkControls(1)
	// Same-ID sync morph updates in place and survives navigation to another page.
	if err := tt.Click(noticeCopy("zh-Hans", "FoldedSyncStart")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText(noticeCopy("zh-Hans", "FoldedSyncStartTitle")) {
		t.Fatal("missing in-progress notice")
	}
	if err := tt.Click(noticeCopy("zh-Hans", "FoldedSyncFinish")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText(noticeCopy("zh-Hans", "FoldedSyncDoneTitle")) || tt.HasText(noticeCopy("zh-Hans", "FoldedSyncStartTitle")) ||
		!tt.HasText(noticeCopy("zh-Hans", "FoldedBillingTitle")) || !tt.HasText(noticeCopy("zh-Hans", "FoldedStorageTitle")) {
		t.Fatal("same-ID morph did not update collapsible stack notice")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	if !s.NoticeFamily.Collapsible.Peek() || !tt.HasText(noticeCopy("zh-Hans", "FoldedSyncDoneTitle")) {
		t.Fatal("collapsible mode or active stack lost on page navigation")
	}
	mustClick(t, tt, noticeCopy("zh-Hans", "FoldedOpenArchive"))
	if got := s.NoticeFamily.Forms[6].feedback.Peek(); got != noticeCopy("zh-Hans", "FoldedArchiveFeedback") {
		t.Fatalf("updated notification action feedback = %q", got)
	}
}

func TestNotificationCollapsibleBillingExpiresAcrossPages(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Notification-07")
	tt := newGalleryTester(t, s.View, 1280, 900)
	if err := tt.Click(noticeCopy("zh-Hans", "FoldedOpenBatch")); err != nil {
		t.Fatal(err)
	}
	s.RestoreBrowserLocation("#components/Notification-06")
	tt.Frame()
	tt.MoveTo(ui.Point{X: 1, Y: 20})
	tt.Advance(15 * time.Second)
	if !tt.HasText(noticeCopy("zh-Hans", "FoldedBillingTitle")) {
		t.Fatal("billing notice should keep its longer lifetime across navigation")
	}
	tt.Advance(11 * time.Second)
	if tt.HasText(noticeCopy("zh-Hans", "FoldedBillingTitle")) {
		t.Fatal("billing notice must expire across navigation")
	}
	if !strings.Contains(compiledExample("Notification-07"), "Duration:    -1") {
		t.Fatal("usage should retain persistent action example")
	}
}

// Exercise a viewport mounted before any page or click has seeded the family.
func TestNotificationViewportFollowsLivePlacement(t *testing.T) {
	var f notificationFamily
	tt := newGalleryTester(t, func() {
		geometry := ui.NewMemo(func() noticeGeometry {
			options := f.viewportOptions(browserToolbarHeight, 640, 800)
			return noticeGeometry{options.Stack, options.Placement, options.Margin}
		})
		ui.DynamicOn(geometry.Get, func(g noticeGeometry) {
			notification.Viewport(&f.Stack, notification.NotificationViewportOptions{
				Stack:     g.stack,
				Placement: g.placement,
				Margin:    g.margin,
			})
		})
	}, 640, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	const title = "Pinned update"
	f.Stack.Show(notification.Notice{ID: "pinned", Title: title, Duration: -1})
	check := func(bottom bool) {
		t.Helper()
		tt.Advance(time.Second)
		b, ok := tt.Find(title)
		if !ok || b.Y < browserToolbarHeight || (b.Y > 400) != bottom {
			t.Fatalf("bottom=%t, notice present=%t bounds=%+v", bottom, ok, b)
		}
	}
	check(false)
	f.Collapsible.Set(true)
	check(true)
	f.TopEnd.Set(true)
	check(false)
	f.TopEnd.Set(false)
	check(true)
	f.Collapsible.Set(false)
	check(false)
	f.Stack.DismissAll()
	tt.Advance(time.Second)
	if tt.HasText(title) || galleryPending(tt) {
		t.Fatal("clearing the last notification did not stop the viewport")
	}
}

func TestNotificationPlacementControlsUpdateLiveStackAndCode(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Notification-07")
	tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	wantCode := compiledExample("Notification-07")
	detail := s.notificationSections(6)
	if detail.BuildCode != nil || detail.resolveCode() != wantCode {
		t.Fatalf("Notification-07 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	mustClick(t, tt, noticeCopy("en", "FoldedSyncStart"))
	for _, top := range []bool{false, true, false} {
		if top {
			mustClick(t, tt, noticeCopy("en", "FoldedAnchorBottom"))
		} else if s.NoticeFamily.TopEnd.Peek() {
			mustClick(t, tt, noticeCopy("en", "FoldedAnchorTop"))
		}
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		tt.Advance(time.Second)
		bounds, ok := tt.Find(noticeCopy("en", "FoldedSyncStartTitle"))
		if !ok || bounds.Y < browserToolbarHeight || (bounds.Y < 450) != top {
			t.Fatalf("top=%t present=%t bounds=%+v", top, ok, bounds)
		}
		if got := s.notificationSections(6).resolveCode(); got != wantCode {
			t.Fatalf("Notification-07 compiled snippet drifted on placement toggle")
		}
	}
}
