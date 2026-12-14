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

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func toneConst(v badge.Tone) func() badge.Tone {
	return func() badge.Tone { return v }
}

func presenceConst(v badge.BadgePresence) func() badge.BadgePresence {
	return func() badge.BadgePresence { return v }
}

func colorConst(v s.Color) func() s.Color {
	return func() s.Color { return v }
}

func iconConst(v *ui.SVG) func() *ui.SVG {
	return func() *ui.SVG { return v }
}

func itemToOptions(v badge.Item) badge.Options {
	var icon func() *ui.SVG
	if v.Icon != nil {
		icon = iconConst(v.Icon)
	}
	var pres func() badge.BadgePresence
	if v.Presence != badge.PresenceNone {
		pres = presenceConst(v.Presence)
	}
	var tone func() badge.Tone
	if v.Tone != badge.BadgeDanger {
		tone = toneConst(v.Tone)
	}
	var col func() s.Color
	if v.Color.IsSet() {
		col = colorConst(v.Color)
	}
	var cut func() s.Color
	if v.CutoutColor.IsSet() {
		cut = colorConst(v.CutoutColor)
	}
	return badge.Options{
		Max:         v.Max,
		ShowZero:    v.ShowZero,
		Text:        prop.Str(v.Text),
		Icon:        icon,
		Subtle:      v.Subtle,
		Dot:         v.Dot,
		Presence:    pres,
		Invisible:   prop.Flag(v.Invisible),
		Tone:        tone,
		Color:       col,
		Size:        v.Size,
		Anchor:      v.Anchor,
		Overlap:     v.Overlap,
		Offset:      v.Offset,
		CutoutColor: cut,
		NoCutout:    v.NoCutout,
		Label:       prop.Str(v.Label),
		Decorative:  v.Decorative,
	}
}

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
	if badge.BadgeVisible(badge.Item{Count: 0}) {
		t.Fatal("zero count without ShowZero should be hidden")
	}
	if !badge.BadgeVisible(badge.Item{Count: 0, ShowZero: true}) {
		t.Fatal("zero count with ShowZero should be visible")
	}
	if badge.BadgeVisible(badge.Item{Count: 9, Invisible: true}) {
		t.Fatal("Invisible should hide positive count")
	}

	count := ui.NewSignal(0)
	showZero := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Gap(20), s.Padding(20)).Children(func() {
			ui.DynamicOn(showZero.Get, func(sz bool) {
				badge.BadgeBox(count.Get, badge.Options{ShowZero: sz}, func() {
					ui.Icon(icons.Mail()).Style(s.Width(20), s.Height(20)).Label("Zero mail")
				})
			})
			badge.BadgeBox(120, badge.Options{}, func() {
				ui.Icon(icons.Mail()).Style(s.Width(20), s.Height(20)).Label("Overflow mail")
			})
			badge.Text("NEW", badge.Options{Tone: toneConst(badge.BadgeAccent)})
		})
	}, testkit.WithSize(420, 160), testkit.WithMode(theme.AppearanceDark))

	if h.HasText("0") {
		t.Fatal("0 rendered when ShowZero is false")
	}
	if !h.HasText("99+") || !h.HasText("NEW") {
		t.Fatal("expected 99+ overflow pill and NEW text pill")
	}

	showZero.Set(true)
	h.Frame()
	h.Advance(400 * time.Millisecond)
	if !h.HasText("0") {
		t.Fatal("0 did not render when ShowZero enabled")
	}
}

func TestBadgeVisibilityPreservesTargetGeometryAndSettles(t *testing.T) {
	invisible := ui.NewSignal(false)
	showUnread := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(24), s.Gap(16), s.Align(s.Center)).Children(func() {
			badge.BadgeBox(4, badge.Options{Tone: toneConst(badge.BadgeAccent), Invisible: invisible.Get}, func() {
				ui.Box().Style(s.Width(24), s.Height(24), s.Align(s.Center), s.Justify(s.Center)).Label("Mail target").Children(func() {
					ui.Icon(icons.Mail()).Style(s.Width(20), s.Height(20)).AccessHidden(true)
				})
			})
			ui.Switch(showUnread, "Show unread count")
		})
	}, testkit.WithSize(420, 160), testkit.WithMode(theme.AppearanceDark))

	beforeMail := h.MustFind("Mail target")
	beforeSwitch := h.MustFind("Show unread count")
	if !h.HasText("4") {
		t.Fatal("expected unread count 4 while visible")
	}

	invisible.Set(true)
	h.Frame()
	h.Advance(500 * time.Millisecond)
	if h.FrameRequested() {
		t.Fatal("badge hide animation left frames pending")
	}
	if h.HasText("4") {
		t.Fatal("badge count 4 still present after settling invisible")
	}

	afterMail := h.MustFind("Mail target")
	afterSwitch := h.MustFind("Show unread count")
	if beforeMail != afterMail || beforeSwitch != afterSwitch {
		t.Fatalf("toggling Invisible shifted layout: mail %v -> %v, switch %v -> %v",
			beforeMail, afterMail, beforeSwitch, afterSwitch)
	}

	invisible.Set(false)
	h.Frame()
	h.Advance(500 * time.Millisecond)
	if h.FrameRequested() || !h.HasText("4") {
		t.Fatal("badge show animation did not settle cleanly with count 4")
	}
}

func TestBadgeDotAndPresenceAccessibility(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
			badge.BadgeBox(-1, badge.Options{Dot: true, Tone: toneConst(badge.BadgeBrand)}, func() {
				ui.Icon(icons.Bell()).Style(s.Width(20), s.Height(20)).Label("Notifications")
			})
			badge.PresenceAvatar("Aniseed Alpha", badge.PresenceAvatarOptions{
				Presence: presenceConst(badge.PresenceOnline),
			})
			badge.PresenceAvatar("runner CLI", badge.PresenceAvatarOptions{
				Icon:     iconConst(icons.Terminal()),
				Shape:    badge.AvatarTile,
				Presence: presenceConst(badge.PresenceOffline),
			})
			badge.StatusBadge("Regional Gateway", badge.Options{Presence: presenceConst(badge.PresenceOnline)})
		})
	}, testkit.WithSize(420, 280), testkit.WithMode(theme.AppearanceDark))

	h.MustAccessNamed("有未读提醒")
	h.MustAccessNamed("Aniseed Alpha，在线")
	h.MustAccessNamed("runner CLI，离线")
	h.MustAccessNamed("Regional Gateway，在线")

	h.SetLocale("en")
	h.Frame()
	h.MustAccessNamed("Unread notification")
	h.MustAccessNamed("Aniseed Alpha, Online")
	h.MustAccessNamed("runner CLI, Offline")
}

func TestBadgeHostButtonDescriptionAndDecorativeComposition(t *testing.T) {
	unread := ui.NewSignal(4)
	clicks := 0
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(16), s.Gap(16), s.Align(s.Center)).Children(func() {
			mailItem := ui.NewMemo(func() badge.Item {
				return badge.Item{Count: unread.Get(), Tone: badge.BadgeAccent, Decorative: true}
			})
			badge.BadgeBox(unread.Get, badge.Options{Tone: toneConst(badge.BadgeAccent), Decorative: true}, func() {
				ui.Button("Mail").Description(func() string {
					return badge.AccessibleSummary(mailItem.Get())
				}).OnClick(func() { clicks++ })
			})
			badge.Count(12, badge.Options{Tone: toneConst(badge.BadgeNeutral)})
		})
	}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceDark))

	mailTrig := h.MustAccessByRole(ui.RoleButton, "Mail")
	if mailTrig.Description != "4" {
		t.Fatalf("Mail button description = %q, want 4", mailTrig.Description)
	}
	h.MustClick("Mail")
	if clicks != 1 {
		t.Fatalf("Mail clicks = %d, want 1", clicks)
	}
	unread.Set(18)
	h.Advance(400 * time.Millisecond)
	if got := h.MustAccessByRole(ui.RoleButton, "Mail").Description; got != "18" {
		t.Fatalf("updated Mail description = %q, want 18", got)
	}
}

func TestBadgeCornerOverflowTextFits(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, size := range []badge.Size{badge.BadgeMedium, badge.BadgeSmall} {
			for _, capVal := range []int{99, 999} {
				var measured float32
				text := badge.FormatBadgeCount(capVal+1, capVal)
				h := testkit.New(t, func() {
					c := ui.Current()
					tok := theme.TokensOf().Peek()
					fontSize := tok.Typography.Micro
					if size == badge.BadgeSmall {
						fontSize = max(9, tok.Typography.Micro-1)
					}
					attr := s.Of(s.Font(tok.Typography.UIFont), s.FontSize(fontSize), s.FontWeight(s.Semibold), s.FontFeatures("tnum"))
					measured = c.ShapeText(text, attr, 0).Width
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40)).Children(func() {
						badge.BadgeBox(capVal+1, badge.Options{Max: capVal, Size: size}, func() {
							ui.Icon(icons.Bell()).Style(s.Width(20), s.Height(20))
						})
					})
				}, testkit.WithSize(300, 180), testkit.WithMode(mode), testkit.WithReduceMotion(true))
				bounds := h.MustFind(text)
				if bounds.W+.1 < measured {
					t.Fatalf("mode=%v size=%v cap=%d: count bounds=%v measured=%v", mode, size, capVal, bounds, measured)
				}
			}
		}
	}
}

func TestBadgeDisplayAndAccessibleSummaryPriority(t *testing.T) {
	for _, test := range []struct {
		name          string
		item          badge.Item
		visible       bool
		text, summary string
	}{
		{name: "empty labeled badge", item: badge.Item{Label: "Unread"}},
		{name: "hidden overrides all", item: badge.Item{Invisible: true, Label: "Unread", Text: "new", Dot: true, Presence: badge.PresenceOnline, Count: 123}},
		{name: "negative count is not zero", item: badge.Item{Count: math.MinInt, ShowZero: true}},
		{name: "zero", item: badge.Item{ShowZero: true}, visible: true, text: "0", summary: "0"},
		{name: "exact cap", item: badge.Item{Count: 99}, visible: true, text: "99", summary: "99"},
		{name: "overflow", item: badge.Item{Count: math.MaxInt}, visible: true, text: "99+", summary: "99+"},
		{name: "uncapped", item: badge.Item{Count: math.MaxInt, Max: -2}, visible: true, text: strconv.Itoa(math.MaxInt), summary: strconv.Itoa(math.MaxInt)},
		{name: "presence and zero", item: badge.Item{Presence: badge.PresenceOnline, ShowZero: true}, visible: true, text: "0", summary: "0"},
		{name: "negative count leaves presence dot", item: badge.Item{Presence: badge.PresenceOnline, Count: -1, ShowZero: true}, visible: true, summary: "Online"},
		{name: "text before count and presence", item: badge.Item{Text: "new", Count: 3, Presence: badge.PresenceOnline}, visible: true, text: "new", summary: "new"},
		{name: "dot before text and count", item: badge.Item{Dot: true, Text: "new", Count: 3}, visible: true, summary: "Unread notification"},
		{name: "presence before unread dot", item: badge.Item{Dot: true, Presence: badge.PresenceOnline, Count: 3}, visible: true, summary: "Online"},
		{name: "label before visible text", item: badge.Item{Text: "new", Label: "Release"}, visible: true, text: "new", summary: "Release"},
		{name: "decorative configuration supports caller summary", item: badge.Item{Count: 3, Decorative: true}, visible: true, text: "3", summary: "3"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := badge.BadgeVisible(test.item); got != test.visible {
				t.Errorf("BadgeVisible = %v, want %v", got, test.visible)
			}
			if got := badge.BadgeDisplayText(test.item); got != test.text {
				t.Errorf("BadgeDisplayText = %q, want %q", got, test.text)
			}
			var ctx *ui.Context
			h := testkit.New(t, func() {
				ctx = ui.Current()
				badge.Count(test.item.Count, itemToOptions(test.item))
			}, testkit.WithSize(300, 80))
			h.SetLocale("en")
			h.Frame()
			summary := badge.AccessibleSummaryIn(ctx, test.item)
			if summary != test.summary {
				t.Errorf("AccessibleSummary = %q, want %q", summary, test.summary)
			}
			if test.summary != "" {
				if _, ok := h.AccessNamed(test.summary); ok == test.item.Decorative {
					t.Errorf("native accessible name %q present = %v, decorative = %v", test.summary, ok, test.item.Decorative)
				}
			}
		})
	}

	// PresenceBadge preset returns dot options for active presence and empty for PresenceNone.
	hPres := testkit.New(t, func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			badge.Badge(badge.PresenceBadge(badge.PresenceOnline))
			badge.Badge(badge.PresenceBadge(badge.PresenceNone))
		})
	}, testkit.WithSize(160, 60))
	hPres.SetLocale("en")
	hPres.Frame()
	hPres.MustAccessNamed("Online")
}

func TestBadgeBoxTargetKeysAndFocusSurviveVisibilityChanges(t *testing.T) {
	invisible := ui.NewSignal(false)
	count := ui.NewSignal(-1)
	isDot := ui.NewSignal(true)
	var clicks int
	hovered := false
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(12)).Children(func() {
			badge.BadgeBox(count.Get, badge.Options{
				Invisible: invisible.Get,
				Text: func() string {
					if isDot.Get() {
						return ""
					}
					return ""
				},
				Presence: func() badge.BadgePresence {
					if isDot.Get() {
						return badge.PresenceOnline
					}
					return badge.PresenceNone
				},
			}, func() {
				ui.Button("Open inbox").Style(s.Width(100), s.Height(32)).
					OnHover(func(in bool) { hovered = in }).
					OnClick(func() { clicks++ })
			})
		})
	}, testkit.WithSize(240, 90), testkit.WithReduceMotion(true))

	target := h.MustAccessByRole(ui.RoleButton, "Open inbox")
	pt := ui.Point{X: target.Bounds.X + target.Bounds.W - 2, Y: target.Bounds.Y + target.Bounds.H - 2}
	h.SetLocale("en")
	h.Frame()
	dot := h.MustAccessByRole(ui.RoleStatus, "Online")
	if pt.X < dot.Bounds.X || pt.X >= dot.Bounds.X+dot.Bounds.W || pt.Y < dot.Bounds.Y || pt.Y >= dot.Bounds.Y+dot.Bounds.H {
		t.Fatalf("test point (%v, %v) does not overlap dot bounds %v", pt.X, pt.Y, dot.Bounds)
	}
	h.MoveTo(pt)
	if !hovered {
		t.Error("overlapping dot blocked the target's hover")
	}
	h.ClickAt(pt)
	if clicks != 1 {
		t.Fatalf("overlapping dot blocked the target's click: got %d clicks", clicks)
	}
	invisible.Set(true)
	h.Frame()
	isDot.Set(false)
	count.Set(12)
	invisible.Set(false)
	h.Frame()
	target = h.MustAccessByRole(ui.RoleButton, "Open inbox")
	if !target.Focused {
		t.Fatalf("target lost keyboard focus across visibility changes: focused=%v", target.Focused)
	}
	h.ClickAt(pt)
	h.Key(0, ui.KeyEnter)
	if clicks != 3 {
		t.Fatalf("target clicks = %d, want 3 after overlapping pill and keyboard clicks", clicks)
	}
}

func TestBadgeBoxExitKeepsVisualWithoutAnnouncement(t *testing.T) {
	count := ui.NewSignal(42)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(24)).Children(func() {
			badge.BadgeBox(count.Get, badge.Options{Label: prop.Str("Unread mail"), Offset: [2]float32{12, 8}}, func() {
				ui.Icon(icons.Mail()).Style(s.Width(20), s.Height(20))
			})
		})
	}, testkit.WithSize(240, 90))

	h.MustAccessNamed("Unread mail")
	before := h.MustFind("42")
	count.Set(0)
	h.Frame()
	outgoing, ok := h.Find("42")
	if !ok {
		t.Fatal("outgoing pill missing at start of exit")
	}
	center := func(r ui.Rect) (float64, float64) {
		return float64(r.X + r.W/2), float64(r.Y + r.H/2)
	}
	beforeX, beforeY := center(before)
	startX, startY := center(outgoing)
	if math.Abs(startX-beforeX) > 1 || math.Abs(startY-beforeY) > 1 {
		t.Fatalf("outgoing pill jumped position at start of exit: bounds=%v, want center near %v", outgoing, before)
	}
	for _, name := range []string{"Unread mail", "42"} {
		if _, ok := h.AccessNamed(name); ok {
			t.Errorf("outgoing pill still exposes %q", name)
		}
	}
	h.AssertBudget("badge-exit-pure-paint", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(64 * time.Millisecond)
	})
	outgoing, ok = h.Find("42")
	duringX, duringY := center(outgoing)
	if !ok || outgoing.W >= before.W || math.Abs(duringX-beforeX) > 1 || math.Abs(duringY-beforeY) > 1 {
		t.Errorf("pill should scale around its offset corner: before=%v, during=%v, found=%v", before, outgoing, ok)
	}
	h.Advance(500 * time.Millisecond)
	if _, ok := h.Find("42"); ok || h.FrameRequested() {
		t.Fatal("exiting pill did not settle and disappear")
	}
}

func TestBadgeBoxVisibilityMotionPreferences(t *testing.T) {
	for _, mode := range []struct {
		name          string
		scope, system bool
	}{
		{name: "scope", scope: true},
		{name: "system", system: true},
		{name: "animated"},
	} {
		t.Run(mode.name, func(t *testing.T) {
			count := ui.NewSignal(0)
			reduced := ui.NewSignal(mode.scope)
			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(24)).Children(func() {
					theme.WithReducedMotion(reduced, func() {
						badge.BadgeBox(count.Get, badge.Options{}, func() { ui.Box().Style(s.Width(32), s.Height(32)) })
					})
				})
			}, testkit.WithSize(240, 90), testkit.WithReduceMotion(mode.system))
			instant := mode.scope || mode.system
			count.Set(42)
			if instant {
				h.Frame()
				if !h.HasText("42") || h.FrameRequested() {
					t.Fatalf("reduced motion entry did not snap: visible=%v pending=%v", h.HasText("42"), h.FrameRequested())
				}
			} else {
				if !h.Animating() {
					t.Fatal("animated entry did not start scale animation")
				}
				h.Advance(500 * time.Millisecond)
				if !h.HasText("42") || h.FrameRequested() {
					t.Fatal("indicator did not settle visible")
				}
			}
			count.Set(0)
			if instant {
				h.Frame()
				if h.HasText("42") || h.FrameRequested() {
					t.Fatalf("reduced motion exit did not snap: visible=%v pending=%v", h.HasText("42"), h.FrameRequested())
				}
			} else {
				if !h.Animating() {
					t.Fatal("animated exit did not start scale animation")
				}
				h.Advance(500 * time.Millisecond)
				if h.HasText("42") || h.FrameRequested() {
					t.Fatal("indicator did not settle hidden")
				}
			}
			reduced.Set(false)
			h.SetPreferences(ui.Preferences{})
			h.Frame()
			if h.HasText("42") || h.FrameRequested() {
				t.Fatal("leaving reduced motion replayed an obsolete exit")
			}
		})
	}
}

func TestStatusBadgeNarrowLabelAndAccessibility(t *testing.T) {
	const label = "Synchronization gateway"
	invisible := ui.NewSignal(false)
	customLabel := ui.NewSignal("")
	decorative := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(82)).Children(func() {
			ui.DynamicOn(decorative.Get, func(decor bool) {
				badge.StatusBadge(label, badge.Options{
					Presence:   presenceConst(badge.PresenceOnline),
					Invisible:  invisible.Get,
					Label:      customLabel.Get,
					Decorative: decor,
				})
			})
		})
	}, testkit.WithSize(240, 90))

	h.SetLocale("en")
	h.Frame()
	info := h.MustAccessNamed(label + ", Online")
	if info.Bounds.W > 82 {
		t.Fatalf("narrow status label out of bounds: %+v", info)
	}
	bounds := h.MustFind(label)
	if bounds.X+bounds.W > 82.1 {
		t.Fatalf("status text overflows its row: bounds=%v", bounds)
	}
	invisible.Set(true)
	h.Frame()
	if _, ok := h.AccessNamed(label + ", Online"); ok {
		t.Error("hidden status indicator is still announced")
	}
	h.MustAccessNamed(label)
	invisible.Set(false)
	customLabel.Set("Custom status")
	h.Frame()
	h.MustAccessNamed("Custom status")
	decorative.Set(true)
	h.Frame()
	for _, name := range []string{label, label + ", Online", "Custom status"} {
		if _, ok := h.AccessNamed(name); ok {
			t.Errorf("decorative status row exposes %q", name)
		}
	}
}

func TestPresenceAvatarHidesCustomStatusWithIndicator(t *testing.T) {
	invisible := ui.NewSignal(false)
	h := testkit.New(t, func() {
		badge.PresenceAvatar("Build runner", badge.PresenceAvatarOptions{
			Presence:    presenceConst(badge.PresenceOnline),
			StatusLabel: prop.Str("Ready"),
			Invisible:   invisible.Get,
		})
	}, testkit.WithSize(120, 80))
	h.SetLocale("en")
	h.Frame()
	h.MustAccessByRole(ui.RoleImage, "Build runner, Ready")
	invisible.Set(true)
	h.Frame()
	if _, ok := h.AccessNamed("Build runner, Ready"); ok {
		t.Error("hidden presence indicator still exposes its custom status")
	}
	h.MustAccessByRole(ui.RoleImage, "Build runner")
}

func BenchmarkBadgeVisibleOverflow(b *testing.B) {
	items := [2]badge.Item{{Count: 1240, Max: 999}, {Count: 128}}
	b.ReportAllocs()
	for i := range b.N {
		if !badge.BadgeVisible(items[i%len(items)]) {
			b.Fatal("overflow count is hidden")
		}
	}
}

func BenchmarkBadgeBoxRebuild(b *testing.B) {
	h := testkit.New(b, func() {
		ui.Row().Style(s.Gap(20), s.Padding(16)).Children(func() {
			for range 6 {
				badge.BadgeBox(1240, badge.Options{Max: 999}, func() {
					ui.Box().Style(s.Width(32), s.Height(32))
				})
			}
		})
	}, testkit.WithSize(360, 90))
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		h.Frame()
	}
}

func TestBadgeSemanticPaintAcrossAppearances(t *testing.T) {
	seed := s.Hex("#777777").Alpha(.6)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, hc), func(t *testing.T) {
				appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				customNative := *appearance.Theme
				customNative.Accent = s.Hex("#a6de90")
				appearance.Theme = &customNative
				tok := appearance.Tokens()
				cases := []struct {
					label string
					opts  badge.Options
					tone  theme.Tone
				}{
					{"Danger", badge.Options{Tone: toneConst(badge.BadgeDanger)}, tok.Status.Danger},
					{"Brand", badge.Options{Tone: toneConst(badge.BadgeBrand)}, tok.Accent.Brand},
					{"Accent", badge.Options{Tone: toneConst(badge.BadgeAccent)}, tok.ToneFromSeed(customNative.Accent)},
					{"Success", badge.Options{Tone: toneConst(badge.BadgeSuccess)}, tok.Status.Success},
					{"Warning", badge.Options{Tone: toneConst(badge.BadgeWarning)}, tok.Status.Warning},
					{"Neutral", badge.Options{Tone: toneConst(badge.BadgeNeutral)}, tok.Status.Neutral},
					{"Custom", badge.Options{Tone: toneConst(badge.BadgeWarning), Presence: presenceConst(badge.PresenceError), Color: colorConst(seed)}, tok.ToneFromSeed(seed)},
				}
				h := testkit.New(t, func() {
					theme.AdoptAppearance(appearance)
					background := tok.Surface.Canvas
					if mode == theme.AppearanceBlack {
						background = tok.Surface.Pressed
					}
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8), s.Gap(4), s.Background(background)).Children(func() {
						ui.Row().Style(s.Gap(4)).Children(func() {
							for _, tc := range cases {
								o := tc.opts
								o.Label = prop.Str(tc.label)
								badge.Text("88", o)
							}
						})
						badge.Badge(badge.Options{Presence: presenceConst(badge.PresenceOnline), Label: prop.Str("Online")})
						badge.PresenceAvatar("Runner", badge.PresenceAvatarOptions{})
					})
				}, testkit.WithSize(320, 100), testkit.WithoutTheme())

				img := h.Image()
				for _, tc := range cases {
					bounds := h.MustFind(tc.label)
					x, y := int(bounds.X+bounds.W/2), int(bounds.Y)+2
					got := img.RGBAAt(x, y)
					want := color.RGBA{R: tc.tone.Fill.R, G: tc.tone.Fill.G, B: tc.tone.Fill.B, A: 255}
					if got != want {
						t.Errorf("%s fill = %v, want %v", tc.label, got, want)
					}
					if ratio := theme.ContrastRatio(tc.tone.OnFill, s.RGB(got.R, got.G, got.B)); ratio < theme.ContrastNormalText {
						t.Errorf("%s foreground contrast = %.2f", tc.label, ratio)
					}
				}
				dot := h.MustFind("Online")
				mark := tok.Status.Success.Mark
				if got := img.RGBAAt(int(dot.X+dot.W/2), int(dot.Y+dot.H/2)); got != (color.RGBA{R: mark.R, G: mark.G, B: mark.B, A: 255}) {
					t.Errorf("online mark = %v, want %v", got, mark)
				}

				avatar := h.MustFind("Runner")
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
	h := testkit.New(t, func() {
		tok := theme.TokensOf().Peek()
		canvas, raised, base := tok.Surface.Canvas, tok.Surface.Raised, tok.Surface.Base
		dot := func(label string, override s.Color, noCutout bool) {
			var cut func() s.Color
			if override.IsSet() {
				cut = colorConst(override)
			}
			badge.BadgeBox(-1, badge.Options{
				Label: prop.Str(label), Dot: true, CutoutColor: cut, NoCutout: noCutout,
			}, func() {
				ui.Box().Style(s.Width(28), s.Height(28), s.Background(tok.Surface.Inset))
			})
		}
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Align(s.Start), s.Gap(16), s.Background(canvas)).Children(func() {
			dot("Canvas", s.Transparent, false)
			ui.Row().Style(s.Padding(10), s.Gap(16), s.Background(raised)).Children(func() {
				badge.WithCutoutColor(raised, func() {
					dot("Raised", s.Transparent, false)
					ui.Row().Style(s.Padding(8), s.Background(base)).Children(func() {
						badge.WithCutoutColor(base, func() {
							dot("Base", s.Transparent, false)
						})
					})
					dot("Raised again", s.Transparent, false)
					dot("Explicit", tok.Surface.Hover, false)
					dot("No cutout", tok.Surface.Hover, true)
				})
			})
			dot("Canvas again", s.Transparent, false)
		})
	}, testkit.WithSize(380, 100), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

	tok := h.Tokens().Peek()
	canvas, raised, base := tok.Surface.Canvas, tok.Surface.Raised, tok.Surface.Base
	img := h.Image()
	for _, tc := range []struct {
		label string
		ink   s.Color
		width float32
	}{
		{"Canvas", canvas, 12}, {"Raised", raised, 12}, {"Base", base, 12},
		{"Raised again", raised, 12}, {"Explicit", tok.Surface.Hover, 12},
		{"No cutout", tok.Status.Danger.Mark, 8}, {"Canvas again", canvas, 12},
	} {
		info := h.MustAccessByRole(ui.RoleStatus, tc.label)
		if info.Bounds.W != tc.width {
			t.Errorf("%s dot has wrong size: %+v", tc.label, info)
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
			count := ui.NewSignal(42)
			unavailable := ui.NewSignal(false)
			h := testkit.New(t, func() {
				row := ui.Row().Style(s.Padding(24))
				if cause == "disabled" {
					row.Disabled(unavailable.Get)
				}
				if cause == "route" {
					row.Hidden(unavailable.Get)
				}
				row.Children(func() {
					badge.BadgeBox(count.Get, badge.Options{}, func() { ui.Box().Style(s.Width(32), s.Height(32)) })
				})
			}, testkit.WithSize(240, 90))
			count.Set(0)
			h.Frame()
			if !h.HasText("42") || !h.FrameRequested() {
				t.Fatal("badge exit did not start")
			}
			unavailable.Set(true)
			if cause == "window" {
				h.SetWindowHidden(true)
			}
			h.Frame()
			h.Frame()
			if cause == "disabled" && h.HasText("42") {
				t.Fatal("disabled badge retained the exiting indicator")
			}
			unavailable.Set(false)
			if cause == "window" {
				h.SetWindowHidden(false)
			}
			h.Frame()
			h.Frame()
			if h.HasText("42") || h.FrameRequested() {
				t.Fatal("badge resumed an obsolete exit")
			}
		})
	}
}

func TestBadgeNonFiniteGeometryUsesDefaults(t *testing.T) {
	value := ui.NewSignal(float32(0))
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(20), s.Gap(35)).Children(func() {
			ui.DynamicOn(value.Get, func(v float32) {
				badge.BadgeBox(42, badge.Options{Offset: [2]float32{v, v}}, func() {
					ui.Box().Style(s.Width(36), s.Height(36))
				})
			})
			ui.DynamicOn(value.Get, func(v float32) {
				badge.PresenceAvatar("Avatar", badge.PresenceAvatarOptions{Size: v, Shape: badge.AvatarTile})
			})
		})
	}, testkit.WithSize(240, 100))

	bounds := h.MustFind("42")
	avatar := h.MustFind("Avatar")
	if avatar.W != 36 {
		t.Fatalf("expected 36 DIP avatar: %+v", avatar)
	}
	for _, invalid := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		value.Set(float32(invalid))
		h.Frame()
		got := h.MustFind("42")
		gotAvatar := h.MustFind("Avatar")
		if got != bounds || gotAvatar != avatar {
			t.Fatalf("invalid geometry %v moved badge or avatar: %+v, %+v", invalid, got, gotAvatar)
		}
	}
}

func TestBadgeCountRollsAndSettles(t *testing.T) {
	count := ui.NewSignal(9)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(24), s.Gap(24), s.Align(s.Center)).Children(func() {
			badge.BadgeBox(count.Get, badge.Options{Max: 99, Tone: toneConst(badge.BadgeBrand)}, func() {
				ui.Box().Style(s.Width(32), s.Height(32))
			})
			badge.Count(count.Get, badge.Options{Max: 99, Tone: toneConst(badge.BadgeNeutral)})
		})
	}, testkit.WithSize(260, 100), testkit.WithMode(theme.AppearanceDark))

	if h.FrameRequested() {
		t.Fatal("initial count badge scheduled animation frames")
	}

	// Single-to-double digit transition rolls digits and expands pill width cleanly.
	count.Set(10)
	h.Frame()
	if !h.FrameRequested() {
		t.Fatal("count increment 9 -> 10 did not start numeric rolling")
	}
	h.Advance(64 * time.Millisecond)
	mid := slices.Clone(h.Image().Pix)
	h.Advance(600 * time.Millisecond)
	if h.FrameRequested() {
		t.Fatal("count increment 9 -> 10 did not settle")
	}
	settled := slices.Clone(h.Image().Pix)
	if bytes.Equal(mid, settled) {
		t.Fatal("midpoint frame matched settled frame during count roll")
	}

	// Overflow threshold 99 -> 100 ("99" -> "99+") rolls and settles.
	count.Set(99)
	h.Frame()
	h.Advance(600 * time.Millisecond)
	count.Set(100)
	h.Frame()
	if !h.FrameRequested() {
		t.Fatal("overflow transition 99 -> 99+ did not animate")
	}
	h.Advance(600 * time.Millisecond)
	if h.FrameRequested() || !h.HasText("99+") {
		t.Fatal("overflow transition 99 -> 99+ did not settle with 99+")
	}

	// Staying capped at "99+" (100 -> 108) must not schedule frames.
	count.Set(108)
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("unchanged capped display text (99+ -> 99+) scheduled animation frames")
	}

	// Stepping back below cap ("99+" -> "99") rolls downward and settles.
	count.Set(99)
	h.Frame()
	if !h.FrameRequested() {
		t.Fatal("stepping below cap 99+ -> 99 did not animate")
	}
	h.Advance(600 * time.Millisecond)
	if h.FrameRequested() || !h.HasText("99") {
		t.Fatal("stepping below cap did not settle at 99")
	}
}

func TestBadgeCountMotionGuardsAndStaticText(t *testing.T) {
	for _, tc := range []struct {
		name                                  string
		scopeReduce, sysReduce, disable, hide bool
	}{
		{name: "scope-reduce", scopeReduce: true},
		{name: "system-reduce", sysReduce: true},
		{name: "disabled", disable: true},
		{name: "window-hidden", hide: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			count := ui.NewSignal(4)
			scopeReduce := ui.NewSignal(tc.scopeReduce)
			disabled := ui.NewSignal(tc.disable)
			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(24), s.Gap(20)).Disabled(disabled.Get).Children(func() {
					theme.WithReducedMotion(scopeReduce, func() {
						ui.Row().Style(s.Gap(20)).Children(func() {
							badge.BadgeBox(count.Get, badge.Options{}, func() {
								ui.Box().Style(s.Width(32), s.Height(32))
							})
							badge.Count(count.Get, badge.Options{})
						})
					})
				})
			}, testkit.WithSize(260, 100), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(tc.sysReduce))

			if tc.disable {
				// Let ancestor Disabled paint probe settle before count mutation.
				h.Frame()
			}
			if tc.hide {
				h.SetWindowHidden(true)
			}
			count.Set(12)
			h.Frame()
			if h.Animating() || h.FrameRequested() {
				t.Fatalf("%s: count update scheduled frames while motion suppressed", tc.name)
			}

			// Restoring motion without another count change must not replay a stale roll.
			scopeReduce.Set(false)
			disabled.Set(false)
			if tc.sysReduce {
				h.SetPreferences(ui.Preferences{})
			}
			if tc.hide {
				h.SetWindowHidden(false)
			}
			h.Frame()
			h.Frame()
			if h.Animating() || h.FrameRequested() {
				t.Fatalf("%s: restoring motion replayed a stale count roll", tc.name)
			}
		})
	}

	// Static text badges never run numeric rolling when their label changes.
	label := ui.NewSignal("NEW")
	h := testkit.New(t, func() {
		badge.Text(label, badge.Options{Tone: toneConst(badge.BadgeBrand)})
	}, testkit.WithSize(160, 60), testkit.WithMode(theme.AppearanceDark))
	label.Set("v2")
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("static Text badge scheduled numeric roll frames")
	}
}

func TestBadgeSettlesOnLateParentDisabled(t *testing.T) {
	count := ui.NewSignal(9)
	lateDisabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		row := ui.Row().Style(s.Padding(24), s.Gap(20))
		row.Children(func() {
			badge.BadgeBox(count.Get, badge.Options{Tone: toneConst(badge.BadgeBrand)}, func() {
				ui.Box().Style(s.Width(32), s.Height(32))
			})
			badge.Count(count.Get, badge.Options{Tone: toneConst(badge.BadgeNeutral)})
		})
		row.Disabled(lateDisabled.Get)
	}, testkit.WithSize(260, 100), testkit.WithMode(theme.AppearanceDark))

	count.Set(10)
	h.Frame()
	if !h.FrameRequested() {
		t.Fatal("badge count transition did not start")
	}
	lateDisabled.Set(true)
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("late parent Disabled after Children did not settle badge animations")
	}
}

func TestDotExitUnderLateDisabledAncestor(t *testing.T) {
	hidden := ui.NewSignal(false)
	h := testkit.New(t, func() {
		row := ui.Row().Style(s.Padding(12))
		row.Children(func() {
			badge.BadgeBox(-1, badge.Options{Dot: true, Invisible: hidden.Get}, func() { ui.Box().Style(s.Width(32), s.Height(32)) })
		})
		row.Disabled(hidden.Get)
	}, testkit.WithSize(80, 80))

	hidden.Set(true)
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("disabled dot exit continued animating")
	}
}

func TestBadgeIconSubtleAutoAnchorAndUnknownPreset(t *testing.T) {
	t.Run("Icon pure and with count or text", func(t *testing.T) {
		if !badge.BadgeVisible(badge.Item{Icon: icons.Check()}) {
			t.Fatal("BadgeVisible must be true for non-nil Icon")
		}
		if badge.BadgeVisible(badge.Item{Icon: icons.Check(), Invisible: true}) {
			t.Fatal("BadgeVisible must be false when Invisible is true")
		}
		showIcon := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12), s.Align(s.Center)).Children(func() {
				badge.Badge(badge.Options{
					Icon:  iconConst(icons.Check()),
					Tone:  toneConst(badge.BadgeSuccess),
					Label: prop.Str("Verified"),
				})
				badge.Count(7, badge.Options{
					Icon:  iconConst(icons.Bell()),
					Tone:  toneConst(badge.BadgeDanger),
					Label: prop.Str("7 alerts"),
				})
				badge.Text("PRO", badge.Options{
					Icon: iconConst(icons.Star()),
					Tone: toneConst(badge.BadgeBrand),
				})
				badge.BadgeBox(-1, badge.Options{
					Icon:      iconConst(icons.Check()),
					Invisible: func() bool { return !showIcon.Get() },
					Tone:      toneConst(badge.BadgeSuccess),
					Label:     prop.Str("Corner verified"),
				}, func() {
					ui.Box().Style(s.Width(32), s.Height(32))
				})
			})
		}, testkit.WithSize(360, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		pure := h.MustAccessNamed("Verified")
		if math.Abs(float64(pure.Bounds.W-pure.Bounds.H)) > 0.5 || math.Abs(float64(pure.Bounds.H-18)) > 0.5 {
			t.Fatalf("pure-icon badge bounds = %+v, want 18x18 circle", pure.Bounds)
		}
		if pure.Description != "Verified" {
			t.Fatalf("pure-icon badge tooltip description = %q, want Verified", pure.Description)
		}
		withCount := h.MustAccessNamed("7 alerts")
		if !h.HasText("7") || withCount.Bounds.W <= pure.Bounds.W {
			t.Fatalf("icon+count badge missing or did not widen: bounds=%+v", withCount.Bounds)
		}
		if !h.HasText("PRO") {
			t.Fatal("icon+text badge missing text")
		}
		h.MustAccessNamed("Corner verified")
		showIcon.Set(false)
		h.Frame()
		if _, ok := h.AccessNamed("Corner verified"); ok {
			t.Fatal("BadgeBox with Icon did not hide when Invisible toggled")
		}
	})

	t.Run("Subtle uses tone Surface Text Border across Light Dark OLED", func(t *testing.T) {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			t.Run(string(mode), func(t *testing.T) {
				h := testkit.New(t, func() {
					tokens := theme.TokensOf()
					ui.Row().Style(
						s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12),
						s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
					).Children(func() {
						badge.Text("BETA", badge.Options{
							Tone:   toneConst(badge.BadgeBrand),
							Subtle: true,
							Label:  prop.Str("Subtle badge"),
						})
					})
				}, testkit.WithSize(200, 64), testkit.WithMode(mode))

				tok := h.Tokens().Peek()
				b := h.MustFind("Subtle badge")
				img := h.Image()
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
		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(32)).Children(func() {
				badge.BadgeBox(3, badge.Options{Label: prop.Str("CountAuto")}, func() {
					ui.Box().Style(s.Width(36), s.Height(36)).Label("HostA")
				})
				badge.BadgeBox(-1, badge.Options{Presence: presenceConst(badge.PresenceOnline), Label: prop.Str("PresenceAuto")}, func() {
					ui.Box().Style(s.Width(36), s.Height(36)).Label("HostB")
				})
				badge.BadgeBox(-1, badge.Options{Presence: presenceConst(badge.PresenceOnline), Anchor: badge.BadgeTopEnd, Label: prop.Str("PresenceTop")}, func() {
					ui.Box().Style(s.Width(36), s.Height(36)).Label("HostC")
				})
			})
		}, testkit.WithSize(320, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		hostA := h.MustFind("HostA")
		countAuto := h.MustFind("CountAuto")
		if countAuto.Y+countAuto.H/2 > hostA.Y+hostA.H/2 {
			t.Fatalf("CountAuto placed at bottom instead of top-end: host=%+v badge=%+v", hostA, countAuto)
		}
		hostB := h.MustFind("HostB")
		presAuto := h.MustFind("PresenceAuto")
		if presAuto.Y+presAuto.H/2 < hostB.Y+hostB.H/2 {
			t.Fatalf("PresenceAuto placed at top instead of bottom-end: host=%+v badge=%+v", hostB, presAuto)
		}
		hostC := h.MustFind("HostC")
		presTop := h.MustFind("PresenceTop")
		if presTop.Y+presTop.H/2 > hostC.Y+hostC.H/2 {
			t.Fatalf("explicit BadgeTopEnd on presence did not stay at top-end: host=%+v badge=%+v", hostC, presTop)
		}
	})

	t.Run("Accent badge with custom unknown preset and mode renders safely", func(t *testing.T) {
		for i := range 20 {
			o := theme.AppearanceOptions{
				Mode:        theme.AppearanceMode(fmt.Sprintf("custom-mode-%d", i)),
				LightPreset: theme.PresetID(fmt.Sprintf("custom-preset-%d", i)),
				DarkPreset:  theme.PresetID(fmt.Sprintf("custom-preset-%d", i)),
			}
			h := testkit.New(t, func() {
				badge.Count(i+1, badge.Options{Tone: toneConst(badge.BadgeAccent)})
			}, testkit.WithSize(80, 40), testkit.WithAppearanceOptions(o), testkit.WithReduceMotion(true))
			if !h.HasText(strconv.Itoa(i + 1)) {
				t.Fatalf("custom preset %d badge missing count", i)
			}
		}
	})
}

func TestBadgeAccentFollowsRawLiveThemeAccentSeed(t *testing.T) {
	rawSeed := s.Hex("#f5d742")
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			customNative := *app.Theme
			customNative.Accent = rawSeed
			app.Theme = &customNative
			tok := app.Tokens()
			if tok.AccentSeed() != rawSeed {
				t.Fatalf("mode=%s AccentSeed = %v, want %v", mode, tok.AccentSeed(), rawSeed)
			}
			if mode == theme.AppearanceLight && tok.Action.Primary == rawSeed {
				t.Fatalf("expected Light Action.Primary to be contrast-fitted away from %v", rawSeed)
			}
			wantTone := tok.ToneFromSeed(rawSeed)
			wantFill := color.RGBA{R: wantTone.Fill.R, G: wantTone.Fill.G, B: wantTone.Fill.B, A: 255}

			h := testkit.New(t, func() {
				theme.AdoptAppearance(app)
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Align(s.Center), s.Justify(s.Center), s.Background(tok.Surface.Canvas)).Children(func() {
					badge.Text("88", badge.Options{
						Label: prop.Str("LiveAccentBadge"),
						Tone:  toneConst(badge.BadgeAccent),
					})
				})
			}, testkit.WithSize(160, 72), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			bounds := h.MustFind("LiveAccentBadge")
			got := h.Image().RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y)+2)
			if got != wantFill {
				t.Fatalf("mode=%s BadgeAccent fill = %v, want ToneFromSeed(rawSeed) %v (Action.Primary=%v)", mode, got, wantFill, tok.Action.Primary)
			}
		})
	}
}

func TestBadgeDynamicCountSkipsFramesWhenOffscreenOrHidden(t *testing.T) {
	t.Run("initially offscreen and scrolled out", func(t *testing.T) {
		count := ui.NewSignal(1)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(200), s.Height(100), s.Overflow(s.Scroll), s.Gap(0)).Children(func() {
				ui.Box().Style(s.Width(200), s.Height(400), s.NoShrink(true))
				badge.Count(count.Get, badge.Options{})
			})
		}, testkit.WithSize(220, 120))

		// Update while initially offscreen: must not schedule animation frames.
		count.Set(5)
		h.Frame()
		if h.FrameRequested() {
			t.Fatal("initially offscreen badge started animation frames on Count update")
		}

		// Scroll badge into view (positive dy scrolls down) and confirm final number displays immediately.
		h.Scroll(ui.Point{X: 100, Y: 50}, 0, 500)
		h.Frame()
		if !h.HasText("5") {
			t.Fatal("badge missing updated count 5 upon entering viewport")
		}

		// Scroll back out of view, then update Count again: zero frames.
		h.Scroll(ui.Point{X: 100, Y: 50}, 0, -500)
		h.Frame()
		count.Set(12)
		h.Frame()
		if h.FrameRequested() {
			t.Fatal("scrolled-out badge started animation frames on Count update")
		}
		h.Scroll(ui.Point{X: 100, Y: 50}, 0, 500)
		h.Frame()
		if !h.HasText("12") {
			t.Fatal("badge missing final count 12 upon re-entering viewport")
		}
	})

	t.Run("inside hidden ancestor", func(t *testing.T) {
		count := ui.NewSignal(3)
		hidden := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Hidden(hidden.Get).Style(s.Padding(16)).Children(func() {
				badge.Count(count.Get, badge.Options{})
			})
		}, testkit.WithSize(160, 80))

		if !h.HasText("3") {
			t.Fatal("initial visible badge missing count 3")
		}
		hidden.Set(true)
		h.Frame()
		count.Set(27)
		h.Frame()
		if h.FrameRequested() {
			t.Fatal("badge inside hidden ancestor started animation frames on Count update")
		}
		hidden.Set(false)
		h.Frame()
		if !h.HasText("27") || h.FrameRequested() {
			t.Fatalf("unhidden badge should show final count 27 immediately: has27=%v pending=%v", h.HasText("27"), h.FrameRequested())
		}
	})
}

func TestBadgeConstantClosureProducesZeroStaticEffects(t *testing.T) {
	for _, reduce := range []bool{true, false} {
		t.Run(fmt.Sprintf("reduce=%t", reduce), func(t *testing.T) {
			h := testkit.New(t, func() {
				theme.WithReducedMotion(ui.NewSignal(reduce), func() {
					ui.Row().Style(s.Padding(16), s.Gap(12)).Children(func() {
						badge.Count(func() int { return 1 }, badge.Options{})
						badge.Count(func() int { return 2 }, badge.Options{}).Disabled(true)
					})
				})
			}, testkit.WithSize(200, 80))

			if !h.HasText("1") || !h.HasText("2") {
				t.Fatal("constant-closure count badges missing rendered text")
			}
			// testkit.New also enforces StaticEffects == 0 at cleanup; check directly too.
			if got := h.StaticEffects(); len(got) != 0 {
				t.Fatalf("unexpected StaticEffects for reduce=%t: %q", reduce, got)
			}
		})
	}
}

func TestBadgeSourceTypesAndDisabledContract(t *testing.T) {
	countSig := ui.NewSignal(4)
	nameSig := ui.NewSignal("Node A")
	nameMemo := ui.NewMemo(func() string { return nameSig.Get() + "!" })

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(12), s.Gap(8)).Children(func() {
			badge.Count(1, badge.Options{})
			badge.Count(func() int { return 2 }, badge.Options{})
			badge.Count(countSig.Get, badge.Options{})
			badge.Text("NEW", badge.Options{Text: prop.Str("ignored")})
			badge.Text(nameSig, badge.Options{})
			badge.Text(nameMemo, badge.Options{})
			badge.PresenceAvatar("Static", badge.PresenceAvatarOptions{Presence: presenceConst(badge.PresenceOnline)})
			badge.PresenceAvatar(nameSig, badge.PresenceAvatarOptions{Presence: presenceConst(badge.PresenceOnline)})
		})
	}, testkit.WithSize(480, 100))

	for _, want := range []string{"1", "2", "4", "NEW", "Node A", "Node A!"} {
		if !h.HasText(want) {
			t.Fatalf("missing expected badge text %q", want)
		}
	}

	t.Run("BadgeBox with interactive target", func(t *testing.T) {
		unread := ui.NewSignal(3)
		clicks := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return badge.BadgeBox(unread.Get, badge.Options{Tone: toneConst(badge.BadgeAccent), Decorative: true}, func() {
					ui.Button("Inbox").OnClick(func() { clicks++ })
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				unread.Set(unread.Peek() + 1)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				h.MustClickAccess("Inbox")
			},
			Fires: func() int { return clicks },
		})
	})

	t.Run("StatusBadge", func(t *testing.T) {
		tone := ui.NewSignal(badge.BadgeSuccess)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return badge.StatusBadge("Worker", badge.Options{Tone: tone.Get, Label: prop.Str("Worker status")})
			},
			ChurnInternal: func(h *testkit.Harness) {
				tone.Set(badge.BadgeWarning)
				h.Frame()
			},
		})
	})

	t.Run("PresenceAvatar", func(t *testing.T) {
		bg := ui.NewSignal(s.Hex("#3366cc"))
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return badge.PresenceAvatar("Node", badge.PresenceAvatarOptions{
					Presence:   presenceConst(badge.PresenceOnline),
					Background: bg.Get,
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				bg.Set(s.Hex("#228855"))
				h.Frame()
			},
		})
	})
}

func TestBadgeSuppressesAnimationsWhileWindowInactive(t *testing.T) {
	boxCount := ui.NewSignal(0)
	pillCount := ui.NewSignal(5)

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(24), s.Gap(24), s.Align(s.Center)).Children(func() {
			badge.BadgeBox(boxCount.Get, badge.Options{Tone: toneConst(badge.BadgeAccent)}, func() {
				ui.Box().Style(s.Size(36))
			})
			badge.Count(pillCount.Get, badge.Options{Tone: toneConst(badge.BadgeAccent)})
		})
	}, testkit.WithSize(280, 120))
	h.SettleFrames(2)

	// Deactivate window: enter, count width transition, and exit must all settle
	// immediately with zero animation frames.
	h.SetWindowActive(false)
	h.Frame()

	boxCount.Set(4)
	pillCount.Set(999)
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("badge started animation frames while window was inactive (0->4 / 5->999)")
	}
	if !h.HasText("4") || !h.HasText("99+") {
		t.Fatalf("inactive badge transitions did not settle to final text: texts=%v", h.Texts())
	}

	boxCount.Set(0)
	pillCount.Set(1)
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("badge exit/shrink animated while window was inactive")
	}
	if h.HasText("4") || !h.HasText("1") {
		t.Fatalf("inactive badge exit did not settle immediately: texts=%v", h.Texts())
	}

	// Re-activate window, start a live badge enter animation, then deactivate mid-flight.
	h.SetWindowActive(true)
	h.Frame()
	boxCount.Set(7)
	h.Frame()
	if !h.Animating() && !h.FrameRequested() {
		t.Fatal("expected active window badge enter to animate")
	}

	h.SetWindowActive(false)
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("deactivating window mid-animation did not settle badge immediately")
	}
	if !h.HasText("7") {
		t.Fatalf("settled badge missing text 7 after mid-flight deactivation: texts=%v", h.Texts())
	}
	h.AssertClean()
}
