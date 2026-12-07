package workbench

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNavStateRestoreMatchesWorktreeByIDBeforeBranchName(t *testing.T) {
	var d navState
	d.init("en")
	d.projects = []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "repo", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{ID: "wt-1", Branch: "main", Node: "usw1", Expanded: true},
				{
					ID: "wt-2", Branch: "main", Node: "sfo3", Expanded: true,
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
	s.nav.selectID("wb-wt-ui-main")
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
	s.b1.wtLastOwner["wb-wt-ui-main"] = "wb-sess-contrast"
	s.nav.selectID("wb-sess-contrast")
	s.syncB1View("zh-Hans")
	s.retireB1Session("wb-sess-contrast")
	if _, ok := s.b1.sessions["wb-sess-contrast"]; ok {
		t.Fatal("expected wb-sess-contrast bucket deleted on retire")
	}
	if _, ok := s.b1.viewActiveTab["session:wb-sess-contrast"]; ok {
		t.Fatal("expected viewActiveTab entry deleted on retire")
	}
	if s.b1.wtLastOwner["wb-wt-ui-main"] == "wb-sess-contrast" {
		t.Fatal("expected wtLastOwner cleared for retired session")
	}
	if s.b1.activeViewKey != "" {
		t.Fatalf("activeViewKey = %q, want empty after retiring active view", s.b1.activeViewKey)
	}

	// Removing clean worktree returns removed=true and retires worktree view state + its live sessions.
	s.nav.selectID("wb-wt-ui-empty")
	s.syncB1View("zh-Hans")
	createdID := s.nav.createSessionInWorktree("zh-Hans", "wb-proj-ui", "wb-wt-ui-empty", false)
	if s.nav.selectedID != "wb-wt-ui-empty" {
		t.Fatalf("creating session with selectCreated=false changed selectedID to %q", s.nav.selectedID)
	}
	wt := s.nav.findWorktreeByID("wb-wt-ui-empty")
	wt.Sessions[0].Status.Tone = ""
	s.syncB1View("zh-Hans")
	if _, ok := s.b1.sessions[createdID]; !ok {
		t.Fatal("expected session bucket seeded for created worktree session")
	}
	removed, sessIDs := s.nav.removeWorktreeByID("wb-wt-ui-empty")
	if !removed || len(sessIDs) != 1 || sessIDs[0] != createdID {
		t.Fatalf("removeWorktreeByID = (%v, %v), want (true, [%s])", removed, sessIDs, createdID)
	}
	s.retireB1Worktree("wb-wt-ui-empty", sessIDs)
	if _, ok := s.b1.viewActiveTab["wt:wb-wt-ui-empty"]; ok {
		t.Fatal("expected wt:wb-wt-ui-empty viewActiveTab deleted after removal")
	}
	if _, ok := s.b1.wtLastOwner["wb-wt-ui-empty"]; ok {
		t.Fatal("expected wb-wt-ui-empty wtLastOwner deleted after removal")
	}
	if _, ok := s.b1.sessions[createdID]; ok {
		t.Fatal("expected live session bucket deleted with removed worktree")
	}
}

func TestB1SharedFileDirtyDraftIsolationAndReorderAnchorClamp(t *testing.T) {
	s := New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		s.View(c, Host{Chrome: ChromeWindows})
	}, 1440, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Session A (wb-sess-review) and Session B (wb-sess-cli) both open README.md and view.go.
	s.nav.selectID("wb-sess-review")
	s.openFileInB1Tab("en", "README.md")
	tt.Frame()
	s.openFileInB1Tab("en", "internal/review/view.go")
	tt.Frame()

	s.nav.selectID("wb-sess-cli")
	s.openFileInB1Tab("en", "README.md")
	tt.Frame()
	s.openFileInB1Tab("en", "internal/review/view.go")
	tt.Frame()

	tabAMD := s.findB1Tab("file:wb-sess-review:README.md")
	tabBMD := s.findB1Tab("file:wb-sess-cli:README.md")
	tabACode := s.findB1Tab("file:wb-sess-review:internal/review/view.go")
	tabBCode := s.findB1Tab("file:wb-sess-cli:internal/review/view.go")
	if tabAMD == nil || tabBMD == nil || tabACode == nil || tabBCode == nil {
		t.Fatal("expected all 4 shared file tabs created with distinct owner-encoded IDs")
	}

	// Make Session B's README.md dirty while keeping Session B's view.go clean.
	docB := tabBMD.fileView.Markdown.Document()
	docB.SetSelection(0, 0)
	docB.InsertText("UNSAVED_B ")
	if !tabBMD.fileView.Markdown.Dirty() {
		t.Fatal("expected Session B README.md dirty after edit")
	}

	// Session A saves new revisions of both README.md and view.go.
	s.c1.saveFile("README.md", "# Saved By Session A\n")
	s.c1.saveFile("internal/review/view.go", "package review // saved by A\n")

	// Render Session B's dirty README.md: unsaved draft MUST be preserved!
	s.setViewActiveTab("session:wb-sess-cli", tabBMD.id)
	tt.Frame()
	if got := tabBMD.fileView.Markdown.Markdown(); got == "# Saved By Session A\n" || !tabBMD.fileView.Markdown.Dirty() {
		t.Fatalf("dirty README.md draft in Session B was overwritten: dirty=%v content=%q", tabBMD.fileView.Markdown.Dirty(), got)
	}
	// Render Session B's clean view.go: MUST auto-reload to Session A's saved revision!
	s.setViewActiveTab("session:wb-sess-cli", tabBCode.id)
	tt.Frame()
	if got := tabBCode.fileView.Code.Buffer.String(); got != "package review // saved by A\n" {
		t.Fatalf("clean view.go in Session B did not auto-reload: got %q", got)
	}

	// Render Session A's clean README.md: auto-reloads to rev 2.
	s.nav.selectID("wb-sess-review")
	tt.Frame()
	s.setViewActiveTab("session:wb-sess-review", tabAMD.id)
	tt.Frame()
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
	allowed := map[string]bool{"": true, "usw1": true, "L-PC": true, "sfo3": true}
	for _, p := range d.projects {
		for _, w := range p.Worktrees {
			if !allowed[w.Node] {
				t.Fatalf("unexpected worktree node code %q on %s/%s", w.Node, p.ID, w.ID)
			}
			if meta := d.ensureWorktreeMeta(w); !allowed[meta.node] {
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
	// Newly created fallback worktree without Node defaults to usw1.
	if got := d.ensureWorktreeMeta(sidebar.WorkspaceWorktree{ID: "tmp-wt", Branch: "feat/x"}).node; got != "usw1" {
		t.Fatalf("default fallback worktree node = %q, want usw1", got)
	}
}

func TestSetActiveB1TabClosesImageViewerLightbox(t *testing.T) {
	s := New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		s.View(c, Host{Chrome: ChromeWindows})
	}, 1440, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	s.openFileInB1Tab("zh-Hans", "assets/diagram.svg")
	tt.Frame()
	openLightbox := func(label string) {
		t.Helper()
		thumbBtn, ok := tt.AccessByRole(ui.RoleButton, "放大查看：diagram.svg")
		if !ok {
			t.Fatalf("%s: missing thumbnail button for diagram.svg", label)
		}
		tt.ClickAt(thumbBtn.Bounds.X+thumbBtn.Bounds.W/2, thumbBtn.Bounds.Y+thumbBtn.Bounds.H/2)
		tt.Frame()
		if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); !open {
			t.Fatalf("%s: expected diagram.svg lightbox dialog to open", label)
		}
	}

	// 1. Programmatic same-scope tab switch closes the image tab's lightbox.
	openLightbox("programmatic")
	s.openFileInB1Tab("zh-Hans", "README.md")
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox remained open after programmatic switch in the same scope")
	}
	s.openFileInB1Tab("zh-Hans", "assets/diagram.svg")
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox auto-reopened after returning from programmatic switch")
	}

	// 2. Direct viewActiveTab mutation between frames closes lightbox cleanly.
	openLightbox("between-frame-tab-switch")
	s.b1.viewActiveTab[s.b1.activeViewKey] = "sess:wb-sess-shell"
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox remained open after between-frame tab switch")
	}
	s.b1.viewActiveTab[s.b1.activeViewKey] = "file:wb-sess-shell:assets/diagram.svg"
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox auto-reopened after returning from between-frame tab switch")
	}

	// 3. Cross-view switch closes the previous view's active image tab lightbox.
	openLightbox("cross-view")
	s.nav.selectID("wb-sess-contrast")
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox remained open after cross-view switch")
	}
	s.nav.selectID("wb-sess-shell")
	tt.Frame()
	s.openFileInB1Tab("zh-Hans", "assets/diagram.svg")
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox auto-reopened after returning from cross-view switch")
	}
}
