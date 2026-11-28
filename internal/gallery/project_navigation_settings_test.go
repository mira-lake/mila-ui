package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filter"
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

	// Structured filter via ui/filter hides non-CLI rows without jumping SelectedID.
	s.NavWorkbench.Form.FilterConditions = []filter.Condition{
		{ID: "rt", Field: "runtime", Operator: "eq", Values: []string{"cli"}},
	}
	tt.Frame()
	if !tt.HasText(navWorkbenchCopy("zh-Hans", "SessCLI")) || tt.HasText(navWorkbenchCopy("zh-Hans", "SessRouting")) {
		t.Fatal("structured runtime=cli filter did not narrow session rows")
	}
	if s.NavWorkbench.Form.SelectedID != "wb-sess-routing" {
		t.Fatalf("structured filter auto-jumped SelectedID to %q", s.NavWorkbench.Form.SelectedID)
	}
	s.NavWorkbench.Form.clearFilters()
	tt.Frame()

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

	// Quick display popover opens from top bar gear/sliders icon and exposes Sort + ShowWorktrees.
	dispBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "TopDisplayAction"))
	if !ok {
		t.Fatal("missing top-bar display settings button")
	}
	tt.ClickAt(dispBtn.Bounds.X+dispBtn.Bounds.W/2, dispBtn.Bounds.Y+dispBtn.Bounds.H/2)
	tt.Advance(200 * time.Millisecond)
	if !s.NavWorkbench.Form.SettingsPopoverOpen || !tt.HasText(navWorkbenchCopy("zh-Hans", "QuickPopoverTitle")) {
		t.Fatal("clicking display settings button did not open quick popover")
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
		if m.mode == theme.AppearanceDark {
			// Capture right-click WorktreeActionMenu directly inside ProjectNavigation-04
			if wtBox, ok := tt4.Find("feat/session-nav"); ok {
				tt4.RightClickAt(wtBox.X+wtBox.W/2, wtBox.Y+wtBox.H/2)
				tt4.Advance(200 * time.Millisecond)
				savePNG(tt4, "nav04-dark-wt-menu.png")
				tt4.Key(0, ui.KeyEscape)
				tt4.Frame()
			}
			// Capture active top-bar search + structured filter
			s4.NavWorkbench.Form.SearchOpen = true
			s4.NavWorkbench.Form.FilterOpen = true
			s4.NavWorkbench.Form.FilterConditions = []filter.Condition{
				{ID: "st", Field: "status", Operator: "eq", Values: []string{"running"}},
			}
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
