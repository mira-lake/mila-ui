package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestProjectNavigationWorkbenchTopBarSearchFilterAndContextMenus(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-04")
	tt := ui.NewTesterWith(s.View, 1280, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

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
	tt.ClickAt(searchBtn.Bounds.X+searchBtn.Bounds.W/2, searchBtn.Bounds.Y+searchBtn.Bounds.H/2)
	tt.Frame()
	if !s.NavWorkbench.Form.SearchOpen {
		t.Fatal("clicking search button did not open inline search bar")
	}

	// Filter to match the collapsed fix/scroll-clip session only; SelectedID must stay untouched.
	s.NavWorkbench.Form.SearchQuery = "滚动裁剪"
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
	s.NavWorkbench.Form.SearchQuery = ""
	tt.Frame()
	if !tt.HasText(navWorkbenchCopy("zh-Hans", "SessRouting")) {
		t.Fatal("clearing search did not restore full session list")
	}

	// Open the composable view & filter control menu from the top bar.
	viewBtn, ok := tt.AccessByRole(ui.RoleMenuButton, controlMenuCopy("zh-Hans", "TriggerLabel"))
	if !ok {
		t.Fatal("missing top-bar view & filter menu button")
	}
	tt.ClickAt(viewBtn.Bounds.X+viewBtn.Bounds.W/2, viewBtn.Bounds.Y+viewBtn.Bounds.H/2)
	tt.Advance(200 * time.Millisecond)
	if !s.NavWorkbench.Form.ViewMenuOpen {
		t.Fatal("clicking top-bar view & filter button did not open control menu")
	}

	// Toggle inline switches "隐藏休眠项" and "隐藏空工作树": menu stays open,
	// hibernated CLI session & empty chore/sandbox hide immediately without blowing open collapsed worktrees.
	hideHib, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, controlMenuCopy("zh-Hans", "HideHibernated"))
	if !ok {
		t.Fatal("missing HideHibernated inline switch inside top-bar menu")
	}
	tt.ClickAt(hideHib.Bounds.X+hideHib.Bounds.W/2, hideHib.Bounds.Y+hideHib.Bounds.H/2)
	tt.Frame()
	if !s.NavWorkbench.Form.ViewMenuOpen || !s.NavWorkbench.Form.HideHibernated {
		t.Fatalf("HideHibernated switch closed menu or did not toggle: open=%v hide=%v",
			s.NavWorkbench.Form.ViewMenuOpen, s.NavWorkbench.Form.HideHibernated)
	}
	if tt.HasText(navWorkbenchCopy("zh-Hans", "SessCLI")) {
		t.Fatal("HideHibernated did not hide hibernated CLI session")
	}

	hideEmpty, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, navWorkbenchCopy("zh-Hans", "ViewHideEmpty"))
	if !ok {
		t.Fatal("missing ViewHideEmpty inline switch inside top-bar menu")
	}
	tt.ClickAt(hideEmpty.Bounds.X+hideEmpty.Bounds.W/2, hideEmpty.Bounds.Y+hideEmpty.Bounds.H/2)
	tt.Frame()
	if !s.NavWorkbench.Form.ViewMenuOpen || !s.NavWorkbench.Form.HideEmptyWorktrees {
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
	tt.ClickAt(resetBtn.Bounds.X+resetBtn.Bounds.W/2, resetBtn.Bounds.Y+resetBtn.Bounds.H/2)
	tt.Frame()
	if !s.NavWorkbench.Form.ViewMenuOpen || s.NavWorkbench.Form.HideHibernated || s.NavWorkbench.Form.HideEmptyWorktrees {
		t.Fatal("group-header Reset closed menu or failed to restore filters")
	}

	// Hover "项目显隐" -> hide docs-site via eye toggle without closing menu, then click "显示全部".
	projEntry, ok := tt.AccessByRole(ui.RoleMenuItem, navWorkbenchCopy("zh-Hans", "ViewProjects"))
	if !ok {
		t.Fatal("missing Projects visibility submenu entry")
	}
	tt.Move(projEntry.Bounds.X+projEntry.Bounds.W/2, projEntry.Bounds.Y+projEntry.Bounds.H/2)
	tt.Advance(250 * time.Millisecond)
	docsEye, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "docs-site")
	if !ok {
		t.Fatal("missing docs-site visibility toggle inside Projects submenu")
	}
	tt.ClickAt(docsEye.Bounds.X+docsEye.Bounds.W/2, docsEye.Bounds.Y+docsEye.Bounds.H/2)
	tt.Frame()
	if !s.NavWorkbench.Form.ViewMenuOpen || s.NavWorkbench.Form.isProjectVisible("wb-proj-docs") {
		t.Fatal("hiding docs-site closed menu or did not update visibility")
	}
	showAllBtn, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "ShowAll"))
	if !ok {
		t.Fatal("missing ShowAll header action after hiding a project")
	}
	tt.ClickAt(showAllBtn.Bounds.X+showAllBtn.Bounds.W/2, showAllBtn.Bounds.Y+showAllBtn.Bounds.H/2)
	tt.Frame()
	if !s.NavWorkbench.Form.ViewMenuOpen || !s.NavWorkbench.Form.isProjectVisible("wb-proj-docs") {
		t.Fatal("ShowAll closed menu or failed to restore hidden project")
	}

	// Hover "筛选" -> hover "运行类型" -> uncheck Agent to keep only CLI rows without jumping SelectedID.
	filterEntry, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "Filter"))
	if !ok {
		t.Fatal("missing Filter cascading entry")
	}
	tt.Move(filterEntry.Bounds.X+filterEntry.Bounds.W/2, filterEntry.Bounds.Y+filterEntry.Bounds.H/2)
	tt.Advance(250 * time.Millisecond)
	rtFacet, ok := tt.AccessByRole(ui.RoleMenuItem, navWorkbenchCopy("zh-Hans", "FilterRuntime"))
	if !ok {
		t.Fatal("missing Runtime facet inside Filter submenu")
	}
	tt.Move(rtFacet.Bounds.X+rtFacet.Bounds.W/2, rtFacet.Bounds.Y+rtFacet.Bounds.H/2)
	tt.Advance(250 * time.Millisecond)
	agentOpt, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Agent")
	if !ok {
		t.Fatal("missing Agent checkbox inside 3rd-level Runtime submenu")
	}
	tt.ClickAt(agentOpt.Bounds.X+agentOpt.Bounds.W/2, agentOpt.Bounds.Y+agentOpt.Bounds.H/2)
	tt.Frame()
	if !s.NavWorkbench.Form.ViewMenuOpen || s.NavWorkbench.Form.FilterTypeAgent {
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
	if s.NavWorkbench.Form.ViewMenuOpen {
		t.Fatal("Escape did not close view & filter menu")
	}
	clearBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "TopClearFilter"))
	if !ok {
		t.Fatal("active filter summary bar missing 1-click clear button")
	}
	tt.ClickAt(clearBtn.Bounds.X+clearBtn.Bounds.W/2, clearBtn.Bounds.Y+clearBtn.Bounds.H/2)
	tt.Frame()
	if s.NavWorkbench.Form.activeViewFilterCount() != 0 || !tt.HasText(navWorkbenchCopy("zh-Hans", "SessRouting")) {
		t.Fatal("active filter bar clear button did not restore all rows")
	}

	// Reopen menu and invoke one-shot "全部标为已读": clears unread flags and auto-closes menu.
	tt.ClickAt(viewBtn.Bounds.X+viewBtn.Bounds.W/2, viewBtn.Bounds.Y+viewBtn.Bounds.H/2)
	tt.Advance(200 * time.Millisecond)
	markAll, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "ActMarkDone"))
	if !ok {
		t.Fatal("missing Mark all as read one-shot action")
	}
	tt.ClickAt(markAll.Bounds.X+markAll.Bounds.W/2, markAll.Bounds.Y+markAll.Bounds.H/2)
	tt.Frame()
	if s.NavWorkbench.Form.ViewMenuOpen || s.NavWorkbench.Form.hasUnreadSessions() {
		t.Fatalf("Mark all as read did not close menu or clear unread flags: open=%v unread=%v",
			s.NavWorkbench.Form.ViewMenuOpen, s.NavWorkbench.Form.hasUnreadSessions())
	}

	// Right-click a standalone worktree row opens WorktreeActionMenu without changing selection.
	wtBox, ok := tt.Find("feat/session-nav")
	if !ok {
		t.Fatal("missing feat/session-nav row for context menu")
	}
	tt.RightClickAt(wtBox.X+wtBox.W/2, wtBox.Y+wtBox.H/2)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("提交当前改动") || !tt.HasText("交给 AI 收口 / 处理冲突") {
		t.Fatal("right-clicking dirty feat/session-nav worktree did not open WorktreeActionMenu")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// Regression: filtering out running sessions in a clean standalone worktree MUST NOT
	// enable WorktreeActionRemove, and collapsing a matched worktree under search must persist.
	d := &s.NavWorkbench.Form
	d.WorktreeMeta["wb-wt-mila-nav"].DirtyFiles = 0
	d.WorktreeMeta["wb-wt-mila-nav"].UnmergedCommits = 0
	d.FilterTypeAgent = false // hides running wb-sess-routing, leaving only hibernated wb-sess-cli
	tt.Frame()
	if wtFiltered, ok := tt.Find("feat/session-nav"); ok {
		tt.RightClickAt(wtFiltered.X+wtFiltered.W/2, wtFiltered.Y+wtFiltered.H/2)
		tt.Advance(200 * time.Millisecond)
		remItem, okR := tt.AccessByRole(ui.RoleMenuItem, "长按移除工作树")
		if !okR || !remItem.Disabled {
			t.Fatalf("filtered-out running session bypassed WorktreeActionRemove guard: found=%v disabled=%v", okR, remItem.Disabled)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
	}
	// Dispatch revalidation also refuses guarded removal while running sessions exist.
	if d.removeWorktreeByID("zh-Hans", "wb-wt-mila-nav", true) {
		t.Fatal("guarded removeWorktreeByID removed worktree while running session existed")
	}
	// Unmerged commits on clean fix/scroll-clip also block guarded removal.
	d.Projects[0].Worktrees[2].Sessions[0].Status.Tone = "idle"
	if d.removeWorktreeByID("zh-Hans", "wb-wt-mila-clip", true) {
		t.Fatal("guarded removeWorktreeByID removed clean worktree with UnmergedCommits > 0")
	}
	d.clearFilters()

	// Regression: collapsing a matched worktree during search persists across rebuilds and restores on clear.
	d.SearchQuery = "滚动裁剪"
	tt.Frame()
	clipWT, ok := tt.Find("fix/scroll-clip")
	if !ok {
		t.Fatal("missing matched fix/scroll-clip worktree during search")
	}
	tt.ClickAt(clipWT.X+clipWT.W/2, clipWT.Y+clipWT.H/2)
	tt.Frame()
	tt.Frame()
	if tt.HasText(navWorkbenchCopy("zh-Hans", "SessClip")) {
		t.Fatal("collapsing matched worktree during search vanished on next rebuild")
	}
	d.clearFilters()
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
	if !ok || entry.Index != 798 || entry.Legacy || entry.NavigationGroup != "AI 组件" || entry.NavigationModule != "项目与会话导航" {
		t.Fatalf("ProjectNavigation-05 not discoverable: ok=%v entry=%+v", ok, entry)
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-05")
	tt := ui.NewTesterWith(s.View, 1280, 2200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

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
	s.NavSettings.Form.DotSemantics = "focused"
	s.NavSettings.Form.DotSaturation = "soft"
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
	tt.ClickAt(resetBtn.Bounds.X+resetBtn.Bounds.W/2, resetBtn.Bounds.Y+resetBtn.Bounds.H/2)
	tt.Frame()
	if !s.NavSettings.Form.isPrefsDefault() {
		t.Fatal("Reset all did not restore ProjectNavigation-05 preferences to defaults")
	}
}

func TestProjectNavigationBrick3BEvidence(t *testing.T) {
	dir := os.Getenv("MILA_BRICK3B_EVIDENCE")
	if dir == "" {
		return
	}
	for _, m := range []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	} {
		// Capture ProjectNavigation-04 (assembled workbench + top bar + popover/menu)
		s4 := New()
		s4.ComponentsOnly = true
		s4.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}))
		s4.RestoreBrowserLocation("#components/ProjectNavigation-04")
		tt4 := ui.NewTesterWith(s4.View, 1280, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt4.Advance(300 * time.Millisecond)
		savePNG := func(tt *ui.Tester, filename string) {
			f, err := os.Create(filepath.Join(dir, filename))
			if err != nil {
				t.Fatal(err)
			}
			err, cerr := png.Encode(f, tt.Image()), f.Close()
			if err != nil || cerr != nil {
				t.Fatalf("capture %s: %v %v", filename, err, cerr)
			}
		}
		savePNG(tt4, fmt.Sprintf("nav04-%s-default.png", m.name))
		// Capture open top-bar composable view & filter menu across Light, Dark, and OLED Black
		if viewBtn, ok := tt4.AccessByRole(ui.RoleMenuButton, controlMenuCopy("zh-Hans", "TriggerLabel")); ok {
			tt4.ClickAt(viewBtn.Bounds.X+viewBtn.Bounds.W/2, viewBtn.Bounds.Y+viewBtn.Bounds.H/2)
			tt4.Advance(200 * time.Millisecond)
			savePNG(tt4, fmt.Sprintf("nav04-%s-view-menu.png", m.name))
			if m.mode == theme.AppearanceDark {
				if filt, ok := tt4.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "Filter")); ok {
					tt4.Move(filt.Bounds.X+filt.Bounds.W/2, filt.Bounds.Y+filt.Bounds.H/2)
					tt4.Advance(250 * time.Millisecond)
					if st, ok := tt4.AccessByRole(ui.RoleMenuItem, filterCopy("zh-Hans", "filterDemoRunStatus")); ok {
						tt4.Move(st.Bounds.X+st.Bounds.W/2, st.Bounds.Y+st.Bounds.H/2)
						tt4.Advance(250 * time.Millisecond)
						savePNG(tt4, "nav04-dark-filter-cascade.png")
					}
				}
			}
			for range 3 {
				tt4.Key(0, ui.KeyEscape)
				tt4.Frame()
			}
		}
		if m.mode == theme.AppearanceDark {
			// Capture right-click WorktreeActionMenu directly inside ProjectNavigation-04
			if wtBox, ok := tt4.Find("feat/session-nav"); ok {
				tt4.RightClickAt(wtBox.X+wtBox.W/2, wtBox.Y+wtBox.H/2)
				tt4.Advance(200 * time.Millisecond)
				savePNG(tt4, "nav04-dark-wt-menu.png")
				tt4.Key(0, ui.KeyEscape)
				tt4.Frame()
			}
			// Capture active top-bar search + active filter summary strip
			s4.NavWorkbench.Form.SearchOpen = true
			s4.NavWorkbench.Form.HideHibernated = true
			s4.NavWorkbench.Form.HideEmptyWorktrees = true
			tt4.Frame()
			savePNG(tt4, "nav04-dark-filtered.png")
		}
		s4.Close()

		// Capture ProjectNavigation-05 (full settings overview)
		s5 := New()
		s5.ComponentsOnly = true
		s5.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}))
		s5.RestoreBrowserLocation("#components/ProjectNavigation-05")
		tt5 := ui.NewTesterWith(s5.View, 1280, 1900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt5.Advance(300 * time.Millisecond)
		savePNG(tt5, fmt.Sprintf("nav05-%s-overview.png", m.name))
		if m.mode == theme.AppearanceDark {
			s5.NavSettings.Form.DotSemantics = "focused"
			s5.NavSettings.Form.DotSaturation = "soft"
			s5.NavSettings.Form.BadgeTint = 0
			tt5.Frame()
			savePNG(tt5, "nav05-dark-focused-soft.png")
		}
		s5.Close()
	}
}
