package workbench

import (
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/ui/sidebar"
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
