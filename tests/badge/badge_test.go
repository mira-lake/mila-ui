package badge_test

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestBadgeCountOverflowAndZeroVisibility(t *testing.T) {
	if got := badge.FormatBadgeCount(4, 0); got != "4" {
		t.Fatalf("FormatBadgeCount(4, 0) = %q, want 4", got)
	}
	if got := badge.FormatBadgeCount(128, 0); got != "99+" {
		t.Fatalf("FormatBadgeCount(128, 0) = %q, want 99+", got)
	}
	if got := badge.FormatBadgeCount(1200, 999); got != "999+" {
		t.Fatalf("FormatBadgeCount(1200, 999) = %q, want 999+", got)
	}
	if got := badge.FormatBadgeCount(1200, badge.BadgeNoMax); got != "1200" {
		t.Fatalf("FormatBadgeCount(1200, BadgeNoMax) = %q, want 1200", got)
	}
	if badge.BadgeVisible(badge.Options{Count: 0}) {
		t.Fatal("zero count without ShowZero should be hidden")
	}
	if !badge.BadgeVisible(badge.Options{Count: 0, ShowZero: true}) {
		t.Fatal("zero count with ShowZero should be visible")
	}
	if badge.BadgeVisible(badge.Options{Count: 9, Invisible: true}) {
		t.Fatal("Invisible should hide positive count")
	}

	count := 0
	showZero := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Gap(20).Padding(20).Children(func() {
			c.Key("zero")
			badge.BadgeBox(c, badge.Options{Count: count, ShowZero: showZero}, func() {
				ui.Icon(c, icons.Mail()).Size(20, 20).Label("Zero mail")
			})
			c.Key("overflow")
			badge.BadgeBox(c, badge.Options{Count: 120}, func() {
				ui.Icon(c, icons.Mail()).Size(20, 20).Label("Overflow mail")
			})
			c.Key("text")
			badge.Badge(c, badge.Options{Text: "NEW", Tone: badge.BadgeAccent})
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
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Padding(24).Gap(16).AlignItems(ui.Center).Children(func() {
			c.Key("mail")
			badge.BadgeBox(c, badge.Options{Count: 4, Tone: badge.BadgeAccent, Invisible: invisible}, func() {
				ui.Box(c).Size(24, 24).Center().Label("Mail target").Children(func() {
					ui.Icon(c, icons.Mail()).Size(20, 20).AccessHidden(true)
				})
			})
			c.Key("toggle")
			toggle.Switch(c, &showUnread, toggle.SwitchOptions{Label: "Show unread count"})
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

func TestBadgeDotAndPresenceAccessibility(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Padding(20).Gap(12).Children(func() {
			badge.BadgeBox(c, badge.Options{Dot: true, Tone: badge.BadgeBrand}, func() {
				ui.Icon(c, icons.Bell()).Size(20, 20).Label("Notifications")
			})
			badge.PresenceAvatar(c, badge.PresenceAvatarOptions{
				Name:     "Aniseed Alpha",
				Presence: badge.PresenceOnline,
			})
			badge.PresenceAvatar(c, badge.PresenceAvatarOptions{
				Name:     "claude-code CLI",
				Icon:     icons.Terminal(),
				Shape:    badge.AvatarTile,
				Presence: badge.PresenceOffline,
			})
			badge.StatusBadge(c, "Regional Gateway", badge.Options{Presence: badge.PresenceOnline})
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
	if _, ok := tt.Access("Regional Gateway，在线"); !ok {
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
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(16).Gap(16).Children(func() {
			menus := []menubar.MenuBarMenu{
				{
					ID:    "mail",
					Label: "Mail",
					Icon:  icons.Mail(),
					Badge: &badge.Options{Count: 4, Tone: badge.BadgeAccent},
					Groups: []menu.MenuGroup{{
						ID: "folders",
						Items: []menu.Entry{
							{
								ID:        "inbox",
								Label:     "Inbox",
								Icon:      icons.Inbox(),
								IconBadge: &badge.Options{Count: 4, Tone: badge.BadgeAccent},
							},
							{
								ID:    "alerts",
								Label: "Server alerts",
								Icon:  icons.Server(),
								Badge: &badge.Options{Count: 2, Tone: badge.BadgeDanger},
							},
						},
					}},
				},
				{
					ID:        "nodes",
					Label:     "Nodes",
					Icon:      icons.Terminal(),
					IconBadge: &badge.Options{Presence: badge.PresenceOnline},
					Groups: []menu.MenuGroup{{
						ID: "runners",
						Items: []menu.Entry{
							{ID: "cli", Label: "claude-code CLI", Icon: icons.Terminal(), IconBadge: &badge.Options{Presence: badge.PresenceOnline}},
						},
					}},
				},
			}
			menubar.MenuBar(c, &openBar, menus, menubar.Options{
				Label:    "Workspace bar",
				OnAction: func(id string) { lastAction = id },
			})

			nodes := []sidebar.SidebarNode{
				{
					ID:        "inbox",
					Label:     "Inbox",
					Icon:      icons.Inbox(),
					IconBadge: &badge.Options{Count: 4, Tone: badge.BadgeAccent},
				},
				{
					ID:            "sent",
					Label:         "Sent",
					Icon:          icons.Send(),
					TrailingBadge: &badge.Options{Count: 12, Tone: badge.BadgeNeutral},
				},
				{
					ID:    "drafts",
					Label: "Drafts",
					Icon:  icons.MailOpen(),
				},
			}
			sidebar.Sidebar(c, nodes, sidebar.Options{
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
		t.Fatalf("menu.Entry Inbox description = %q, ok = %v", inboxItem.Description, ok)
	}
	if err := tt.Click("Server alerts"); err != nil {
		t.Fatal(err)
	}
	if lastAction != "alerts" {
		t.Fatalf("menu.Entry action = %q, want alerts", lastAction)
	}
}

func TestBadgeCornerOverflowTextFits(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, size := range []badge.Size{badge.BadgeMedium, badge.BadgeSmall} {
			for _, cap := range []int{99, 999} {
				var measured float32
				text := badge.FormatBadgeCount(cap+1, cap)
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					fontSize := float32(11)
					if size == badge.BadgeSmall {
						fontSize = 10
					}
					measured, _ = c.MeasureText(0, ui.Span{Text: text, Font: c.Theme().Font, Size: fontSize, Weight: 600})
					ui.Column(c).Fill().Padding(40).Children(func() {
						badge.BadgeBox(c, badge.Options{Count: cap + 1, Max: cap, Size: size, ReduceMotion: true}, func() {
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

func TestBadgeDisplayAndAccessibleSummaryPriority(t *testing.T) {
	for _, test := range []struct {
		name          string
		opts          badge.Options
		visible       bool
		text, summary string
	}{
		{name: "empty labeled badge", opts: badge.Options{Label: "Unread"}},
		{name: "hidden overrides all", opts: badge.Options{Invisible: true, Label: "Unread", Text: "new", Dot: true, Presence: badge.PresenceOnline, Count: 123}},
		{name: "negative count is not zero", opts: badge.Options{Count: math.MinInt, ShowZero: true}},
		{name: "zero", opts: badge.Options{ShowZero: true}, visible: true, text: "0", summary: "0"},
		{name: "exact cap", opts: badge.Options{Count: 99}, visible: true, text: "99", summary: "99"},
		{name: "overflow", opts: badge.Options{Count: math.MaxInt}, visible: true, text: "99+", summary: "99+"},
		{name: "uncapped", opts: badge.Options{Count: math.MaxInt, Max: -2}, visible: true, text: strconv.Itoa(math.MaxInt), summary: strconv.Itoa(math.MaxInt)},
		{name: "presence and zero", opts: badge.Options{Presence: badge.PresenceOnline, ShowZero: true}, visible: true, text: "0", summary: "0"},
		{name: "negative count leaves presence dot", opts: badge.Options{Presence: badge.PresenceOnline, Count: -1, ShowZero: true}, visible: true, summary: "Online"},
		{name: "text before count and presence", opts: badge.Options{Text: "new", Count: 3, Presence: badge.PresenceOnline}, visible: true, text: "new", summary: "new"},
		{name: "dot before text and count", opts: badge.Options{Dot: true, Text: "new", Count: 3}, visible: true, summary: "Unread notification"},
		{name: "presence before unread dot", opts: badge.Options{Dot: true, Presence: badge.PresenceOnline, Count: 3}, visible: true, summary: "Online"},
		{name: "presence preset", opts: badge.PresenceBadge(badge.PresenceOnline), visible: true, summary: "Online"},
		{name: "unset presence preset", opts: badge.PresenceBadge(badge.PresenceNone)},
		{name: "label before visible text", opts: badge.Options{Text: "new", Label: "Release"}, visible: true, text: "new", summary: "Release"},
		{name: "decorative configuration supports caller summary", opts: badge.Options{Count: 3, Decorative: true}, visible: true, text: "3", summary: "3"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := badge.BadgeVisible(test.opts); got != test.visible {
				t.Errorf("BadgeVisible = %v, want %v", got, test.visible)
			}
			if got := badge.BadgeDisplayText(test.opts); got != test.text {
				t.Errorf("BadgeDisplayText = %q, want %q", got, test.text)
			}
			var summary string
			tt := ui.NewTester(func(c *ui.Context) {
				summary = badge.AccessibleSummary(c, test.opts)
				badge.Badge(c, test.opts)
			}, 300, 80)
			tt.SetLocale("en")
			if summary != test.summary {
				t.Errorf("AccessibleSummary = %q, want %q", summary, test.summary)
			}
			if test.summary != "" {
				if _, ok := tt.Access(test.summary); ok == test.opts.Decorative {
					t.Errorf("native accessible name %q present = %v, decorative = %v", test.summary, ok, test.opts.Decorative)
				}
			}
		})
	}
}

func TestBadgeBoxTargetKeysAndFocusSurviveVisibilityChanges(t *testing.T) {
	opts := badge.Options{Dot: true, ReduceMotion: true}
	var clicks int
	var hovered bool
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Padding(12).Children(func() {
			badge.BadgeBox(c, opts, func() {
				c.Key("badge")
				hovered = ui.Button(c, "Open inbox").Width(100).Height(32).OnClick(func() { clicks++ }).Hovered()
			})
		})
	}, 240, 90)
	target, ok := tt.AccessByRole(ui.RoleButton, "Open inbox")
	if !ok {
		t.Fatal("badge target button missing")
	}
	x, y := target.Bounds.X+target.Bounds.W-2, target.Bounds.Y+2
	tt.SetLocale("en")
	dot, ok := tt.AccessByRole(ui.RoleStatus, "Unread notification")
	if !ok || x < dot.Bounds.X || x >= dot.Bounds.X+dot.Bounds.W || y < dot.Bounds.Y || y >= dot.Bounds.Y+dot.Bounds.H {
		t.Fatalf("test point (%v, %v) does not overlap dot bounds %v", x, y, dot.Bounds)
	}
	tt.Move(x, y)
	if !hovered {
		t.Error("overlapping dot blocked the target's hover")
	}
	tt.ClickAt(x, y)
	if clicks != 1 {
		t.Fatalf("overlapping dot blocked the target's click: got %d clicks", clicks)
	}
	opts.Invisible = true
	tt.Frame()
	opts.Invisible = false
	opts.Dot = false
	opts.Count = 12
	tt.Frame()
	target, ok = tt.AccessByRole(ui.RoleButton, "Open inbox")
	if !ok || !target.Focused {
		t.Fatalf("target lost keyboard focus across visibility changes: found=%v focused=%v", ok, target.Focused)
	}
	tt.ClickAt(x, y)
	tt.Key(0, ui.KeyEnter)
	if clicks != 3 {
		t.Fatalf("target clicks = %d, want 3 after overlapping pill and keyboard clicks", clicks)
	}
}

func TestBadgeBoxExitKeepsVisualWithoutAnnouncement(t *testing.T) {
	opts := badge.Options{Count: 42, Label: "Unread mail", Offset: [2]float32{12, 8}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Padding(24).Children(func() {
			badge.BadgeBox(c, opts, func() {
				ui.Icon(c, icons.Mail()).Size(20, 20)
			})
		})
	}, 240, 90)
	if _, ok := tt.Access("Unread mail"); !ok {
		t.Fatal("visible indicator missing accessible name")
	}
	before, ok := tt.Find("42")
	if !ok {
		t.Fatal("visible pill missing text")
	}
	opts.Count = 0
	opts.Anchor = badge.BadgeBottomStart
	tt.Frame()
	if outgoing, ok := tt.Find("42"); !ok || outgoing != before {
		t.Fatalf("outgoing pill changed position at the start of its exit: bounds=%v, want %v, found=%v", outgoing, before, ok)
	}
	for _, name := range []string{"Unread mail", "42"} {
		if _, ok := tt.Access(name); ok {
			t.Errorf("outgoing pill still exposes %q", name)
		}
	}
	tt.Advance(64 * time.Millisecond)
	outgoing, ok := tt.Find("42")
	center := func(r ui.Rect) (float64, float64) {
		return float64(r.X + r.W/2), float64(r.Y + r.H/2)
	}
	beforeX, beforeY := center(before)
	duringX, duringY := center(outgoing)
	if !ok || outgoing.W >= before.W || math.Abs(duringX-beforeX) > 1 || math.Abs(duringY-beforeY) > 1 {
		t.Errorf("pill should scale around its offset corner: before=%v, during=%v, found=%v", before, outgoing, ok)
	}
	tt.Advance(500 * time.Millisecond)
	if _, ok := tt.Find("42"); ok || tt.FramePending() {
		t.Fatal("exiting pill did not settle and disappear")
	}
}

func TestBadgeBoxVisibilityMotionPreferences(t *testing.T) {
	for _, mode := range []struct {
		name           string
		option, system bool
	}{
		{name: "option", option: true},
		{name: "system", system: true},
		{name: "animated"},
	} {
		t.Run(mode.name, func(t *testing.T) {
			opts := badge.Options{ReduceMotion: mode.option}
			tt := ui.NewTesterWith(func(c *ui.Context) {
				ui.Row(c).Padding(24).Children(func() {
					badge.BadgeBox(c, opts, func() { ui.Box(c).Size(32, 32) })
				})
			}, 240, 90, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: mode.system}})
			instant := mode.option || mode.system
			opts.Count = 42
			tt.Frame()
			if visible, pending := tt.HasText("42"), tt.FramePending(); visible != instant || pending == instant {
				t.Fatalf("at start of entry: visible=%v, frame pending=%v, reduced motion=%v", visible, pending, instant)
			}
			tt.Advance(500 * time.Millisecond)
			if !tt.HasText("42") || tt.FramePending() {
				t.Fatal("indicator did not settle visible")
			}
			opts.Count = 0
			tt.Frame()
			if visible, pending := tt.HasText("42"), tt.FramePending(); visible == instant || pending == instant {
				t.Fatalf("at start of exit: visible=%v, frame pending=%v, reduced motion=%v", visible, pending, instant)
			}
			tt.Advance(500 * time.Millisecond)
			if tt.HasText("42") || tt.FramePending() {
				t.Fatal("indicator did not settle hidden")
			}
			opts.ReduceMotion = false
			tt.SetPreferences(ui.Preferences{})
			if tt.HasText("42") || tt.FramePending() {
				t.Fatal("leaving reduced motion replayed an obsolete exit")
			}
		})
	}
}

func TestStatusBadgeNarrowLabelAndAccessibility(t *testing.T) {
	const label = "Synchronization gateway"
	opts := badge.Options{Presence: badge.PresenceOnline}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(82).Children(func() {
			badge.StatusBadge(c, label, opts)
		})
	}, 240, 90)
	tt.SetLocale("en")
	info, ok := tt.Access(label + ", Online")
	if !ok || info.Bounds.W > 82 {
		t.Fatalf("narrow status label missing or out of bounds: %+v, found=%v", info, ok)
	}
	if bounds, ok := tt.Find(label); !ok || bounds.X+bounds.W > 82.1 {
		t.Fatalf("status text overflows its row: bounds=%v, found=%v", bounds, ok)
	}
	opts.Invisible = true
	tt.Frame()
	if _, ok := tt.Access(label + ", Online"); ok {
		t.Error("hidden status indicator is still announced")
	}
	if _, ok := tt.Access(label); !ok {
		t.Error("hiding the indicator removed the row's name")
	}
	opts.Invisible = false
	opts.Label = "Custom status"
	tt.Frame()
	if _, ok := tt.Access("Custom status"); !ok {
		t.Error("explicit status label did not override inferred presence")
	}
	opts.Decorative = true
	tt.Frame()
	for _, name := range []string{label, label + ", Online", "Custom status"} {
		if _, ok := tt.Access(name); ok {
			t.Errorf("decorative status row exposes %q", name)
		}
	}
}

func TestPresenceAvatarHidesCustomStatusWithIndicator(t *testing.T) {
	opts := badge.PresenceAvatarOptions{Name: "Build runner", Presence: badge.PresenceOnline, StatusLabel: "Ready"}
	tt := ui.NewTester(func(c *ui.Context) { badge.PresenceAvatar(c, opts) }, 120, 80)
	tt.SetLocale("en")
	if _, ok := tt.AccessByRole(ui.RoleImage, "Build runner, Ready"); !ok {
		t.Fatal("custom avatar status missing")
	}
	opts.Invisible = true
	tt.Frame()
	if _, ok := tt.Access("Build runner, Ready"); ok {
		t.Error("hidden presence indicator still exposes its custom status")
	}
	if _, ok := tt.AccessByRole(ui.RoleImage, "Build runner"); !ok {
		t.Error("hidden presence indicator removed the avatar name")
	}
}

func BenchmarkBadgeVisibleOverflow(b *testing.B) {
	opts := [2]badge.Options{{Count: 1240, Max: 999}, {Count: 128}}
	b.ReportAllocs()
	for i := range b.N {
		if !badge.BadgeVisible(opts[i%len(opts)]) {
			b.Fatal("overflow count is hidden")
		}
	}
}

func BenchmarkBadgeBoxRebuild(b *testing.B) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Gap(20).Padding(16).Children(func() {
			for range 6 {
				badge.BadgeBox(c, badge.Options{Count: 1240, Max: 999}, func() {
					ui.Box(c).Size(32, 32)
				})
			}
		})
	}, 360, 90)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}

func TestBadgeSemanticPaintAcrossAppearances(t *testing.T) {
	seed := ui.Hex("#777777").Alpha(.6)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, hc), func(t *testing.T) {
				appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				// Accent badges follow a live host override as well as explicit seeds.
				appearance.Theme.Accent = ui.Hex("#a6de90")
				tok := appearance.Tokens()
				cases := []struct {
					label string
					opts  badge.Options
					tone  theme.Tone
				}{
					{"Danger", badge.Options{Tone: badge.BadgeDanger}, tok.Status.Danger},
					{"Brand", badge.Options{Tone: badge.BadgeBrand}, tok.Accent.Brand},
					{"Accent", badge.Options{Tone: badge.BadgeAccent}, theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc}).Tokens().ToneFromSeed(appearance.Theme.Accent)},
					{"Success", badge.Options{Tone: badge.BadgeSuccess}, tok.Status.Success},
					{"Warning", badge.Options{Tone: badge.BadgeWarning}, tok.Status.Warning},
					{"Neutral", badge.Options{Tone: badge.BadgeNeutral}, tok.Status.Neutral},
					{"Custom", badge.Options{Tone: badge.BadgeWarning, Presence: badge.PresenceError, Color: seed}, theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc}).Tokens().ToneFromSeed(seed)},
				}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					background := tok.Surface.Canvas
					if mode == theme.AppearanceBlack {
						background = tok.Surface.Pressed
					}
					ui.Column(c).Fill().Padding(8).Gap(4).Background(background).Children(func() {
						ui.Row(c).Gap(4).Children(func() {
							for _, tc := range cases {
								o := tc.opts
								o.Text, o.Label = "88", tc.label
								badge.Badge(c, o)
							}
						})
						badge.Badge(c, badge.Options{Presence: badge.PresenceOnline, Label: "Online"})
						badge.PresenceAvatar(c, badge.PresenceAvatarOptions{Name: "Runner"})
					})
				}, 320, 100)

				img := tt.Image()
				for _, tc := range cases {
					bounds, ok := tt.Find(tc.label)
					if !ok {
						t.Fatalf("missing %s badge", tc.label)
					}
					x, y := int(bounds.X+bounds.W/2), int(bounds.Y)+2
					got := img.RGBAAt(x, y)
					want := color.RGBA{R: tc.tone.Fill.R, G: tc.tone.Fill.G, B: tc.tone.Fill.B, A: 255}
					if got != want {
						t.Errorf("%s fill = %v, want %v", tc.label, got, want)
					}
					if ratio := theme.ContrastRatio(tc.tone.OnFill, ui.RGB(got.R, got.G, got.B)); ratio < theme.ContrastNormalText {
						t.Errorf("%s foreground contrast = %.2f", tc.label, ratio)
					}
				}
				dot, ok := tt.Find("Online")
				if !ok {
					t.Fatal("missing online presence dot")
				}
				mark := tok.Status.Success.Mark
				if got := img.RGBAAt(int(dot.X+dot.W/2), int(dot.Y+dot.H/2)); got != (color.RGBA{R: mark.R, G: mark.G, B: mark.B, A: 255}) {
					t.Errorf("online mark = %v, want %v", got, mark)
				}

				avatar, ok := tt.Find("Runner")
				if !ok {
					t.Fatal("missing avatar")
				}
				x, y := int(avatar.X+avatar.W/2), int(avatar.Y)
				base := tok.Surface.Base
				if got := img.RGBAAt(x, y+4); got != (color.RGBA{R: base.R, G: base.G, B: base.B, A: 255}) {
					t.Errorf("avatar face = %v, want %v", got, base)
				}
				if mode == theme.AppearanceBlack {
					edge := tok.Border.Base
					got := img.RGBAAt(x, y)
					// The curved edge can round a channel one step down.
					if math.Abs(float64(got.R)-float64(edge.R)) > 1 || got.R != got.G || got.R != got.B {
						t.Errorf("OLED avatar perimeter = %v, want %v", got, edge)
					}
				}
			})
		}
	}
}

func TestBadgeBoxCutoutUsesScopedSurface(t *testing.T) {
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := a.Tokens()
	canvas, raised, base := tok.Surface.Canvas, tok.Surface.Raised, tok.Surface.Base
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(a.Theme)
		dot := func(label string, override ui.Color, noCutout bool) {
			badge.BadgeBox(c, badge.Options{
				Label: label, Dot: true, CutoutColor: override, NoCutout: noCutout, ReduceMotion: true,
			}, func() {
				ui.Box(c).Size(28, 28).Background(tok.Surface.Inset)
			})
		}
		ui.Row(c).Fill().Padding(12).AlignItems(ui.Start).Gap(16).Background(canvas).Children(func() {
			dot("Canvas", ui.Transparent, false)
			ui.Row(c).Padding(10).Gap(16).Background(raised).Children(func() {
				badge.WithCutoutColor(c, raised, func() {
					dot("Raised", ui.Transparent, false)
					ui.Row(c).Padding(8).Background(base).Children(func() {
						badge.WithCutoutColor(c, base, func() {
							dot("Base", ui.Transparent, false)
						})
					})
					dot("Raised again", ui.Transparent, false)
					dot("Explicit", tok.Surface.Hover, false)
					dot("No cutout", tok.Surface.Hover, true)
				})
			})
			dot("Canvas again", ui.Transparent, false)
		})
	}, 380, 100)

	img := tt.Image()
	for _, tc := range []struct {
		label string
		ink   ui.Color
		width float32
	}{
		{"Canvas", canvas, 12}, {"Raised", raised, 12}, {"Base", base, 12},
		{"Raised again", raised, 12}, {"Explicit", tok.Surface.Hover, 12},
		{"No cutout", tok.Status.Danger.Mark, 8}, {"Canvas again", canvas, 12},
	} {
		info, ok := tt.AccessByRole(ui.RoleStatus, tc.label)
		if !ok || info.Bounds.W != tc.width {
			t.Errorf("%s dot is missing or has the wrong size: %+v", tc.label, info)
			continue
		}
		r := info.Bounds
		got := img.RGBAAt(int(r.X+r.W/2), int(r.Y)+1)
		want := color.RGBA{R: tc.ink.R, G: tc.ink.G, B: tc.ink.B, A: 255}
		if got != want {
			t.Errorf("%s cutout pixel = %v, want %v", tc.label, got, want)
		}
	}
}

func TestBadgeBoxSettlesMidExitWhenUnavailable(t *testing.T) {
	for _, cause := range []string{"disabled", "window", "route"} {
		t.Run(cause, func(t *testing.T) {
			count := 42
			unavailable := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Row(c).Padding(24).Disabled(unavailable && cause == "disabled").
					Hidden(unavailable && cause == "route").Children(func() {
					badge.BadgeBox(c, badge.Options{Count: count}, func() { ui.Box(c).Size(32, 32) })
				})
			}, 240, 90)
			count = 0
			tt.Frame()
			if !tt.HasText("42") || !tt.FramePending() {
				t.Fatal("badge exit did not start")
			}
			unavailable = true
			if cause == "window" {
				tt.SetWindowHidden(true)
			}
			tt.Frame()
			if cause == "disabled" && tt.HasText("42") {
				t.Fatal("disabled badge retained the exiting indicator")
			}
			unavailable = false
			if cause == "window" {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			if tt.HasText("42") || tt.FramePending() {
				t.Fatal("badge resumed an obsolete exit")
			}
		})
	}
}

func TestBadgeNonFiniteGeometryUsesDefaults(t *testing.T) {
	var value float32
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Padding(20).Gap(35).Children(func() {
			badge.BadgeBox(c, badge.Options{Count: 42, Offset: [2]float32{value, value}}, func() {
				ui.Box(c).Size(36, 36)
			})
			badge.PresenceAvatar(c, badge.PresenceAvatarOptions{Name: "Avatar", Size: value, Shape: badge.AvatarTile})
		})
	}, 240, 100)
	bounds, ok := tt.Find("42")
	avatar, avatarOK := tt.Find("Avatar")
	if !ok || !avatarOK || avatar.W != 36 {
		t.Fatalf("missing default indicator or 36 DIP avatar: %+v, %+v", bounds, avatar)
	}
	for _, invalid := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		value = float32(invalid)
		tt.Frame()
		got, ok := tt.Find("42")
		gotAvatar, avatarOK := tt.Find("Avatar")
		if !ok || !avatarOK || got != bounds || gotAvatar != avatar {
			t.Fatalf("invalid geometry %v moved badge or avatar: %+v, %+v", value, got, gotAvatar)
		}
	}
}

func TestBadgeCountRollsAndSettles(t *testing.T) {
	count := 9
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Padding(24).Gap(24).AlignItems(ui.Center).Children(func() {
			c.Key("corner")
			badge.BadgeBox(c, badge.Options{Count: count, Max: 99, Tone: badge.BadgeBrand}, func() {
				ui.Box(c).Size(32, 32)
			})
			c.Key("inline")
			badge.Badge(c, badge.Options{Count: count, Max: 99, Tone: badge.BadgeNeutral})
		})
	}, 260, 100)

	if tt.FramePending() {
		t.Fatal("initial count badge scheduled animation frames")
	}

	// Single-to-double digit transition rolls digits and expands pill width cleanly.
	count = 10
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("count increment 9 -> 10 did not start numeric rolling")
	}
	tt.Advance(64 * time.Millisecond)
	mid := slices.Clone(tt.Image().Pix)
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("count increment 9 -> 10 did not settle")
	}
	settled := slices.Clone(tt.Image().Pix)
	if bytes.Equal(mid, settled) {
		t.Fatal("midpoint frame matched settled frame during count roll")
	}

	// Overflow threshold 99 -> 100 ("99" -> "99+") rolls and settles.
	count = 99
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	count = 100
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("overflow transition 99 -> 99+ did not animate")
	}
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() || !tt.HasText("99+") {
		t.Fatal("overflow transition 99 -> 99+ did not settle with 99+")
	}

	// Staying capped at "99+" (100 -> 108) must not schedule frames.
	count = 108
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("unchanged capped display text (99+ -> 99+) scheduled animation frames")
	}

	// Stepping back below cap ("99+" -> "99") rolls downward and settles.
	count = 99
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("stepping below cap 99+ -> 99 did not animate")
	}
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() || !tt.HasText("99") {
		t.Fatal("stepping below cap did not settle at 99")
	}
}

func TestBadgeCountMotionGuardsAndStaticText(t *testing.T) {
	for _, tc := range []struct {
		name                                string
		optReduce, sysReduce, disable, hide bool
	}{
		{name: "option-reduce", optReduce: true},
		{name: "system-reduce", sysReduce: true},
		{name: "disabled", disable: true},
		{name: "window-hidden", hide: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			count := 4
			optReduce := tc.optReduce
			disabled := tc.disable
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Row(c).Padding(24).Gap(20).Disabled(disabled).Children(func() {
					c.Key("corner")
					badge.BadgeBox(c, badge.Options{Count: count, ReduceMotion: optReduce}, func() {
						ui.Box(c).Size(32, 32)
					})
					c.Key("inline")
					badge.Badge(c, badge.Options{Count: count, ReduceMotion: optReduce})
				})
			}, 260, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: tc.sysReduce}})

			if tc.hide {
				tt.SetWindowHidden(true)
			}
			count = 12
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("%s: count update scheduled frames while motion suppressed", tc.name)
			}

			// Restoring motion without another count change must not replay a stale roll.
			optReduce = false
			disabled = false
			if tc.sysReduce {
				tt.SetPreferences(ui.Preferences{})
			}
			if tc.hide {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("%s: restoring motion replayed a stale count roll", tc.name)
			}
		})
	}

	// Static text badges never run numeric rolling when their label changes.
	label := "NEW"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		badge.Badge(c, badge.Options{Text: label, Tone: badge.BadgeBrand})
	}, 160, 60)
	label = "v2"
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("static Text badge scheduled numeric roll frames")
	}
}

func TestBadgeSettlesOnLateParentDisabled(t *testing.T) {
	count := 9
	lateDisabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		row := ui.Row(c).Padding(24).Gap(20)
		row.Children(func() {
			c.Key("corner")
			badge.BadgeBox(c, badge.Options{Count: count, Tone: badge.BadgeBrand}, func() {
				ui.Box(c).Size(32, 32)
			})
			c.Key("inline")
			badge.Badge(c, badge.Options{Count: count, Tone: badge.BadgeNeutral})
		})
		row.Disabled(lateDisabled)
	}, 260, 100)

	count = 10
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("badge count transition did not start")
	}
	lateDisabled = true
	tt.Frame()
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("late parent Disabled after Children did not settle badge animations")
	}
}

func TestDotExitUnderLateDisabledAncestor(t *testing.T) {
	hidden := false
	tt := ui.NewTester(func(c *ui.Context) {
		row := ui.Row(c).Padding(12)
		row.Children(func() {
			badge.BadgeBox(c, badge.Options{Dot: true, Invisible: hidden}, func() { ui.Box(c).Size(32, 32) })
		})
		row.Disabled(hidden)
	}, 80, 80)
	hidden = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("disabled dot exit continued animating")
	}
}

func TestBadgeIconSubtleAutoAnchorAndUnknownPreset(t *testing.T) {
	t.Run("Icon pure and with count or text", func(t *testing.T) {
		if !badge.BadgeVisible(badge.Options{Icon: icons.Check()}) {
			t.Fatal("BadgeVisible must be true for non-nil Icon")
		}
		if badge.BadgeVisible(badge.Options{Icon: icons.Check(), Invisible: true}) {
			t.Fatal("BadgeVisible must be false when Invisible is true")
		}
		showIcon := true
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			ui.Row(c).Fill().Padding(16).Gap(12).AlignItems(ui.Center).Children(func() {
				c.Key("icon-only")
				badge.Badge(c, badge.Options{
					Icon:  icons.Check(),
					Tone:  badge.BadgeSuccess,
					Label: "Verified",
				})
				c.Key("icon-count")
				badge.Badge(c, badge.Options{
					Icon:  icons.Bell(),
					Count: 7,
					Tone:  badge.BadgeDanger,
					Label: "7 alerts",
				})
				c.Key("icon-text")
				badge.Badge(c, badge.Options{
					Icon: icons.Star(),
					Text: "PRO",
					Tone: badge.BadgeBrand,
				})
				c.Key("icon-box")
				badge.BadgeBox(c, badge.Options{
					Icon:         icons.Check(),
					Invisible:    !showIcon,
					Tone:         badge.BadgeSuccess,
					Label:        "Corner verified",
					ReduceMotion: true,
				}, func() {
					ui.Box(c).Size(32, 32)
				})
			})
		}, 360, 80)

		pure, ok := tt.Access("Verified")
		if !ok {
			t.Fatal("pure-icon badge missing accessible Label")
		}
		if math.Abs(float64(pure.Bounds.W-pure.Bounds.H)) > 0.5 || math.Abs(float64(pure.Bounds.H-18)) > 0.5 {
			t.Fatalf("pure-icon badge bounds = %+v, want 18x18 circle", pure.Bounds)
		}
		if pure.Description != "Verified" {
			t.Fatalf("pure-icon badge tooltip description = %q, want Verified", pure.Description)
		}
		withCount, ok := tt.Access("7 alerts")
		if !ok || !tt.HasText("7") || withCount.Bounds.W <= pure.Bounds.W {
			t.Fatalf("icon+count badge missing or did not widen: found=%v bounds=%+v", ok, withCount.Bounds)
		}
		if !tt.HasText("PRO") {
			t.Fatal("icon+text badge missing text")
		}
		if _, ok := tt.Access("Corner verified"); !ok {
			t.Fatal("BadgeBox with Icon did not show indicator")
		}
		showIcon = false
		tt.Frame()
		if _, ok := tt.Access("Corner verified"); ok {
			t.Fatal("BadgeBox with Icon did not hide when Invisible toggled")
		}
	})

	t.Run("Subtle uses tone Surface Text Border across Light Dark OLED", func(t *testing.T) {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			t.Run(string(mode), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				tok := app.Tokens()
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					ui.Row(c).Fill().Padding(16).Gap(12).Background(tok.Surface.Canvas).Children(func() {
						badge.Badge(c, badge.Options{
							Text:   "BETA",
							Tone:   badge.BadgeBrand,
							Subtle: true,
							Label:  "Subtle badge",
						})
					})
				}, 200, 64)
				b, ok := tt.Find("Subtle badge")
				if !ok {
					t.Fatal("missing subtle badge")
				}
				img := tt.Image()
				wantBg := theme.Composite(tok.Accent.Brand.Surface, tok.Surface.Canvas)
				wantBgRGBA := color.RGBA{R: wantBg.R, G: wantBg.G, B: wantBg.B, A: 255}
				wantEdge := theme.Composite(tok.Accent.Brand.Border, wantBg)
				wantEdgeRGBA := color.RGBA{R: wantEdge.R, G: wantEdge.G, B: wantEdge.B, A: 255}
				within1 := func(a, b color.RGBA) bool {
					return a.A == b.A &&
						int(max(a.R, b.R))-int(min(a.R, b.R)) <= 1 &&
						int(max(a.G, b.G))-int(min(a.G, b.G)) <= 1 &&
						int(max(a.B, b.B))-int(min(a.B, b.B)) <= 1
				}
				topEdge := img.RGBAAt(int(b.X+b.W/2), int(b.Y))
				innerBg := img.RGBAAt(int(b.X+b.W/2), int(b.Y)+2)
				if !within1(topEdge, wantEdgeRGBA) {
					t.Fatalf("%s subtle border = %v, want tone.Border %v", mode, topEdge, wantEdgeRGBA)
				}
				if !within1(innerBg, wantBgRGBA) {
					t.Fatalf("%s subtle surface = %v, want tone.Surface %v", mode, innerBg, wantBgRGBA)
				}
				if ratio := theme.ContrastRatio(tok.Accent.Brand.Text, wantBg); ratio < theme.ContrastNormalText {
					t.Fatalf("%s subtle text contrast = %.2f < %.1f", mode, ratio, theme.ContrastNormalText)
				}
			})
		}
	})

	t.Run("BadgeAnchorAuto defaults and explicit TopEnd override on presence", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			ui.Row(c).Fill().Padding(24).Gap(32).Children(func() {
				c.Key("count-auto")
				badge.BadgeBox(c, badge.Options{Count: 3, Label: "CountAuto", ReduceMotion: true}, func() {
					ui.Box(c).Size(36, 36).Label("HostA")
				})
				c.Key("presence-auto")
				badge.BadgeBox(c, badge.Options{Presence: badge.PresenceOnline, Label: "PresenceAuto", ReduceMotion: true}, func() {
					ui.Box(c).Size(36, 36).Label("HostB")
				})
				c.Key("presence-top")
				badge.BadgeBox(c, badge.Options{Presence: badge.PresenceOnline, Anchor: badge.BadgeTopEnd, Label: "PresenceTop", ReduceMotion: true}, func() {
					ui.Box(c).Size(36, 36).Label("HostC")
				})
			})
		}, 320, 100)

		hostA, _ := tt.Find("HostA")
		countAuto, _ := tt.Find("CountAuto")
		if countAuto.Y+countAuto.H/2 > hostA.Y+hostA.H/2 {
			t.Fatalf("CountAuto placed at bottom instead of top-end: host=%+v badge=%+v", hostA, countAuto)
		}
		hostB, _ := tt.Find("HostB")
		presAuto, _ := tt.Find("PresenceAuto")
		if presAuto.Y+presAuto.H/2 < hostB.Y+hostB.H/2 {
			t.Fatalf("PresenceAuto placed at top instead of bottom-end: host=%+v badge=%+v", hostB, presAuto)
		}
		hostC, _ := tt.Find("HostC")
		presTop, _ := tt.Find("PresenceTop")
		if presTop.Y+presTop.H/2 > hostC.Y+hostC.H/2 {
			t.Fatalf("explicit BadgeTopEnd on presence did not stay at top-end: host=%+v badge=%+v", hostC, presTop)
		}
	})

	t.Run("Accent badge with custom unknown preset and mode renders safely", func(t *testing.T) {
		for i := range 20 {
			app := theme.NewAppearance(theme.AppearanceOptions{
				Mode:        theme.AppearanceMode(fmt.Sprintf("custom-mode-%d", i)),
				LightPreset: theme.PresetID(fmt.Sprintf("custom-preset-%d", i)),
				DarkPreset:  theme.PresetID(fmt.Sprintf("custom-preset-%d", i)),
			})
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				badge.Badge(c, badge.Options{Count: i + 1, Tone: badge.BadgeAccent, ReduceMotion: true})
			}, 80, 40)
			if !tt.HasText(strconv.Itoa(i + 1)) {
				t.Fatalf("custom preset %d badge missing count", i)
			}
		}
	})
}

func TestBadgeAccentFollowsRawLiveThemeAccentSeed(t *testing.T) {
	rawSeed := ui.Hex("#f5d742")
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			app.Theme.Accent = rawSeed
			tok := app.Tokens()
			if tok.AccentSeed() != rawSeed {
				t.Fatalf("mode=%s AccentSeed = %v, want %v", mode, tok.AccentSeed(), rawSeed)
			}
			if mode == theme.AppearanceLight && tok.Action.Primary == rawSeed {
				t.Fatalf("expected Light Action.Primary to be contrast-fitted away from %v", rawSeed)
			}
			wantTone := tok.ToneFromSeed(rawSeed)
			wantFill := color.RGBA{R: wantTone.Fill.R, G: wantTone.Fill.G, B: wantTone.Fill.B, A: 255}

			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Box(c).Fill().Padding(16).Center().Background(tok.Surface.Canvas).Children(func() {
					badge.Badge(c, badge.Options{
						Text:         "88",
						Label:        "LiveAccentBadge",
						Tone:         badge.BadgeAccent,
						ReduceMotion: true,
					})
				})
			}, 160, 72)
			bounds, ok := tt.Find("LiveAccentBadge")
			if !ok {
				t.Fatalf("mode=%s missing LiveAccentBadge", mode)
			}
			got := tt.Image().RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y)+2)
			if got != wantFill {
				t.Fatalf("mode=%s BadgeAccent fill = %v, want ToneFromSeed(rawSeed) %v (Action.Primary=%v)", mode, got, wantFill, tok.Action.Primary)
			}
		})
	}
}
