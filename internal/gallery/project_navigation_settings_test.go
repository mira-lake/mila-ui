package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestProjectNavigationAllProjectsHidden(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-04")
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
	s.RestoreBrowserLocation("#components/ProjectNavigation-04")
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
	entry, ok := LookupCatalogCode("ProjectNavigation-05")
	if !ok || entry.Index != 798 || entry.Legacy || entry.NavigationGroup != "AI 协同与编排" || entry.NavigationModule != "项目与会话导航" {
		t.Fatalf("ProjectNavigation-05 not discoverable: ok=%v entry=%+v", ok, entry)
	}
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-05")
	var post func(func())
	tt := newGalleryTester(t, func() { post = ui.Current().Post; s.View() }, 1280, 2200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	// All five grouped settings sections must mount cleanly.
	for _, key := range []string{
		"SecHierarchyTitle", "SecBadgesTitle", "SecDotsTitle", "SecHoverTitle", "SecSpotlightTitle",
	} {
		title := navSettingsCopy("zh-Hans", key)
		if !tt.HasText(title) {
			t.Fatalf("ProjectNavigation-05 missing section %q", title)
		}
	}
	if !s.NavSettings.Form.isPrefsDefault() {
		t.Fatal("ProjectNavigation-05 did not start at clean defaults")
	}

	// Mutating independent semantic dot settings updates modified counts without touching ProjectNavigation-04 or Module.
	post(func() {
		s.NavSettings.Form.DotSemantics.Set("minimal")
		s.NavSettings.Form.DotSaturation.Set("soft")
	})
	tt.Frame()
	if s.NavSettings.Form.dotsModifiedCount() != 2 || s.NavSettings.Form.isPrefsDefault() {
		t.Fatalf("dotsModifiedCount = %d, want 2", s.NavSettings.Form.dotsModifiedCount())
	}
	if s.NavWorkbench.Form.initialized || s.NavSettings.Module.initialized {
		t.Fatal("ProjectNavigation-05 edits leaked into ProjectNavigation-04 or module state")
	}

	// Reset all button restores every section back to defaults.
	resetBtn, ok := tt.AccessByRole(ui.RoleButton, navSettingsCopy("zh-Hans", "ResetAll"))
	if !ok {
		t.Fatal("missing Reset all button on ProjectNavigation-05")
	}
	tt.ClickAt(ui.Point{X: resetBtn.Bounds.X + resetBtn.Bounds.W/2, Y: resetBtn.Bounds.Y + resetBtn.Bounds.H/2})
	tt.Frame()
	if !s.NavSettings.Form.isPrefsDefault() {
		t.Fatal("Reset all did not restore ProjectNavigation-05 preferences to defaults")
	}
}
