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
	if v.Tone != badge.Danger {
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
	if got := badge.FormatBadgeCount(1200, badge.NoMax); got != "1200" {
		t.Fatalf("FormatBadgeCount(1200, BadgeNoMax) = %q, want 1200", got)
	}
	if badge.Visible(badge.Item{Count: 0}) {
		t.Fatal("zero count without ShowZero should be hidden")
	}
	if !badge.Visible(badge.Item{Count: 0, ShowZero: true}) {
		t.Fatal("zero count with ShowZero should be visible")
	}
	if badge.Visible(badge.Item{Count: 9, Invisible: true}) {
		t.Fatal("Invisible should hide positive count")
	}

	count := ui.NewSignal(0)
	showZero := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Gap(20), s.Padding(20)).Children(func() {
			ui.DynamicOn(showZero.Get, func(sz bool) {
				badge.Box(count.Get, badge.Options{ShowZero: sz}, func() {
					ui.Icon(icons.Mail()).Style(s.Width(20), s.Height(20)).Label("Zero mail")
				})
			})
			badge.Box(120, badge.Options{}, func() {
				ui.Icon(icons.Mail()).Style(s.Width(20), s.Height(20)).Label("Overflow mail")
			})
			badge.Text("NEW", badge.Options{Tone: toneConst(badge.Accent)})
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
			badge.Box(4, badge.Options{Tone: toneConst(badge.Accent), Invisible: invisible.Get}, func() {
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
			badge.Box(-1, badge.Options{Dot: true, Tone: toneConst(badge.Brand)}, func() {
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
				return badge.Item{Count: unread.Get(), Tone: badge.Accent, Decorative: true}
			})
			badge.Box(unread.Get, badge.Options{Tone: toneConst(badge.Accent), Decorative: true}, func() {
				ui.Button("Mail").Description(func() string {
					return badge.AccessibleSummary(mailItem.Get())
				}).OnClick(func() { clicks++ })
			})
			badge.Count(12, badge.Options{Tone: toneConst(badge.Neutral)})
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
		for _, size := range []badge.Size{badge.Medium, badge.Small} {
			for _, capVal := range []int{99, 999} {
				var measured float32
				text := badge.FormatBadgeCount(capVal+1, capVal)
				h := testkit.New(t, func() {
					c := ui.Current()
					tok := theme.TokensOf().Peek()
					fontSize := tok.Typography.Micro
					if size == badge.Small {
						fontSize = max(9, tok.Typography.Micro-1)
					}
					attr := s.Of(s.Font(tok.Typography.UIFont), s.FontSize(fontSize), s.FontWeight(s.Semibold), s.FontFeatures("tnum"))
					measured = c.ShapeText(text, attr, 0).Width
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40)).Children(func() {
						badge.Box(capVal+1, badge.Options{Max: capVal, Size: size}, func() {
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
			if got := badge.Visible(test.item); got != test.visible {
				t.Errorf("BadgeVisible = %v, want %v", got, test.visible)
			}
			if got := badge.DisplayText(test.item); got != test.text {
				t.Errorf("BadgeDisplayText = %q, want %q", got, test.text)
			}
			var summary string
			rev := ui.NewSignal(0)
			h := testkit.New(t, func() {
				badge.Count(test.item.Count, itemToOptions(test.item))
				ui.Effect(func() {
					_ = rev.Get()
					summary = badge.AccessibleSummary(test.item)
				})
			}, testkit.WithSize(300, 80))
			h.SetLocale("en")
			rev.Set(1)
			h.Frame()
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
			badge.Box(count.Get, badge.Options{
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
			badge.Box(count.Get, badge.Options{Label: prop.Str("Unread mail"), Offset: [2]float32{12, 8}}, func() {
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
						badge.Box(count.Get, badge.Options{}, func() { ui.Box().Style(s.Width(32), s.Height(32)) })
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
		if !badge.Visible(items[i%len(items)]) {
			b.Fatal("overflow count is hidden")
		}
	}
}

// BenchmarkBadgeBoxWarmFrame measures steady-state warm frames for a row of
// overflow badge boxes.
func BenchmarkBadgeBoxWarmFrame(b *testing.B) {
	h := testkit.New(b, func() {
		ui.Row().Style(s.Gap(20), s.Padding(16)).Children(func() {
			for range 6 {
				badge.Box(1240, badge.Options{Max: 999}, func() {
					ui.Box().Style(s.Width(32), s.Height(32))
				})
			}
		})
	}, testkit.WithSize(360, 90))
	h.Advance(time.Second)
	h.Frame()
	b.ReportAllocs()
	for b.Loop() {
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
					{"Danger", badge.Options{Tone: toneConst(badge.Danger)}, tok.Status.Danger},
					{"Brand", badge.Options{Tone: toneConst(badge.Brand)}, tok.Accent.Brand},
					{"Accent", badge.Options{Tone: toneConst(badge.Accent)}, tok.ToneFromSeed(customNative.Accent)},
					{"Success", badge.Options{Tone: toneConst(badge.Success)}, tok.Status.Success},
					{"Warning", badge.Options{Tone: toneConst(badge.Warning)}, tok.Status.Warning},
					{"Neutral", badge.Options{Tone: toneConst(badge.Neutral)}, tok.Status.Neutral},
					{"Custom", badge.Options{Tone: toneConst(badge.Warning), Presence: presenceConst(badge.PresenceError), Color: colorConst(seed)}, tok.ToneFromSeed(seed)},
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
			badge.Box(-1, badge.Options{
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
					badge.Box(count.Get, badge.Options{}, func() { ui.Box().Style(s.Width(32), s.Height(32)) })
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
				badge.Box(42, badge.Options{Offset: [2]float32{v, v}}, func() {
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
			badge.Box(count.Get, badge.Options{Max: 99, Tone: toneConst(badge.Brand)}, func() {
				ui.Box().Style(s.Width(32), s.Height(32))
			})
			badge.Count(count.Get, badge.Options{Max: 99, Tone: toneConst(badge.Neutral)})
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
							badge.Box(count.Get, badge.Options{}, func() {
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
		badge.Text(label, badge.Options{Tone: toneConst(badge.Brand)})
	}, testkit.WithSize(160, 60), testkit.WithMode(theme.AppearanceDark))
	label.Set("v2")
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("static Text badge scheduled numeric roll frames")
	}
}

func TestTintedAvatarFallsBackToMonogram(t *testing.T) {
	name := ui.NewSignal("North")
	monogram := ui.NewSignal("NW")
	showIcon := ui.NewSignal(false)
	warm := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		tokens := theme.TokensOf()
		ui.Row().Children(func() {
			badge.PresenceAvatar(name, badge.PresenceAvatarOptions{
				Shape: badge.AvatarTile, Monogram: monogram.Get,
				Icon: func() *ui.SVG {
					if showIcon.Get() {
						return icons.Server()
					}
					return nil
				},
				TileTint: func() s.Color {
					if warm.Get() {
						return tokens.Get().Accent.Amber.Mark
					}
					return tokens.Get().Accent.Blue.Mark
				},
			}).Disabled(disabled.Get)
		})
	}, testkit.WithSize(140, 70))
	h.MustAccessByRole(ui.RoleImage, "North")
	if !h.HasExactText("NW") {
		t.Fatal("missing monogram")
	}
	pixel := func() color.RGBA {
		h.SettleFrames(2)
		return h.Image().RGBAAt(7, 8)
	}
	cool := pixel()
	warm.Set(true)
	if pixel() == cool {
		t.Fatal("tile tint did not update")
	}
	showIcon.Set(true)
	h.Frame()
	if h.HasExactText("NW") {
		t.Fatal("icon must take precedence")
	}
	disabled.Set(true)
	off := pixel()
	warm.Set(false)
	if pixel() != off {
		t.Fatal("disabled tile kept its tint")
	}
	showIcon.Set(false)
	monogram.Set("")
	name.Set("• delta")
	disabled.Set(false)
	h.SettleFrames(3)
	h.MustAccessByRole(ui.RoleImage, "• delta")
	if !h.HasExactText("D") {
		t.Fatal("expected the first letter after the punctuation")
	}
	h.AssertZeroIdleRepaints(100)
}
