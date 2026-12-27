package gallery

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
)

func TestBadgeGalleryFormsBilingualBoundsAndCatalogRegistration(t *testing.T) {
	codes := []string{"Badge-01", "Badge-02", "Badge-03", "Badge-04", "Badge-05", "Badge-06"}
	englishTitles := []string{
		"Count and Overflow Badge",
		"Dot Notification Badge",
		"Badge Visibility and Zero",
		"Colored Badge",
		"Presence Badge",
		"Menu and Sidebar Badges",
	}

	for i, code := range codes {
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.ID != badgeIDs[i] || entry.Index != 193+i {
			t.Fatalf("unexpected registration for %s: %+v (ok=%v)", code, entry, ok)
		}
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				s := New()
				s.ComponentsOnly = true
				s.Dark = dark
				s.RestoreBrowserLocation("#components/" + code)
				tt := newGalleryTester(t, s.View, float32(width), 844)
				if !tt.HasText(code) {
					t.Fatalf("%s missing code at width=%d dark=%v", code, width, dark)
				}
				tt.SetLocale("en")
				if !tt.HasText(englishTitles[i]) || !tt.HasText("Interactive example") {
					t.Fatalf("%s missing English copy at width=%d dark=%v", code, width, dark)
				}
				if tt.HasText("交互示例") {
					t.Fatalf("%s leaked Chinese heading in English locale", code)
				}
				tt.Close()
				s.Close()
			}
		}
	}
}

func TestBadgeVisibilityPresenceAndNavigationInteractions(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true

	// Badge-01: Overflow jump updates live count to 99+.
	s.RestoreBrowserLocation("#components/Badge-01")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")
	mustClick(t, tt, "Set 108")
	if s.Badges.Forms[0].LiveCount.Peek() != 108 || !tt.HasText("Live count: 108") {
		t.Fatalf("Badge-01 Set 108 failed: count=%d", s.Badges.Forms[0].LiveCount.Peek())
	}

	// Badge-02: clearing unread removes the native dot summaries.
	s.RestoreBrowserLocation("#components/Badge-02")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Unread notification"); !ok {
		t.Fatal("Badge-02 missing unread dots")
	}
	mustClick(t, tt, "Mark read")
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Unread notification"); ok || s.Badges.Forms[1].DotUnread.Peek() {
		t.Fatal("Badge-02 still exposes unread dots after marking read")
	}

	// Badge-03: Visibility switch and zero auto-hide / ShowZero.
	s.RestoreBrowserLocation("#components/Badge-03")
	tt.Frame()
	if !s.Badges.Forms[2].ShowUnread.Peek() {
		t.Fatal("expected ShowUnread initially true")
	}
	mustClick(t, tt, "Show unread count")
	tt.Advance(500 * time.Millisecond)
	if s.Badges.Forms[2].ShowUnread.Peek() {
		t.Fatal("clicking Show unread count did not toggle ShowUnread off")
	}
	mustClick(t, tt, "Set to 0")
	tt.Advance(500 * time.Millisecond)
	if s.Badges.Forms[2].UnreadCount.Peek() != 0 {
		t.Fatalf("Set to 0 failed: got %d", s.Badges.Forms[2].UnreadCount.Peek())
	}
	if _, ok := tt.Find("0"); ok {
		t.Fatal("zero badge rendered before enabling ShowZero")
	}
	mustClick(t, tt, "Show 0 when empty")
	tt.Advance(400 * time.Millisecond)
	if _, ok := tt.Find("0"); !s.Badges.Forms[2].ShowZero.Peek() || !ok {
		t.Fatal("enabling ShowZero did not render 0 badge")
	}

	// Badge-05: CLI presence cycling and collaborator presence list.
	s.RestoreBrowserLocation("#components/Badge-05")
	tt.Frame()
	if !tt.HasText("Aniseed Alpha") || !tt.HasText("Aniseed Beta") || !tt.HasText("claude-code CLI") {
		t.Fatal("Badge-05 missing expected CLI/collaborator rows")
	}
	mustClick(t, tt, "Cycle CLI status")
	if badge.BadgePresence(s.Badges.Forms[4].CLIState.Peek()) != badge.PresenceBusy {
		t.Fatalf("CLIState = %v, want PresenceBusy", badge.BadgePresence(s.Badges.Forms[4].CLIState.Peek()))
	}

	// Badge-06: MenuBar and Sidebar badges work interactively.
	s.RestoreBrowserLocation("#components/Badge-06")
	tt.Frame()
	mustClick(t, tt, "Sent")
	if s.Badges.Forms[5].SelectedNav.Peek() != "sent" {
		t.Fatalf("Sidebar selection = %q, want sent", s.Badges.Forms[5].SelectedNav.Peek())
	}
	mustClick(t, tt, "Mail")
	mustClick(t, tt, "Server alerts")
	if s.Badges.Forms[5].LastNav.Peek() != "menu-alerts" {
		t.Fatalf("MenuBar action = %q, want menu-alerts", s.Badges.Forms[5].LastNav.Peek())
	}
}

func TestBadgeCompiledExamplesStayStaticUnderInteractiveMutations(t *testing.T) {
	s := New()
	defer s.Close()
	for i := range 6 {
		codeName := fmt.Sprintf("Badge-%02d", i+1)
		want := compiledExample(codeName)
		d := &s.Badges.ensure().Forms[i]
		d.LiveCount.Set(108)
		d.DotUnread.Set(!d.DotUnread.Peek())
		d.ShowUnread.Set(!d.ShowUnread.Peek())
		d.UnreadCount.Set(0)
		d.ShowZero.Set(true)
		d.CLIState.Set(uint8(badge.PresenceOffline))
		d.GatewayError.Set(true)
		d.InboxUnread.Set(9)
		d.LastNav.Set("sidebar:sent")
		d.Disabled.Set(true)
		for _, locale := range []string{"en", "zh-Hans"} {
			s.locale = locale
			detail := s.badgeSections(i)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s (%s) expected static compiled example, dynamic=%v", codeName, locale, detail.BuildCode != nil)
			}
		}
	}
}

func TestBadgeGalleryNarrowVisibleContent(t *testing.T) {
	for _, width := range []int{320, 390} {
		for _, locale := range []string{"zh-Hans", "en"} {
			for i, texts := range [][]string{
				{"999+", badgeCopy(locale, "JumpOverflow")},
				{badgeCopy(locale, "ClearDot"), badgeCopy(locale, "StatusWebhook")},
				{badgeCopy(locale, "VisShowZero"), badgeCopy(locale, "VisResetZero")},
				{"99+", badgeCopy(locale, "ToneNeutral")},
				{"Aniseed Beta", badgeCopy(locale, "ToggleGateway")},
				{badgeCopy(locale, "NavDrafts"), badgeCopy(locale, "NavNoEvent")},
			} {
				s := New()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation(fmt.Sprintf("#components/Badge-%02d", i+1))
				tt := newGalleryTester(t, s.View, float32(width), 1000)
				tt.SetLocale(locale)
				for _, name := range texts {
					bounds, ok := tt.Find(name)
					if !ok || bounds.W <= 0 || bounds.H <= 0 || bounds.X <= 0 || bounds.X+bounds.W >= float32(width) {
						t.Errorf("Badge-%02d width=%d locale=%s: %q bounds=%v, found=%v", i+1, width, locale, name, bounds, ok)
					}
				}
				tt.Close()
				s.Close()
			}
		}
	}
}

func TestBadgeMenuAndFolderBindings(t *testing.T) {
	d := newBadgeDemo(5)
	if !d.UseTrailing.Peek() {
		t.Fatal("Badge-06 expanded sidebar should default to trailing pill badge mode")
	}
	tt := newGalleryTester(t, func() { renderBadgeNavigation(&d, false) }, 620, 440)
	tt.SetLocale("en")
	mustClick(t, tt, "Sent")
	if d.LastNav.Peek() != "sidebar:sent" || !tt.HasText(badgeCopy("en", "NavLastEvent", map[string]any{"event": "Sidebar · Sent"})) || tt.HasText("sidebar:sent") {
		t.Fatalf("expected readable sidebar destination while preserving raw event: last=%q texts=%v", d.LastNav.Peek(), tt.Texts())
	}
	d.UseTrailing.Set(false)
	d.InboxUnread.Set(12)
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleTreeItem, "Sent"); !ok || !row.Selected || !tt.HasText("Live count: 12") {
		t.Fatal("moving the unread badge to icon corner lost selection or the shared count")
	}
	d.UseTrailing.Set(true)
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleTreeItem, "Sent"); !ok || !row.Selected || !tt.HasText("Live count: 12") {
		t.Fatal("restoring trailing pill badge lost selection or the shared count")
	}
	mustClick(t, tt, "Mail")
	mustClick(t, tt, "Server alerts")
	if d.LastNav.Peek() != "menu-alerts" || !tt.HasText(badgeCopy("en", "NavLastEvent", map[string]any{"event": "Mail · Server alerts"})) || tt.HasText("menu-alerts") {
		t.Fatalf("expected readable menu destination while preserving raw event: last=%q texts=%v", d.LastNav.Peek(), tt.Texts())
	}
	d.Disabled.Set(true)
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleTreeItem, "Sent"); !ok || !row.Disabled {
		t.Fatal("the mounted folder did not follow the disabled setting")
	}
}

func TestBadgeNavigationTrailingDefaultAndGeometryToggle(t *testing.T) {
	d := newBadgeDemo(5)
	if !d.UseTrailing.Peek() {
		t.Fatal("expected expanded sidebar demo to default to trailing pill badge")
	}
	tt := newGalleryTester(t, func() { renderBadgeNavigation(&d, true) }, 300, 220)
	tt.SetLocale("en")

	inboxText, ok := tt.Find("Inbox")
	if !ok {
		t.Fatal("missing Inbox label in sidebar preview")
	}
	trailingBadge, ok := tt.Find("4")
	if !ok {
		t.Fatal("missing default trailing badge count")
	}
	if trailingBadge.X < inboxText.X+inboxText.W {
		t.Fatalf("default trailing badge should sit after Inbox label: badge=%+v label=%+v", trailingBadge, inboxText)
	}

	d.UseTrailing.Set(false)
	tt.Frame()
	iconBadge, ok := tt.Find("4")
	if !ok {
		t.Fatal("missing icon-corner badge count after toggling off trailing mode")
	}
	if iconBadge.X >= inboxText.X {
		t.Fatalf("corner icon badge should sit on the leading icon before Inbox label: badge=%+v label=%+v", iconBadge, inboxText)
	}

	// Verify the full Badge-06 Settings checkbox starts checked and toggles both ways.
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Badge-06")
	page := newGalleryTester(t, s.View, 1280, 900)
	page.SetLocale("en")
	optLabel := badgeCopy("en", "OptTrailing")
	if !s.Badges.Forms[5].UseTrailing.Peek() || !page.Checked(optLabel) {
		t.Fatalf("Badge-06 OptTrailing should start checked: signal=%v checked=%v", s.Badges.Forms[5].UseTrailing.Peek(), page.Checked(optLabel))
	}
	mustClick(t, page, optLabel)
	if s.Badges.Forms[5].UseTrailing.Peek() || page.Checked(optLabel) {
		t.Fatal("clicking OptTrailing did not switch to corner icon badge mode")
	}
	mustClick(t, page, optLabel)
	if !s.Badges.Forms[5].UseTrailing.Peek() || !page.Checked(optLabel) {
		t.Fatal("clicking OptTrailing a second time did not restore trailing pill badge mode")
	}
}

func TestBadgeCountAcrossWindows(t *testing.T) {
	left, right := newBadgeDemo(0), newBadgeDemo(0)
	view := func(d *badgeDemo) func() { return func() { renderBadge(0, d, false) } }
	a := newGalleryTester(t, view(&left), 520, 400)
	b := newGalleryTester(t, view(&right), 520, 400)
	a.SetLocale("en")
	b.SetLocale("en")
	mustClick(t, a, "Set 108")
	b.Frame()
	if !a.HasText("Live count: 108") || !b.HasText("Live count: 12") {
		t.Fatal("count labels crossed windows")
	}
	a.MoveTo(ui.Point{})
	a.Advance(time.Second)
	if a.FrameRequested() || a.Timers() != 0 {
		t.Fatalf("count animation did not settle: timers=%d", a.Timers())
	}
}
