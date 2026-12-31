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
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.key != id || entry.NavigationModule != "通知提醒" {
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
			if i == 6 && (!strings.Contains(source, "notification.Viewport(notices, notification.ViewportOptions{") || !strings.Contains(source, "notification.StackCollapsible")) {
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

func TestNotificationUpdateLeavesPagerAccessible(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Notification-04")
	tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
	tt.SetLocale("en")
	next, ok := tt.AccessByRole(ui.RoleButton, "Next")
	if !ok {
		t.Fatal("missing next page button")
	}
	mustClick(t, tt, noticeCopy("en", "Start"))
	start, ok := tt.AccessByRole(ui.RoleStatus, noticeCopy("en", "StartTitle"))
	if !ok || !start.Bounds.Intersect(next.Bounds).Empty() {
		t.Fatalf("expected persistent notice clear of pager: notice=%v next=%v", start.Bounds, next.Bounds)
	}
	mustClick(t, tt, noticeCopy("en", "Finish"))
	finish, ok := tt.AccessByRole(ui.RoleStatus, noticeCopy("en", "FinishTitle"))
	if !ok || start.Bounds.X != finish.Bounds.X || start.Bounds.Y != finish.Bounds.Y || tt.HasText(start.Name) {
		t.Fatalf("export notice did not update in place: start=%v finish=%v", start.Bounds, finish.Bounds)
	}
	tt.ClickAt(next.Bounds.Center())
	if !tt.HasText("Notification-05") || !tt.HasText(finish.Name) {
		t.Fatal("page navigation failed or dismissed the updated notice")
	}
	if card, ok := tt.AccessByRole(ui.RoleStatus, finish.Name); !ok || card.Bounds.Y != finish.Bounds.Y {
		t.Fatalf("notice moved on the first frame after paging: before=%v after=%v", finish.Bounds, card.Bounds)
	}
	mustClick(t, tt, "Close notification")
	if tt.HasText(finish.Name) {
		t.Fatal("updated notice remained after close")
	}
	s.RestoreBrowserLocation("#components/Notification-04")
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("remounting the pager after closing the last notice requested another frame")
	}
}

func TestNotificationFollowsWrappedPagerAndRestoresSpace(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Notification-04")
	tt := newGalleryTester(t, s.View, 1024, 720, reducedMotionTesterOptions)
	tt.SetLocale("en")
	mustClick(t, tt, noticeCopy("en", "Start"))
	noticeY := func() float32 {
		t.Helper()
		tt.Advance(100 * time.Millisecond)
		card, ok := tt.AccessByRole(ui.RoleStatus, noticeCopy("en", "StartTitle"))
		if !ok || card.Offscreen {
			t.Fatal("persistent export notice disappeared")
		}
		return card.Bounds.Y
	}
	initial := noticeY()
	tt.Resize(610, 850)
	tt.SetZoom(1.5)
	var next ui.Rect
	for _, locale := range []string{"zh-Hans", "en"} {
		tt.SetLocale(locale)
		y := noticeY()
		button, ok := tt.AccessByRole(ui.RoleButton, galleryText(locale, "siblingNext"))
		next = button.Bounds
		if !ok || y < next.Y+next.H {
			t.Fatalf("%s: notice at %v did not clear pager %v", locale, y, next)
		}
	}
	if noticeY() <= initial {
		t.Fatal("notice did not follow the wrapped toolbar")
	}
	tt.ClickAt(ui.Point{X: next.Center().X, Y: next.Y + next.H - 2})
	if !tt.HasText("Notification-05") {
		t.Fatal("cannot click the lower edge of the wrapped pager")
	}
	if card, ok := tt.AccessByRole(ui.RoleStatus, noticeCopy("en", "StartTitle")); !ok || card.Bounds.Y < next.Y+next.H {
		t.Fatalf("notice did not clear the wrapped pager on navigation: card=%v next=%v", card.Bounds, next)
	}
	tt.SetZoom(1)
	tt.Resize(1024, 720)
	for _, route := range []string{"#components", "#components/NotificationCenter-01"} {
		s.RestoreBrowserLocation(route)
		if y := noticeY(); y >= initial || y < browserToolbarHeight {
			t.Fatalf("%s: unexpected notice position without a pager: %v", route, y)
		}
	}
}

func TestNotificationLongStackLeavesActionsReachable(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Notification-02")
	tt := newGalleryTester(t, s.View, 1024, 720, reducedMotionTesterOptions)
	tt.SetLocale("en")
	for _, key := range []string{"Info", "Success", "Warning", "Error"} {
		mustClick(t, tt, noticeCopy("en", key))
		if !tt.HasText(noticeCopy("en", key+"Title")) {
			t.Fatalf("notice stack blocked %s", key)
		}
	}
	tt.Resize(900, 720)
	s.RestoreBrowserLocation("#components/Notification-06")
	tt.Advance(100 * time.Millisecond)
	mustClick(t, tt, noticeCopy("en", "Pause"))
	mustClick(t, tt, noticeCopy("en", "Continue"))
	if !tt.HasText(noticeCopy("en", "PauseBody")) || !tt.HasText(noticeCopy("en", "ContinueBody")) {
		t.Fatal("stack blocked a countdown action")
	}
	mustClick(t, tt, "Previous")
	tt.Advance(100 * time.Millisecond)
	clear, ok := tt.AccessByRole(ui.RoleButton, noticeCopy("en", "Clear"))
	if !ok || clear.Offscreen {
		t.Fatal("clear action is out of view")
	}
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleStatus && !node.Bounds.Intersect(clear.Bounds).Empty() {
			t.Fatalf("stack overlaps clear: %v vs %v", node.Bounds, clear.Bounds)
		}
	}
	tt.ClickAt(ui.Point{X: clear.Bounds.Center().X, Y: clear.Bounds.Y + 2})
	if tt.HasText(noticeCopy("en", "PauseBody")) || tt.HasText(noticeCopy("en", "ContinueBody")) {
		t.Fatal("stack blocked the upper edge of the clear button")
	}
	mustClick(t, tt, noticeCopy("en", "OpenStack"))
	tt.Key(0, ui.KeyPageDown)
	tt.Advance(100 * time.Millisecond)
	scrolled, ok := tt.AccessByRole(ui.RoleButton, noticeCopy("en", "Clear"))
	if !ok || scrolled.Bounds.Y >= clear.Bounds.Y {
		t.Fatal("page did not scroll the actions up")
	}
	tt.ClickAt(ui.Point{X: scrolled.Bounds.Center().X, Y: scrolled.Bounds.Y + 2})
	if tt.HasText(noticeCopy("en", "StackSynced")) {
		t.Fatal("stack blocked the clear button after scrolling")
	}
}

func TestNotificationGalleryStackClearStaysClickable(t *testing.T) {
	for _, width := range []int{390, 480, 560, 600, 900, 1024, 1280} {
		for _, locale := range []string{"zh-Hans", "en"} {
			t.Run(fmt.Sprintf("%s/%d", locale, width), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/Notification-05")
				tt := newGalleryTester(t, s.View, float32(width), 900)
				tt.SetLocale(locale)
				titles := []string{noticeCopy(locale, "StackSaved"), noticeCopy(locale, "StackExport"), noticeCopy(locale, "StackReport"), noticeCopy(locale, "StackSynced")}
				if err := tt.Click(noticeCopy(locale, "OpenStack")); err != nil {
					t.Fatal(err)
				}
				if tt.HasText(titles[0]) {
					t.Fatal("stack retained the oldest notice")
				}
				if _, ok := tt.Find(titles[3]); !ok {
					t.Fatal("stack trigger did not show the latest notice")
				}
				title, ok := tt.Find(titles[1])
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
					card, ok := tt.AccessNamed(titles[i-1])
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
					if _, ok := tt.Find(titles[i-1]); ok {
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
	mustClick(t, tt, noticeCopy("zh-Hans", "FoldedAnchorBottom"))
	tt.Advance(400 * time.Millisecond)
	if err := tt.Hover(noticeCopy("zh-Hans", "FoldedBillingTitle")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(450 * time.Millisecond)
	checkControls(3)
	tt.MoveTo(ui.Point{X: 20, Y: 20})
	tt.Advance(450 * time.Millisecond)
	mustClick(t, tt, noticeCopy("zh-Hans", "FoldedAnchorTop"))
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
			notification.Viewport(&f.Stack, notification.ViewportOptions{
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

func TestNotificationCollapsibleControlsStayInPlace(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		for _, width := range []int{1440, 900} {
			t.Run(fmt.Sprintf("%s/%d", locale, width), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/Notification-07")
				tt := newGalleryTester(t, s.View, float32(width), 900, reducedMotionTesterOptions)
				tt.SetLocale(locale)
				label := func(key string) string { return noticeCopy(locale, key) }
				button := func(key string) ui.AccessInfo {
					t.Helper()
					b, ok := tt.AccessByRole(ui.RoleButton, label(key))
					if !ok || b.Offscreen || b.Bounds.Empty() {
						t.Fatalf("missing visible button %s", key)
					}
					return b
				}
				controls := func(sync, anchor string) [5]ui.Rect {
					return [5]ui.Rect{button("FoldedOpenBatch").Bounds, button("FoldedArrival").Bounds, button(sync).Bounds, button(anchor).Bounds, button("Clear").Bounds}
				}
				start, finish := "FoldedSyncStart", "FoldedSyncFinish"
				top, bottom := "FoldedAnchorTop", "FoldedAnchorBottom"
				initial := controls(start, bottom)
				if (initial[0].Y != initial[4].Y) != (width == 900) {
					t.Fatalf("unexpected wrapping: %v", initial)
				}
				check := func(sync, anchor, focus string) {
					t.Helper()
					if got := controls(sync, anchor); got != initial || !button(focus).Focused || s.NoticeFamily.TopEnd.Peek() != (anchor == top) {
						t.Fatalf("want %s focused at %s with bounds %v, got %v", focus, anchor, initial, got)
					}
				}
				edge := func(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W - 3, Y: r.Center().Y} }
				for _, anchor := range []string{top, bottom, top} {
					tt.ClickAt(edge(initial[3]))
					check(start, anchor, anchor)
				}
				point := edge(initial[2])
				for _, next := range []string{finish, start, finish} {
					tt.ClickAt(point)
					check(next, top, next)
					title := "FoldedSyncStartTitle"
					if next == start {
						title = "FoldedSyncDoneTitle"
					}
					if !tt.HasText(label(title)) {
						t.Fatalf("missing %s after repeated click", title)
					}
				}
				tt.Key(0, ui.KeyEnter)
				check(start, top, start)
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeySpace)
				check(start, bottom, bottom)
				if !tt.HasText(label("FoldedSyncDoneTitle")) {
					t.Fatal("moving the stack lost the result")
				}
			})
		}
	}
}

func TestCenterClearsReadWhileStackIsLive(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Notification-07")
	tt := newGalleryTester(t, s.View, 1080, 740, reducedMotionTesterOptions)
	tt.SetLocale("en")
	mustClick(t, tt, noticeCopy("en", "FoldedOpenBatch"))
	s.RestoreBrowserLocation("#components/NotificationCenter-01")
	tt.Frame()
	tt.Advance(time.Second)
	mustClick(t, tt, "Notification center, 3 Unread")
	d := s.notificationCenterOwner()
	before := len(*d.items.Peek())
	mustClick(t, tt, "Clear read")
	if len(*d.items.Peek()) == before {
		t.Fatal("live notices blocked clearing the inbox")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if !tt.HasText(noticeCopy("en", "FoldedBillingTitle")) {
		t.Fatal("opening the inbox discarded an active notice")
	}
}
