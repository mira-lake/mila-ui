package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestProjectNavigationAllProjectsHidden(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/WorkspaceTree-01")
	tt := newGalleryTester(t, s.View, 1280, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	d := &s.NavWorkbench.Form
	for _, p := range d.Projects {
		d.Prefs.SetProjectVisible(p.ID, false)
	}
	d.Prefs.SetProjectVisible("unlisted", false)
	d.Filter.SearchQuery = "mila-ui"
	d.Filter.Invalidate()
	tt.Frame()
	restore, ok := tt.AccessByRole(ui.RoleButton, "显示全部项目")
	if !ok || restore.Offscreen || restore.Bounds.Center().Y >= 1200/2 || !tt.HasText("所有项目均已隐藏") {
		t.Fatal("missing recovery action near the project header")
	}
	tt.ClickAt(restore.Bounds.Center())
	tt.Frame()
	if d.Prefs.HiddenProjectCount(d.Projects) != 0 || d.Prefs.IsProjectVisible("unlisted") || d.Filter.SearchQuery != "mila-ui" {
		t.Fatal("restoring current projects should preserve search and unrelated visibility settings")
	}
	if !tt.HasText("mila-ui") || tt.HasText("docs-site") || tt.HasText("所有项目均已隐藏") {
		t.Fatal("restored projects did not respect quick search")
	}
}

func TestProjectNavigationWorkbenchTopBarSearchFilterAndContextMenus(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/WorkspaceTree-01")
	var post func(func())
	tt := newGalleryTester(t, func() { post = ui.Current().Post; s.View() }, 1280, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	// Selected session starts at wb-sess-routing.
	if s.NavWorkbench.Form.SelectedID != "wb-sess-routing" {
		t.Fatalf("initial SelectedID = %q, want wb-sess-routing", s.NavWorkbench.Form.SelectedID)
	}

	// Quick search reveals inline input, preserves parent paths for matched sessions,
	// and never auto-jumps SelectedID when the currently selected session is hidden.
	searchBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "TopSearchAction"))
	if !ok {
		t.Fatal("missing top-bar search button")
	}
	tt.ClickAt(ui.Point{X: searchBtn.Bounds.X + searchBtn.Bounds.W/2, Y: searchBtn.Bounds.Y + searchBtn.Bounds.H/2})
	tt.Frame()
	if !s.NavWorkbench.Form.Filter.SearchOpen {
		t.Fatal("clicking search button did not open inline search bar")
	}

	// Filter to match the collapsed fix/scroll-clip session only; SelectedID must stay untouched.
	post(func() {
		s.NavWorkbench.Form.Filter.SearchQuery = "滚动裁剪"
		s.NavWorkbench.Form.Filter.Invalidate()
	})
	tt.Frame()
	if !tt.HasText(navWorkbenchCopy("zh-Hans", "SessClip")) {
		t.Fatal("search did not surface matching session inside collapsed worktree")
	}
	if tt.HasText(navWorkbenchCopy("zh-Hans", "SessRouting")) {
		t.Fatal("non-matching session remained visible under search filter")
	}
	if s.NavWorkbench.Form.SelectedID != "wb-sess-routing" {
		t.Fatalf("hiding selected session auto-jumped SelectedID to %q", s.NavWorkbench.Form.SelectedID)
	}

	// Clear search -> original tree restores and fix/scroll-clip returns to collapsed.
	post(func() {
		s.NavWorkbench.Form.Filter.SearchQuery = ""
		s.NavWorkbench.Form.Filter.Invalidate()
	})
	tt.Frame()
	if !tt.HasText(navWorkbenchCopy("zh-Hans", "SessRouting")) {
		t.Fatal("clearing search did not restore full session list")
	}

	// Open the composable view & filter control menu from the top bar.
	viewBtn, ok := tt.AccessByRole(ui.RoleMenuButton, controlMenuCopy("zh-Hans", "TriggerLabel"))
	if !ok {
		t.Fatal("missing top-bar view & filter menu button")
	}
	tt.ClickAt(ui.Point{X: viewBtn.Bounds.X + viewBtn.Bounds.W/2, Y: viewBtn.Bounds.Y + viewBtn.Bounds.H/2})
	tt.Advance(200 * time.Millisecond)
	if !s.NavWorkbench.Form.Filter.ViewMenuOpen {
		t.Fatal("clicking top-bar view & filter button did not open control menu")
	}

	// Toggle inline switches "隐藏休眠项" and "隐藏空 Worktree": menu stays open,
	// hibernated CLI session & empty chore/sandbox hide immediately without blowing open collapsed worktrees.
	hideHib, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, controlMenuCopy("zh-Hans", "HideHibernated"))
	if !ok {
		t.Fatal("missing HideHibernated inline switch inside top-bar menu")
	}
	tt.ClickAt(ui.Point{X: hideHib.Bounds.X + hideHib.Bounds.W/2, Y: hideHib.Bounds.Y + hideHib.Bounds.H/2})
	tt.Frame()
	if !s.NavWorkbench.Form.Filter.ViewMenuOpen || !s.NavWorkbench.Form.Prefs.HideHibernated {
		t.Fatalf("HideHibernated switch closed menu or did not toggle: open=%v hide=%v",
			s.NavWorkbench.Form.Filter.ViewMenuOpen, s.NavWorkbench.Form.Prefs.HideHibernated)
	}
	if tt.HasText(navWorkbenchCopy("zh-Hans", "SessCLI")) {
		t.Fatal("HideHibernated did not hide hibernated CLI session")
	}

	hideEmpty, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, navWorkbenchCopy("zh-Hans", "ViewHideEmpty"))
	if !ok {
		t.Fatal("missing ViewHideEmpty inline switch inside top-bar menu")
	}
	tt.ClickAt(ui.Point{X: hideEmpty.Bounds.X + hideEmpty.Bounds.W/2, Y: hideEmpty.Bounds.Y + hideEmpty.Bounds.H/2})
	tt.Frame()
	if !s.NavWorkbench.Form.Filter.ViewMenuOpen || !s.NavWorkbench.Form.Prefs.HideEmptyWorktrees {
		t.Fatal("ViewHideEmpty did not stay open and toggle")
	}
	if tt.HasText("chore/sandbox") {
		t.Fatal("ViewHideEmpty did not hide empty chore/sandbox worktree")
	}

	// Group header Reset restores defaults while keeping menu open.
	resetBtn, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "Reset"))
	if !ok {
		t.Fatal("missing group-header Reset action after modifying menu state")
	}
	tt.ClickAt(ui.Point{X: resetBtn.Bounds.X + resetBtn.Bounds.W/2, Y: resetBtn.Bounds.Y + resetBtn.Bounds.H/2})
	tt.Frame()
	if !s.NavWorkbench.Form.Filter.ViewMenuOpen || s.NavWorkbench.Form.Prefs.HideHibernated || s.NavWorkbench.Form.Prefs.HideEmptyWorktrees {
		t.Fatal("group-header Reset closed menu or failed to restore filters")
	}

	// Hover "项目显隐" -> hide docs-site via eye toggle without closing menu, then click "显示全部".
	projEntry, ok := tt.AccessByRole(ui.RoleMenuItem, navWorkbenchCopy("zh-Hans", "ViewProjects"))
	if !ok {
		t.Fatal("missing Projects visibility submenu entry")
	}
	tt.MoveTo(ui.Point{X: projEntry.Bounds.X + projEntry.Bounds.W/2, Y: projEntry.Bounds.Y + projEntry.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	docsEye, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "docs-site")
	if !ok {
		t.Fatal("missing docs-site visibility toggle inside Projects submenu")
	}
	tt.ClickAt(ui.Point{X: docsEye.Bounds.X + docsEye.Bounds.W/2, Y: docsEye.Bounds.Y + docsEye.Bounds.H/2})
	tt.Frame()
	if !s.NavWorkbench.Form.Filter.ViewMenuOpen || s.NavWorkbench.Form.Prefs.IsProjectVisible("wb-proj-docs") {
		t.Fatal("hiding docs-site closed menu or did not update visibility")
	}
	showAllBtn, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "ShowAll"))
	if !ok {
		t.Fatal("missing ShowAll header action after hiding a project")
	}
	tt.ClickAt(ui.Point{X: showAllBtn.Bounds.X + showAllBtn.Bounds.W/2, Y: showAllBtn.Bounds.Y + showAllBtn.Bounds.H/2})
	tt.Frame()
	if !s.NavWorkbench.Form.Filter.ViewMenuOpen || !s.NavWorkbench.Form.Prefs.IsProjectVisible("wb-proj-docs") {
		t.Fatal("ShowAll closed menu or failed to restore hidden project")
	}
	docsEye, ok = tt.AccessByRole(ui.RoleMenuItemCheckBox, "docs-site")
	if !ok {
		t.Fatal("missing restored project in the visibility menu")
	}
	tt.ClickAt(docsEye.Bounds.Center())
	tt.Frame()
	if s.NavWorkbench.Form.Prefs.IsProjectVisible("wb-proj-docs") || tt.HasText(navWorkbenchCopy("zh-Hans", "TopClearFilter")) {
		t.Fatal("project visibility alone must not show the filter strip")
	}

	// Hover "筛选" -> hover "运行类型" -> uncheck Agent to keep only CLI rows without jumping SelectedID.
	filterEntry, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "Filter"))
	if !ok {
		t.Fatal("missing Filter cascading entry")
	}
	tt.MoveTo(ui.Point{X: filterEntry.Bounds.X + filterEntry.Bounds.W/2, Y: filterEntry.Bounds.Y + filterEntry.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	rtFacet, ok := tt.AccessByRole(ui.RoleMenuItem, navWorkbenchCopy("zh-Hans", "FilterRuntime"))
	if !ok {
		t.Fatal("missing Runtime facet inside Filter submenu")
	}
	tt.MoveTo(ui.Point{X: rtFacet.Bounds.X + rtFacet.Bounds.W/2, Y: rtFacet.Bounds.Y + rtFacet.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	agentOpt, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Agent")
	if !ok {
		t.Fatal("missing Agent checkbox inside 3rd-level Runtime submenu")
	}
	tt.ClickAt(ui.Point{X: agentOpt.Bounds.X + agentOpt.Bounds.W/2, Y: agentOpt.Bounds.Y + agentOpt.Bounds.H/2})
	tt.Frame()
	if !s.NavWorkbench.Form.Filter.ViewMenuOpen || s.NavWorkbench.Form.Prefs.IsRuntimeIncluded(sidebar.WorkspaceRuntimeAgent) {
		t.Fatal("3rd-level Agent checkbox did not toggle while keeping menu open")
	}
	if !tt.HasText(navWorkbenchCopy("zh-Hans", "SessCLI")) || tt.HasText(navWorkbenchCopy("zh-Hans", "SessRouting")) {
		t.Fatal("unchecking Agent did not narrow session rows to CLI")
	}
	if s.NavWorkbench.Form.SelectedID != "wb-sess-routing" {
		t.Fatalf("multi-select filter auto-jumped SelectedID to %q", s.NavWorkbench.Form.SelectedID)
	}

	// Dismiss 3-level cascade back to closed -> compact active-filter bar appears with 1-click clear.
	for range 3 {
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
	}
	if s.NavWorkbench.Form.Filter.ViewMenuOpen {
		t.Fatal("Escape did not close view & filter menu")
	}
	clearBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "TopClearFilter"))
	if !ok {
		t.Fatal("active filter summary bar missing 1-click clear button")
	}
	tt.ClickAt(ui.Point{X: clearBtn.Bounds.X + clearBtn.Bounds.W/2, Y: clearBtn.Bounds.Y + clearBtn.Bounds.H/2})
	tt.Frame()
	if s.NavWorkbench.Form.Prefs.ActiveViewFilterCount(s.NavWorkbench.Form.Projects) != 0 || !tt.HasText(navWorkbenchCopy("zh-Hans", "SessRouting")) || tt.HasText("docs-site") {
		t.Fatal("clearing filters should restore sessions in visible projects only")
	}

	// Reopen menu and invoke one-shot "全部标为已读": clears unread flags and auto-closes menu.
	tt.ClickAt(ui.Point{X: viewBtn.Bounds.X + viewBtn.Bounds.W/2, Y: viewBtn.Bounds.Y + viewBtn.Bounds.H/2})
	tt.Advance(200 * time.Millisecond)
	markAll, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "ActMarkDone"))
	if !ok {
		t.Fatal("missing Mark all as read one-shot action")
	}
	tt.ClickAt(ui.Point{X: markAll.Bounds.X + markAll.Bounds.W/2, Y: markAll.Bounds.Y + markAll.Bounds.H/2})
	tt.Frame()
	if s.NavWorkbench.Form.Filter.ViewMenuOpen || sidebar.HasUnreadSessions(s.NavWorkbench.Form.Projects) {
		t.Fatalf("Mark all as read did not close menu or clear unread flags: open=%v unread=%v",
			s.NavWorkbench.Form.Filter.ViewMenuOpen, sidebar.HasUnreadSessions(s.NavWorkbench.Form.Projects))
	}

	// Right-click a standalone worktree row opens WorktreeActionMenu without changing selection.
	wtBox, ok := tt.Find("feat/session-nav")
	if !ok {
		t.Fatal("missing feat/session-nav row for context menu")
	}
	tt.RightClickAt(ui.Point{X: wtBox.X + wtBox.W/2, Y: wtBox.Y + wtBox.H/2})
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("提交当前改动") || !tt.HasText("交给 AI 收口 / 处理冲突") {
		t.Fatal("right-clicking dirty feat/session-nav worktree did not open WorktreeActionMenu")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// Regression: filtering out running sessions in a clean standalone worktree MUST NOT
	// enable WorktreeActionRemove, and collapsing a matched worktree under search must persist.
	d := &s.NavWorkbench.Form
	post(func() {
		d.WorktreeMeta["wb-wt-mila-nav"].DirtyFiles = 0
		d.WorktreeMeta["wb-wt-mila-nav"].UnmergedCommits = 0
		d.Prefs.SetRuntimeIncluded(sidebar.WorkspaceRuntimeAgent, false) // hides running wb-sess-routing, leaving only hibernated wb-sess-cli
		d.Filter.Invalidate()
	})
	tt.Frame()
	wtFiltered, ok := tt.Find("feat/session-nav")
	if !ok {
		t.Fatal("missing feat/session-nav row after filtering out Agent sessions")
	}
	tt.RightClickAt(ui.Point{X: wtFiltered.X + wtFiltered.W/2, Y: wtFiltered.Y + wtFiltered.H/2})
	tt.Advance(200 * time.Millisecond)
	remItem, okR := tt.AccessByRole(ui.RoleMenuItem, "长按移除")
	if !okR || !remItem.Disabled {
		t.Fatalf("filtered-out running session bypassed WorktreeActionRemove guard: found=%v disabled=%v", okR, remItem.Disabled)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	// Dispatch revalidation also refuses guarded removal while running sessions exist.
	var removedNav, removedClip bool
	post(func() {
		removedNav = d.removeWorktreeByID("zh-Hans", "wb-wt-mila-nav", true)
		d.Projects[0].Worktrees[2].Sessions[0].Status.Tone = "idle"
		removedClip = d.removeWorktreeByID("zh-Hans", "wb-wt-mila-clip", true)
	})
	tt.Frame()
	if removedNav {
		t.Fatal("guarded removeWorktreeByID removed worktree while running session existed")
	}
	// Unmerged commits on clean fix/scroll-clip also block guarded removal.
	if removedClip {
		t.Fatal("guarded removeWorktreeByID removed clean worktree with UnmergedCommits > 0")
	}
	post(func() { d.Prefs.ClearFilters(); d.Filter.ClearSearch() })

	// Regression: collapsing a matched worktree during search persists across rebuilds and restores on clear.
	post(func() { d.Filter.SearchQuery = "滚动裁剪"; d.Filter.Invalidate() })
	tt.Frame()
	clipWT, ok := tt.Find("fix/scroll-clip")
	if !ok {
		t.Fatal("missing matched fix/scroll-clip worktree during search")
	}
	tt.ClickAt(ui.Point{X: clipWT.X + clipWT.W/2, Y: clipWT.Y + clipWT.H/2})
	tt.Frame()
	tt.Frame()
	if tt.HasText(navWorkbenchCopy("zh-Hans", "SessClip")) {
		t.Fatal("collapsing matched worktree during search vanished on next rebuild")
	}
	post(func() { d.Prefs.ClearFilters(); d.Filter.ClearSearch() })
	tt.Frame()

	// Regression: archiving the first selected session falls back to a non-archived session.
	d.SelectedID = "wb-sess-audit"
	d.Archived["wb-sess-audit"] = true
	d.selectFallback()
	if d.SelectedID == "wb-sess-audit" || d.SelectedID == "" {
		t.Fatalf("selectFallback stayed on archived session or cleared selection: %q", d.SelectedID)
	}
}

func TestProjectNavigationSettingsOverviewRegistrationAndResets(t *testing.T) {
	entry, ok := LookupCatalogCode("WorkspaceTree-02")
	if !ok || entry.Legacy || entry.NavigationGroup != "AI 协同与编排" || entry.NavigationModule != "项目与会话导航" {
		t.Fatalf("WorkspaceTree-02 not discoverable: ok=%v entry=%+v", ok, entry)
	}
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/WorkspaceTree-02")
	var post func(func())
	tt := newGalleryTester(t, func() { post = ui.Current().Post; s.View() }, 1280, 2200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	// All five grouped settings sections must mount cleanly.
	for _, key := range []string{
		"SecHierarchyTitle", "SecBadgesTitle", "SecDotsTitle", "SecHoverTitle", "SecSpotlightTitle",
	} {
		title := navSettingsCopy("zh-Hans", key)
		if !tt.HasText(title) {
			t.Fatalf("WorkspaceTree-02 missing section %q", title)
		}
	}
	if !s.NavSettings.Form.isPrefsDefault() {
		t.Fatal("WorkspaceTree-02 did not start at clean defaults")
	}

	// Mutating independent semantic dot settings updates modified counts without touching WorkspaceTree-01 or Module.
	post(func() {
		s.NavSettings.Form.DotSemantics.Set("minimal")
		s.NavSettings.Form.DotSaturation.Set("soft")
	})
	tt.Frame()
	if s.NavSettings.Form.dotsModifiedCount() != 2 || s.NavSettings.Form.isPrefsDefault() {
		t.Fatalf("dotsModifiedCount = %d, want 2", s.NavSettings.Form.dotsModifiedCount())
	}
	if s.NavWorkbench.Form.initialized || s.NavSettings.Module.initialized {
		t.Fatal("WorkspaceTree-02 edits leaked into WorkspaceTree-01 or module state")
	}

	// Reset all button restores every section back to defaults.
	resetBtn, ok := tt.AccessByRole(ui.RoleButton, navSettingsCopy("zh-Hans", "ResetAll"))
	if !ok {
		t.Fatal("missing Reset all button on WorkspaceTree-02")
	}
	tt.ClickAt(ui.Point{X: resetBtn.Bounds.X + resetBtn.Bounds.W/2, Y: resetBtn.Bounds.Y + resetBtn.Bounds.H/2})
	tt.Frame()
	if !s.NavSettings.Form.isPrefsDefault() {
		t.Fatal("Reset all did not restore WorkspaceTree-02 preferences to defaults")
	}
}

func TestProjectNavigationSettingsHeaderActionsFitAtZoom(t *testing.T) {
	const width = 520
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/WorkspaceTree-02")
	tt := newGalleryTester(t, s.View, width, 1340, ui.TesterOptions{ReduceMotion: true})
	tt.SetZoom(1.5)
	for _, locale := range []string{"en", "zh-Hans"} {
		tt.SetLocale(locale)
		tt.Frame()
		for _, key := range []string{"OpenWorkbench", "ResetAll"} {
			label := navSettingsCopy(locale, key)
			// Find includes the part of a button clipped by the viewport.
			bounds, ok := tt.Find(label)
			if !ok || bounds.Empty() || bounds.X < 0 || bounds.X+bounds.W > width {
				t.Errorf("expected %q inside the window, got %+v", label, bounds)
			}
		}
	}
}

func TestProjectNavigationSettingsWideSplitScrollKeepsPreviewVisible(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/WorkspaceTree-02")
	tt := newGalleryTester(t, s.View, 1240, 925, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	d := &s.NavSettings.Form

	secHier, okL := tt.AccessByRole(ui.RoleGroup, navSettingsCopy("zh-Hans", "SecHierarchyTitle"))
	treeBefore, okR := tt.AccessByRole(ui.RoleTree, navWorkbenchCopy("zh-Hans", "Name"))
	lensBefore, okLens := tt.AccessByRole(ui.RoleRadioGroup, navSettingsCopy("zh-Hans", "LensLabel"))
	if !okL || !okR || !okLens {
		t.Fatalf("expected wide two-column layout at 1240x925: left=%v tree=%v lens=%v", okL, okR, okLens)
	}
	if secHier.Bounds.X+secHier.Bounds.W > treeBefore.Bounds.X {
		t.Fatalf("left settings column overlaps right preview: left=%+v tree=%+v", secHier.Bounds, treeBefore.Bounds)
	}
	if treeBefore.Offscreen || treeBefore.Bounds.H < 200 || lensBefore.Offscreen || lensBefore.Bounds.Y+lensBefore.Bounds.H > 925 {
		t.Fatalf("right preview clipped or too short at 1240x925: tree=%+v(off=%v) lens=%+v(off=%v)",
			treeBefore.Bounds, treeBefore.Offscreen, lensBefore.Bounds, lensBefore.Offscreen)
	}

	// Scroll left settings column all the way to the bottom section.
	maxY := d.SettingsUI.settingsScroll.MaxY()
	if maxY <= 0 {
		t.Fatalf("expected scrollable 5-group settings list in left column, got MaxY=%.1f", maxY)
	}
	d.SettingsUI.settingsScroll.ScrollTo(0, maxY)
	tt.Frame()

	peekMod, okMod := tt.AccessByRole(ui.RoleRadio, "Ctrl+Shift")
	if !okMod || peekMod.Offscreen {
		t.Fatalf("scrolling left column to bottom did not reveal bottom shortcut controls: ok=%v offscreen=%v", okMod, peekMod.Offscreen)
	}
	treeAfter, okTree := tt.AccessByRole(ui.RoleTree, navWorkbenchCopy("zh-Hans", "Name"))
	lensAfter, okLensAfter := tt.AccessByRole(ui.RoleRadioGroup, navSettingsCopy("zh-Hans", "LensLabel"))
	if !okTree || treeAfter.Offscreen || treeAfter.Bounds != treeBefore.Bounds {
		t.Fatalf("live WorkspaceTree moved or left viewport after scrolling settings: before=%+v after=%+v offscreen=%v",
			treeBefore.Bounds, treeAfter.Bounds, treeAfter.Offscreen)
	}
	if !okLensAfter || lensAfter.Offscreen || lensAfter.Bounds != lensBefore.Bounds {
		t.Fatalf("preview specimen lens moved after scrolling settings: before=%+v after=%+v", lensBefore.Bounds, lensAfter.Bounds)
	}
}

func TestProjectNavigationSettingsHoverAndKeyboardFocusLinkage(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/WorkspaceTree-02")
	var post func(func())
	tt := newGalleryTester(t, func() { post = ui.Current().Post; s.View() }, 1240, 925, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	d := &s.NavSettings.Form

	// Collapse docs-site inside the live preview tree to confirm hover linkage never resets or remounts tree state.
	d.Projects[1].Expanded = false
	d.Filter.Invalidate()
	tt.Frame()

	// Hover RuntimeTag row -> right preview switches to Badges lens without modifying any real preference.
	runtimeTitle, ok := tt.Find(navSettingsCopy("zh-Hans", "RuntimeTagTitle"))
	if !ok {
		t.Fatal("missing RuntimeTagTitle row")
	}
	tt.MoveTo(runtimeTitle.Center())
	tt.Frame()
	if d.SettingsUI.activeTopic.Peek() != navTopicRuntimeTag || d.SettingsUI.lensGroup.Peek() != "badges" {
		t.Fatalf("hovering RuntimeTag did not focus badges lens: topic=%v lens=%q", d.SettingsUI.activeTopic.Peek(), d.SettingsUI.lensGroup.Peek())
	}
	if !d.isPrefsDefault() || d.Projects[1].Expanded {
		t.Fatal("hovering a settings row mutated real preferences or reset WorkspaceTree state")
	}
	if !tt.HasText(navSettingsCopy("zh-Hans", "SpecimenResting")) || !tt.HasText(navSettingsCopy("zh-Hans", "SpecimenHovered")) {
		t.Fatal("badges focus did not display live resting vs hover row-tail specimen")
	}

	// Keep pointer resting on RuntimeTag while keyboard focuses DotSemantics -> latest effective interaction wins.
	d.SettingsUI.settingsScroll.ScrollTo(0, 580)
	tt.Frame()
	if err := tt.Focus(navWorkbenchCopy("zh-Hans", "DotSemMinimal")); err != nil {
		t.Fatalf("focus DotSemMinimal failed: %v", err)
	}
	tt.Frame()
	if d.SettingsUI.activeTopic.Peek() != navTopicDotSemantics || d.SettingsUI.lensGroup.Peek() != "dots" {
		t.Fatalf("keyboard focus did not supersede resting hover: topic=%v lens=%q", d.SettingsUI.activeTopic.Peek(), d.SettingsUI.lensGroup.Peek())
	}

	// A control passing under a stationary pointer cannot reclaim keyboard focus.
	d.SettingsUI.settingsScroll.ScrollTo(0, 665)
	tt.Frame()
	tt.HoldModifiers(ui.Shift)
	tt.Frame()
	tt.HoldModifiers(0)
	tt.Frame()
	if d.SettingsUI.activeTopic.Peek() != navTopicDotSemantics {
		t.Errorf("scroll or stationary Shift replaced the focused setting with %v", d.SettingsUI.activeTopic.Peek())
	}
	d.SettingsUI.settingsScroll.ScrollTo(0, 580)
	tt.Frame()

	// New pointer move onto HoverEnabled (visible in the same scrolled viewport) updates preview while keeping native keyboard focus untouched.
	hoverRow, ok := tt.Find(navSettingsCopy("zh-Hans", "HoverEnabledTitle"))
	if !ok || hoverRow.Center().Y >= 920 {
		t.Fatalf("missing onscreen HoverEnabledTitle row: ok=%v bounds=%+v", ok, hoverRow)
	}
	tt.MoveTo(hoverRow.Center())
	tt.Frame()
	if d.SettingsUI.activeTopic.Peek() != navTopicHoverEnabled || d.SettingsUI.lensGroup.Peek() != "hover" {
		t.Fatalf("new pointer hover did not update preview to hover card: topic=%v lens=%q", d.SettingsUI.activeTopic.Peek(), d.SettingsUI.lensGroup.Peek())
	}
	if !tt.HasText(navHoverCopy("zh-Hans", "Field_node")) || !tt.HasText(navHoverCopy("zh-Hans", "Field_git")) {
		t.Fatal("hover card focus did not mount live SessionHoverCardContent specimen")
	}
	if minimalAfter, okMin := tt.AccessByRole(ui.RoleRadio, navWorkbenchCopy("zh-Hans", "DotSemMinimal")); !okMin || !minimalAfter.Focused {
		t.Fatalf("hovering another row stole keyboard focus from DotSemMinimal: ok=%v focused=%v", okMin, minimalAfter.Focused)
	}

	// Scroll to bottom and hover Jump modifier row -> transiently previews Jump spotlight in WorkspaceTree without changing JumpSimulated.
	d.SettingsUI.settingsScroll.ScrollTo(0, d.SettingsUI.settingsScroll.MaxY())
	tt.Frame()
	jumpRow, ok := tt.Find(navSettingsCopy("zh-Hans", "JumpModTitle"))
	if !ok {
		t.Fatal("missing JumpModTitle row")
	}
	tt.MoveTo(jumpRow.Center())
	tt.Frame()
	if !d.extraJumpPreviewActive() || d.JumpSimulated.Peek() {
		t.Fatalf("hovering JumpModTitle did not transiently activate Jump preview cleanly: extra=%v sim=%v",
			d.extraJumpPreviewActive(), d.JumpSimulated.Peek())
	}

	// Moving pointer into WorkspaceTree yields transient shortcut preview immediately so tree stays interactive.
	treeNode, ok := tt.AccessByRole(ui.RoleTree, navWorkbenchCopy("zh-Hans", "Name"))
	if !ok {
		t.Fatal("missing live WorkspaceTree")
	}
	tt.MoveTo(treeNode.Bounds.Center())
	tt.Frame()
	if d.extraJumpPreviewActive() || !d.SettingsUI.pointerInTree.Peek() {
		t.Fatalf("moving pointer into WorkspaceTree did not yield transient shortcut preview: extra=%v inTree=%v",
			d.extraJumpPreviewActive(), d.SettingsUI.pointerInTree.Peek())
	}
	if d.Projects[1].Expanded || !d.isPrefsDefault() {
		t.Fatal("preview linkage altered tree state or settings")
	}

	if err := tt.Focus("Ctrl"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.HoldModifiers(ui.Alt)
	tt.Frame()
	tt.HoldModifiers(0)
	tt.Frame()
	if !d.extraJumpPreviewActive() || d.SettingsUI.pointerInTree.Peek() {
		t.Error("stationary pointer in the tree suppressed the keyboard preview")
	}
	point := treeNode.Bounds.Center()
	point.X += 5
	tt.MoveTo(point)
	tt.Frame()
	if !d.SettingsUI.pointerInTree.Peek() || d.extraJumpPreviewActive() {
		t.Error("moving inside the tree did not restore direct interaction")
	}

	// Change the actual visibility switch in the field editor.
	d.SettingsUI.settingsScroll.ScrollTo(0, d.SettingsUI.settingsScroll.MaxY()-300)
	tt.Frame()
	label := navHoverCopy("zh-Hans", "FieldOrderTitle") + " · " + navHoverCopy("zh-Hans", "Field_model")
	field, ok := tt.AccessByRole(ui.RoleSwitch, label)
	if !ok || field.Offscreen || field.Checked {
		t.Fatalf("expected visible unchecked model switch: %+v", field)
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Frame()
	if d.SettingsUI.lensGroup.Peek() != "hover" || !tt.HasExactText("Sol · medium") {
		t.Fatal("enabling model field did not update the live hover card")
	}
	const cue = "模型与思考档 · Sol · medium"
	checkCue := func(want string) {
		t.Helper()
		box, ok := tt.Find(want)
		if !ok || box.Y < 0 || box.Y+box.H > 925 || !tt.HasExactText(want) {
			t.Errorf("expected edited field above the scrollable card, got %q at %+v", want, box)
		}
	}
	checkCue(cue)
	tt.ClickAt(field.Bounds.Center())
	tt.Frame()
	checkCue("模型与思考档 · 关闭")
	if tt.HasExactText("Sol · medium") {
		t.Error("hidden model still appears in the card")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Frame()
	checkCue(cue)
	post(func() {
		if !d.removeSessionByID("zh-Hans", "wb-sess-routing") {
			t.Error("expected live routing session")
		}
	})
	tt.Frame()
	if d.SettingsUI.lensGroup.Peek() != "hover" || tt.HasExactText("Sol · medium") || tt.HasExactText(cue) {
		t.Error("the preview kept the removed session")
	}
	post(func() {
		d.Projects = nil
		d.structureChanged()
	})
	tt.Frame()
	if !tt.HasExactText(navSettingsCopy("zh-Hans", "SpecimenNoSession")) {
		t.Error("empty tree must not revive a removed sample")
	}
}

func TestProjectNavigationSettingsShortWindow(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/WorkspaceTree-02")
	tt := newGalleryTester(t, s.View, 1240, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	d := &s.NavSettings.Form
	for _, locale := range []string{"zh-Hans", "en"} {
		tt.SetLocale(locale)
		tt.Frame()
		d.SettingsUI.settingsScroll.ScrollTo(0, d.SettingsUI.settingsScroll.MaxY())
		tt.Frame()
		if err := tt.Focus("Ctrl+Shift"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if y := d.SettingsUI.specimenScroll.MaxY(); y > 0 {
			t.Errorf("%s: shortcut rows need %.1f extra pixels at 1240x720", locale, y)
		}
		lens, ok := tt.AccessByRole(ui.RoleRadioGroup, navSettingsCopy(locale, "LensLabel"))
		last, found := tt.Find(navSettingsCopy(locale, "SpecimenPeekAction"))
		tree, present := tt.AccessByRole(ui.RoleTree, navWorkbenchCopy(locale, "Name"))
		if !ok || lens.Offscreen || !found || last.Y+last.H > 720 || last.Y < lens.Bounds.Y+lens.Bounds.H || !present || tree.Bounds.H < 72 {
			t.Errorf("%s: preview does not fit: lens=%+v last=%+v tree=%+v", locale, lens.Bounds, last, tree.Bounds)
		}
	}
}

func TestProjectNavigationSettingsDisabledSimulation(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/WorkspaceTree-02")
	tt := newGalleryTester(t, s.View, 1240, 925, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	d := &s.NavSettings.Form
	d.SettingsUI.settingsScroll.ScrollTo(0, d.SettingsUI.settingsScroll.MaxY())
	tt.Frame()
	click := func(role ui.AccessRole, name string) {
		t.Helper()
		item, ok := tt.AccessByRole(role, name)
		if !ok || item.Offscreen {
			t.Fatalf("%q not visible", name)
		}
		tt.ClickAt(item.Bounds.Center())
		tt.Frame()
	}
	click(ui.RoleButton, "模拟跳转（Alt）")
	if !d.JumpSimulated.Peek() {
		t.Fatal("jump simulation did not start")
	}
	click(ui.RoleSwitch, navSettingsCopy("zh-Hans", "JumpTitle"))
	if err := tt.Focus("Ctrl+Shift"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if d.JumpEnabled.Peek() || !d.extraPeekPreviewActive() || d.extraJumpPreviewActive() {
		t.Fatal("disabled jump simulation blocked the worktree preview")
	}
}

func TestProjectNavigationSettingsModifierHintsAndResetIsolation(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/WorkspaceTree-02")
	var post func(func())
	tt := newGalleryTester(t, func() { post = ui.Current().Post; s.View() }, 1240, 925, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	d := &s.NavSettings.Form
	d.SettingsUI.settingsScroll.ScrollTo(0, d.SettingsUI.settingsScroll.MaxY())
	tt.Frame()

	// Verify initial defaults (Alt / Alt+Shift) on simulation buttons and descriptions.
	if _, ok := tt.AccessByRole(ui.RoleButton, "模拟跳转（Alt）"); !ok {
		t.Fatal("missing default Alt jump simulation button")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "模拟汇总（Alt+Shift）"); !ok {
		t.Fatal("missing default Alt+Shift peek simulation button")
	}

	// Switch Jump modifier through Ctrl and Ctrl+Alt, and Worktree Peek through Ctrl+Shift.
	for _, tc := range []struct {
		radio    string
		wantJump string
		wantPeek string
		wantDesc string
	}{
		{"Ctrl", "模拟跳转（Ctrl）", "模拟汇总（Alt+Shift）", "按住 Ctrl 查看行尾数字，按 Ctrl+数字跳到对应会话。"},
		{"Ctrl+Alt", "模拟跳转（Ctrl+Alt）", "模拟汇总（Alt+Shift）", "按住 Ctrl+Alt 查看行尾数字，按 Ctrl+Alt+数字跳到对应会话。"},
		{"Ctrl+Shift", "模拟跳转（Ctrl+Alt）", "模拟汇总（Ctrl+Shift）", "按住 Ctrl+Shift 查看各 Worktree 的汇总，子会话会变暗。"},
	} {
		opt, ok := tt.AccessByRole(ui.RoleRadio, tc.radio)
		if !ok {
			t.Fatalf("missing modifier radio %q", tc.radio)
		}
		tt.ClickAt(opt.Bounds.Center())
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, tc.wantJump); !ok {
			t.Fatalf("after selecting %s, missing jump button %q", tc.radio, tc.wantJump)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, tc.wantPeek); !ok {
			t.Fatalf("after selecting %s, missing peek button %q", tc.radio, tc.wantPeek)
		}
		if !tt.HasExactText(tc.wantDesc) {
			t.Fatalf("after selecting %s, missing updated description %q", tc.radio, tc.wantDesc)
		}
	}

	// Verify English locale reflects Ctrl+Alt and Ctrl+Shift cleanly.
	tt.SetLocale("en")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Try jump (Ctrl+Alt)"); !ok {
		t.Fatal("English jump simulation button did not reflect Ctrl+Alt")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Try summary (Ctrl+Shift)"); !ok {
		t.Fatal("English peek simulation button did not reflect Ctrl+Shift")
	}

	// Verify real business shortcut uses configured Ctrl+Alt+1 (not old Alt+1).
	tt.SetLocale("zh-Hans")
	tt.Frame()
	d.SelectedID = "wb-sess-guide"
	d.Filter.Invalidate()
	tt.Frame()
	tree, ok := tt.AccessByRole(ui.RoleTree, navWorkbenchCopy("zh-Hans", "Name"))
	if !ok {
		t.Fatal("missing preview tree")
	}
	tt.MoveTo(tree.Bounds.Center())
	tt.Frame()
	// Isolate the numbered hints from existing badge counts in the tree.
	hints := func() int {
		n := 0
		for _, text := range tt.Texts() {
			if text == "2" {
				n++
			}
		}
		return n
	}
	base := hints()
	tt.HoldModifiers(ui.Ctrl | ui.Alt)
	tt.Advance(theme.DurationNormal + time.Millisecond)
	if hints() != base+1 {
		t.Errorf("configured modifiers did not reveal the second shortcut: %d -> %d", base, hints())
	}
	tt.HoldModifiers(0)
	tt.Frame()
	if hints() != base {
		t.Errorf("shortcut stayed visible after release: %d -> %d", base, hints())
	}
	tt.Key(ui.Alt, ui.Key1)
	tt.Frame()
	if d.SelectedID != "wb-sess-guide" {
		t.Fatalf("stale Alt+1 fired while JumpModifier is ctrl-alt: selected=%q", d.SelectedID)
	}
	tt.Key(ui.Ctrl|ui.Alt, ui.Key1)
	tt.Frame()
	if d.SelectedID != "wb-sess-audit" {
		t.Fatalf("configured Ctrl+Alt+1 did not jump to first session: selected=%q", d.SelectedID)
	}

	// WorkspaceTree-02 edits must NOT leak into WorkspaceTree-01.
	if s.NavWorkbench.Form.initialized {
		t.Fatal("WorkspaceTree-02 modifier changes initialized WorkspaceTree-01")
	}

	// Reset All restores Alt / Alt+Shift across buttons and descriptions.
	resetBtn, ok := tt.AccessByRole(ui.RoleButton, navSettingsCopy("zh-Hans", "ResetAll"))
	if !ok {
		t.Fatal("missing ResetAll button")
	}
	tt.ClickAt(resetBtn.Bounds.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "模拟跳转（Alt）"); !ok {
		t.Fatal("ResetAll did not restore Alt jump button label")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "模拟汇总（Alt+Shift）"); !ok {
		t.Fatal("ResetAll did not restore Alt+Shift peek button label")
	}
	if d.JumpModifier.Peek() != "alt" || d.WorktreePeekModifier.Peek() != "alt-shift" {
		t.Fatalf("ResetAll left stale modifiers: jump=%q peek=%q", d.JumpModifier.Peek(), d.WorktreePeekModifier.Peek())
	}

	// Navigate to WorkspaceTree-01 and confirm shared spotlightButtons react independently.
	post(func() { s.RestoreBrowserLocation("#components/WorkspaceTree-01") })
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "模拟跳转（Alt）"); !ok {
		t.Fatal("WorkspaceTree-01 missing default Alt jump button")
	}
	post(func() {
		s.NavWorkbench.Form.JumpModifier.Set("ctrl")
		s.NavWorkbench.Form.WorktreePeekModifier.Set("ctrl-shift")
	})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "模拟跳转（Ctrl）"); !ok {
		t.Fatal("WorkspaceTree-01 jump button did not update for Ctrl")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "模拟汇总（Ctrl+Shift）"); !ok {
		t.Fatal("WorkspaceTree-01 peek button did not update for Ctrl+Shift")
	}
	if !tt.HasText("按住 Ctrl 或 Ctrl+Shift") {
		t.Fatal("WorkspaceTree-01 hint did not reflect updated modifiers")
	}
	if s.NavSettings.Form.JumpModifier.Peek() != "alt" || s.NavSettings.Form.WorktreePeekModifier.Peek() != "alt-shift" {
		t.Fatal("WorkspaceTree-01 modifier changes leaked into WorkspaceTree-02")
	}
}

func TestProjectNavigationSettingsNarrowPinnedAndResizeDegradation(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/WorkspaceTree-02")
	tt := newGalleryTester(t, s.View, 720, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	d := &s.NavSettings.Form

	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, navSettingsCopy("zh-Hans", "NarrowModeLabel")); !ok {
		t.Fatal("expected narrow pinned stage mode switch at 720x860")
	}
	// Verify PinnedStage stays pinned in narrow mode (not unpinned flow fallback).
	if !tt.HasText("已 Pin") {
		t.Fatal("narrow preview did not stay pinned at 720x860")
	}
	treeBefore, ok := tt.AccessByRole(ui.RoleTree, navWorkbenchCopy("zh-Hans", "Name"))
	if !ok || treeBefore.Offscreen {
		t.Fatalf("narrow WorkspaceTree missing or offscreen: ok=%v offscreen=%v", ok, treeBefore.Offscreen)
	}

	// Scroll settings to the bottom and verify pinned preview stays visible onscreen.
	if maxY := d.SettingsUI.settingsScroll.MaxY(); maxY > 0 {
		d.SettingsUI.settingsScroll.ScrollTo(0, maxY)
		tt.Frame()
	}
	treeAfter, ok := tt.AccessByRole(ui.RoleTree, navWorkbenchCopy("zh-Hans", "Name"))
	if !ok || treeAfter.Offscreen || treeAfter.Bounds.Y != treeBefore.Bounds.Y {
		t.Fatalf("narrow pinned preview scrolled offscreen: before=%+v after=%+v offscreen=%v",
			treeBefore.Bounds, treeAfter.Bounds, treeAfter.Offscreen)
	}
	if ctrlOpt, ok := tt.AccessByRole(ui.RoleRadio, "Ctrl"); !ok || ctrlOpt.Offscreen {
		t.Fatalf("bottom settings control unreachable in narrow pinned stage: ok=%v offscreen=%v", ok, ctrlOpt.Offscreen)
	}

	// Switch narrow preview between Tree and Effect while preserving collapsed tree state.
	d.Projects[1].Expanded = false
	d.Filter.Invalidate()
	tt.Frame()
	detailRadio, ok := tt.AccessByRole(ui.RoleRadio, navSettingsCopy("zh-Hans", "NarrowModeDetail"))
	if !ok {
		t.Fatal("missing narrow detail preview toggle")
	}
	tt.ClickAt(detailRadio.Bounds.Center())
	tt.Frame()
	if d.SettingsUI.narrowViewMode.Peek() != "detail" {
		t.Fatal("clicking narrow detail toggle did not switch preview mode")
	}
	treeRadio, ok := tt.AccessByRole(ui.RoleRadio, navSettingsCopy("zh-Hans", "NarrowModeTree"))
	if !ok {
		t.Fatal("missing narrow tree preview toggle")
	}
	tt.ClickAt(treeRadio.Bounds.Center())
	tt.Frame()
	if d.Projects[1].Expanded {
		t.Fatal("toggling narrow preview modes lost WorkspaceTree collapsed state")
	}

	// Resize up to wide (1240x925) and back to narrow (520x780) cleanly without losing edits.
	d.DotSemantics.Set("minimal")
	tt.Resize(1240, 925)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, navSettingsCopy("zh-Hans", "NarrowModeLabel")); ok {
		t.Fatal("resizing from narrow to 1240x925 stayed in narrow mode instead of wide two-column layout")
	}
	secHier, okH := tt.AccessByRole(ui.RoleGroup, navSettingsCopy("zh-Hans", "SecHierarchyTitle"))
	wideTree, okWT := tt.AccessByRole(ui.RoleTree, navWorkbenchCopy("zh-Hans", "Name"))
	if !okH || !okWT || secHier.Bounds.X+secHier.Bounds.W > wideTree.Bounds.X {
		t.Fatalf("wide split geometry invalid after resize: sec=%+v tree=%+v", secHier.Bounds, wideTree.Bounds)
	}
	if d.DotSemantics.Peek() != "minimal" || d.Projects[1].Expanded {
		t.Fatal("resizing to wide lost user preferences or tree state")
	}
	tt.Resize(520, 780)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, navSettingsCopy("zh-Hans", "NarrowModeLabel")); !ok {
		t.Fatal("resizing to 520x780 did not degrade cleanly to narrow stage")
	}
	if treeSmall, ok := tt.AccessByRole(ui.RoleTree, navWorkbenchCopy("zh-Hans", "Name")); !ok || treeSmall.Bounds.X+treeSmall.Bounds.W > 520 {
		t.Fatalf("narrow tree overflowed 520px viewport: ok=%v bounds=%+v", ok, treeSmall.Bounds)
	}
}

func TestProjectNavigationSettingsThemesReducedMotionAndNoLeaks(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/WorkspaceTree-02")
	var post func(func())
	tt := newGalleryTester(t, func() { post = ui.Current().Post; s.View() }, 1240, 925, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	d := &s.NavSettings.Form

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		post(func() {
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode, ReduceMotion: true}))
		})
		tt.Frame()
		if tree, ok := tt.AccessByRole(ui.RoleTree, navWorkbenchCopy("zh-Hans", "Name")); !ok || tree.Offscreen {
			t.Fatalf("live WorkspaceTree missing under theme mode %v: ok=%v offscreen=%v", mode, ok, tree.Offscreen)
		}
	}

	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText(navSettingsCopy("en", "SecSpotlightTitle")) || !strings.Contains(d.summaryLine("en"), "Worktree") {
		t.Fatal("English locale did not render WorkspaceTree-02 cleanly")
	}

	// Engage transient hover then navigate away to verify cleanup leaves zero timers or idle frames.
	d.SettingsUI.settingsScroll.ScrollTo(0, d.SettingsUI.settingsScroll.MaxY())
	tt.Frame()
	r, ok := tt.AccessByRole(ui.RoleSwitch, navSettingsCopy("en", "JumpTitle"))
	if !ok || r.Offscreen {
		t.Fatal("missing visible jump switch")
	}
	tt.MoveTo(r.Bounds.Center())
	tt.Frame()
	if !d.extraJumpPreviewActive() || d.SettingsUI.hoveredTopic.Peek() != navTopicJumpEnabled {
		t.Fatal("expected active hover before leaving the page")
	}
	post(func() { s.RestoreBrowserLocation("#components/Sidebar-10") })
	tt.Frame()
	tt.Advance(time.Second)
	if d.HoverScope.Open() || d.SettingsUI.hoveredTopic.Peek() != navTopicOverview || d.SettingsUI.focusedTopic.Peek() != navTopicOverview {
		t.Fatal("navigating away from WorkspaceTree-02 leaked hover or focus state")
	}
	if tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("unmounted WorkspaceTree-02 left timers (%d) or requested idle frames (%v)", tt.Timers(), tt.FrameRequested())
	}
}

func TestWorkspaceViewMenuLeavesHoverPreferencesEnabled(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/WorkspaceTree-02")
	tt := newGalleryTester(t, s.View, 1280, 2200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	mustClick(t, tt, "View and filter")
	if !s.NavSettings.Form.Filter.ViewMenuOpen {
		t.Fatal("preview view menu did not open")
	}
	if warm, ok := tt.AccessByRole(ui.RoleRadioGroup, navHoverCopy("en", "WarmLabel")); !ok || warm.Disabled {
		t.Fatalf("hover delay controls missing or disabled with view menu open: %v", warm)
	}
}
