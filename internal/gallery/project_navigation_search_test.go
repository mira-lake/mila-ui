package gallery

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestProjectNavigationSearchVirtual(t *testing.T) {
	const locale = "zh-Hans"
	var d navWorkbenchDemo
	t.Cleanup(d.close)
	d.init(locale)
	main := &d.Projects[0].Worktrees[0]
	for i := range 60 {
		id := fmt.Sprintf("session-%d", i)
		main.Sessions = append(main.Sessions, sidebar.WorkspaceSession{ID: id, Title: id})
	}
	tt := newGalleryTester(t, func() {
		renderNavWorkbenchPane(&d, nil, false)
	}, 960, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	search := navWorkbenchCopy(locale, "TopSearchAction")
	if err := tt.Click(search); err != nil {
		t.Fatal(err)
	}
	tt.Type("滚动裁剪")
	tt.Key(ui.Alt, ui.Key1)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	title := navWorkbenchCopy(locale, "SessClip")
	if !tt.Focused(search) {
		t.Fatal("Escape did not restore focus to search")
	}
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleTreeItem && strings.HasPrefix(node.Name, title) && node.Selected && !node.Offscreen {
			return
		}
	}
	t.Fatal("clearing search should reveal the distant selected row")
}

func TestProjectNavigationSearchExit(t *testing.T) {
	const locale = "zh-Hans"
	for _, path := range []string{"clear together", "clear separately", "details", "fallback", "tree focus"} {
		t.Run(path, func(t *testing.T) {
			var d navWorkbenchDemo
			t.Cleanup(d.close)
			d.init(locale)
			d.Projects[0].Worktrees[0].Expanded = false
			if strings.HasPrefix(path, "clear") {
				d.Prefs.SetRuntimeIncluded(sidebar.WorkspaceRuntimeCLI, false)
			}
			var post func(func())
			tt := newGalleryTester(t, func() {
				post = ui.Current().Post
				renderNavWorkbenchPane(&d, nil, false)
			}, 960, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			click := func(key string) {
				t.Helper()
				if err := tt.Click(navWorkbenchCopy(locale, key)); err != nil {
					t.Fatal(err)
				}
			}
			click("TopSearchAction")
			if path == "fallback" {
				tt.Type("mila-ui")
				click("SessAudit")
				post(func() { d.createWorktreeWithSession(locale) })
				tt.Frame()
				post(func() { d.removeSelectedSession(locale) })
				tt.Frame()
				post(d.Filter.ClearSearch)
				tt.Frame()
				if d.SelectedID != "wb-sess-audit" || d.Projects[0].Worktrees[0].Expanded {
					t.Fatalf("fallback to %q must not reopen the earlier search choice", d.SelectedID)
				}
				return
			}
			tt.Type("滚动裁剪")
			if path == "details" {
				p := &d.Projects[0]
				wt := p.Worktrees[2]
				post(func() { d.handleSessionAction(locale, p.ID, wt.ID, wt.Sessions[0], sidebar.SessionActionDetails) })
				tt.Frame()
			} else {
				click("SessClip")
			}
			focused := func() string {
				for _, node := range tt.AccessAll() {
					if node.Focused {
						return node.Name
					}
				}
				return ""
			}
			title := navWorkbenchCopy(locale, "SessClip")
			if path == "tree focus" && !strings.HasPrefix(focused(), title) {
				t.Fatalf("expected session focus before clear, got %q", focused())
			}
			if path != "clear together" {
				post(d.Filter.ClearSearch)
				tt.Frame()
			}
			if strings.HasPrefix(path, "clear") {
				// The search field's clear icon shares the banner's name.
				var r ui.Rect
				for _, node := range tt.AccessAll() {
					if node.Role == ui.RoleButton && node.Name == "清空筛选" && node.Bounds.Y > r.Y {
						r = node.Bounds
					}
				}
				if r.Empty() {
					t.Fatal("missing filter banner")
				}
				tt.ClickAt(r.Center())
				tt.Frame()
				if d.Prefs.ActiveFacetCount() != 0 || d.Filter.SearchQuery != "" {
					t.Fatal("filter banner did not clear search and facets")
				}
			}
			if !d.Projects[0].Worktrees[2].Expanded || !tt.HasText(title) {
				t.Fatal("selected session disappeared when leaving filtered results")
			}
			if path == "tree focus" && !strings.HasPrefix(focused(), title) {
				t.Fatalf("selected session lost tree focus to %q", focused())
			}
		})
	}
}

func TestProjectNavigationSearch(t *testing.T) {
	search := navWorkbenchCopy("zh-Hans", "TopSearchAction")
	for _, tc := range []struct {
		name    string
		query   string
		choices []string
		wantID  string
		remove  bool
		remount bool
	}{
		{name: "cancel", query: "mila-ui", wantID: "wb-sess-routing"},
		{name: "return to original", query: "mila-ui", choices: []string{"SessClip", "SessRouting"}, wantID: "wb-sess-routing"},
		{name: "last choice", query: "mila-ui", choices: []string{"SessAudit", "SessClip"}, wantID: "wb-sess-clip"},
		{name: "revisit before clearing", query: "滚动裁剪", choices: []string{"SessClip"}, wantID: "wb-sess-clip", remount: true},
		{name: "revisit without choosing", query: "mila-ui", wantID: "wb-sess-routing", remount: true},
		{name: "direct session", query: "核对清单", choices: []string{"SessChecklist"}, wantID: "wb-sess-checklist"},
		{name: "removed", query: "滚动裁剪", choices: []string{"SessClip"}, wantID: "wb-sess-clip", remove: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d navWorkbenchDemo
			t.Cleanup(d.close)
			d.init("zh-Hans")
			p := &d.Projects[0]
			p.Expanded, d.Projects[2].Expanded = false, false
			p.Worktrees[0].Expanded, p.Worktrees[1].Expanded = false, false
			var post func(func())
			visible := ui.NewSignal(true)
			tt := newGalleryTester(t, func() {
				post = ui.Current().Post
				ui.Show(visible.Get, func() { renderNavWorkbenchPane(&d, nil, false) })
			}, 960, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			if err := tt.Click(search); err != nil {
				t.Fatal(err)
			}
			tt.Type(tc.query)
			if len(tc.choices) == 0 && !tt.HasText(navWorkbenchCopy("zh-Hans", "SessClip")) {
				t.Fatal("matching session missing under folded parents")
			}
			for _, key := range tc.choices {
				if err := tt.Click(navWorkbenchCopy("zh-Hans", key)); err != nil {
					t.Fatal(err)
				}
			}
			if d.SelectedID != tc.wantID || d.Filter.SearchQuery != tc.query {
				t.Fatalf("selected %q with query %q", d.SelectedID, d.Filter.SearchQuery)
			}
			if p.Expanded || d.Projects[2].Expanded || p.Worktrees[0].Expanded || p.Worktrees[2].Expanded {
				t.Fatal("search changed persistent disclosure before clearing")
			}
			if tc.remount {
				visible.Set(false)
				tt.Frame()
				visible.Set(true)
				tt.Frame()
			}
			if tc.remove {
				post(func() { d.removeSelectedSession("zh-Hans") })
				tt.Frame()
				if d.SelectedID == tc.wantID || len(p.Worktrees[2].Sessions) != 0 {
					t.Fatal("removing the selected result did not select a fallback")
				}
			}
			field, ok := tt.AccessByRole(ui.RoleTextField, search)
			if !ok {
				t.Fatal("missing search field")
			}
			tt.ClickAt(field.Bounds.Center())
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if d.Filter.SearchOpen || !tt.Focused(search) {
				t.Fatal("Escape did not restore the search trigger")
			}
			wantClip := tc.wantID == "wb-sess-clip" && !tc.remove
			wantNotes := tc.wantID == "wb-sess-checklist"
			if p.Expanded != wantClip || p.Worktrees[2].Expanded != wantClip || d.Projects[2].Expanded != wantNotes {
				t.Fatalf("after clear: project=%v clip=%v notes=%v", p.Expanded, p.Worktrees[2].Expanded, d.Projects[2].Expanded)
			}
			if p.Worktrees[0].Expanded || p.Worktrees[1].Expanded || p.Worktrees[3].Expanded || !d.Projects[1].Expanded {
				t.Fatal("unrelated disclosure changed")
			}
		})
	}
}

func TestProjectNavigationSearchKeyboard(t *testing.T) {
	search := navWorkbenchCopy("zh-Hans", "TopSearchAction")
	var d navWorkbenchDemo
	t.Cleanup(d.close)
	tt := newGalleryTester(t, func() { renderNavWorkbenchPane(&d, nil, false) }, 960, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if err := tt.Click(search); err != nil {
		t.Fatal(err)
	}
	tt.Type("滚动裁剪")
	tt.Key(ui.Alt, ui.Key1)
	if d.SelectedID != "wb-sess-clip" || d.Filter.SearchQuery != "滚动裁剪" {
		t.Fatalf("jump selected %q with query %q", d.SelectedID, d.Filter.SearchQuery)
	}
	clearQuery := func() {
		t.Helper()
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Key(0, ui.KeyBackspace)
		tt.Frame()
		field, ok := tt.AccessByRole(ui.RoleTextField, search)
		if d.Filter.SearchQuery != "" || !ok || !field.Focused {
			t.Fatalf("cleared query %q, focused=%v", d.Filter.SearchQuery, field.Focused)
		}
	}
	clearQuery()
	if !d.Projects[0].Worktrees[2].Expanded || !tt.HasText(navWorkbenchCopy("zh-Hans", "SessClip")) {
		t.Fatal("keyboard selection hidden after clear")
	}
	if err := tt.Click(navWorkbenchCopy("zh-Hans", "SessAudit")); err != nil {
		t.Fatal(err)
	}
	if d.SelectedID != "wb-sess-audit" {
		t.Fatal("could not leave search result")
	}
	if err := tt.Click(navWorkbenchCopy("zh-Hans", "SessClip")); err != nil {
		t.Fatal(err)
	}
	if d.SelectedID != "wb-sess-clip" {
		t.Fatal("could not return to search result")
	}
	if err := tt.Click("fix/scroll-clip"); err != nil {
		t.Fatal(err)
	}
	if d.Projects[0].Worktrees[2].Expanded {
		t.Fatal("worktree did not collapse")
	}
	field, _ := tt.AccessByRole(ui.RoleTextField, search)
	tt.ClickAt(field.Bounds.Center())
	tt.Type("滚动")
	if d.Filter.SearchQuery != "滚动" || !tt.HasText(navWorkbenchCopy("zh-Hans", "SessClip")) {
		t.Fatal("second search did not reveal the folded session")
	}
	clearQuery()
	if d.Projects[0].Worktrees[2].Expanded {
		t.Fatal("later search reopened a manually collapsed worktree")
	}
}
