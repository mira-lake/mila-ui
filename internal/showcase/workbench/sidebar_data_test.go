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
				{ID: "wt-1", Branch: "main", Node: "node-a", Expanded: true},
				{
					ID: "wt-2", Branch: "main", Node: "node-b", Expanded: true,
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

func TestRetireB1ScopeDeletesEntryAndClearsActiveKey(t *testing.T) {
	s := New()
	defer s.Close()
	s.nav.init("zh-Hans")

	s.nav.selectID("wb-sess-contrast")
	s.syncB1Scope("zh-Hans")
	if _, ok := s.b1.scopes["session:wb-sess-contrast"]; !ok {
		t.Fatal("expected session:wb-sess-contrast scope seeded")
	}

	s.retireB1Scope("session:wb-sess-contrast")
	if _, ok := s.b1.scopes["session:wb-sess-contrast"]; ok {
		t.Fatal("expected session:wb-sess-contrast scope deleted on retire")
	}
	if s.b1.activeScopeKey != "" {
		t.Fatalf("activeScopeKey = %q, want empty after retiring active scope", s.b1.activeScopeKey)
	}

	// Removing clean worktree returns removed=true and lists its sessions so caller can retire scopes.
	s.nav.createSessionInTarget("zh-Hans", "wb-proj-ui", "wb-wt-ui-empty")
	createdID := s.nav.selectedID
	// Mark created session idle so removeWorktreeByID allows deletion.
	wt := s.nav.findWorktreeByID("wb-wt-ui-empty")
	wt.Sessions[0].Status.Tone = ""
	s.syncB1Scope("zh-Hans")
	if _, ok := s.b1.scopes["wt:wb-wt-ui-empty"]; !ok {
		t.Fatal("expected wt:wb-wt-ui-empty scope seeded")
	}
	removed, sessIDs := s.nav.removeWorktreeByID("wb-wt-ui-empty")
	if !removed || len(sessIDs) != 1 || sessIDs[0] != createdID {
		t.Fatalf("removeWorktreeByID = (%v, %v), want (true, [%s])", removed, sessIDs, createdID)
	}
	s.retireB1Scope("wt:wb-wt-ui-empty")
	for _, sid := range sessIDs {
		s.retireB1Scope("session:" + sid)
	}
	if _, ok := s.b1.scopes["wt:wb-wt-ui-empty"]; ok {
		t.Fatal("expected wt:wb-wt-ui-empty deleted after worktree removal")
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

	// 2. Direct &sc.activeTabID mutation (as performed by tabs.Tabs OnClick between frames) closes lightbox.
	openLightbox("between-frame-tab-switch")
	sc := s.b1.scopes[s.b1.activeScopeKey]
	sc.activeTabID = "sess:wb-sess-shell"
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox remained open after between-frame tab switch")
	}
	sc.activeTabID = "file:assets/diagram.svg"
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox auto-reopened after returning from between-frame tab switch")
	}

	// 3. Cross-scope switch closes the previous scope's active image tab lightbox.
	openLightbox("cross-scope")
	s.nav.selectID("wb-sess-contrast")
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox remained open after cross-scope switch")
	}
	s.nav.selectID("wb-sess-shell")
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "diagram.svg"); open {
		t.Fatal("lightbox auto-reopened after returning from cross-scope switch")
	}
}
