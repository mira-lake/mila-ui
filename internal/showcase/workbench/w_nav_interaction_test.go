package workbench

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
	"github.com/mira-lake/mila-ui/x/quotapool"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestBotListLeavesWorkspaceNavigationReachable(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	tt, _ := mountNavWorkspace(t, s, theme.AppearanceDark, "en")
	for range 29 {
		if err := tt.Click("New bot"); err != nil {
			t.Fatal(err)
		}
	}
	for _, height := range []float32{860, 600} {
		tt.Resize(1440, height)
		tt.Frame()
		tt.Frame()
		tree, ok := tt.Find("Projects and sessions")
		footer, found := tt.Find("Archived")
		if !ok || !found || min(tree.H, footer.Y-tree.Y) < 120 || footer.Y+footer.H > height {
			t.Fatalf("height %.0f: project tree %+v or footer %+v squeezed out by bots", height, tree, footer)
		}
	}
	last, ok := tt.Find("Bot 32")
	if !ok || last.Empty() {
		t.Fatal("missing latest bot")
	}
	tt.Scroll(last.Center(), 0, -1600)
	tt.Frame()
	if first, ok := tt.Find("Bot 1"); !ok || first.Empty() || tt.HasText("Bot 32") {
		t.Fatal("the bot list did not scroll independently and release distant rows")
	}
	if err := tt.Click("Cross-review and regression check"); err != nil {
		t.Fatal(err)
	}
	if s.nav.selectedID != "wb-sess-review" {
		t.Fatal("workspace tree no longer receives input")
	}
}

func TestNavPaletteKeepsSearchAcrossCatalogChanges(t *testing.T) {
	var d navState
	d.init("en")
	t.Cleanup(d.close)
	p := commandpalette.NewState()
	p.Open.Set(true)
	changed := ui.NewSignal[uint64](0)
	notify := func() { bumpRev(changed) }
	var post func(func())
	var choices []string
	reads := 0
	tt := newWorkbenchTester(t, func() {
		post = ui.Current().Post
		d.renderPalette("en", p, func() {
			changed.Get()
			reads++
		}, func(id string) { choices = append(choices, id) })
	}, 800, 640)
	tt.Frame()
	tab, ok := tt.AccessByRole(ui.RoleTab, "Sessions")
	if !ok {
		t.Fatal("missing session scope")
	}
	tt.ClickAt(tab.Bounds.Center())
	tt.Compose("OLED", 4)
	tt.Key(0, ui.KeyEnter)
	tt.Type("OLED")
	tt.Frame()
	if len(choices) != 0 || p.Query.Peek() != "OLED" || p.Scope.Peek() != wbScopeSessions || !tt.HasText("OLED contrast verification") {
		t.Fatalf("unexpected candidate commit: choices=%v, query=%q, scope=%q, texts=%v", choices, p.Query.Peek(), p.Scope.Peek(), tt.Texts())
	}
	if reads != 1 {
		t.Fatalf("query and scope rebuilt the catalog %d times", reads)
	}
	post(func() {
		d.archiveSessionByID("en", "wb-sess-contrast")
		d.findWorktree(navParentKey{"wb-proj-ui", "wb-wt-ui-scroll"}).Sessions[0].Title = "OLED preview"
		notify()
	})
	tt.Frame()
	if !tt.Focused("Search workspace") || !tt.HasText("OLED preview") || tt.HasText("OLED contrast verification") {
		t.Fatalf("catalog or focus out of date: %v", tt.Texts())
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if p.Query.Peek() != "" {
		t.Fatalf("lost search undo history: %q", p.Query.Peek())
	}
	tt.Type("OLED")
	tt.Key(0, ui.KeyEnter)
	if p.Open.Peek() || len(choices) != 1 || choices[0] != "sess:wb-sess-clip" {
		t.Fatalf("expected the new match exactly once, got %v", choices)
	}
}

func TestNavBotButtonsRespectPointerOwnership(t *testing.T) {
	var d navState
	d.init("en")
	t.Cleanup(d.close)
	disabled, mounted := ui.NewSignal(false), ui.NewSignal(true)
	tt := newWorkbenchTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
		ui.Column().Disabled(disabled).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Show(mounted, func() { d.renderSidebarBotSection("en") })
		})
	}, 320, 320)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	from, ok := tt.Find("Bot")
	if !ok {
		t.Fatal("missing disclosure")
	}
	to, ok := tt.Find("New bot")
	if !ok {
		t.Fatal("missing add button")
	}
	for _, b := range []int{1, 2} {
		tt.PressButton(from.Center(), 0, 1)
		tt.PressButton(to.Center(), b, 1)
		tt.ReleaseButton(to.Center(), 0)
		tt.ReleaseButton(to.Center(), b)
		if d.botsCollapsed || len(d.bots) != 3 {
			t.Fatalf("button %d stole the press", b)
		}
	}
	tt.ClickAt(from.Center())
	if !d.botsCollapsed || tt.HasText("Bot 1") {
		t.Fatal("collapse failed")
	}
	tt.Press(to.Center(), 0)
	disabled.Set(true)
	tt.Release(to.Center())
	if len(d.bots) != 3 {
		t.Fatal("ancestor disabled mid-press")
	}
	disabled.Set(false)
	tt.Frame()
	tt.ClickAt(to.Center())
	if d.botsCollapsed || !tt.HasText("Bot 4") {
		t.Fatal("add failed to expand the list")
	}
	tt.Key(0, ui.KeyEnter)
	if len(d.bots) != 5 {
		t.Fatal("keyboard activation missed")
	}
	tt.ClickAt(from.Center())
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	mounted.Set(false)
	tt.Frame()
	tt.Frame()
	if workbenchPending(tt) {
		t.Fatal("motion survived unmount")
	}
}

func TestNavQuotaIndependentDeadlines(t *testing.T) {
	var refresh quotaRefreshState
	var rail quotapool.RailState
	pools := []quotapool.Pool{{ID: "first", Label: "First"}, {ID: "second", Label: "Second"}}
	mounted := ui.NewSignal(true)
	var read func() []quotapool.Pool
	tt := newWorkbenchTester(t, func() {
		ui.Show(mounted, func() {
			read = refresh.bind("en", pools)
			quotapool.Rail(&rail, read, quotapool.RailOptions{
				PoolSize: railQuotaPoolSize, Variant: quotapool.VariantSubmergedLogo,
				OnRefresh: func(pool quotapool.Pool) { refresh.start(pool.ID) },
			})
		})
	}, 640, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	start := func(label string) {
		t.Helper()
		item, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing button %q", label)
		}
		tt.ClickAt(item.Bounds.Center())
		tt.Frame()
	}
	start("First")
	tt.Advance(200 * time.Millisecond)
	start("Second")
	tt.Advance(200 * time.Millisecond)
	start("First")
	tt.Advance(480 * time.Millisecond)
	if got := read(); !got[0].Refreshing || got[1].Refreshing || got[1].Updated != "Updated just now" {
		t.Fatalf("independent refreshes = %+v", got)
	}
	tt.Advance(200 * time.Millisecond)
	if got := read(); got[0].Updated != "Updated just now" || got[0].Refreshing || pools[0].Updated != "" {
		t.Fatalf("finished refreshes = %+v", got)
	}
	start("Refresh quota")
	if !read()[0].Refreshing {
		t.Fatal("manual refresh did not start")
	}
	mounted.Set(false)
	if n := tt.Timers(); n != 0 {
		t.Fatalf("%d timers after removing quota rail", n)
	}
}

func TestNavSessionActionsWithSameWorktreeID(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	d := &s.nav
	d.init("en")
	d.projects = nil
	for _, id := range []string{"first", "second"} {
		d.projects = append(d.projects, sidebar.WorkspaceProject{
			ID: id, Label: id, Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{{
				ID: "main", Branch: id + "-main", Expanded: true,
				Sessions: []sidebar.WorkspaceSession{{ID: id + "-session", Title: id + " task"}},
			}},
		})
	}
	tt := newWorkbenchTester(t, func() {
		list := ui.NewMemo(func() *navListing {
			s.observeWorkspace()
			return d.listing()
		})
		ui.Column().Style(style.Width(320), style.Height(style.Fill)).Children(func() {
			d.renderWorkspaceTree(list, s.navTreeActions("en", list), s.workspaceChanged)
		})
	}, 960, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	for _, id := range []string{"second", "first"} {
		key := navParentKey{id, "main"}
		if !d.jumpToWorktree(key.worktreeViewKey()) {
			t.Fatalf("missing workspace %s", id)
		}
		s.workspaceChanged()
		tt.Frame()
		tt.Frame()
		for _, project := range []string{"first", "second"} {
			row, ok := tt.AccessByRole(ui.RoleTreeItem, project+"-main")
			if !ok || row.Selected != (project == id) {
				t.Fatalf("selected %s, worktree in %s: present=%v selected=%v", id, project, ok, row.Selected)
			}
		}
	}
	for _, id := range []string{"second", "first"} {
		name, title := id+"-session", id+" task"
		row, ok := tt.Find(title)
		if !ok {
			t.Fatalf("missing %q", title)
		}
		tt.ClickAt(row.Center())
		tt.Frame()
		if d.selectedID != name {
			t.Fatalf("selected %q for %q", d.selectedID, title)
		}
		tt.RightClickAt(row.Center())
		tt.Advance(200 * time.Millisecond)
		if !d.sessionMenus[name].IsContextOpen() {
			t.Fatalf("missing menu for %q", name)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		tt.MoveTo(row.Center())
		tt.Frame()
		if err := tt.Click("Archive · " + title); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if d.archives[name].Phase() != undobutton.Pending {
			t.Fatalf("wrong archive target for %q", name)
		}
		if err := tt.Click("Undo · " + title); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
}

func TestNavRowOverlaysUseCurrentSessionAndWorktree(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	d := &s.nav
	d.init("en")
	notify := s.workspaceChanged
	var post func(func())
	tt := newWorkbenchTester(t, func() {
		post = ui.Current().Post
		list := ui.NewMemo(func() *navListing {
			s.observeWorkspace()
			return d.listing()
		})
		ui.Column().Style(style.Width(320), style.Height(style.Fill)).Children(func() {
			d.renderWorkspaceTree(list, sidebar.WorkspaceTreeOptions{
				OnWorktreeRow: func(p sidebar.WorkspaceProject, w sidebar.WorkspaceWorktree, row ui.Element) {
					s.worktreeRow(row, list, navParentKey{p.ID, w.ID})
				},
				OnSessionRow: func(p sidebar.WorkspaceProject, wt *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) {
					wtID := ""
					if wt != nil {
						wtID = wt.ID
					}
					d.sessionRow(row, list, p.ID, wtID, sess.ID, func(current sidebar.WorkspaceSession, action sidebar.SessionMenuActionID) {
						d.handleSessionAction(d.locale, p.ID, wtID, current, action)
						notify()
					})
				},
			}, notify)
		})
	}, 960, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	const branch = "feat/nav-bar"
	row, ok := tt.Find(branch)
	if !ok {
		t.Fatal("missing worktree")
	}
	tt.MoveTo(row.Center())
	tt.Advance(500 * time.Millisecond)
	if d.hoverScope.ActiveID() != "wb-wt-ui-nav" || !tt.HasText("4 uncommitted") {
		t.Fatalf("worktree hover missing, active=%q, texts=%v", d.hoverScope.ActiveID(), tt.Texts())
	}
	tt.RightClickAt(row.Center())
	tt.Advance(200 * time.Millisecond)
	if d.hoverScope.IsOpen() {
		t.Errorf("hover survived opening the row menu, active=%q, menu=%v, texts=%v", d.hoverScope.ActiveID(), d.worktreeMenus[navParentKey{"wb-proj-ui", "wb-wt-ui-nav"}].IsContextOpen(), tt.Texts())
	}
	if item, ok := tt.AccessByRole(ui.RoleMenuItem, "View changes"); !ok || item.Disabled {
		t.Fatalf("unexpected diff action, present=%v disabled=%v", ok, item.Disabled)
	}
	post(func() {
		d.reorderWorktree("wb-proj-ui", "wb-wt-ui-nav", 2)
		d.worktreeMeta[navParentKey{"wb-proj-ui", "wb-wt-ui-nav"}].path = "updated"
		notify()
	})
	tt.Frame()
	item, ok := tt.AccessByRole(ui.RoleMenuItem, "Copy path")
	if !ok || item.Disabled {
		t.Fatalf("copy unavailable: %v", tt.Texts())
	}
	tt.ClickAt(item.Bounds.Center())
	tt.Frame()
	if tt.Clipboard() != "updated" {
		t.Fatalf("copied %q after reorder", tt.Clipboard())
	}

	const title = "OLED contrast verification"
	sess, found := tt.Find(title)
	if !found {
		t.Fatal("missing session")
	}
	tt.RightClickAt(sess.Center())
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click("Release runtime resources"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.RightClickAt(sess.Center())
	tt.Advance(200 * time.Millisecond)
	target := &d.findWorktree(navParentKey{"wb-proj-ui", "wb-wt-ui-main"}).Sessions[1]
	if target.ID != "wb-sess-contrast" || target.Status.Tone != session.Hibernated {
		t.Fatal("release did not hibernate the target session")
	}
	if err := tt.Click("Resume session"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if target.Status.Tone != session.Running {
		t.Fatal("resume did not wake the target session")
	}
	tt.RightClickAt(sess.Center())
	tt.Advance(200 * time.Millisecond)
	post(d.dismissTransient)
	tt.Frame()
	if tt.HasText("Resume session") {
		t.Fatal("session menu still open")
	}
	tt.MoveTo(sess.Center())
	tt.Frame()
	if err := tt.Click("Archive · " + title); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if d.archives["wb-sess-contrast"].Phase() != undobutton.Pending {
		t.Fatal("context menu intercepted the archive action")
	}
	if err := tt.Click("Undo · " + title); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if d.archives["wb-sess-contrast"].Phase() != undobutton.Idle {
		t.Fatal("archive was not cancelled")
	}
}

func TestNavJumpRetainsScrollAndReselects(t *testing.T) {
	var d navState
	d.init("en")
	t.Cleanup(d.close)
	changed := ui.NewSignal[uint64](0)
	notify := func() { bumpRev(changed) }
	var post func(func())
	tt := newWorkbenchTester(t, func() {
		post = ui.Current().Post
		list := ui.NewMemo(func() *navListing {
			changed.Get()
			return d.listing()
		})
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			d.renderWorkspaceTree(list, sidebar.WorkspaceTreeOptions{}, notify)
		})
	}, 320, 200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()
	d.prefs.AttentionOnly = true
	post(d.notifyPrefsChange)
	tt.Frame()
	post(func() { d.jumpToSession("wb-sess-clip"); notify() })
	tt.Frame()
	if d.selectedID != "wb-sess-clip" || d.prefs.AttentionOnly || !d.findWorktree(navParentKey{"wb-proj-ui", "wb-wt-ui-scroll"}).Expanded {
		t.Fatal("session jump did not reveal the folded worktree")
	}
	tt.Frame()
	if d.scroll.Y() <= 0 {
		t.Fatal("jump did not scroll to the session")
	}
	gen, seq := d.selectGen, d.revealSeq
	d.jumpToSession("wb-sess-clip")
	if d.selectGen != gen+1 || d.revealSeq != seq+1 {
		t.Fatal("reselect was ignored")
	}
	if !d.jumpToWorktree("wt:wb-proj-code/wb-wt-code-main") {
		t.Fatal("missing second project")
	}
	post(notify)
	tt.Frame()
	tt.Frame()
	offset := d.scroll.Y()
	if d.selectedID != "wb-wt-code-main" || offset <= 0 {
		t.Fatalf("selected %q at %v", d.selectedID, offset)
	}
	tt.Scroll(ui.Point{X: 100, Y: 90}, 0, -240)
	tt.Frame()
	if d.scroll.Y() >= offset {
		t.Fatalf("did not scroll up from %v: %v", offset, d.scroll.Y())
	}
	offset = d.scroll.Y()
	d.prefs.SectionCollapsed = true
	post(d.notifyPrefsChange)
	tt.Frame()
	d.prefs.SectionCollapsed = false
	post(d.notifyPrefsChange)
	tt.Frame()
	tt.Frame()
	if d.scroll.Y() != offset {
		t.Fatalf("scroll changed on remount from %v to %v", offset, d.scroll.Y())
	}
}

func TestNavMenuTargetsOriginalRow(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	tt, _ := mountNavWorkspace(t, s, theme.AppearanceDark, "en")
	open := func(title string) {
		t.Helper()
		for _, row := range tt.AccessAll() {
			if row.Role == ui.RoleTreeItem && strings.HasPrefix(row.Name, title+" · ") {
				tt.RightClickAt(row.Bounds.Center())
				tt.Advance(200 * time.Millisecond)
				return
			}
		}
		t.Fatalf("missing tree row %q", title)
	}
	click := func(label string) {
		t.Helper()
		item, ok := tt.AccessByRole(ui.RoleMenuItem, label)
		if !ok || item.Disabled {
			t.Fatalf("missing enabled menu item %q", label)
		}
		tt.ClickAt(item.Bounds.Center())
		tt.Frame()
	}
	const title = "OLED contrast verification"
	open(title)
	if !tt.HasText("Gemini · studio-app") || !tt.HasText("/queue") || tt.HasText("codex queue") {
		t.Fatal("unexpected provider for the Gemini session")
	}
	click("Rename")
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Rename"); !ok || s.nav.selectedID != "wb-sess-shell" {
		t.Fatal("command feedback missing or selection changed")
	}
	open("feat/nav-bar")
	click("View changes")
	if !s.nav.selectedWorktree("wb-proj-ui", "wb-wt-ui-nav") || s.c1Panel != c1PanelChanges || s.panels().location.parent.worktreeID != "wb-wt-ui-nav" {
		t.Fatal("changes did not follow the targeted checkout")
	}
	open(title)
	click("Session details")
	if s.nav.selectedID != "wb-sess-contrast" || s.c1Panel != c1PanelThreadInfo || s.panels().location.parent.worktreeID != "wb-wt-ui-main" {
		t.Fatal("details did not follow the targeted session")
	}
}
