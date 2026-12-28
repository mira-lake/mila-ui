package gallery

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/quotapool"
)

func clickSwitchByLabel(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleSwitch, label)
	if !ok {
		t.Fatalf("switch %q not found", label)
	}
	if info.Offscreen {
		t.Fatalf("switch %q is offscreen: %+v", label, info.Bounds)
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
}

func TestQuotaPoolCatalogRegistrationAndRoutes(t *testing.T) {
	want := []struct {
		code string
		slug string
		idx  int
	}{
		{"QuotaPool-01", quotaPoolBadgeID, 778},
		{"QuotaPool-02", quotaPoolSubmergedID, 779},
		{"QuotaPool-03", quotaPoolRailID, 780},
		{"QuotaPool-04", quotaPoolWorkbenchID, 781},
	}
	for _, tc := range want {
		entry, ok := LookupCatalogCode(tc.code)
		if !ok {
			t.Fatalf("%s not registered in catalog", tc.code)
		}
		if entry.ID != tc.slug || entry.Index != tc.idx {
			t.Fatalf("%s identity mismatch: got id=%q index=%d, want id=%q index=%d", tc.code, entry.ID, entry.Index, tc.slug, tc.idx)
		}
		if entry.NavigationGroup != "AI 观测与装配" || entry.NavigationModule != "额度池" {
			t.Fatalf("%s unexpected navigation: %s / %s", tc.code, entry.NavigationGroup, entry.NavigationModule)
		}
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true

	for _, tc := range want {
		entry, _ := LookupCatalogCode(tc.code)
		detail := entry.sections(s)
		if detail.BuildCode != nil || detail.resolveCode() != compiledExample(tc.code) {
			t.Fatalf("%s expected static compiled example, dynamic=%v", tc.code, detail.BuildCode != nil)
		}
	}

	tt := newGalleryTester(t, s.View, 1280, 820)
	tt.SetLocale("en")

	// Visit all four forms and the module overview page cleanly.
	for _, route := range []string{
		"#components/QuotaPool-01",
		"#components/QuotaPool-02",
		"#components/QuotaPool-03",
		"#components/QuotaPool-04",
		"#components/module/quota-pool",
	} {
		s.RestoreBrowserLocation(route)
		tt.Frame()
		if got := s.BrowserLocation(); got != route {
			t.Fatalf("route %q restored as %q", route, got)
		}
	}
}

func TestQuotaPoolModulePreviewEmitsNoOverlayDialog(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true

	tt := newGalleryTester(t, s.View, 1280, 860)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/module/quota-pool")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Antigravity"); ok {
		t.Fatal("QuotaPool-03 compact thumbnail must not spawn a window-level overlay dialog before user interaction")
	}
	if s.QuotaPools.RailPreview.Rail.OpenID() != "" {
		t.Fatalf("QuotaPool-03 preview rail state should stay closed, got %q", s.QuotaPools.RailPreview.Rail.OpenID())
	}
}

func TestQuotaPoolRailPopoverControls(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true

	tt := newGalleryTester(t, s.View, 1280, 820)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/QuotaPool-03")
	tt.Frame()

	if s.QuotaPools.RailForm.Rail.OpenID() != "" {
		t.Fatal("the rail form should start closed")
	}
	if err := tt.Click("Open detail popover"); err != nil {
		t.Fatalf("open detail popover: %v", err)
	}
	if s.QuotaPools.RailForm.Rail.OpenID() != "agy" {
		t.Fatalf("expected Antigravity card, got %q", s.QuotaPools.RailForm.Rail.OpenID())
	}
	if err := tt.Click("Close detail popover"); err != nil {
		t.Fatalf("close detail popover: %v", err)
	}
	if s.QuotaPools.RailForm.Rail.OpenID() != "" {
		t.Fatalf("expected closed rail popover, got %q", s.QuotaPools.RailForm.Rail.OpenID())
	}
}

func TestQuotaPoolBrowseFromEachGalleryRail(t *testing.T) {
	for _, form := range []string{"QuotaPool-03", "QuotaPool-04"} {
		t.Run(form, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + form)
			rail, refresh := &s.QuotaPools.RailForm.Rail, &s.QuotaPools.RailForm.Refresh
			openOnHover := &s.QuotaPools.RailForm.OpenOnHover
			if form == "QuotaPool-04" {
				rail, refresh = &s.QuotaPools.WorkbenchForm.Rail, &s.QuotaPools.WorkbenchForm.Refresh
				openOnHover = &s.QuotaPools.WorkbenchForm.OpenOnHover
			}

			tt := newGalleryTester(t, s.View, 1280, 860)
			tt.SetLocale("en")
			tt.Advance(140 * time.Millisecond)
			bounds := func(role ui.AccessRole, label string) ui.Rect {
				t.Helper()
				n, ok := tt.AccessByRole(role, label)
				if !ok || n.Offscreen {
					t.Fatalf("%q is missing or offscreen: %+v", label, n)
				}
				return n.Bounds
			}
			hover := func(label string) {
				t.Helper()
				r := bounds(ui.RoleButton, label)
				tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			}
			click := func(label string) {
				t.Helper()
				r := bounds(ui.RoleButton, label)
				tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			}
			for _, label := range []string{"Antigravity", "Codex", "Kimi"} {
				hover(label)
				tt.Advance(180 * time.Millisecond)
			}
			if rail.OpenID() != "" || refresh.PoolID != "" {
				t.Fatalf("closed rail showed a preview or requested a refresh: open=%q, refresh=%q", rail.OpenID(), refresh.PoolID)
			}
			click("Antigravity")
			if rail.OpenID() != "agy" || refresh.PoolID != "agy" {
				t.Fatalf("Antigravity did not open and refresh on click: open=%q, refresh=%q", rail.OpenID(), refresh.PoolID)
			}
			refreshDeadline := refresh.Until.Peek()
			for _, pool := range []struct{ id, label string }{
				{"codex", "Codex"}, {"opencode", "OpenCode"}, {"kimi", "Kimi"}, {"codex", "Codex"},
			} {
				hover(pool.label)
				if rail.OpenID() != pool.id {
					t.Fatalf("hover over %q should switch immediately: open=%q", pool.label, rail.OpenID())
				}
				bounds(ui.RoleDialog, pool.label)
				tt.Advance(35 * time.Millisecond)
				if refresh.Until.Peek() != refreshDeadline || refresh.PoolID != "agy" {
					t.Fatalf("brief hover over %q requested a refresh: refresh=%q", pool.label, refresh.PoolID)
				}
			}
			tt.Advance(180 * time.Millisecond)
			if rail.OpenID() != "codex" || refresh.PoolID != "codex" {
				t.Fatalf("Codex hover failed to switch and refresh: open=%q, refresh=%q", rail.OpenID(), refresh.PoolID)
			}
			icon := bounds(ui.RoleButton, "Codex")
			card := bounds(ui.RoleDialog, "Codex")
			iconY := icon.Y + icon.H/2
			if gap := card.X - (icon.X + icon.W); gap <= 0 {
				t.Fatalf("detail should open beside its icon: icon=%+v, card=%+v", icon, card)
			}
			tt.MoveTo(ui.Point{X: (card.X + icon.X + icon.W) / 2, Y: iconY})
			tt.Advance(60 * time.Millisecond)
			tt.MoveTo(ui.Point{X: card.X + 20, Y: iconY})
			tt.Advance(300 * time.Millisecond)
			card = bounds(ui.RoleDialog, "Codex")
			tt.Wheel(ui.Point{X: card.X + card.W/2, Y: card.Y + card.H - 20}, 0, 100, false, 0)
			beforeManualRefresh := refresh.Until.Peek()
			click("Refresh quota")
			if refresh.PoolID != "codex" || refresh.Until.Peek() != beforeManualRefresh {
				t.Fatalf("click during refresh changed the active request: %+v", refresh)
			}
			tt.Advance(quotaPoolRefreshDuration)
			if refresh.PoolID != "" || !refresh.Until.Peek().IsZero() {
				t.Fatalf("Codex refresh did not finish: %+v", refresh)
			}
			click("Refresh quota")
			if refresh.PoolID != "codex" || !refresh.Until.Peek().After(beforeManualRefresh) {
				t.Fatalf("refresh action unavailable in the Codex card: %+v", refresh)
			}
			if !tt.HasText("Hover to switch pools. Click the current pool again, click outside, or press Esc to close.") {
				t.Fatal("the open detail should retain its interaction hint during refresh")
			}
			tt.MoveTo(ui.Point{X: 1250, Y: 100})
			tt.Advance(110 * time.Millisecond)
			if rail.OpenID() != "codex" {
				t.Fatal("card closed before the leave delay")
			}
			tt.Advance(60 * time.Millisecond)
			if rail.OpenID() != "" {
				t.Fatalf("card stayed open after leaving: open=%q", rail.OpenID())
			}

			(*openOnHover).Set(true)
			tt.Frame()
			hover("Antigravity")
			tt.Advance(200 * time.Millisecond)
			if rail.OpenID() != "agy" || rail.Pinned() || !tt.HasText("Hover to switch pools. Click the current pool to select it. Click outside or press Esc to close.") {
				t.Fatal("an unselected hover preview should offer to select the pool")
			}
			click("Antigravity")
			if rail.OpenID() != "agy" || !rail.Pinned() || !tt.HasText("Hover to switch pools. Click the current pool again, click outside, or press Esc to close.") {
				t.Fatal("clicking the preview's pool should select it and offer to close it")
			}
			click("Antigravity")
			if rail.OpenID() != "" {
				t.Fatal("clicking the selected pool again should close the card")
			}
			(*openOnHover).Set(false)

			tt.Resize(520, 730)
			tt.Advance(140 * time.Millisecond)
			icon = bounds(ui.RoleButton, "Antigravity")
			if icon.W <= 0 || icon.H <= 0 || icon.X < 0 || icon.X+icon.W > 520 || rail.OpenID() != "" {
				t.Fatalf("expected a visible, closed rail after resize: icon=%+v open=%q", icon, rail.OpenID())
			}
			click("Antigravity")
			card = bounds(ui.RoleDialog, "Antigravity")
			if rail.OpenID() != "agy" || !rail.Pinned() {
				t.Fatalf("click at %+v did not select the narrow rail pool: open=%q pinned=%v", icon.Center(), rail.OpenID(), rail.Pinned())
			}
			t.Logf("narrow rail click at %+v opened %+v", icon.Center(), card)
			if card.X < 11.5 || card.X+card.W > 508.5 || card.Y < 11.5 || card.Y+card.H > 718.5 {
				t.Fatalf("narrow Gallery card escaped viewport margins: %+v", card)
			}
			tt.Key(0, ui.KeyEscape)
			if rail.OpenID() != "" || !tt.Focused("Antigravity") {
				t.Fatal("Escape did not close the narrow-window card and return focus")
			}
			tt.MoveTo(ui.Point{X: 495, Y: 90})
			tt.Key(0, ui.KeyEnter)
			tt.Key(0, ui.KeyTab)
			tt.Advance(350 * time.Millisecond)
			if rail.OpenID() != "agy" || !tt.Focused("Showing used percentage; click to switch to remaining") {
				t.Fatal("keyboard-opened card should reach the header display mode tag on first Tab")
			}
			tt.Key(0, ui.KeyTab)
			tt.Advance(350 * time.Millisecond)
			if rail.OpenID() != "agy" || !tt.Focused("Refresh quota") {
				t.Fatal("keyboard-opened card should retain its focused refresh control")
			}
			tt.Key(0, ui.KeyEscape)
			if rail.OpenID() != "" || !tt.Focused("Antigravity") {
				t.Fatal("Escape from the refresh control did not return focus to Antigravity")
			}
		})
	}
}

func TestQuotaPoolWorkbenchDefaultExpandToSixteenYieldsSixteenPoolsAndOverflowsAt900(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true

	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/QuotaPool-04")
	tt.Frame()

	// From default settings (ShowQwen=false), toggling "Expand to 16 pools" must yield 16 pools.
	s.QuotaPools.WorkbenchForm.SettingsScroll.ScrollTo(0, 340)
	tt.Frame()
	clickSwitchByLabel(t, tt, "Expand to 16 pools")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}
	d := &s.QuotaPools.WorkbenchForm
	show := map[string]bool{
		"agy": d.ShowAGY.Peek(), "codex": d.ShowCodex.Peek(), "opencode": d.ShowOpenCode.Peek(),
		"kimi": d.ShowKimi.Peek(), "claude": d.ShowClaude.Peek(), "qwen": d.ShowQwen.Peek(),
	}
	pools := quotaPoolRailDataset("en", d.SplitAGYSecondary.Peek(), d.colorKey.Peek() == "custom", d.ExpandTwelve.Peek(), d.AGYPrimary.Peek(), d.CodexPrimary.Peek(), d.CodexSecondary.Peek(), show)
	if len(pools) != 16 {
		t.Fatalf("default workbench settings + ExpandTwelve must produce exactly 16 pools, got %d", len(pools))
	}
	for _, want := range []string{"Qwen", "Volcengine · VC", "DeepSeek · DS", "StepFun · SF"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, want); !ok {
			t.Fatalf("expanded 16-pool rail missing expected pool %q", want)
		}
	}
	// Open Original-size preview at 1440x900 and verify the 16-pool rail overflows and scrolls.
	d.SettingsScroll.ScrollTo(0, 0)
	tt.Frame()
	clickOriginalSize(t, tt, "Original-size preview")
	tt.Frame()
	if d.Rail.Scroll().MaxY() <= 0 {
		t.Fatalf("expected 16 pools to overflow in 1440x900 original-size preview, got MaxY=%v", d.Rail.Scroll().MaxY())
	}
}

func TestQuotaPoolWorkbenchSettingsAndOriginalSize(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true

	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/QuotaPool-04")
	tt.Frame()

	// Switch variant to Corner badge.
	if err := tt.Click("Corner badge"); err != nil {
		t.Fatalf("switch to Corner badge: %v", err)
	}
	if s.QuotaPools.WorkbenchForm.variant() != quotapool.VariantCornerBadge {
		t.Fatalf("expected VariantCornerBadge, got %v", s.QuotaPools.WorkbenchForm.variant())
	}

	// Scroll the settings pane to reach bucket-splitting and density controls.
	s.QuotaPools.WorkbenchForm.SettingsScroll.ScrollTo(0, 340)
	tt.Frame()

	clickSwitchByLabel(t, tt, "Split Antigravity Opus bucket")
	if !s.QuotaPools.WorkbenchForm.SplitAGYSecondary.Peek() {
		t.Fatal("expected SplitAGYSecondary=true")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Antigravity · Op"); !ok {
		t.Fatal("splitting Antigravity bucket should mount the standalone Op pool in A1 rail")
	}

	clickSwitchByLabel(t, tt, "Expand to 16 pools")
	if !s.QuotaPools.WorkbenchForm.ExpandTwelve.Peek() || s.QuotaPools.WorkbenchForm.Rail.Scroll().MaxY() <= 0 {
		t.Fatalf("expected 16 pools to overflow and scroll in A1 rail: expand=%v maxY=%v",
			s.QuotaPools.WorkbenchForm.ExpandTwelve.Peek(), s.QuotaPools.WorkbenchForm.Rail.Scroll().MaxY())
	}

	// Reset settings scroll and open Original-size preview, confirming Escape returns cleanly.
	s.QuotaPools.WorkbenchForm.SettingsScroll.ScrollTo(0, 0)
	tt.Frame()
	clickOriginalSize(t, tt, "Original-size preview")
	if !s.Browser.OriginalSizeOpen {
		t.Fatal("expected OriginalSizeOpen=true")
	}
	if !tt.HasText("Subscription Quota Pools") {
		t.Fatal("original-size workbench preview missing settings header")
	}
	tt.Key(0, ui.KeyEscape)
	if s.Browser.OriginalSizeOpen {
		t.Fatal("Escape should close original-size workbench preview")
	}
	if !tt.Focused("Original-size preview") {
		t.Fatal("closing original-size preview should restore focus to the entry button")
	}
}

func TestQuotaPoolRealSchemasBottomAlignAndAutoRefresh(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true

	tt := newGalleryTester(t, s.View, 1280, 860)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/QuotaPool-03")
	for range 6 {
		tt.Advance(16 * time.Millisecond)
	}

	// Verify Antigravity shows all 4 real bars in default DisplayUsed mode (100 - remaining).
	if err := tt.Click("Antigravity"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Gemini", "Claude / GPT", "15%", "6%", "82%", "40%"} {
		if !tt.HasText(want) {
			t.Fatalf("QuotaPool-03 Antigravity detail card missing %q", want)
		}
	}

	// Click Kimi: immediately triggers refresh animation and displays all 3 real Kimi bars in default DisplayUsed mode.
	kimi, ok := tt.AccessByRole(ui.RoleButton, "Kimi")
	if !ok {
		t.Fatal("missing Kimi button in QuotaPool-03")
	}
	tt.ClickAt(ui.Point{X: kimi.Bounds.X + kimi.Bounds.W/2, Y: kimi.Bounds.Y + kimi.Bounds.H/2})
	tt.Advance(16 * time.Millisecond)
	if s.QuotaPools.RailForm.Rail.OpenID() != "kimi" {
		t.Fatalf("expected Kimi open, got %q", s.QuotaPools.RailForm.Rail.OpenID())
	}
	if !tt.HasText("Refreshing…") {
		t.Fatal("clicking Kimi should immediately trigger refresh animation state")
	}
	for _, want := range []string{"5h window", "Monthly total", "Monthly Coding", "32%", "61%", "48%"} {
		if !tt.HasText(want) {
			t.Fatalf("QuotaPool-03 Kimi detail card missing 3-bar entry %q", want)
		}
	}

	// Advance past refresh duration and verify it settles cleanly with zero idle frames.
	tt.MoveTo(ui.Point{X: 950, Y: 420})
	for range 55 {
		tt.Advance(16 * time.Millisecond)
	}
	if tt.HasText("Refreshing…") {
		t.Fatal("refresh indicator should stop after refresh duration")
	}
	if galleryPending(tt) {
		t.Fatal("QuotaPool-03 should have zero idle frames after refresh settles")
	}

	// Verify QuotaPool-04 anchors pools at the bottom of the A1 rail space.
	s.RestoreBrowserLocation("#components/QuotaPool-04")
	tt.Frame()
	for range 8 {
		tt.Advance(16 * time.Millisecond)
	}
	rail, ok := tt.AccessByRole(ui.RoleGroup, "Subscription quota pools")
	if !ok {
		t.Fatal("missing QuotaPool-04 rail group")
	}
	claudeBtn, ok := tt.AccessByRole(ui.RoleButton, "Claude")
	if !ok {
		t.Fatal("missing Claude bottom pool button in QuotaPool-04")
	}
	gapToBottom := (rail.Bounds.Y + rail.Bounds.H) - (claudeBtn.Bounds.Y + claudeBtn.Bounds.H)
	if math.Abs(float64(gapToBottom-10)) > 4 {
		t.Fatalf("QuotaPool-04 pools must anchor at rail bottom (gap ~10 DIP): rail=%+v claude=%+v gap=%v",
			rail.Bounds, claudeBtn.Bounds, gapToBottom)
	}
}

func TestQuotaPoolSixteenPoolsCustomTintAppliesToAll(t *testing.T) {
	show := map[string]bool{
		"agy": true, "codex": true, "opencode": true, "kimi": true, "claude": true, "qwen": true,
	}
	pools := quotaPoolRailDataset("en", false, true, true, 85, 8, 39, show)
	if len(pools) != 16 {
		t.Fatalf("expected 16 pools, got %d", len(pools))
	}
	for _, p := range pools {
		if p.PrimaryUnknown {
			continue
		}
		if p.Color.A == 0 {
			t.Fatalf("pool %q missing custom primary tint", p.ID)
		}
		if p.HasSecondary && p.SecondaryColor.A == 0 {
			t.Fatalf("pool %q missing custom secondary tint", p.ID)
		}
		for _, g := range p.Groups {
			for _, w := range g.Windows {
				if !w.Unknown && w.Color.A == 0 {
					t.Fatalf("pool %q window %q missing custom tint", p.ID, w.ID)
				}
			}
		}
	}
}

func TestQuotaPoolDisplayModeTwoWaySync(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true

	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")

	// 1. QuotaPool-04: card header tag and Display settings segmented control stay two-way synced.
	s.RestoreBrowserLocation("#components/QuotaPool-04")
	tt.Frame()
	if s.QuotaPools.WorkbenchForm.displayMode() != quotapool.DisplayUsed {
		t.Fatalf("expected WorkbenchForm to default to DisplayUsed, got %v", s.QuotaPools.WorkbenchForm.displayMode())
	}
	if err := tt.Click("Codex"); err != nil {
		t.Fatalf("open Codex card: %v", err)
	}
	if !quotaPoolCardShows(tt, "92%", "61%") {
		t.Fatal("Codex detail card should show 92% and 61% in default DisplayUsed mode")
	}

	tagBtn, ok := tt.AccessByRole(ui.RoleButton, "Showing used percentage; click to switch to remaining")
	if !ok {
		t.Fatal("missing display mode toggle tag in QuotaPool-04 card header")
	}
	tt.ClickAt(ui.Point{X: tagBtn.Bounds.X + tagBtn.Bounds.W/2, Y: tagBtn.Bounds.Y + tagBtn.Bounds.H/2})
	if s.QuotaPools.WorkbenchForm.displayMode() != quotapool.DisplayRemaining {
		t.Fatalf("clicking card header tag should switch WorkbenchForm to DisplayRemaining, got %v", s.QuotaPools.WorkbenchForm.displayMode())
	}
	if !quotaPoolCardShows(tt, "8%", "39%") {
		t.Fatal("Codex detail card should show 8% and 39% after switching to DisplayRemaining")
	}

	// Dismiss card, toggle back via Display settings segmented control, reopen and verify sync.
	tt.Key(0, ui.KeyEscape)
	if err := tt.Click("Used"); err != nil {
		t.Fatalf("click Used in settings segmented control: %v", err)
	}
	if s.QuotaPools.WorkbenchForm.displayMode() != quotapool.DisplayUsed {
		t.Fatalf("clicking Used in settings should switch WorkbenchForm back to DisplayUsed, got %v", s.QuotaPools.WorkbenchForm.displayMode())
	}
	if err := tt.Click("Codex"); err != nil {
		t.Fatalf("reopen Codex card: %v", err)
	}
	if !quotaPoolCardShows(tt, "92%", "61%") {
		t.Fatal("reopened Codex card did not reflect DisplayUsed chosen in settings")
	}

	// 2. QuotaPool-03: clicking the card header tag toggles mode immediately.
	s.RestoreBrowserLocation("#components/QuotaPool-03")
	tt.Frame()
	if err := tt.Click("Antigravity"); err != nil {
		t.Fatalf("open Antigravity card in QuotaPool-03: %v", err)
	}
	if !tt.HasText("15%") || !tt.HasText("6%") {
		t.Fatal("QuotaPool-03 Antigravity card should start in DisplayUsed mode")
	}
	tagBtn, ok = tt.AccessByRole(ui.RoleButton, "Showing used percentage; click to switch to remaining")
	if !ok {
		t.Fatal("missing display mode toggle tag in QuotaPool-03 card header")
	}
	tt.ClickAt(ui.Point{X: tagBtn.Bounds.X + tagBtn.Bounds.W/2, Y: tagBtn.Bounds.Y + tagBtn.Bounds.H/2})
	if s.QuotaPools.RailForm.displayMode() != quotapool.DisplayRemaining {
		t.Fatalf("expected RailForm to switch to DisplayRemaining, got %v", s.QuotaPools.RailForm.displayMode())
	}
	if !tt.HasText("85%") || !tt.HasText("94%") {
		t.Fatal("QuotaPool-03 Antigravity card should display remaining percentages after toggle")
	}
}

func TestQuotaPoolIndicatorPreviewIsolatedFromModuleOwner(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true

	// Mutate module indicator owners before rendering catalog previews.
	s.QuotaPools.BadgeModule.seed(11, 0, "")
	s.QuotaPools.SubmergedModule.seed(22, 0, "")
	s.QuotaPools.BadgeForm.seed(33, 0, "")
	s.QuotaPools.SubmergedForm.seed(44, 0, "")

	tt := newGalleryTester(t, func() {
		s.browserPreview(catalogEntry(778))
		s.browserPreview(catalogEntry(779))
	}, 640, 400)
	tt.SetLocale("en")
	tt.Frame()

	if s.QuotaPools.BadgePreview.Primary == nil || s.QuotaPools.SubmergedPreview.Primary == nil {
		t.Fatal("catalog indicator previews did not seed dedicated preview owners")
	}
	if s.QuotaPools.BadgeModule.Primary.Peek() != 11 || s.QuotaPools.SubmergedModule.Primary.Peek() != 22 {
		t.Fatalf("catalog preview mutated module owners: badge=%v submerged=%v",
			s.QuotaPools.BadgeModule.Primary.Peek(), s.QuotaPools.SubmergedModule.Primary.Peek())
	}
	if s.QuotaPools.BadgeForm.Primary.Peek() != 33 || s.QuotaPools.SubmergedForm.Primary.Peek() != 44 {
		t.Fatalf("catalog preview mutated detail form owners: badge=%v submerged=%v",
			s.QuotaPools.BadgeForm.Primary.Peek(), s.QuotaPools.SubmergedForm.Primary.Peek())
	}
	if s.QuotaPools.BadgePreview.Primary.Peek() == s.QuotaPools.BadgeModule.Primary.Peek() ||
		s.QuotaPools.SubmergedPreview.Primary.Peek() == s.QuotaPools.SubmergedModule.Primary.Peek() {
		t.Fatal("catalog preview aliased module owner values")
	}
}

func TestQuotaPoolDatasetCacheZeroAllocsAndRefreshIsolation(t *testing.T) {
	var cache quotaPoolDatasetCache
	key := quotaPoolDatasetKey{
		locale:         "en",
		agyPrimary:     85,
		codexPrimary:   8,
		codexSecondary: 39,
		showAGY:        true,
		showCodex:      true,
		showOpenCode:   true,
		showKimi:       true,
		showClaude:     true,
		showQwen:       false,
	}

	first := cache.get(key)
	if len(first) != 5 {
		t.Fatalf("initial dataset len = %d, want 5", len(first))
	}
	origUpdated := first[0].Updated

	// Transient refresh mutations on the returned slice must not leak into the next frame.
	first[0].Refreshing = true
	first[0].Updated = "mutated-for-frame"

	second := cache.get(key)
	if second[0].Refreshing || second[0].Updated != origUpdated {
		t.Fatalf("transient refresh state leaked across frames: refreshing=%v updated=%q want=%q",
			second[0].Refreshing, second[0].Updated, origUpdated)
	}

	allocs := testing.AllocsPerRun(50, func() {
		_ = cache.get(key)
	})
	if allocs != 0 {
		t.Fatalf("warmed quotaPoolDatasetCache.get allocated %.1f times, want 0", allocs)
	}

	// Changing a key input must rebuild the cached dataset.
	key.splitAGY = true
	split := cache.get(key)
	if len(split) != 6 {
		t.Fatalf("split dataset len = %d, want 6", len(split))
	}
}

func TestQuotaPoolDatasetCacheOwnerAndLocaleIsolation(t *testing.T) {
	baseKey := quotaPoolDatasetKey{
		locale:         "en",
		agyPrimary:     85,
		codexPrimary:   8,
		codexSecondary: 39,
		showAGY:        true,
		showCodex:      true,
		showOpenCode:   true,
		showKimi:       true,
		showClaude:     true,
		showQwen:       false,
	}

	var ownerA, ownerB quotaPoolDatasetCache
	poolsA := ownerA.get(baseKey)
	poolsB := ownerB.get(baseKey)

	if &poolsA[0] == &poolsB[0] {
		t.Fatal("independent dataset caches shared top-level slice backing")
	}
	if &poolsA[0].Groups[0] == &poolsB[0].Groups[0] {
		t.Fatal("independent dataset caches shared nested Groups backing")
	}
	elapsedA := poolsA[0].Groups[0].Windows[0].Elapsed
	elapsedB := poolsB[0].Groups[0].Windows[0].Elapsed
	if elapsedA == nil || elapsedB == nil || elapsedA == elapsedB {
		t.Fatal("independent dataset caches shared mutable Elapsed pointer")
	}
	*elapsedA = 99
	if *elapsedB != 42.0 {
		t.Fatalf("mutating ownerA Elapsed affected ownerB: got %v, want 42", *elapsedB)
	}

	// Switching locale on ownerB must rebuild localized labels and distinct Elapsed storage
	// without affecting ownerA's cached English snapshot.
	zhKey := baseKey
	zhKey.locale = "zh-Hans"
	poolsZH := ownerB.get(zhKey)
	if poolsZH[0].Updated == poolsA[0].Updated {
		t.Fatalf("locale switch did not rebuild localized pool copy: %q", poolsZH[0].Updated)
	}
	if poolsZH[0].Groups[0].Windows[0].Elapsed == elapsedB {
		t.Fatal("locale rebuild reused prior Elapsed pointer")
	}
	if ownerA.get(baseKey)[0].Updated != quotaPoolCopy("en", "Updated1m") {
		t.Fatal("ownerB locale switch affected ownerA")
	}
}

func TestQuotaPoolIndicatorContinuousDrag(t *testing.T) {
	var d quotaPoolIndicatorDemo
	tt := newGalleryTester(t, func() {
		renderQuotaPoolIndicatorShowcase(&d, quotapool.VariantCornerBadge, false)
	}, 880, 600, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	label := quotaPoolCopy("en", "PrimaryLevel")
	slider, ok := tt.AccessByRole(ui.RoleSlider, label)
	if !ok || slider.Bounds.W <= 0 {
		t.Fatalf("missing primary slider: %+v", slider)
	}
	at := func(pct float32) ui.Point {
		b := slider.Bounds
		return ui.Point{X: b.X + b.W*pct/100, Y: b.Y + b.H/2}
	}
	tt.Press(at(20), 0)
	for _, pct := range []float32{35, 70, 45, 0} {
		tt.MoveTo(at(pct))
		if got := d.Primary.Peek(); got != float64(pct) || !tt.HasText(fmt.Sprintf("%s · %.0f%%", label, pct)) {
			t.Fatalf("primary drag at %v reported %v, texts %v", pct, got, tt.Texts())
		}
	}
	tt.Release(at(0))
	clickSwitchByLabel(t, tt, quotaPoolCopy("en", "FieldSecondaryRing"))
	other, ok := tt.AccessByRole(ui.RoleSlider, quotaPoolCopy("en", "SecondaryLevel"))
	if !ok || !other.Disabled || d.Secondary.Peek() != 58 {
		t.Fatalf("secondary slider lost its value or remained enabled: %+v", other)
	}
}

func TestQuotaPoolFooterFollowsGalleryRefresh(t *testing.T) {
	for _, mode := range []string{"detail", "detail-func", "rail", "rail-func"} {
		t.Run(mode, func(t *testing.T) {
			var d quotaPoolRailDemo
			d.seed()
			t.Cleanup(d.Rail.Reset)
			level := ui.NewSignal(85.0)
			draft := ui.NewSignal("note")
			enabled := ui.NewSignal(true)
			var editor *ui.TextInputElement
			var reader ui.Reader[quotapool.Pool]
			builds := 0
			footer := func(pool ui.Reader[quotapool.Pool]) {
				builds++
				reader = pool
				ui.Text(func() string {
					p := pool.Get()
					return fmt.Sprintf("Level %.0f / %t", p.Primary, p.Refreshing)
				})
				editor = ui.TextInput(draft)
				editor.Label("Pool note")
			}
			pools := func() []quotapool.Pool {
				return d.pools(quotaPoolDatasetKey{locale: "en", showAGY: true, agyPrimary: level.Get()})
			}
			var refresh func()
			rail := strings.HasPrefix(mode, "rail")
			dynamic := strings.HasSuffix(mode, "-func")
			tt := newGalleryTester(t, func() {
				watchReadingDeadline(d.Refresh.Until, d.Refresh.finish)
				render := func(showFooter bool) {
					o := d.options(ui.Untrack(d.railConfig))
					refresh = func() { o.OnRefresh(reader.Peek()) }
					if rail {
						if showFooter {
							o.RenderCardFooter = footer
						}
						quotapool.Rail(&d.Rail, pools, o)
					} else {
						card := quotapool.DetailCardOptions{}
						if showFooter {
							card.RenderFooter = footer
						}
						quotapool.DetailCard(func() quotapool.Pool { return pools()[0] }, card)
					}
				}
				if dynamic {
					ui.DynamicOn(enabled.Get, render)
				} else {
					render(true)
				}
			}, 640, 720, ui.TesterOptions{ReduceMotion: true})
			if rail {
				// Complete the bottom-aligned rail's initial scroll before opening the card.
				tt.Advance(140 * time.Millisecond)
				mustClick(t, tt, "Antigravity")
				tt.Advance(quotaPoolRefreshDuration)
			}
			if builds != 1 {
				t.Fatalf("footer built %d times on open", builds)
			}
			if err := tt.Focus("Pool note"); err != nil {
				t.Fatal(err)
			}
			original := editor
			editor.SetTextSelection(1, 3)
			tt.Type("i")
			if draft.Peek() != "nie" {
				t.Fatalf("footer edit got %q", draft.Peek())
			}
			editor.SetTextSelection(1, 3)
			level.Set(0)
			tt.Frame()
			if a, b := editor.TextSelection(); a != 1 || b != 3 || !tt.HasText("Level 0 / false") || reader.Peek().PrimaryUnknown {
				t.Fatalf("known zero or selection lost: (%d,%d), %v", a, b, tt.Texts())
			}
			tt.Key(ui.Cmd, ui.KeyZ)
			if draft.Peek() != "note" {
				t.Fatalf("undo after update got %q", draft.Peek())
			}
			editor.SetTextSelection(1, 1)
			tt.Compose("ni", 1)
			refresh()
			tt.Frame()
			if !tt.HasText("Level 0 / true") || editor != original || builds != 1 || !editor.Composing() {
				t.Fatal("refresh lost preedit or used stale data")
			}
			tt.Advance(quotaPoolRefreshDuration)
			if builds != 1 || editor != original || !editor.Composing() || !tt.Focused("Pool note") || reader.Peek().Updated != quotaPoolCopy("en", "UpdatedNow") || !tt.HasText("Level 0 / false") {
				t.Fatalf("receipt changed the editor or left stale data: builds=%d same=%t composing=%t focused=%t updated=%q texts=%v", builds, editor == original, editor.Composing(), tt.Focused("Pool note"), reader.Peek().Updated, tt.Texts())
			}
			tt.Type("宁")
			if draft.Peek() != "n宁ote" {
				t.Fatalf("composition committed at wrong caret: %q", draft.Peek())
			}
			if dynamic {
				enabled.Set(false)
				tt.Frame()
				if original.Valid() || reader.Peek().ID != "" {
					t.Fatal("nil footer kept the old input or pool")
				}
			}
		})
	}
}

func TestQuotaPoolWorkbenchLiveSettingsAndEmptyRail(t *testing.T) {
	var d quotaPoolWorkbenchDemo
	t.Cleanup(d.Rail.Reset)
	tt := newGalleryTester(t, func() {
		renderQuotaPoolWorkbench(&d, 900, 600, false)
	}, 900, 600, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	mustClick(t, tt, "Corner badge")
	if d.variant() != quotapool.VariantCornerBadge {
		t.Fatal("variant setting did not reach the rail")
	}
	d.SettingsScroll.ScrollTo(0, 340)
	tt.Frame()
	clickSwitchByLabel(t, tt, "Expand to 16 pools")
	if !tt.HasText("A1 Rail · 16") || d.Rail.Scroll().MaxY() <= 0 {
		t.Fatalf("rail did not expand: %v", tt.Texts())
	}
	d.Rail.Scroll().ScrollTo(0, 80)
	tt.Frame()
	railY, settingsY := d.Rail.Scroll().Y(), d.SettingsScroll.Y()
	d.AGYPrimary.Set(0)
	tt.Frame()
	if railY <= 0 || settingsY <= 0 || railY != d.Rail.Scroll().Y() || settingsY != d.SettingsScroll.Y() {
		t.Fatal("a new observation moved a viewport")
	}
	d.ExpandTwelve.Set(false)
	for _, show := range []*ui.Signal[bool]{d.ShowAGY, d.ShowCodex, d.ShowOpenCode, d.ShowKimi, d.ShowClaude, d.ShowQwen} {
		show.Set(false)
	}
	tt.Frame()
	if !tt.HasText("A1 Rail · 0") || d.Rail.Scroll().MaxY() != 0 {
		t.Fatal("empty dataset retained pools or stale overflow")
	}
	d.ShowAGY.Set(true)
	tt.Frame()
	mustClick(t, tt, "Antigravity")
	if !tt.HasText("100%") || !tt.HasText("Refreshing…") {
		t.Fatalf("empty rail failed to recover a known zero: %v", tt.Texts())
	}
	tt.Advance(time.Second)
	if d.Refresh.PoolID != "" || !d.Refresh.SyncedIDs["agy"] || tt.HasText("Refreshing…") {
		t.Fatal("refresh did not settle")
	}
}

func TestQuotaPoolRailRefreshOwnershipAndClose(t *testing.T) {
	var family quotaPoolFamily
	d := &family.RailForm
	shown := ui.NewSignal(true)
	t.Cleanup(family.close)
	tt := newGalleryTester(t, func() {
		ui.Show(shown, func() { renderQuotaPoolRailDemo(d, false) })
	}, 780, 620, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	tt.Advance(140 * time.Millisecond)
	mustClick(t, tt, "Antigravity")
	first := d.Refresh.Until.Peek()
	tt.Advance(240 * time.Millisecond)
	item, ok := tt.AccessByRole(ui.RoleButton, "Codex")
	if !ok {
		t.Fatal("missing second pool")
	}
	b := item.Bounds
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(180 * time.Millisecond)
	if d.Refresh.PoolID != "codex" || !d.Refresh.Until.Peek().After(first) {
		t.Fatal("switching pools did not replace the first request")
	}
	tt.Advance(260 * time.Millisecond)
	if d.Refresh.PoolID != "codex" || len(d.Refresh.SyncedIDs) != 0 {
		t.Fatal("superseded deadline published a receipt")
	}
	shown.Set(false)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("unmounted rail retained %d timers", tt.Timers())
	}
	tt.Advance(time.Second)
	if len(d.Refresh.SyncedIDs) != 0 {
		t.Fatal("an unmounted rail published a receipt")
	}
	shown.Set(true)
	tt.Frame()
	if d.Refresh.PoolID != "" || !d.Refresh.SyncedIDs["codex"] || d.Refresh.SyncedIDs["agy"] {
		t.Fatal("reopen did not retain just the current receipt")
	}
	shown.Set(false)
	tt.Frame()
	family.RailModule.Rail.Open("agy")
	family.close()
	if family.RailModule.Rail.OpenID() != "" || d.Rail.OpenID() != "" || len(d.Refresh.SyncedIDs) != 0 || tt.Timers() != 0 {
		t.Fatal("close did not release selections, receipts and timers")
	}
}

func TestQuotaPoolIndicatorScaleRowFitsDepletedLabel(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, variant := range []struct {
		name string
		code string
	}{
		{"QuotaPool-01", "QuotaPool-01"},
		{"QuotaPool-02", "QuotaPool-02"},
	} {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(variant.name+"/"+locale, func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/" + variant.code)

				tt := newGalleryTester(t, s.View, 1280, 820)
				tt.SetLocale(locale)
				tt.Frame()

				depletedText := quotaPoolCopy(locale, "StateDepleted")
				for _, m := range modes {
					s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}))
					tt.Frame()

					depletedRect, ok := tt.Find(depletedText)
					if !ok {
						t.Fatalf("%s (%s/%s): missing depleted label %q", variant.code, locale, m.name, depletedText)
					}
					activeRect, ok := tt.Find(quotaPoolCopy(locale, "StateHealthy"))
					if !ok {
						t.Fatalf("%s (%s/%s): missing healthy label", variant.code, locale, m.name)
					}
					unavailableRect, ok := tt.Find(quotaPoolCopy(locale, "StateUnknown"))
					if !ok {
						t.Fatalf("%s (%s/%s): missing unavailable label", variant.code, locale, m.name)
					}

					var measuredW float32
					_ = newGalleryTester(t, func() {
						tok := s.Appearance.Tokens()
						measuredW = ui.Current().ShapeText(depletedText, style.Of(
							style.Font(tok.Typography.UIFont),
							style.FontSize(tok.Typography.Caption),
						), 0).Width
					}, 200, 40)

					if depletedRect.W+0.5 < measuredW {
						t.Fatalf("%s (%s/%s): depleted label %q truncated: layoutW=%.1f < measuredW=%.1f",
							variant.code, locale, m.name, depletedText, depletedRect.W, measuredW)
					}
					if math.Abs(float64(activeRect.Y-depletedRect.Y)) > 1 || math.Abs(float64(unavailableRect.Y-depletedRect.Y)) > 1 {
						t.Fatalf("%s (%s/%s): scale lineup wrapped unexpectedly at desktop width: active=%+v depleted=%+v unavailable=%+v",
							variant.code, locale, m.name, activeRect, depletedRect, unavailableRect)
					}
				}

				// Narrow showcase width must wrap cleanly without clipping past the container,
				// and ultra-narrow widths must clamp within the container for graceful ellipsis.
				var narrowDemo quotaPoolIndicatorDemo
				narrowVariant := quotapool.VariantCornerBadge
				if variant.code == "QuotaPool-02" {
					narrowVariant = quotapool.VariantSubmergedLogo
				}
				narrowTT := newGalleryTester(t, func() {
					renderQuotaPoolIndicatorShowcase(&narrowDemo, narrowVariant, false)
				}, 320, 420)
				narrowTT.SetLocale(locale)
				narrowTT.Frame()
				if r, ok := narrowTT.Find(depletedText); !ok || r.X+r.W > 320.5 {
					t.Fatalf("%s (%s) narrow width clipped depleted label: ok=%v rect=%+v", variant.code, locale, ok, r)
				}
				narrowTT.Resize(68, 900)
				narrowTT.Frame()
				if r, ok := narrowTT.Find(depletedText); !ok || r.X+r.W > 68.5 {
					t.Fatalf("%s (%s) ultra-narrow width overflowed depleted label: ok=%v rect=%+v", variant.code, locale, ok, r)
				}
			})
		}
	}
}

func TestQuotaPoolRailHintClearsPopovers(t *testing.T) {
	for _, tc := range []struct {
		locale string
		width  float32
		height float32
	}{
		{"en", 1440, 900},
		{"zh-Hans", 1440, 900},
		{"en", 1280, 860},
	} {
		t.Run(fmt.Sprintf("%s-%.0fx%.0f", tc.locale, tc.width, tc.height), func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/QuotaPool-03")

			tt := newGalleryTester(t, s.View, tc.width, tc.height, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Advance(140 * time.Millisecond)

			for _, pool := range []string{"Qwen", "Claude", "Kimi", "OpenCode", "Codex", "Antigravity"} {
				btn, ok := tt.AccessByRole(ui.RoleButton, pool)
				if !ok || btn.Offscreen {
					t.Fatalf("pool %q missing or offscreen: %+v", pool, btn)
				}
				tt.ClickAt(btn.Bounds.Center())
				tt.Frame()

				card, ok := tt.AccessByRole(ui.RoleDialog, pool)
				if !ok || card.Bounds.Empty() {
					t.Fatalf("pool %q detail card did not open", pool)
				}
				hint, ok := tt.Find(quotaPoolCopy(tc.locale, "RailHintOpen"))
				if !ok || hint.Empty() {
					t.Fatalf("pool %q: missing open hint text", pool)
				}
				statusText := galleryText(tc.locale, "quotaPoolRefreshed", map[string]any{"name": pool})
				status, ok := tt.AccessByRole(ui.RoleStatus, statusText)
				if !ok || status.Bounds.Empty() {
					t.Fatalf("pool %q: missing refresh feedback %q", pool, statusText)
				}
				if rectsOverlap(card.Bounds, hint) {
					t.Fatalf("pool %q: detail card %+v overlaps interaction hint %+v", pool, card.Bounds, hint)
				}
				if rectsOverlap(card.Bounds, status.Bounds) {
					t.Fatalf("pool %q: detail card %+v overlaps refresh status %+v", pool, card.Bounds, status.Bounds)
				}
				if hint.X < card.Bounds.X+card.Bounds.W {
					t.Fatalf("pool %q: expected top-right hint %+v to sit right of card %+v", pool, hint, card.Bounds)
				}
				if status.Bounds.Y < hint.Y+hint.H {
					t.Fatalf("pool %q: expected refresh status %+v below hint %+v", pool, status.Bounds, hint)
				}
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
			}
		})
	}
}

func TestQuotaPoolWorkbenchDisplayModeMatchesCardTag(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/QuotaPool-04")

			tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			tt.Frame()

			wantRemaining := i18n.TextFor(locale, "quotaPoolModeRemaining", nil)
			wantUsed := i18n.TextFor(locale, "quotaPoolModeUsed", nil)

			if _, ok := tt.AccessByRole(ui.RoleRadio, wantRemaining); !ok {
				t.Fatalf("settings display mode segmented control missing %q matching detail card tag; texts=%v", wantRemaining, tt.Texts())
			}
			if _, ok := tt.AccessByRole(ui.RoleRadio, wantUsed); !ok {
				t.Fatalf("settings display mode segmented control missing %q matching detail card tag", wantUsed)
			}

			mustClick(t, tt, wantRemaining)
			if s.QuotaPools.WorkbenchForm.displayMode() != quotapool.DisplayRemaining {
				t.Fatalf("clicking %q did not switch to DisplayRemaining", wantRemaining)
			}
			mustClick(t, tt, "Codex")
			if !quotaPoolCardShows(tt, "8%", "39%") {
				t.Fatalf("Codex detail card did not show remaining 8%% / 39%%: %v", tt.Texts())
			}
			tagLabel := i18n.TextFor(locale, "quotaPoolModeSwitchToUsed", nil)
			tagBtn, ok := tt.AccessByRole(ui.RoleButton, tagLabel)
			if !ok {
				t.Fatalf("missing card display mode button %q", tagLabel)
			}
			tt.ClickAt(tagBtn.Bounds.Center())
			if s.QuotaPools.WorkbenchForm.displayMode() != quotapool.DisplayUsed {
				t.Fatal("card header tag did not sync back to DisplayUsed")
			}
			if !quotaPoolCardShows(tt, "92%", "61%") {
				t.Fatalf("Codex detail card did not restore used 92%% / 61%%: %v", tt.Texts())
			}
		})
	}
}

func quotaPoolCardShows(tt *ui.Tester, values ...string) bool {
	card, ok := tt.AccessByRole(ui.RoleDialog, "Codex")
	if !ok || card.Offscreen {
		return false
	}
	for _, v := range values {
		r, ok := tt.Find(v)
		if !ok || r.W <= 0 || r.H <= 0 || !card.Bounds.Contains(r.Center()) {
			return false
		}
	}
	return true
}

func quotaPoolRailDataset(locale string, splitAGY, customTint, expandTwelve bool, agyPrimary, codexPrimary, codexSecondary float64, show map[string]bool) []quotapool.Pool {
	key := quotaPoolDatasetKey{
		locale:         locale,
		splitAGY:       splitAGY,
		customTint:     customTint,
		expandTwelve:   expandTwelve,
		agyPrimary:     agyPrimary,
		codexPrimary:   codexPrimary,
		codexSecondary: codexSecondary,
		showAGY:        true,
		showCodex:      true,
		showOpenCode:   true,
		showKimi:       true,
		showClaude:     true,
		showQwen:       true,
	}
	if show != nil {
		key.showAGY = show["agy"]
		key.showCodex = show["codex"]
		key.showOpenCode = show["opencode"]
		key.showKimi = show["kimi"]
		key.showClaude = show["claude"]
		key.showQwen = show["qwen"]
	}
	return buildQuotaPoolRailDataset(key, time.Time{})
}

func TestQuotaPoolRailReadingSources(t *testing.T) {
	for _, tc := range []struct {
		locale, primary, split, ring string
	}{
		{"en", "Rail · 85% left", "Rail · 18% left", "Outer ring"},
		{"zh-Hans", "侧栏剩余 85%", "侧栏剩余 18%", "外环"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			var d quotaPoolWorkbenchDemo
			defer d.Rail.Reset()
			tt := newGalleryTester(t, func() {
				renderQuotaPoolWorkbench(&d, 0, 0, false)
			}, 1100, 850, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()
			d.Rail.Open("agy")
			tt.Frame()
			check := func(note, reading string) {
				t.Helper()
				n, ok := tt.Find(note)
				v, found := tt.Find(reading)
				if !ok || !found || n.Empty() || !v.Contains(ui.Point{X: v.Center().X, Y: n.Center().Y}) || !tt.HasText(tc.ring) {
					t.Fatalf("want %q beside %q and a ring label, got %v", note, reading, tt.Texts())
				}
			}
			check(tc.primary, "15%")
			if tt.HasText(tc.split) || !tt.HasText("82%") {
				t.Fatal("the shared group must not claim the rail reading")
			}
			d.modeKey.Set("remaining")
			tt.Frame()
			check(tc.primary, "85%")
			d.SplitAGYSecondary.Set(true)
			tt.Frame()
			d.Rail.Open("agy-opus")
			tt.Frame()
			check(tc.split, "18%")
			if tt.HasText(tc.primary) || !tt.HasText("Claude / GPT") {
				t.Fatal("split card lost the group identity")
			}
			d.AGYPrimary.Set(18)
			d.SplitAGYSecondary.Set(false)
			tt.Frame()
			d.Rail.Open("agy")
			tt.Frame()
			n := 0
			for _, text := range tt.Texts() {
				if text == tc.split {
					n++
				}
			}
			if n != 1 {
				t.Fatalf("two equal readings produced %d primary labels", n)
			}
		})
	}
}

func TestQuotaPoolRequestTracksOpenPool(t *testing.T) {
	var d quotaPoolRailDemo
	defer d.Rail.Reset()
	tt := newGalleryTester(t, func() { renderQuotaPoolRailDemo(&d, false) }, 980, 650, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	mustClick(t, tt, "Antigravity")
	request := galleryText("en", "quotaPoolRefreshed", map[string]any{"name": "Antigravity"})
	if !tt.HasText(request) {
		t.Fatal("missing current request")
	}
	next, ok := tt.AccessByRole(ui.RoleButton, "Codex")
	if !ok {
		t.Fatal("missing Codex")
	}
	tt.MoveTo(next.Bounds.Center())
	tt.Frame()
	if d.Rail.OpenID() != "codex" || d.Refresh.PoolID != "agy" || tt.HasText(request) {
		t.Errorf("stale request during hover: open=%s request=%s visible=%t", d.Rail.OpenID(), d.Refresh.PoolID, tt.HasText(request))
	}
	d.Rail.Open("kimi")
	tt.Frame()
	if tt.HasText(request) || d.Refresh.PoolID != "agy" {
		t.Error("external open inherited or changed the request")
	}
	d.Rail.Dismiss()
	tt.Frame()
	mustClick(t, tt, "Claude")
	tt.Advance(quotaPoolRefreshDuration)
	if tt.HasText(quotaPoolCopy("en", "UpdatedNow")) || !tt.HasText(quotaPoolCopy("en", "UpdatedSync")) || tt.HasText(galleryText("en", "quotaPoolRefreshed", map[string]any{"name": "Claude"})) {
		t.Fatalf("unavailable pool after refresh: %v", tt.Texts())
	}
}
