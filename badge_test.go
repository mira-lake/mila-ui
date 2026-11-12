package mila_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

func testLuminance(c ui.Color) float64 {
	lin := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= .04045 {
			return s / 12.92
		}
		return math.Pow((s+.055)/1.055, 2.4)
	}
	return .2126*lin(c.R) + .7152*lin(c.G) + .0722*lin(c.B)
}

func testContrastRatio(a, b ui.Color) float64 {
	la, lb := testLuminance(a), testLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + .05) / (lb + .05)
}

func TestBadgeCountOverflowAndZeroVisibility(t *testing.T) {
	if got := mila.FormatBadgeCount(4, 0); got != "4" {
		t.Fatalf("FormatBadgeCount(4, 0) = %q, want 4", got)
	}
	if got := mila.FormatBadgeCount(128, 0); got != "99+" {
		t.Fatalf("FormatBadgeCount(128, 0) = %q, want 99+", got)
	}
	if got := mila.FormatBadgeCount(1200, 999); got != "999+" {
		t.Fatalf("FormatBadgeCount(1200, 999) = %q, want 999+", got)
	}
	if got := mila.FormatBadgeCount(1200, mila.BadgeNoMax); got != "1200" {
		t.Fatalf("FormatBadgeCount(1200, BadgeNoMax) = %q, want 1200", got)
	}
	if mila.BadgeVisible(mila.BadgeOptions{Count: 0}) {
		t.Fatal("zero count without ShowZero should be hidden")
	}
	if !mila.BadgeVisible(mila.BadgeOptions{Count: 0, ShowZero: true}) {
		t.Fatal("zero count with ShowZero should be visible")
	}
	if mila.BadgeVisible(mila.BadgeOptions{Count: 9, Invisible: true}) {
		t.Fatal("Invisible should hide positive count")
	}

	count := 0
	showZero := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(true))
		ui.Row(c).Gap(20).Padding(20).Children(func() {
			c.Key("zero")
			mila.BadgeBox(c, mila.BadgeOptions{Count: count, ShowZero: showZero}, func() {
				ui.Icon(c, icons.Mail()).Size(20, 20).Label("Zero mail")
			})
			c.Key("overflow")
			mila.BadgeBox(c, mila.BadgeOptions{Count: 120}, func() {
				ui.Icon(c, icons.Mail()).Size(20, 20).Label("Overflow mail")
			})
			c.Key("text")
			mila.Badge(c, mila.BadgeOptions{Text: "NEW", Tone: mila.BadgeAccent})
		})
	}, 420, 160)

	if tt.HasText("0") {
		t.Fatal("0 rendered when ShowZero is false")
	}
	if !tt.HasText("99+") || !tt.HasText("NEW") {
		t.Fatal("expected 99+ overflow pill and NEW text pill")
	}

	showZero = true
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("0") {
		t.Fatal("0 did not render when ShowZero enabled")
	}
}

func TestBadgeVisibilityPreservesTargetGeometryAndSettles(t *testing.T) {
	invisible := false
	showUnread := true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(true))
		ui.Row(c).Padding(24).Gap(16).AlignItems(ui.Center).Children(func() {
			c.Key("mail")
			mila.BadgeBox(c, mila.BadgeOptions{Count: 4, Tone: mila.BadgeAccent, Invisible: invisible}, func() {
				ui.Box(c).Size(24, 24).Center().Label("Mail target").Children(func() {
					ui.Icon(c, icons.Mail()).Size(20, 20).AccessHidden(true)
				})
			})
			c.Key("toggle")
			mila.Switch(c, &showUnread, mila.SwitchOptions{Label: "Show unread count"})
		})
	}, 420, 160)

	beforeMail, ok := tt.Find("Mail target")
	if !ok {
		t.Fatal("Mail target not found")
	}
	beforeSwitch, ok := tt.Find("Show unread count")
	if !ok {
		t.Fatal("Show unread count switch not found")
	}
	if !tt.HasText("4") {
		t.Fatal("expected unread count 4 while visible")
	}

	invisible = true
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("badge hide animation left frames pending")
	}
	if tt.HasText("4") {
		t.Fatal("badge count 4 still present after settling invisible")
	}

	afterMail, ok := tt.Find("Mail target")
	if !ok {
		t.Fatal("Mail target not found after hide")
	}
	afterSwitch, ok := tt.Find("Show unread count")
	if !ok {
		t.Fatal("Show unread count switch not found after hide")
	}
	if beforeMail != afterMail || beforeSwitch != afterSwitch {
		t.Fatalf("toggling Invisible shifted layout: mail %v -> %v, switch %v -> %v",
			beforeMail, afterMail, beforeSwitch, afterSwitch)
	}

	invisible = false
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	if tt.FramePending() || !tt.HasText("4") {
		t.Fatal("badge show animation did not settle cleanly with count 4")
	}
}

func TestBadgeDotCustomColorContrastAndPresence(t *testing.T) {
	// Custom colors from Screenshot 6: sky blue (#93c5fd), leaf green (#68b86c), vivid red (#e5484d).
	for _, hex := range []string{"#93c5fd", "#68b86c", "#dc3545", "#d8b4fe", "#1d4ed8"} {
		fill := ui.Hex(hex)
		darkInk := ui.Hex("#111110")
		lightInk := ui.RGB(255, 255, 255)
		best := max(testContrastRatio(fill, darkInk), testContrastRatio(fill, lightInk))
		if best < 4.5 {
			t.Fatalf("expected WCAG AA ink candidate for %s, got %.2f", hex, best)
		}
	}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(true))
		ui.Column(c).Padding(20).Gap(12).Children(func() {
			mila.BadgeBox(c, mila.BadgeOptions{Dot: true, Tone: mila.BadgeBrand}, func() {
				ui.Icon(c, icons.Bell()).Size(20, 20).Label("Notifications")
			})
			mila.PresenceAvatar(c, mila.PresenceAvatarOptions{
				Name:     "Aniseed Alpha",
				Presence: mila.PresenceOnline,
			})
			mila.PresenceAvatar(c, mila.PresenceAvatarOptions{
				Name:     "claude-code CLI",
				Icon:     icons.Terminal(),
				Shape:    mila.AvatarTile,
				Presence: mila.PresenceOffline,
			})
			mila.StatusBadge(c, "West Gateway", mila.BadgeOptions{Presence: mila.PresenceOnline})
		})
	}, 420, 280)

	if _, ok := tt.Access("有未读提醒"); !ok {
		t.Fatal("dot badge accessible status missing in zh-Hans")
	}
	if _, ok := tt.Access("Aniseed Alpha，在线"); !ok {
		t.Fatal("online avatar accessible label missing")
	}
	if _, ok := tt.Access("claude-code CLI，离线"); !ok {
		t.Fatal("offline CLI tile accessible label missing")
	}
	if _, ok := tt.Access("West Gateway，在线"); !ok {
		t.Fatal("StatusBadge accessible label missing")
	}

	tt.SetLocale("en")
	if _, ok := tt.Access("Unread notification"); !ok {
		t.Fatal("dot badge accessible status missing in en")
	}
	if _, ok := tt.Access("Aniseed Alpha, Online"); !ok {
		t.Fatal("online avatar accessible label missing in en")
	}
	if _, ok := tt.Access("claude-code CLI, Offline"); !ok {
		t.Fatal("offline CLI tile accessible label missing in en")
	}
}

func TestNavigationMenuBarMenuAndSidebarBadges(t *testing.T) {
	openBar := ""
	selected := "inbox"
	lastAction := ""

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(true))
		ui.Column(c).Fill().Padding(16).Gap(16).Children(func() {
			menus := []mila.MenuBarMenu{
				{
					ID:    "mail",
					Label: "Mail",
					Icon:  icons.Mail(),
					Badge: &mila.BadgeOptions{Count: 4, Tone: mila.BadgeAccent},
					Groups: []mila.MenuGroup{{
						ID: "folders",
						Items: []mila.MenuEntry{
							{
								ID:        "inbox",
								Label:     "Inbox",
								Icon:      icons.Inbox(),
								IconBadge: &mila.BadgeOptions{Count: 4, Tone: mila.BadgeAccent},
							},
							{
								ID:    "alerts",
								Label: "Server alerts",
								Icon:  icons.Server(),
								Badge: &mila.BadgeOptions{Count: 2, Tone: mila.BadgeDanger},
							},
						},
					}},
				},
				{
					ID:        "nodes",
					Label:     "Nodes",
					Icon:      icons.Terminal(),
					IconBadge: &mila.BadgeOptions{Presence: mila.PresenceOnline},
					Groups: []mila.MenuGroup{{
						ID: "runners",
						Items: []mila.MenuEntry{
							{ID: "cli", Label: "claude-code CLI", Icon: icons.Terminal(), IconBadge: &mila.BadgeOptions{Presence: mila.PresenceOnline}},
						},
					}},
				},
			}
			mila.MenuBar(c, &openBar, menus, mila.MenuBarOptions{
				Label:    "Workspace bar",
				OnAction: func(id string) { lastAction = id },
			})

			nodes := []mila.SidebarNode{
				{
					ID:        "inbox",
					Label:     "Inbox",
					Icon:      icons.Inbox(),
					IconBadge: &mila.BadgeOptions{Count: 4, Tone: mila.BadgeAccent},
				},
				{
					ID:            "sent",
					Label:         "Sent",
					Icon:          icons.Send(),
					TrailingBadge: &mila.BadgeOptions{Count: 12, Tone: mila.BadgeNeutral},
				},
				{
					ID:    "drafts",
					Label: "Drafts",
					Icon:  icons.MailOpen(),
				},
			}
			mila.Sidebar(c, nodes, mila.SidebarOptions{
				Label:      "Mailbox",
				SelectedID: selected,
				OnSelect:   func(id string) { selected = id },
			}).Width(240).Height(180)
		})
	}, 640, 420)

	mailTrig, ok := tt.Access("Mail")
	if !ok || mailTrig.Description != "4" {
		t.Fatalf("MenuBar trigger Mail description = %q, ok = %v", mailTrig.Description, ok)
	}
	if _, ok := tt.Access("Inbox · 4"); !ok {
		t.Fatal("Sidebar Inbox · 4 accessible label missing")
	}
	if _, ok := tt.Access("Sent · 12"); !ok {
		t.Fatal("Sidebar Sent · 12 accessible label missing")
	}

	if err := tt.Click("Mail"); err != nil {
		t.Fatal(err)
	}
	inboxItem, ok := tt.Access("Inbox")
	if !ok || inboxItem.Description != "4" {
		t.Fatalf("MenuEntry Inbox description = %q, ok = %v", inboxItem.Description, ok)
	}
	if err := tt.Click("Server alerts"); err != nil {
		t.Fatal(err)
	}
	if lastAction != "alerts" {
		t.Fatalf("MenuEntry action = %q, want alerts", lastAction)
	}
}

func TestBadgeCornerOverflowTextFits(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, size := range []mila.BadgeSize{mila.BadgeMedium, mila.BadgeSmall} {
			for _, cap := range []int{99, 999} {
				var measured float32
				text := mila.FormatBadgeCount(cap+1, cap)
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(mila.Theme(dark))
					fontSize := float32(11)
					if size == mila.BadgeSmall {
						fontSize = 10
					}
					measured, _ = c.MeasureText(0, ui.Span{Text: text, Font: c.Theme().Font, Size: fontSize, Weight: 600})
					ui.Column(c).Fill().Padding(40).Children(func() {
						mila.BadgeBox(c, mila.BadgeOptions{Count: cap + 1, Max: cap, Size: size, ReduceMotion: true}, func() {
							ui.Icon(c, icons.Bell()).Size(20, 20)
						})
					})
				}, 300, 180)
				bounds, ok := tt.Find(text)
				if !ok || bounds.W+.1 < measured {
					t.Fatalf("dark=%v size=%v cap=%d: count bounds=%v measured=%v", dark, size, cap, bounds, measured)
				}
			}
		}
	}
}
