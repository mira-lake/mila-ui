package gallery

import (
	"strings"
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
		"Online and Service Presence Badge",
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
				tt := ui.NewTester(s.View, width, 844)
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
	tt := ui.NewTester(s.View, 1280, 900)
	tt.SetLocale("en")
	mustClick(t, tt, "Set 108")
	if s.Badges.Forms[0].LiveCount != 108 || !tt.HasText("Live count: 108") {
		t.Fatalf("Badge-01 Set 108 failed: count=%d", s.Badges.Forms[0].LiveCount)
	}

	// Badge-03: Visibility switch and zero auto-hide / ShowZero.
	s.RestoreBrowserLocation("#components/Badge-03")
	tt.Frame()
	if !s.Badges.Forms[2].ShowUnread {
		t.Fatal("expected ShowUnread initially true")
	}
	mustClick(t, tt, "Show unread count")
	tt.Advance(500 * time.Millisecond)
	if s.Badges.Forms[2].ShowUnread {
		t.Fatal("clicking Show unread count did not toggle ShowUnread off")
	}
	mustClick(t, tt, "Set to 0")
	tt.Advance(500 * time.Millisecond)
	if s.Badges.Forms[2].UnreadCount != 0 {
		t.Fatalf("Set to 0 failed: got %d", s.Badges.Forms[2].UnreadCount)
	}
	mustClick(t, tt, "Display 0 when count is zero (ShowZero)")
	tt.Advance(400 * time.Millisecond)
	if !s.Badges.Forms[2].ShowZero || !tt.HasText("0") {
		t.Fatal("enabling ShowZero did not render 0 badge")
	}

	// Badge-05: CLI presence cycling and collaborator presence list.
	s.RestoreBrowserLocation("#components/Badge-05")
	tt.Frame()
	if !tt.HasText("Aniseed Alpha") || !tt.HasText("Aniseed Beta") || !tt.HasText("claude-code CLI") {
		t.Fatal("Badge-05 missing expected CLI/collaborator rows")
	}
	mustClick(t, tt, "Cycle CLI status")
	if s.Badges.Forms[4].CLIState != badge.PresenceBusy {
		t.Fatalf("CLIState = %v, want PresenceBusy", s.Badges.Forms[4].CLIState)
	}

	// Badge-06: MenuBar and Sidebar badges work interactively.
	s.RestoreBrowserLocation("#components/Badge-06")
	tt.Frame()
	mustClick(t, tt, "Sent")
	if s.Badges.Forms[5].SelectedNav != "sent" {
		t.Fatalf("Sidebar selection = %q, want sent", s.Badges.Forms[5].SelectedNav)
	}
	mustClick(t, tt, "Mail")
	mustClick(t, tt, "Server alerts")
	if s.Badges.Forms[5].LastNav != "menu-alerts" {
		t.Fatalf("MenuBar action = %q, want menu-alerts", s.Badges.Forms[5].LastNav)
	}
}

func TestBadgeCodeCacheZeroAllocOnInteractiveMutations(t *testing.T) {
	for i := range 6 {
		d := newBadgeDemo(i)
		before := badgeCode(i, &d, "en")
		d.LiveCount = 108
		d.DotUnread = !d.DotUnread
		d.ShowUnread = !d.ShowUnread
		d.UnreadCount = 0
		d.ShowZero = true
		d.CLIState = badge.PresenceOffline
		d.GatewayError = true
		d.InboxUnread = 9
		d.LastNav = "sidebar:sent"
		if allocs := testing.AllocsPerRun(50, func() { badgeCode(i, &d, "en") }); allocs != 0 {
			t.Fatalf("badgeCode(%d) allocated on interactive state change: %g", i, allocs)
		}
		d.Disabled = true
		after := badgeCode(i, &d, "en")
		if after == before || !strings.Contains(after, "Disabled: true") {
			t.Fatalf("badgeCode(%d) did not invalidate on Disabled setting change: %s", i, after)
		}
	}
}
