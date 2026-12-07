package gallery

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/quotapool"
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
	tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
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
		if entry.NavigationGroup != "AI 观测与装配" || entry.NavigationModule != "订阅水池" {
			t.Fatalf("%s unexpected navigation: %s / %s", tc.code, entry.NavigationGroup, entry.NavigationModule)
		}
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true

	tt := ui.NewTester(s.View, 1280, 820)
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

	tt := ui.NewTester(s.View, 1280, 860)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/module/quota-pool")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Antigravity"); ok {
		t.Fatal("QuotaPool-03 compact thumbnail must not spawn a window-level overlay dialog before user interaction")
	}
	if s.QuotaPools.RailPreview.Rail.OpenID != "" {
		t.Fatalf("QuotaPool-03 preview rail state should stay closed, got %q", s.QuotaPools.RailPreview.Rail.OpenID)
	}
}

func TestQuotaPoolRailPopoverControls(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true

	tt := ui.NewTester(s.View, 1280, 820)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/QuotaPool-03")
	tt.Frame()

	if s.QuotaPools.RailForm.Rail.OpenID != "" {
		t.Fatal("the rail form should start closed")
	}
	if err := tt.Click("Open detail popover"); err != nil {
		t.Fatalf("open detail popover: %v", err)
	}
	if s.QuotaPools.RailForm.Rail.OpenID != "agy" {
		t.Fatalf("expected Antigravity card, got %q", s.QuotaPools.RailForm.Rail.OpenID)
	}
	if err := tt.Click("Close detail popover"); err != nil {
		t.Fatalf("close detail popover: %v", err)
	}
	if s.QuotaPools.RailForm.Rail.OpenID != "" {
		t.Fatalf("expected closed rail popover, got %q", s.QuotaPools.RailForm.Rail.OpenID)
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

			tt := ui.NewTester(s.View, 1280, 860)
			tt.SetLocale("en")
			tt.Advance(140 * time.Millisecond)
			bounds := func(role ui.Role, label string) ui.Rect {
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
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
			}
			click := func(label string) {
				t.Helper()
				r := bounds(ui.RoleButton, label)
				tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			}
			for _, label := range []string{"Antigravity", "Codex", "Kimi"} {
				hover(label)
				tt.Advance(180 * time.Millisecond)
			}
			if rail.OpenID != "" || refresh.PoolID != "" {
				t.Fatalf("closed rail showed a preview or requested a refresh: open=%q, refresh=%q", rail.OpenID, refresh.PoolID)
			}
			click("Antigravity")
			if rail.OpenID != "agy" || refresh.PoolID != "agy" {
				t.Fatalf("Antigravity did not open and refresh on click: open=%q, refresh=%q", rail.OpenID, refresh.PoolID)
			}
			refreshDeadline := refresh.Until
			for _, pool := range []struct{ id, label string }{
				{"codex", "Codex"}, {"opencode", "OpenCode"}, {"kimi", "Kimi"}, {"codex", "Codex"},
			} {
				hover(pool.label)
				if rail.OpenID != pool.id {
					t.Fatalf("hover over %q should switch immediately: open=%q", pool.label, rail.OpenID)
				}
				bounds(ui.RoleDialog, pool.label)
				tt.Advance(35 * time.Millisecond)
				if refresh.Until != refreshDeadline || refresh.PoolID != "agy" {
					t.Fatalf("brief hover over %q requested a refresh: refresh=%q", pool.label, refresh.PoolID)
				}
			}
			tt.Advance(180 * time.Millisecond)
			if rail.OpenID != "codex" || refresh.PoolID != "codex" {
				t.Fatalf("Codex hover failed to switch and refresh: open=%q, refresh=%q", rail.OpenID, refresh.PoolID)
			}
			icon := bounds(ui.RoleButton, "Codex")
			card := bounds(ui.RoleDialog, "Codex")
			iconY := icon.Y + icon.H/2
			if gap := card.X - (icon.X + icon.W); gap <= 0 {
				t.Fatalf("detail should open beside its icon: icon=%+v, card=%+v", icon, card)
			}
			tt.Move((card.X+icon.X+icon.W)/2, iconY)
			tt.Advance(60 * time.Millisecond)
			tt.Move(card.X+20, iconY)
			tt.Advance(300 * time.Millisecond)
			card = bounds(ui.RoleDialog, "Codex")
			tt.Wheel(card.X+card.W/2, card.Y+card.H-20, 0, 100)
			beforeManualRefresh := refresh.Until
			click("Refresh quota")
			if refresh.PoolID != "codex" || !refresh.Until.After(beforeManualRefresh) {
				t.Fatalf("refresh action unavailable in the Codex card: %+v", refresh)
			}
			if !tt.HasText("Hover to switch pools. Click the current pool again, click outside, or press Esc to close.") {
				t.Fatal("the open detail should retain its interaction hint during refresh")
			}
			tt.Move(1250, 100)
			tt.Advance(110 * time.Millisecond)
			if rail.OpenID != "codex" {
				t.Fatal("card closed before the leave delay")
			}
			tt.Advance(60 * time.Millisecond)
			if rail.OpenID != "" {
				t.Fatalf("card stayed open after leaving: open=%q", rail.OpenID)
			}

			*openOnHover = true
			tt.Frame()
			hover("Antigravity")
			tt.Advance(200 * time.Millisecond)
			if rail.OpenID != "agy" || rail.Pinned || !tt.HasText("Hover to switch pools. Click the current pool to select it. Click outside or press Esc to close.") {
				t.Fatal("an unselected hover preview should offer to select the pool")
			}
			click("Antigravity")
			if rail.OpenID != "agy" || !rail.Pinned || !tt.HasText("Hover to switch pools. Click the current pool again, click outside, or press Esc to close.") {
				t.Fatal("clicking the preview's pool should select it and offer to close it")
			}
			click("Antigravity")
			if rail.OpenID != "" {
				t.Fatal("clicking the selected pool again should close the card")
			}
			*openOnHover = false

			tt.SetSize(520, 730)
			tt.Advance(140 * time.Millisecond)
			click("Antigravity")
			card = bounds(ui.RoleDialog, "Antigravity")
			if card.X < 11.5 || card.X+card.W > 508.5 || card.Y < 11.5 || card.Y+card.H > 718.5 {
				t.Fatalf("narrow Gallery card escaped viewport margins: %+v", card)
			}
			tt.Key(0, ui.KeyEscape)
			if rail.OpenID != "" || !tt.Focused("Antigravity") {
				t.Fatal("Escape did not close the narrow-window card and return focus")
			}
			tt.Move(495, 90)
			tt.Key(0, ui.KeyEnter)
			tt.Key(0, ui.KeyTab)
			tt.Advance(350 * time.Millisecond)
			if rail.OpenID != "agy" || !tt.Focused("Showing used percentage; click to switch to remaining") {
				t.Fatal("keyboard-opened card should reach the header display mode tag on first Tab")
			}
			tt.Key(0, ui.KeyTab)
			tt.Advance(350 * time.Millisecond)
			if rail.OpenID != "agy" || !tt.Focused("Refresh quota") {
				t.Fatal("keyboard-opened card should retain its focused refresh control")
			}
			tt.Key(0, ui.KeyEscape)
			if rail.OpenID != "" || !tt.Focused("Antigravity") {
				t.Fatal("Escape from the refresh control did not return focus to Antigravity")
			}
		})
	}
}

func TestQuotaPoolWorkbenchDefaultExpandToTwelveYieldsTwelvePools(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true

	tt := ui.NewTester(s.View, 1280, 900)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/QuotaPool-04")
	tt.Frame()

	// From default settings (ShowQwen=false), toggling "Expand to 12 pools" must yield exactly 12 pools.
	s.QuotaPools.WorkbenchForm.SettingsScroll.Y = 340
	tt.Frame()
	clickSwitchByLabel(t, tt, "Expand to 12 pools")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}
	d := &s.QuotaPools.WorkbenchForm
	show := map[string]bool{
		"agy": d.ShowAGY, "codex": d.ShowCodex, "opencode": d.ShowOpenCode,
		"kimi": d.ShowKimi, "claude": d.ShowClaude, "qwen": d.ShowQwen,
	}
	pools := quotaPoolRailDataset("en", d.SplitAGYSecondary, d.CustomTint, d.ExpandTwelve, d.AGYPrimary, d.CodexPrimary, d.CodexSecondary, show)
	if len(pools) != 12 {
		t.Fatalf("default workbench settings + ExpandTwelve must produce exactly 12 pools, got %d", len(pools))
	}
	for _, want := range []string{"Qwen", "Volcengine · VC"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, want); !ok {
			t.Fatalf("expanded 12-pool rail missing expected pool %q", want)
		}
	}
}

func TestQuotaPoolWorkbenchSettingsAndOriginalSize(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true

	tt := ui.NewTester(s.View, 1280, 900)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/QuotaPool-04")
	tt.Frame()

	// Switch variant to Corner badge.
	if err := tt.Click("Corner badge"); err != nil {
		t.Fatalf("switch to Corner badge: %v", err)
	}
	if s.QuotaPools.WorkbenchForm.Variant != quotapool.VariantCornerBadge {
		t.Fatalf("expected VariantCornerBadge, got %v", s.QuotaPools.WorkbenchForm.Variant)
	}

	// Scroll the settings pane to reach bucket-splitting and density controls.
	s.QuotaPools.WorkbenchForm.SettingsScroll.Y = 340
	tt.Frame()

	clickSwitchByLabel(t, tt, "Split Antigravity Opus bucket")
	if !s.QuotaPools.WorkbenchForm.SplitAGYSecondary {
		t.Fatal("expected SplitAGYSecondary=true")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Antigravity · Op"); !ok {
		t.Fatal("splitting Antigravity bucket should mount the standalone Op pool in A1 rail")
	}

	clickSwitchByLabel(t, tt, "Expand to 12 pools")
	if !s.QuotaPools.WorkbenchForm.ExpandTwelve || s.QuotaPools.WorkbenchForm.Rail.Scroll.MaxY <= 0 {
		t.Fatalf("expected 12 pools to overflow and scroll in A1 rail: expand=%v maxY=%v",
			s.QuotaPools.WorkbenchForm.ExpandTwelve, s.QuotaPools.WorkbenchForm.Rail.Scroll.MaxY)
	}

	// Reset settings scroll and open Original-size preview, confirming Escape returns cleanly.
	s.QuotaPools.WorkbenchForm.SettingsScroll.Y = 0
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

	tt := ui.NewTester(s.View, 1280, 860)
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
	tt.ClickAt(kimi.Bounds.X+kimi.Bounds.W/2, kimi.Bounds.Y+kimi.Bounds.H/2)
	tt.Advance(16 * time.Millisecond)
	if s.QuotaPools.RailForm.Rail.OpenID != "kimi" {
		t.Fatalf("expected Kimi open, got %q", s.QuotaPools.RailForm.Rail.OpenID)
	}
	if !tt.HasText("Refreshing…") {
		t.Fatal("clicking Kimi should immediately trigger refresh animation state")
	}
	for _, want := range []string{"5-hour window", "Monthly total", "Monthly Coding", "32%", "61%", "48%"} {
		if !tt.HasText(want) {
			t.Fatalf("QuotaPool-03 Kimi detail card missing 3-bar entry %q", want)
		}
	}

	// Advance past refresh duration and verify it settles cleanly with zero idle frames.
	tt.Move(950, 420)
	for range 55 {
		tt.Advance(16 * time.Millisecond)
	}
	if tt.HasText("Refreshing…") {
		t.Fatal("refresh indicator should stop after refresh duration")
	}
	if tt.FramePending() {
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

func TestQuotaPoolTwelvePoolsCustomTintAppliesToAll(t *testing.T) {
	show := map[string]bool{
		"agy": true, "codex": true, "opencode": true, "kimi": true, "claude": true, "qwen": true,
	}
	pools := quotaPoolRailDataset("en", false, true, true, 85, 8, 39, show)
	if len(pools) != 12 {
		t.Fatalf("expected 12 pools, got %d", len(pools))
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

	tt := ui.NewTester(s.View, 1280, 900)
	tt.SetLocale("en")

	// 1. QuotaPool-04: card header tag and Display settings segmented control stay two-way synced.
	s.RestoreBrowserLocation("#components/QuotaPool-04")
	tt.Frame()
	if s.QuotaPools.WorkbenchForm.DisplayMode != quotapool.DisplayUsed {
		t.Fatalf("expected WorkbenchForm to default to DisplayUsed, got %v", s.QuotaPools.WorkbenchForm.DisplayMode)
	}
	if err := tt.Click("Codex"); err != nil {
		t.Fatalf("open Codex card: %v", err)
	}
	if !tt.HasText("92%") || !tt.HasText("61%") {
		t.Fatal("Codex detail card should show 92% and 61% in default DisplayUsed mode")
	}

	tagBtn, ok := tt.AccessByRole(ui.RoleButton, "Showing used percentage; click to switch to remaining")
	if !ok {
		t.Fatal("missing display mode toggle tag in QuotaPool-04 card header")
	}
	tt.ClickAt(tagBtn.Bounds.X+tagBtn.Bounds.W/2, tagBtn.Bounds.Y+tagBtn.Bounds.H/2)
	if s.QuotaPools.WorkbenchForm.DisplayMode != quotapool.DisplayRemaining {
		t.Fatalf("clicking card header tag should switch WorkbenchForm to DisplayRemaining, got %v", s.QuotaPools.WorkbenchForm.DisplayMode)
	}
	if !tt.HasText("8%") || !tt.HasText("39%") {
		t.Fatal("Codex detail card should show 8% and 39% after switching to DisplayRemaining")
	}

	// Dismiss card, toggle back via Display settings segmented control, reopen and verify sync.
	tt.Key(0, ui.KeyEscape)
	if err := tt.Click("Used"); err != nil {
		t.Fatalf("click Used in settings segmented control: %v", err)
	}
	if s.QuotaPools.WorkbenchForm.DisplayMode != quotapool.DisplayUsed {
		t.Fatalf("clicking Used in settings should switch WorkbenchForm back to DisplayUsed, got %v", s.QuotaPools.WorkbenchForm.DisplayMode)
	}
	if err := tt.Click("Codex"); err != nil {
		t.Fatalf("reopen Codex card: %v", err)
	}
	if !tt.HasText("92%") || !tt.HasText("61%") {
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
	tt.ClickAt(tagBtn.Bounds.X+tagBtn.Bounds.W/2, tagBtn.Bounds.Y+tagBtn.Bounds.H/2)
	if s.QuotaPools.RailForm.DisplayMode != quotapool.DisplayRemaining {
		t.Fatalf("expected RailForm to switch to DisplayRemaining, got %v", s.QuotaPools.RailForm.DisplayMode)
	}
	if !tt.HasText("85%") || !tt.HasText("94%") {
		t.Fatal("QuotaPool-03 Antigravity card should display remaining percentages after toggle")
	}
}

func TestQuotaPoolIndicatorPreviewIsolatedFromModuleOwner(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true

	// Mutate module indicator owners before rendering catalog previews.
	s.QuotaPools.BadgeModule.Primary = 11
	s.QuotaPools.SubmergedModule.Primary = 22
	s.QuotaPools.BadgeForm.Primary = 33
	s.QuotaPools.SubmergedForm.Primary = 44

	tt := ui.NewTester(func(c *ui.Context) {
		s.browserPreview(c, catalogEntry(778))
		s.browserPreview(c, catalogEntry(779))
	}, 640, 400)
	tt.SetLocale("en")
	tt.Frame()

	if !s.QuotaPools.BadgePreview.Seeded || !s.QuotaPools.SubmergedPreview.Seeded {
		t.Fatal("catalog indicator previews did not seed dedicated preview owners")
	}
	if s.QuotaPools.BadgeModule.Primary != 11 || s.QuotaPools.SubmergedModule.Primary != 22 {
		t.Fatalf("catalog preview mutated module owners: badge=%v submerged=%v",
			s.QuotaPools.BadgeModule.Primary, s.QuotaPools.SubmergedModule.Primary)
	}
	if s.QuotaPools.BadgeForm.Primary != 33 || s.QuotaPools.SubmergedForm.Primary != 44 {
		t.Fatalf("catalog preview mutated detail form owners: badge=%v submerged=%v",
			s.QuotaPools.BadgeForm.Primary, s.QuotaPools.SubmergedForm.Primary)
	}
	if s.QuotaPools.BadgePreview.Primary == s.QuotaPools.BadgeModule.Primary ||
		s.QuotaPools.SubmergedPreview.Primary == s.QuotaPools.SubmergedModule.Primary {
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
