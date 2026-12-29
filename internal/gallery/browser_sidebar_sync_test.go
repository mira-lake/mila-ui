package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

func TestBrowserCatalogScrollSyncsSidebarAndAllowsClickingHighlightedModule(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")

	builds := 0
	tt := newGalleryTester(t, func() {
		builds++
		s.View()
	}, 1440, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	// At top of overview, sidebar highlights catalog-overview and default first group is open.
	if s.Browser.NavigationSelected != "catalog-overview" {
		t.Fatalf("initial top selection = %q, want catalog-overview", s.Browser.NavigationSelected)
	}
	if !*s.browserGroupOpen(browserGroups[0]) {
		t.Fatal("first group did not start open at overview top")
	}

	// Scroll to the last multi-form module in a later group (AI 对话与执行) so the
	// target row lies well below the sidebar viewport and requires scrolling.
	aiGroup := "AI 对话与执行"
	var targetY float32
	var targetModKey string
	for _, g := range s.Browser.catalogPlan.groups {
		if g.name != aiGroup || g.entryCount == 0 {
			continue
		}
		for _, sub := range s.Browser.catalogPlan.subsections[g.firstSub:g.endSub] {
			if !sub.mergedSingles && sub.module != "" {
				targetY = sub.top
				targetModKey = sub.key
			}
		}
	}
	if targetModKey == "" {
		t.Fatalf("could not locate multi-form module in %q", aiGroup)
	}

	s.Browser.CatalogScroll.ScrollTo(0, targetY)
	tt.Frame()
	tt.Frame()
	tt.Frame()

	if s.Browser.NavigationSelected != targetModKey {
		t.Fatalf("catalog scroll target = %q, want %q", s.Browser.NavigationSelected, targetModKey)
	}
	if !*s.browserGroupOpen(aiGroup) {
		t.Fatalf("catalog scroll did not auto-expand %q", aiGroup)
	}
	if *s.browserGroupOpen(browserGroups[0]) {
		t.Fatal("auto-expanded initial group was not collapsed after scrolling to another group")
	}
	_, targetModName := splitBrowserModuleKey(targetModKey)
	if *s.browserModuleOpen(aiGroup, targetModName) {
		t.Fatalf("catalog scroll should not unfold level-3 variants for %q", targetModKey)
	}
	if s.NavScroll.Y() <= 0 {
		t.Fatalf("sidebar did not scroll to reveal deep module %q: NavScroll.Y=%g", targetModKey, s.NavScroll.Y())
	}
	modRow, ok := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", targetModName))
	if !ok {
		t.Fatalf("missing highlighted module row %q", targetModName)
	}
	if !modRow.Selected || modRow.Bounds.Y < browserToolbarHeight || modRow.Bounds.Y+modRow.Bounds.H > 420 {
		t.Fatalf("module row not selected inside sidebar viewport: %+v", modRow)
	}

	// Catalog scroll position must never be modified by sidebar scrolling, and frames must settle.
	catalogY := s.Browser.CatalogScroll.Y()
	settled := builds
	tt.Advance(500 * time.Millisecond)
	if builds != settled || tt.FrameRequested() {
		t.Fatalf("catalog scroll sync kept rebuilding at rest: %d -> %d", settled, builds)
	}
	if s.Browser.CatalogScroll.Y() != catalogY {
		t.Fatalf("sidebar sync mutated catalog scroll: %g -> %g", catalogY, s.Browser.CatalogScroll.Y())
	}

	// Clicking the scroll-highlighted module row must still navigate into that module page.
	tt.ClickAt(ui.Point{X: modRow.Bounds.X + 72, Y: modRow.Bounds.Y + modRow.Bounds.H/2})
	tt.Frame()
	if s.Mode != "module" || s.Browser.Module != targetModKey {
		t.Fatalf("clicking scroll-highlighted module failed to navigate: mode=%q module=%q", s.Mode, s.Browser.Module)
	}

	// Returning to overview and scrolling back to the top restores catalog-overview and top scroll.
	s.browserNavigate("", "")
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if s.Browser.NavigationSelected != "catalog-overview" {
		t.Fatalf("returning to overview top selected %q, want catalog-overview", s.Browser.NavigationSelected)
	}
	if s.NavScroll.Y() > 8 {
		t.Fatalf("returning to overview top did not scroll sidebar back to top: %g", s.NavScroll.Y())
	}
}

func TestBrowserAutoCollapsePreservesUserOpenedBranchesAndManualFolds(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Button-01")
	tt := newGalleryTester(t, s.View, 1440, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	// Manually open "视觉与动效" via its disclosure chevron so it is user-owned.
	visualRow, ok := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", "视觉与动效"))
	if !ok {
		t.Fatal("missing 视觉与动效 group row")
	}
	tt.ClickAt(ui.Point{X: visualRow.Bounds.X + visualRow.Bounds.W - 16, Y: visualRow.Bounds.Y + visualRow.Bounds.H/2})
	tt.Frame()
	if !*s.browserGroupOpen("视觉与动效") {
		t.Fatal("manual chevron click did not open 视觉与动效")
	}

	// Navigate via B-side jump to a deep AI component whose group header stays in view.
	target, ok := LookupCatalogCode("Composer-01")
	if !ok {
		t.Fatal("missing Composer-01 entry")
	}
	s.browserNavigate(target.Code, "~")
	tt.Frame()
	tt.Frame()

	if !*s.browserGroupOpen("AI 对话与执行") || !*s.browserModuleOpen("AI 对话与执行", target.NavigationModule) {
		t.Fatal("navigation did not expand destination group and module")
	}
	if *s.browserGroupOpen("操作与导航") || *s.browserModuleOpen("操作与导航", "按钮") {
		t.Fatal("previously auto-expanded branches did not collapse after leaving")
	}
	if !*s.browserGroupOpen("视觉与动效") {
		t.Fatal("user-opened branch 视觉与动效 was unexpectedly collapsed")
	}
	if s.NavScroll.Y() <= 0 {
		t.Fatalf("deep destination %s did not scroll sidebar into view: NavScroll.Y=%g", target.Code, s.NavScroll.Y())
	}

	// Manually folding the current group while staying on the same page must not bounce back open.
	aiRow, ok := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", "AI 对话与执行"))
	if !ok {
		t.Fatal("missing AI 对话与执行 row")
	}
	tt.ClickAt(ui.Point{X: aiRow.Bounds.X + aiRow.Bounds.W - 16, Y: aiRow.Bounds.Y + aiRow.Bounds.H/2})
	tt.Frame()
	tt.Frame()
	if *s.browserGroupOpen("AI 对话与执行") {
		t.Fatalf("manual fold of current group bounced back open on the same page (bounds=%+v navScrollY=%g)", aiRow.Bounds, s.NavScroll.Y())
	}

	// Stepping to the next sibling re-triggers sync and unfolds the group again.
	mustClick(t, tt, galleryText("zh-Hans", "siblingNext"))
	tt.Frame()
	tt.Frame()
	if !*s.browserGroupOpen("AI 对话与执行") {
		t.Fatal("sibling navigation did not re-expand folded destination group")
	}

	// Browser back to Button-01 syncs back, reveals Button-01, collapses AI, and keeps manual 视觉与动效 open.
	s.BrowserBack() // back to Composer-01
	s.BrowserBack() // back to Button-01
	tt.Frame()
	tt.Frame()
	if s.Code != "Button-01" {
		t.Fatalf("back did not return to Button-01: code=%q", s.Code)
	}
	if !*s.browserGroupOpen("操作与导航") || !*s.browserModuleOpen("操作与导航", "按钮") {
		t.Fatal("browser back did not expand Button-01 path")
	}
	if *s.browserGroupOpen("AI 对话与执行") {
		t.Fatal("browser back did not collapse auto-expanded AI 对话与执行")
	}
	if !*s.browserGroupOpen("视觉与动效") {
		t.Fatal("browser back collapsed user-opened 视觉与动效")
	}
}

func TestBrowserModulePageScrollKeepsSidebarOnModuleRow(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/button")
	tt := newGalleryTester(t, s.View, 1440, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	modKey := browserModuleKey("操作与导航", "按钮")
	if s.Browser.NavigationSelected != modKey {
		t.Fatalf("module page selected = %q, want %q", s.Browser.NavigationSelected, modKey)
	}
	if !*s.browserGroupOpen("操作与导航") || *s.browserModuleOpen("操作与导航", "按钮") {
		t.Fatal("module page did not keep parent group open and variant children folded")
	}

	// Scroll down through module variants so right-side contents moves to a later variant.
	d := s.moduleDocumentState(modKey)
	d.Scroll.ScrollTo(0, 2400)
	tt.Frame()
	tt.Frame()
	if d.Active == "" || d.Active == "Button-01" {
		t.Fatalf("module scroll did not advance right-side contents active section: %q", d.Active)
	}
	if s.Browser.NavigationSelected != modKey {
		t.Fatalf("module scroll moved sidebar off module row: %q", s.Browser.NavigationSelected)
	}
	if *s.browserModuleOpen("操作与导航", "按钮") {
		t.Fatal("module scroll unexpectedly unfolded child variants in sidebar")
	}
}

func TestBrowserNarrowDrawerRevealsDeepSelectionOnOpen(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	target, ok := LookupCatalogCode("ToolCall-01")
	if !ok {
		t.Fatal("missing ToolCall-01 entry")
	}
	s.RestoreBrowserLocation("#components/" + target.Code)

	tt := newGalleryTester(t, s.View, 390, 460, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	mustClick(t, tt, galleryText("zh-Hans", "shellDirectory"))
	tt.Frame()
	tt.Frame()

	if !s.Browser.NavigationOpen {
		t.Fatal("narrow navigation drawer did not open")
	}
	if s.NavScroll.Y() <= 0 {
		t.Fatalf("narrow drawer did not reveal deep selection %s: NavScroll.Y=%g", target.Code, s.NavScroll.Y())
	}
	row, ok := tt.AccessByRole(ui.RoleTreeItem, sidebarName("zh-Hans", target))
	if !ok {
		t.Fatalf("missing selected row %q in narrow drawer", sidebarName("zh-Hans", target))
	}
	if !row.Selected || row.Bounds.Y < 44 || row.Bounds.Y+row.Bounds.H > 460 {
		t.Fatalf("selected row outside narrow drawer viewport: %+v", row)
	}
}

func TestBrowserSearchModeSyncExpandsFoldedResultWithoutTouchingSavedDisclosure(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	tt := newGalleryTester(t, s.View, 1440, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	s.Query = "Button-01"
	s.routeChanged()
	tt.Frame()

	// Fold the search group manually, then navigate into Button-01 from B-side.
	*s.searchBranchOpen("操作与导航") = false
	tt.Frame()
	s.browserNavigate("Button-01", "~")
	tt.Frame()
	tt.Frame()

	if !*s.searchBranchOpen("操作与导航") || !*s.searchBranchOpen(browserModuleKey("操作与导航", "按钮")) {
		t.Fatal("navigating to a search result did not re-expand its search tree path")
	}
	if *s.browserGroupOpen("操作与导航") || *s.browserModuleOpen("操作与导航", "按钮") {
		t.Fatal("search-mode navigation mutated saved normal disclosure state")
	}
}

func TestBrowserPaletteAndSiblingJumpClearConflictingSearchFilter(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Button-01?q=Button-01")
	tt := newGalleryTester(t, s.View, 1440, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// Clicking next sibling while filtered to Button-01 clears the conflicting query so Button-02 appears in the sidebar.
	mustClick(t, tt, galleryText("zh-Hans", "siblingNext"))
	tt.Frame()
	tt.Frame()
	if s.Query != "" {
		t.Fatalf("sibling jump kept conflicting query %q", s.Query)
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, sidebarName("zh-Hans", catalogEntry(s.Code))); !ok {
		t.Fatalf("sibling target %s missing from sidebar after jump", catalogEntry(s.Code).Code)
	}

	// Re-apply a conflicting query and jump across groups via Command Palette to ToolCall-01.
	s.Query = "Button-01"
	s.routeChanged()
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("ToolCall-01")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	target, _ := LookupCatalogCode("ToolCall-01")
	if s.Query != "" || s.Code != target.Code {
		t.Fatalf("palette jump did not clear query or reach ToolCall-01: query=%q code=%q", s.Query, s.Code)
	}
	row, ok := tt.AccessByRole(ui.RoleTreeItem, sidebarName("zh-Hans", target))
	if !ok || !row.Selected || row.Bounds.Y < browserToolbarHeight || row.Bounds.Y+row.Bounds.H > 480 {
		t.Fatalf("palette target row not visible and selected in sidebar: ok=%v row=%+v", ok, row)
	}
}

func TestBrowserSameIDRouteTransitionReRevealsAfterManualSidebarScroll(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	tt := newGalleryTester(t, s.View, 1440, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	// Locate the last multi-form module in AI 对话与执行 so it starts off-screen in the 420px sidebar.
	aiGroup := "AI 对话与执行"
	var targetY float32
	var targetModKey string
	for _, g := range s.Browser.catalogPlan.groups {
		if g.name != aiGroup || g.entryCount == 0 {
			continue
		}
		for _, sub := range s.Browser.catalogPlan.subsections[g.firstSub:g.endSub] {
			if !sub.mergedSingles && sub.module != "" {
				targetY = sub.top
				targetModKey = sub.key
			}
		}
	}
	if targetModKey == "" {
		t.Fatal("missing multi-form module in AI 对话与执行")
	}

	s.Browser.CatalogScroll.ScrollTo(0, targetY)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if s.Browser.NavigationSelected != targetModKey || s.NavScroll.Y() <= 0 {
		t.Fatalf("scroll-spy did not reach %q: selected=%q navY=%g", targetModKey, s.Browser.NavigationSelected, s.NavScroll.Y())
	}

	// Manually scroll the sidebar back to the top, then open the same module's page from B-side.
	s.NavScroll.ScrollTo(0, 0)
	tt.Frame()
	tt.Frame()
	if s.NavScroll.Y() != 0 {
		t.Fatalf("manual sidebar scroll did not stick: %g", s.NavScroll.Y())
	}

	s.browserNavigateModule(targetModKey)
	tt.Frame()
	tt.Frame()
	if s.NavScroll.Y() <= 0 {
		t.Fatalf("entering module page with same SelectedID did not re-reveal sidebar row: navY=%g", s.NavScroll.Y())
	}
}

func TestBrowserColdStartSearchURLDoesNotPolluteNormalDisclosure(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Button-01?q=Button-01")
	tt := newGalleryTester(t, s.View, 1440, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	if len(s.Browser.Expanded) != 0 {
		t.Fatalf("cold-starting filtered detail URL initialized normal Expanded map: %+v", s.Browser.Expanded)
	}
	// Clear search and return to catalog overview; normal disclosure initializes cleanly from overview defaults.
	s.Query = ""
	s.browserNavigate("", "")
	tt.Frame()
	if *s.browserGroupOpen("操作与导航") || *s.browserModuleOpen("操作与导航", "按钮") {
		t.Fatal("cold-start search polluted saved normal disclosure defaults")
	}
}

func TestCatalogScrollTargetDoesNotJumpAcrossVisibleTrailingMergedSingles(t *testing.T) {
	e1 := CatalogEntry{NavigationModule: "模块甲"}
	e2 := CatalogEntry{NavigationModule: "模块乙"}
	e3 := CatalogEntry{NavigationModule: "模块丙"}
	plan := &catalogLayoutPlan{
		groups: []catalogLayoutGroup{
			{name: "操作与导航", entryCount: 3, firstSub: 0, endSub: 1, top: 24, bottom: 920},
		},
		subsections: []catalogLayoutSubsection{
			{
				catalogSection: catalogSection{key: "操作与导航::singles::first", mergedSingles: true},
				top:            68,
				bottom:         896,
				firstRow:       0,
				endRow:         3,
			},
		},
		rows: []catalogLayoutRow{
			{entries: []CatalogEntry{e1}, top: 68, height: 260},
			{entries: []CatalogEntry{e2}, top: 344, height: 260},
			{entries: []CatalogEntry{e3}, top: 620, height: 260},
		},
		height: 920,
	}
	// Viewport height 600 -> maxScroll = 320. Near bottom (319), anchorY = 391 is inside row 2 (模块乙),
	// so reaching the final 2 pixels must stay on 模块乙 rather than snapping to row 3 (模块丙).
	got := catalogScrollTargetForPlan(plan, 319, 600, 320)
	want := browserModuleKey("操作与导航", "模块乙")
	if got != want {
		t.Fatalf("bottom merged-singles target = %q, want %q", got, want)
	}
}

func TestBrowserCatalogToolbarKeepsBottomBreathingRoomAndScrollDivider(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?group=%E6%95%B0%E6%8D%AE%E5%8F%AF%E8%A7%86%E5%8C%96")
	tt := newGalleryTester(t, s.View, 1440, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	vpBefore := s.Browser.catalogViewport.Bounds()
	countLabel := galleryText("zh-Hans", "exampleCount", map[string]any{"count": len(browserMatches("", "数据可视化"))})
	countRect, ok := tt.Find(countLabel)
	if !ok {
		t.Fatalf("missing catalog toolbar example count %q", countLabel)
	}
	if gap := vpBefore.Y - (countRect.Y + countRect.H); gap < 10 {
		t.Fatalf("catalog toolbar lacks bottom breathing room above scroller: count=%+v viewport=%+v gap=%g", countRect, vpBefore, gap)
	}
	dividerYBefore := galleryPixel(vpBefore.Y) - 1
	bgAtDivider := tt.Image().RGBAAt(int(vpBefore.X+vpBefore.W/2), dividerYBefore)

	s.Browser.CatalogScroll.ScrollTo(0, 400)
	tt.Frame()
	tt.Frame()
	vpAfter := s.Browser.catalogViewport.Bounds()
	if vpAfter.Y != vpBefore.Y {
		t.Fatalf("scroll divider shifted catalog viewport Y from %g to %g", vpBefore.Y, vpAfter.Y)
	}
	dividerYAfter := galleryPixel(vpAfter.Y) - 1
	scrolledDivider := tt.Image().RGBAAt(int(vpAfter.X+vpAfter.W/2), dividerYAfter)
	if scrolledDivider == bgAtDivider {
		t.Fatalf("catalog toolbar divider did not appear on scroll: before=%v after=%v", bgAtDivider, scrolledDivider)
	}
}

func TestBrowserConflictingQueryURLModuleAndCategoryClearFilter(t *testing.T) {
	// 1. An explicit detail URL with a non-matching query preserves its URL query
	// while merging the active destination path into the sidebar so it remains
	// visible, selected, and scrollable without polluting normal disclosure.
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Button-01?q=ToolCall-01")
	tt := newGalleryTester(t, s.View, 1440, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	if s.Query != "ToolCall-01" {
		t.Fatalf("explicit detail URL dropped query: %q", s.Query)
	}
	if len(s.Browser.Expanded) != 0 {
		t.Fatalf("pinned search URL polluted normal Expanded: %+v", s.Browser.Expanded)
	}
	if row, ok := tt.AccessByRole(ui.RoleTreeItem, sidebarName("zh-Hans", catalogEntry("Button-01"))); !ok || !row.Selected {
		t.Fatalf("Button-01 row missing or unselected in filtered sidebar: ok=%v row=%+v", ok, row)
	}
	projection := s.Browser.unscopedFilter
	if projection == nil {
		t.Fatal("filtered sidebar did not cache the unscoped projection")
	}
	for range 4 {
		tt.Frame()
		if s.Browser.unscopedFilter != projection || s.Browser.navPinnedTarget != "Button-01" {
			t.Fatal("detail redraw rebuilt the query projection or lost its pinned route")
		}
	}
	tt.SetLocale("en")
	tt.Frame()
	if s.Browser.unscopedFilter == projection {
		t.Fatal("locale change did not invalidate the query projection")
	}
	tt.SetLocale("zh-Hans")

	// 2. From Button-01?q=Button-01 -> Button module page -> open Button-02 clears the stale query.
	s.RestoreBrowserLocation("#components/Button-01?q=Button-01")
	tt.Frame()
	if s.Query != "Button-01" {
		t.Fatalf("matching detail URL lost query: %q", s.Query)
	}
	s.browserNavigateModule(browserModuleKey("操作与导航", "按钮"))
	tt.Frame()
	entry2 := catalogEntry("Button-02")
	s.activeContentsState().jump(entry2.Code)
	tt.Frame()
	tt.Frame()
	mustClick(t, tt, displayName("zh-Hans", entry2))
	tt.Frame()
	if s.Query != "" || s.Code != entry2.Code {
		t.Fatalf("opening non-matching variant from module page kept stale query: query=%q code=%q", s.Query, s.Code)
	}
	if row, ok := tt.AccessByRole(ui.RoleTreeItem, sidebarName("zh-Hans", entry2)); !ok || !row.Selected {
		t.Fatalf("Button-02 missing or unselected in sidebar: ok=%v row=%+v", ok, row)
	}

	// 3. Switching group via the top-bar Components menu to a group with zero hits for the active query clears it.
	s.Query = "Checkbox-01"
	s.browserNavigate("", "")
	tt.Frame()
	menuTrigger, ok := tt.AccessByRole(ui.RoleMenuButton, galleryText("zh-Hans", "shellBrowseGroups"))
	if !ok {
		t.Fatal("missing top-bar Components groups menu trigger")
	}
	tt.ClickAt(menuTrigger.Bounds.Center())
	tt.Frame()
	aiGroup, ok := tt.AccessByRole(ui.RoleMenuItem, navigationText("zh-Hans", "AI 对话与执行"))
	if !ok {
		t.Fatal("missing AI 对话与执行 group inside Components menu")
	}
	tt.ClickAt(aiGroup.Bounds.Center())
	tt.Frame()
	if s.Query != "" || s.Category != "AI 对话与执行" {
		t.Fatalf("components menu kept conflicting query: query=%q category=%q", s.Query, s.Category)
	}
	if row, ok := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", "AI 对话与执行")); !ok || !row.Selected {
		t.Fatalf("AI 对话与执行 missing or unselected after menu switch: ok=%v row=%+v", ok, row)
	}
}

func TestBrowserCatalogBottomReachUsesCommittedMaxYAndOLEDDivider(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.selectAppearance(uitheme.AppearanceBlack)
	s.RestoreBrowserLocation("#components")

	tt := newGalleryTester(t, s.View, 1440, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	vp := s.Browser.catalogViewport.Bounds()
	dividerY := galleryPixel(vp.Y) - 1
	bgAtDivider := tt.Image().RGBAAt(int(vp.X+vp.W/2), dividerY)
	if s.Browser.CatalogScroll.MaxY() <= 0 {
		t.Fatal("expected positive committed CatalogScroll.MaxY")
	}
	// Scroll to the real committed MaxY (including container bottom padding) and
	// verify the sidebar reaches the final non-empty group and OLED divider renders.
	s.Browser.CatalogScroll.ScrollTo(0, s.Browser.CatalogScroll.MaxY())
	tt.Frame()
	tt.Frame()
	tt.Frame()

	var wantLast string
	for i := len(s.Browser.catalogPlan.groups) - 1; i >= 0; i-- {
		if g := s.Browser.catalogPlan.groups[i]; g.entryCount > 0 {
			wantLast = catalogGroupLastTarget(&s.Browser.catalogPlan, g)
			break
		}
	}
	if s.Browser.NavigationSelected != wantLast {
		t.Fatalf("real bottom scroll selected %q, want %q (MaxY=%g planH=%g)",
			s.Browser.NavigationSelected, wantLast, s.Browser.CatalogScroll.MaxY(), s.Browser.catalogPlan.height)
	}
	scrolledDivider := tt.Image().RGBAAt(int(vp.X+vp.W/2), dividerY)
	if scrolledDivider == bgAtDivider {
		t.Fatalf("OLED catalog toolbar divider did not render on scroll: before=%v after=%v", bgAtDivider, scrolledDivider)
	}
}

func TestBrowserCatalogToolbarFallsBackToCategoryLabelInEnglish(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?group=%E6%95%B0%E6%8D%AE%E5%B1%95%E7%A4%BA")
	tt := newGalleryTester(t, s.View, 1440, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	want := catalogCategoryLabel("en", "数据展示")
	if want == "" || !tt.HasText(want) {
		t.Fatalf("English catalog toolbar did not fall back to category label %q", want)
	}
}
