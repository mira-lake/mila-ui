package workbench

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestNavStateRestoreMatchesWorktreeByIDBeforeBranchName(t *testing.T) {
	var d navState
	d.init("en")
	d.projects = []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "repo", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{ID: "wt-1", Branch: "main", Node: "node-west", Expanded: true},
				{
					ID: "wt-2", Branch: "main", Node: "node-east", Expanded: true,
					Sessions: []sidebar.WorkspaceSession{{ID: "s-target", Title: "Secondary main session"}},
				},
			},
		},
	}
	d.archivedRecords = nil
	d.archivedVersion++

	// Archive from wt-2 and restore: must return to wt-2, not the earlier wt-1 sharing branch "main".
	d.archiveSessionByID("en", "s-target")
	d.restoreArchivedSessions([]string{"s-target"})
	if len(d.projects[0].Worktrees[0].Sessions) != 0 {
		t.Fatalf("wt-1 unexpectedly received session restored from wt-2: %+v", d.projects[0].Worktrees[0].Sessions)
	}
	if len(d.projects[0].Worktrees[1].Sessions) != 1 || d.projects[0].Worktrees[1].Sessions[0].ID != "s-target" {
		t.Fatalf("wt-2 sessions = %+v, want [s-target]", d.projects[0].Worktrees[1].Sessions)
	}

	// Archive again, remove wt-2, then restore: must recreate wt-2 by ID instead of stealing wt-1.
	d.archiveSessionByID("en", "s-target")
	d.projects[0].Worktrees = d.projects[0].Worktrees[:1]
	d.restoreArchivedSessions([]string{"s-target"})
	if len(d.projects[0].Worktrees[0].Sessions) != 0 {
		t.Fatalf("wt-1 stole session whose original worktree wt-2 was deleted: %+v", d.projects[0].Worktrees[0].Sessions)
	}
	if len(d.projects[0].Worktrees) != 2 || d.projects[0].Worktrees[1].ID != "wt-2" || len(d.projects[0].Worktrees[1].Sessions) != 1 {
		t.Fatalf("expected recreated wt-2 with s-target, got %+v", d.projects[0].Worktrees)
	}
}

func TestNavStateBatchRestoreAndArchivePreserveOrderAndReveal(t *testing.T) {
	var d navState
	d.init("en")
	d.projects = []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "repo", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wt-1", Branch: "main", Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "existing", Title: "Existing"},
					},
				},
			},
		},
	}
	d.archivedRecords = []archivedSessionRecord{
		{
			entry:   sidebar.ArchivedSession{ID: "a1", Title: "First archived", ProjectID: "p1", ProjectLabel: "repo", WorktreeID: "wt-1", Worktree: "main"},
			session: sidebar.WorkspaceSession{ID: "a1", Title: "First archived"},
		},
		{
			entry:   sidebar.ArchivedSession{ID: "a2", Title: "Second archived", ProjectID: "p1", ProjectLabel: "repo", WorktreeID: "wt-1", Worktree: "main"},
			session: sidebar.WorkspaceSession{ID: "a2", Title: "Second archived"},
		},
		{
			entry:   sidebar.ArchivedSession{ID: "a3", Title: "Third archived", ProjectID: "p1", ProjectLabel: "repo", WorktreeID: "wt-1", Worktree: "main"},
			session: sidebar.WorkspaceSession{ID: "a3", Title: "Third archived"},
		},
	}
	d.archivedVersion++

	d.restoreArchivedSessions([]string{"a1", "a2", "a3"})
	gotIDs := make([]string, 0, len(d.projects[0].Worktrees[0].Sessions))
	for _, s := range d.projects[0].Worktrees[0].Sessions {
		gotIDs = append(gotIDs, s.ID)
	}
	wantIDs := []string{"a3", "a2", "a1", "existing"}
	if !slices.Equal(gotIDs, wantIDs) {
		t.Fatalf("batch restore order = %v, want %v", gotIDs, wantIDs)
	}
	if d.revealID != "a3" {
		t.Fatalf("revealID = %q, want a3", d.revealID)
	}

	// Settling multiple archived sessions in one frame preserves reverse-prepend newest-first order.
	d.archived["a3"] = true
	d.archived["a2"] = true
	d.pruneSettledArchives("en")
	entries := d.archivedEntries()
	if len(entries) != 2 || entries[0].ID != "a2" || entries[1].ID != "a3" {
		t.Fatalf("batch pruned archived order = %+v, want [a2, a3]", entries)
	}
}

func TestNavStateRelabelBuiltinsTranslatesNewlyArchivedBuiltinsAndPreservesCustom(t *testing.T) {
	var d navState
	d.init("zh-Hans")

	// Create a user session and archive both a built-in session and the user session.
	d.createSessionInTarget("zh-Hans", "wb-proj-ui", "wb-wt-ui-main")
	customID := d.selectedID
	customTitle := d.projects[0].Worktrees[0].Sessions[0].Title

	d.archiveSessionByID("zh-Hans", "wb-sess-contrast")
	d.archiveSessionByID("zh-Hans", customID)

	// Switch locale to English: newly archived built-in translates, user session stays unchanged.
	d.init("en")
	var gotBuiltin, gotCustom string
	for _, e := range d.archivedEntries() {
		switch e.ID {
		case "wb-sess-contrast":
			gotBuiltin = e.Title
		case customID:
			gotCustom = e.Title
		}
	}
	if gotBuiltin != "OLED contrast verification" {
		t.Fatalf("archived built-in title after locale switch = %q, want %q", gotBuiltin, "OLED contrast verification")
	}
	if gotCustom != customTitle {
		t.Fatalf("archived custom session title changed across locale switch: got %q, want %q", gotCustom, customTitle)
	}

	// Restoring the built-in session carries the translated English title back into the tree.
	d.restoreArchivedSessions([]string{"wb-sess-contrast"})
	found := ""
	for _, s := range d.projects[0].Worktrees[0].Sessions {
		if s.ID == "wb-sess-contrast" {
			found = s.Title
			break
		}
	}
	if found != "OLED contrast verification" {
		t.Fatalf("restored built-in session title = %q, want %q", found, "OLED contrast verification")
	}
}

func TestRetireB1SessionAndWorktreeLifecycle(t *testing.T) {
	s := New()
	defer s.Close()
	s.nav.init("zh-Hans")

	// Seed Session bucket with a child file tab and recentlyClosed entry.
	s.nav.selectID("wb-sess-contrast")
	s.openFileInB1Tab("zh-Hans", "README.md")
	s.openFileInB1Tab("zh-Hans", "docs/review.md")
	projected, ctx, _ := s.syncB1View("zh-Hans")
	s.closeB1Tab(ctx, projected, "file:wb-sess-contrast:docs/review.md")
	if bk := s.b1.sessions["wb-sess-contrast"]; bk == nil || len(bk.children) != 1 || len(bk.recentlyClosed) != 1 {
		t.Fatalf("expected seeded bucket with 1 child and 1 closed entry, got %+v", bk)
	}

	// Archiving hides the session's tabs from live views while keeping its bucket stashed for Restore.
	s.nav.archiveSessionByID("zh-Hans", "wb-sess-contrast")
	if s.b1.sessions["wb-sess-contrast"] == nil {
		t.Fatal("archiving should stash session bucket for undo/restore, not retire it")
	}
	s.nav.selectWorktree(navParentKey{"wb-proj-ui", "wb-wt-ui-main"})
	unionTabs, unionCtx, _ := s.syncB1View("zh-Hans")
	for _, tab := range unionTabs {
		if tab.ownerSessionID == "wb-sess-contrast" {
			t.Fatalf("archived session tab %q leaked into live worktree union view", tab.id)
		}
	}
	if recent := s.recentlyClosedEntries(unionCtx, map[string]string{}); len(recent) != 0 {
		t.Fatalf("archived session recentlyClosed leaked into live union view: %+v", recent)
	}

	// Restoring recovers the stashed child tab and recentlyClosed entry cleanly.
	s.nav.restoreArchivedSessions([]string{"wb-sess-contrast"})
	unionTabs, unionCtx, _ = s.syncB1View("zh-Hans")
	foundRestoredFile := false
	for _, tab := range unionTabs {
		if tab.id == "file:wb-sess-contrast:README.md" {
			foundRestoredFile = true
			break
		}
	}
	if !foundRestoredFile {
		t.Fatal("restoring archived session did not recover its stashed file tab")
	}
	if recent := s.recentlyClosedEntries(unionCtx, map[string]string{"wb-sess-contrast": "OLED"}); len(recent) != 1 || recent[0].ID != "file:wb-sess-contrast:docs/review.md" {
		t.Fatalf("restored recentlyClosed = %+v, want [file:wb-sess-contrast:docs/review.md]", recent)
	}

	// Permanent deletion retires the bucket and cleans viewActiveTab & wtLastOwner.
	s.b1.wtLastOwner[navParentKey{"wb-proj-ui", "wb-wt-ui-main"}] = "wb-sess-contrast"
	s.nav.selectID("wb-sess-contrast")
	s.syncB1View("zh-Hans")
	s.retireB1Session("wb-sess-contrast")
	if _, ok := s.b1.sessions["wb-sess-contrast"]; ok {
		t.Fatal("expected wb-sess-contrast bucket deleted on retire")
	}
	if _, ok := s.b1.viewActiveTab["session:wb-sess-contrast"]; ok {
		t.Fatal("expected viewActiveTab entry deleted on retire")
	}
	if s.b1.wtLastOwner[navParentKey{"wb-proj-ui", "wb-wt-ui-main"}] == "wb-sess-contrast" {
		t.Fatal("expected wtLastOwner cleared for retired session")
	}
	if s.b1.activeViewKey != "" {
		t.Fatalf("activeViewKey = %q, want empty after retiring active view", s.b1.activeViewKey)
	}

	// Removing a clean worktree retires its view state and live sessions.
	s.nav.selectWorktree(navParentKey{"wb-proj-ui", "wb-wt-ui-empty"})
	s.syncB1View("zh-Hans")
	createdID := s.nav.createSessionInWorktree("zh-Hans", "wb-proj-ui", "wb-wt-ui-empty", false)
	if s.nav.selectedID != "wb-wt-ui-empty" {
		t.Fatalf("creating session with selectCreated=false changed selectedID to %q", s.nav.selectedID)
	}
	wt := s.nav.findWorktree(navParentKey{"wb-proj-ui", "wb-wt-ui-empty"})
	wt.Sessions[0].Status.Tone = ""
	s.syncB1View("zh-Hans")
	if _, ok := s.b1.sessions[createdID]; !ok {
		t.Fatal("expected session bucket seeded for created worktree session")
	}
	key := navParentKey{"wb-proj-ui", "wb-wt-ui-empty"}
	s.handleWorktreeAction(key, sidebar.WorktreeActionRemove)
	if s.nav.findWorktree(key) != nil || s.checkouts[key] != nil {
		t.Fatal("clean worktree or its checkout survived removal")
	}
	if _, ok := s.b1.viewActiveTab["wt:wb-proj-ui/wb-wt-ui-empty"]; ok {
		t.Fatal("expected wt:wb-proj-ui/wb-wt-ui-empty viewActiveTab deleted after removal")
	}
	if _, ok := s.b1.wtLastOwner[navParentKey{"wb-proj-ui", "wb-wt-ui-empty"}]; ok {
		t.Fatal("expected wb-wt-ui-empty wtLastOwner deleted after removal")
	}
	if _, ok := s.b1.sessions[createdID]; ok {
		t.Fatal("expected live session bucket deleted with removed worktree")
	}
}

func TestWorktreeRemovalKeepsDraftsAndStashes(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	tt, step := mountNavWorkspace(t, s, theme.AppearanceLight, "en")
	key := navParentKey{"wb-proj-ui", "wb-wt-ui-empty"}
	step(func() { s.handleWorktreeAction(key, sidebar.WorktreeActionOpenWorkspace) })
	p := s.checkouts[key]
	if p == nil || s.panels() != p {
		t.Fatal("sandbox checkout did not open")
	}
	row, ok := tt.Find("chore/sandbox")
	if !ok {
		t.Fatal("missing sandbox worktree")
	}
	tt.RightClickAt(row.Center())
	tt.Frame()
	checkMenu := func(disabled bool) {
		t.Helper()
		item, ok := tt.AccessByRole(ui.RoleMenuItem, "Hold to remove")
		if !ok || item.Disabled != disabled {
			t.Fatalf("remove item present=%v disabled=%v, want disabled=%v", ok, item.Disabled, disabled)
		}
	}
	checkMenu(false)
	const path = "README.md"
	step(func() { p.editInspectorFile(path, func() string { return "unsaved" }) })
	checkMenu(true)
	remove := func() { s.handleWorktreeAction(key, sidebar.WorktreeActionRemove) }
	step(remove)
	if s.checkouts[key] != p || !p.hasFileDraft(path) {
		t.Fatal("a late remove discarded an inspector draft")
	}
	step(func() { p.editInspectorFile(path, nil) })
	checkMenu(false)
	step(func() {
		p.saveFile(path, "saved")
		p.gitAction("stash")
	})
	checkMenu(true)
	step(remove)
	if s.checkouts[key] != p || len(p.worktree.stashes) != 1 || len(p.changeFiles()) != 0 {
		t.Fatal("removal lost a stash on a clean worktree")
	}
	step(func() {
		p.gitAction("stash-pop")
		if p.files[path].content != "saved" {
			t.Fatal("stash did not restore the saved file")
		}
		p.gitAction("discard")
	})
	checkMenu(false)
	step(remove)
	if s.checkouts[key] != nil || s.nav.findWorktree(key) != nil {
		t.Fatal("removal stayed blocked after clearing edits")
	}
}

// Run programmatic changes on the same window turn as UI events.
func mountNavWorkspace(t *testing.T, s *State, mode theme.AppearanceMode, locale string) (*ui.Tester, func(func())) {
	t.Helper()
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
	var post func(func())
	tt := newWorkbenchTester(t, func() {
		post = ui.Current().Post
		theme.AdoptAppearance(app)
		s.View(Host{Chrome: ChromeWindows})
	}, 1440, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale(locale)
	tt.Frame()
	tt.Frame()
	return tt, func(change func()) {
		post(change)
		tt.Frame()
	}
}

func TestB1SharedFileDirtyDraftIsolationAndReorderAnchorClamp(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)

	_, step := mountNavWorkspace(t, s, theme.AppearanceLight, "en")
	change := func(fn func()) {
		step(func() {
			fn()
			s.workspaceChanged()
		})
	}

	// Session A (wb-sess-review) and Session B (wb-sess-cli) both open README.md and view.go.
	change(func() {
		s.nav.selectID("wb-sess-review")
		s.openFileInB1Tab("en", "README.md")
	})
	change(func() { s.openFileInB1Tab("en", "internal/review/view.go") })

	change(func() {
		s.nav.selectID("wb-sess-cli")
		s.openFileInB1Tab("en", "README.md")
	})
	change(func() { s.openFileInB1Tab("en", "internal/review/view.go") })

	tabAMD := s.findB1Tab("file:wb-sess-review:README.md")
	tabBMD := s.findB1Tab("file:wb-sess-cli:README.md")
	tabACode := s.findB1Tab("file:wb-sess-review:internal/review/view.go")
	tabBCode := s.findB1Tab("file:wb-sess-cli:internal/review/view.go")
	if tabAMD == nil || tabBMD == nil || tabACode == nil || tabBCode == nil {
		t.Fatal("expected all 4 shared file tabs created with distinct owner-encoded IDs")
	}

	// Make Session B's README.md dirty while keeping Session B's view.go clean.
	docB := tabBMD.fileView.Markdown.Document()
	step(func() {
		docB.SetSelection(0, 0)
		docB.InsertText("UNSAVED_B ")
	})
	if !tabBMD.fileView.Markdown.Dirty() {
		t.Fatal("expected Session B README.md dirty after edit")
	}

	// Session A saves new revisions of both README.md and view.go.
	step(func() {
		s.panels().saveFile("README.md", "# Saved By Session A\n")
		s.panels().saveFile("internal/review/view.go", "package review // saved by A\n")
	})

	// Render Session B's dirty README.md: unsaved draft MUST be preserved!
	change(func() { s.setViewActiveTab("session:wb-sess-cli", tabBMD.id) })
	if got := tabBMD.fileView.Markdown.Markdown(); got == "# Saved By Session A\n" || !tabBMD.fileView.Markdown.Dirty() {
		t.Fatalf("dirty README.md draft in Session B was overwritten: dirty=%v content=%q", tabBMD.fileView.Markdown.Dirty(), got)
	}
	// Render Session B's clean view.go: MUST auto-reload to Session A's saved revision!
	change(func() { s.setViewActiveTab("session:wb-sess-cli", tabBCode.id) })
	if got := tabBCode.fileView.Code.Buffer.String(); got != "package review // saved by A\n" {
		t.Fatalf("clean view.go in Session B did not auto-reload: got %q", got)
	}

	// Render Session A's clean README.md: auto-reloads to rev 2.
	change(func() { s.nav.selectID("wb-sess-review") })
	change(func() { s.setViewActiveTab("session:wb-sess-review", tabAMD.id) })
	if got := tabAMD.fileView.Markdown.Markdown(); got != "# Saved By Session A\n" {
		t.Fatalf("clean README.md in Session A did not auto-reload: got %q", got)
	}

	// Reordering in Session view clamps anchor at slot 0 and reorders only child tabs.
	bk := s.b1.sessions["wb-sess-review"]
	s.moveB1SessionTab(bk, bk.anchor.id, 2)
	if bk.anchor.id != "sess:wb-sess-review" || bk.children[0].id != tabAMD.id {
		t.Fatal("anchor tab moved out of slot 0")
	}
	s.moveB1SessionTab(bk, tabACode.id, 0) // attempting to move to index 0 clamps to index 1 (children[0])
	if bk.children[0].id != tabACode.id || bk.children[1].id != tabAMD.id {
		t.Fatalf("clamped child reorder gave [%s, %s], want [%s, %s]", bk.children[0].id, bk.children[1].id, tabACode.id, tabAMD.id)
	}
}

func TestNavStateNodeCodesAreFourCharsAndExcludeLegacy(t *testing.T) {
	var d navState
	d.init("en")
	d.createProject("en")
	allowed := map[string]bool{"": true, "node-west": true, "workstation-a": true, "node-east": true}
	for _, p := range d.projects {
		for _, w := range p.Worktrees {
			if !allowed[w.Node] {
				t.Fatalf("unexpected worktree node code %q on %s/%s", w.Node, p.ID, w.ID)
			}
			if meta := d.ensureWorktreeMeta(p.ID, w); !allowed[meta.node] {
				t.Fatalf("unexpected worktree meta node code %q on %s", meta.node, w.ID)
			}
			for _, sess := range w.Sessions {
				sm := d.ensureSessionMeta("en", sess, &w)
				for _, f := range sm.fields {
					if f.Label == "Node" && !allowed[f.Value] {
						t.Fatalf("unexpected session meta node code %q on %s", f.Value, sess.ID)
					}
				}
			}
		}
	}
	for _, rec := range d.archivedEntries() {
		if !allowed[rec.Node] {
			t.Fatalf("unexpected archived node code %q on %s", rec.Node, rec.ID)
		}
	}
	// Newly created fallback worktree without Node defaults to node-west.
	if got := d.ensureWorktreeMeta("tmp-project", sidebar.WorkspaceWorktree{ID: "tmp-wt", Branch: "feat/x"}).node; got != "node-west" {
		t.Fatalf("default fallback worktree node = %q, want node-west", got)
	}
}

func TestSetActiveB1TabClosesImageViewerLightbox(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)

	tt, step := mountNavWorkspace(t, s, theme.AppearanceLight, "zh-Hans")
	change := func(fn func()) {
		step(func() {
			fn()
			s.workspaceChanged()
		})
	}

	change(func() { s.openFileInB1Tab("zh-Hans", "assets/diagram.svg") })
	openLightbox := func(label string) {
		t.Helper()
		thumbBtn, ok := tt.AccessByRole(ui.RoleButton, "放大查看：diagram.svg")
		if !ok {
			t.Fatalf("%s: missing thumbnail button for diagram.svg", label)
		}
		tt.ClickAt(ui.Point{X: thumbBtn.Bounds.X + thumbBtn.Bounds.W/2, Y: thumbBtn.Bounds.Y + thumbBtn.Bounds.H/2})
		tt.Frame()
		if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); !open {
			t.Fatalf("%s: expected diagram.svg lightbox dialog to open", label)
		}
	}

	// 1. Programmatic same-scope tab switch closes the image tab's lightbox.
	openLightbox("programmatic")
	change(func() { s.openFileInB1Tab("zh-Hans", "README.md") })
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox remained open after programmatic switch in the same scope")
	}
	change(func() { s.openFileInB1Tab("zh-Hans", "assets/diagram.svg") })
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox auto-reopened after returning from programmatic switch")
	}

	// 2. Direct viewActiveTab mutation between frames closes lightbox cleanly.
	openLightbox("between-frame-tab-switch")
	change(func() { s.b1.viewActiveTab[s.b1.activeViewKey] = "sess:wb-sess-shell" })
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox remained open after between-frame tab switch")
	}
	change(func() { s.b1.viewActiveTab[s.b1.activeViewKey] = "file:wb-sess-shell:assets/diagram.svg" })
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox auto-reopened after returning from between-frame tab switch")
	}

	// 3. Cross-view switch closes the previous view's active image tab lightbox.
	openLightbox("cross-view")
	change(func() { s.nav.selectID("wb-sess-contrast") })
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox remained open after cross-view switch")
	}
	change(func() { s.nav.selectID("wb-sess-shell") })
	change(func() { s.openFileInB1Tab("zh-Hans", "assets/diagram.svg") })
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox auto-reopened after returning from cross-view switch")
	}
}

func TestNavStateAutoSortSessionReorderMaterializesDisplayedOrder(t *testing.T) {
	sessionIDs := func(sessions []sidebar.WorkspaceSession) []string {
		out := make([]string, len(sessions))
		for i, s := range sessions {
			out[i] = s.ID
		}
		return out
	}

	makeProjects := func() ([]sidebar.WorkspaceProject, *bool, *bool) {
		projOpen := true
		wtOpen := true
		return []sidebar.WorkspaceProject{
			{
				ID: "p-git", Label: "git-repo", Open: &projOpen,
				Worktrees: []sidebar.WorkspaceWorktree{
					{
						ID: "wt-1", Branch: "main", Primary: true, Open: &wtOpen,
						Sessions: []sidebar.WorkspaceSession{
							{ID: "s-c", Title: "Charlie", Status: sidebar.SessionStatus{Tone: session.Error}},
							{ID: "s-b", Title: "Bravo", Status: sidebar.SessionStatus{Tone: session.Running}},
							{ID: "s-a", Title: "Alpha", Status: sidebar.SessionStatus{Tone: session.Idle}},
						},
					},
					{
						ID: "wt-2", Branch: "feat/other", Expanded: true,
						Sessions: []sidebar.WorkspaceSession{
							{ID: "s-z", Title: "Zulu", Status: sidebar.SessionStatus{Tone: session.Waiting}},
							{ID: "s-y", Title: "Yankee", Status: sidebar.SessionStatus{Tone: session.Idle}},
						},
					},
				},
			},
			{
				ID: "p-notes", Label: "notes", Expanded: true,
				Sessions: []sidebar.WorkspaceSession{
					{ID: "s-n2", Title: "Note Two", Status: sidebar.SessionStatus{Tone: session.Running}},
					{ID: "s-n1", Title: "Note One", Status: sidebar.SessionStatus{Tone: session.Hibernated}},
				},
			},
		}, &projOpen, &wtOpen
	}

	cases := []struct {
		name        string
		sortMode    string
		firstTitle  string
		secondTitle string
		thirdTitle  string
		wantWT1     []string
		wantWT2     []string
		wantNotes   []string
	}{
		{
			name:        "name-sort",
			sortMode:    sidebar.WorkspaceSortName,
			firstTitle:  "Alpha",
			secondTitle: "Bravo",
			thirdTitle:  "Charlie",
			wantWT1:     []string{"s-b", "s-a", "s-c"},
			wantWT2:     []string{"s-y", "s-z"},
			wantNotes:   []string{"s-n1", "s-n2"},
		},
		{
			name:        "status-sort",
			sortMode:    sidebar.WorkspaceSortStatus,
			firstTitle:  "Charlie",
			secondTitle: "Bravo",
			thirdTitle:  "Alpha",
			wantWT1:     []string{"s-b", "s-c", "s-a"},
			wantWT2:     []string{"s-z", "s-y"},
			wantNotes:   []string{"s-n2", "s-n1"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Verify both direct navState transition and live workbench pointer drag.
			s := New()
			t.Cleanup(s.Close)
			s.nav.init("en")
			projs, projOpen, wtOpen := makeProjects()
			s.nav.projects = projs
			s.nav.selectedID = "s-a"
			s.nav.prefs.Sort = tc.sortMode

			projPtrBefore := &s.nav.projects[0]
			wtPtrBefore := &s.nav.projects[0].Worktrees[0]

			tt, _ := mountNavWorkspace(t, s, theme.AppearanceLight, "en")

			findRow := func(prefix string) ui.Rect {
				t.Helper()
				for _, info := range tt.AccessAll() {
					if info.Role == ui.RoleTreeItem && strings.HasPrefix(info.Name, prefix) {
						return info.Bounds
					}
				}
				t.Fatalf("missing tree item %q", prefix)
				return ui.Rect{}
			}

			first := findRow(tc.firstTitle)
			second := findRow(tc.secondTitle)
			third := findRow(tc.thirdTitle)
			if !(first.Y < second.Y && second.Y < third.Y) {
				t.Fatalf("expected displayed order %s < %s < %s, got Ys (%.1f, %.1f, %.1f)",
					tc.firstTitle, tc.secondTitle, tc.thirdTitle, first.Y, second.Y, third.Y)
			}

			// Drag displayed index 0 onto displayed index 1 -> expect [second, first, third].
			tt.Press(ui.Point{X: first.X + 40, Y: first.Y + first.H/2}, 0)
			tt.MoveTo(ui.Point{X: first.X + 40, Y: second.Y + second.H/2 + 4})
			tt.Release(ui.Point{X: first.X + 40, Y: second.Y + second.H/2 + 4})
			tt.Frame()

			if s.nav.prefs.Sort != sidebar.WorkspaceSortManual {
				t.Fatalf("sort after drag = %q, want %q", s.nav.prefs.Sort, sidebar.WorkspaceSortManual)
			}
			if &s.nav.projects[0] != projPtrBefore || &s.nav.projects[0].Worktrees[0] != wtPtrBefore {
				t.Fatal("auto-sort materialization replaced project or worktree backing storage")
			}
			if s.nav.projects[0].Open != projOpen || s.nav.projects[0].Worktrees[0].Open != wtOpen {
				t.Fatal("auto-sort materialization lost project or worktree Open pointer identity")
			}
			if got := sessionIDs(s.nav.projects[0].Worktrees[0].Sessions); !slices.Equal(got, tc.wantWT1) {
				t.Fatalf("wt-1 order = %v, want %v", got, tc.wantWT1)
			}
			if got := sessionIDs(s.nav.projects[0].Worktrees[1].Sessions); !slices.Equal(got, tc.wantWT2) {
				t.Fatalf("wt-2 sibling group jumped back: got %v, want %v", got, tc.wantWT2)
			}
			if got := sessionIDs(s.nav.projects[1].Sessions); !slices.Equal(got, tc.wantNotes) {
				t.Fatalf("direct project sibling group jumped back: got %v, want %v", got, tc.wantNotes)
			}
		})
	}
}

func TestNavStatePrefsAndTreeToggleCallbacks(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)

	var prefsEvents []sidebar.WorkspacePrefs
	var projToggles []string
	var wtToggles []string
	s.nav.onPrefsChange = func(p sidebar.WorkspacePrefs) {
		prefsEvents = append(prefsEvents, p)
	}
	s.nav.onProjectToggle = func(projectID string, expanded bool) {
		projToggles = append(projToggles, projectID+":"+boolWord(expanded))
	}
	s.nav.onWorktreeToggle = func(projectID, worktreeID string, expanded bool) {
		wtToggles = append(wtToggles, projectID+"/"+worktreeID+":"+boolWord(expanded))
	}

	tt, step := mountNavWorkspace(t, s, theme.AppearanceDark, "en")

	// Collapsing and expanding the Projects section updates WorkspacePrefs and fires OnPrefsChange.
	if err := tt.Click("Projects"); err != nil {
		t.Fatalf("collapse Projects section: %v", err)
	}
	tt.Frame()
	if !s.nav.prefs.SectionCollapsed || len(prefsEvents) == 0 || !prefsEvents[len(prefsEvents)-1].SectionCollapsed {
		t.Fatalf("section collapse did not persist/notify: collapsed=%v events=%+v", s.nav.prefs.SectionCollapsed, prefsEvents)
	}
	if err := tt.Click("Projects"); err != nil {
		t.Fatalf("expand Projects section: %v", err)
	}
	tt.Frame()
	if s.nav.prefs.SectionCollapsed || prefsEvents[len(prefsEvents)-1].SectionCollapsed {
		t.Fatalf("section expand did not persist/notify: collapsed=%v", s.nav.prefs.SectionCollapsed)
	}

	// Clicking a project row and a worktree row fires OnProjectToggle and OnWorktreeToggle.
	projRow, ok := tt.AccessByRole(ui.RoleTreeItem, "studio-app")
	if !ok {
		t.Fatal("missing studio-app project row")
	}
	tt.ClickAt(ui.Point{X: projRow.Bounds.X + 40, Y: projRow.Bounds.Y + projRow.Bounds.H/2})
	tt.Frame()
	if len(projToggles) != 1 || projToggles[0] != "wb-proj-ui:false" {
		t.Fatalf("projToggles = %v, want [wb-proj-ui:false]", projToggles)
	}
	tt.ClickAt(ui.Point{X: projRow.Bounds.X + 40, Y: projRow.Bounds.Y + projRow.Bounds.H/2})
	tt.Frame()
	if len(projToggles) != 2 || projToggles[1] != "wb-proj-ui:true" {
		t.Fatalf("projToggles after reopen = %v, want [wb-proj-ui:false wb-proj-ui:true]", projToggles)
	}

	wtBox, ok := tt.Find("feat/nav-bar")
	if !ok {
		t.Fatal("missing feat/nav-bar worktree row")
	}
	tt.ClickAt(ui.Point{X: wtBox.X + wtBox.W/2, Y: wtBox.Y + wtBox.H/2})
	tt.Frame()
	if len(wtToggles) != 1 || wtToggles[0] != "wb-proj-ui/wb-wt-ui-nav:false" {
		t.Fatalf("wtToggles = %v, want [wb-proj-ui/wb-wt-ui-nav:false]", wtToggles)
	}

	// View menu toggle updates WorkspacePrefs and notifies OnPrefsChange.
	step(func() {
		s.nav.filter.ViewMenuOpen = true
		s.nav.filter.Invalidate()
	})
	if err := tt.Click("Link reveal highlight"); err != nil {
		t.Fatalf("click Link reveal highlight: %v", err)
	}
	tt.Frame()
	if s.nav.prefs.RevealHighlight() {
		t.Fatalf("DisableReveal did not update prefs: %+v", s.nav.prefs)
	}
	if !prefsEvents[len(prefsEvents)-1].DisableReveal {
		t.Fatalf("OnPrefsChange snapshot missing DisableReveal: %+v", prefsEvents[len(prefsEvents)-1])
	}
}

func boolWord(v bool) string {
	if v {
		return "true"
	}
	return "false"
}
