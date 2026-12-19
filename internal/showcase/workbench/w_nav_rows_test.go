package workbench

import (
	"fmt"
	"testing"

	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestNavSessionEntryTracksParentAndID(t *testing.T) {
	rows := make([]sidebar.WorkspaceSession, 10000)
	for i := range rows {
		rows[i] = sidebar.WorkspaceSession{ID: fmt.Sprintf("row-%d", i), Title: "Background"}
	}
	last := len(rows) - 1
	rows[last].Title = "Selected"
	d := navState{projects: []sidebar.WorkspaceProject{
		{ID: "direct", Sessions: []sidebar.WorkspaceSession{{ID: "plain", Title: "Plain"}}},
		{ID: "project", Worktrees: []sidebar.WorkspaceWorktree{{ID: "branch", Sessions: rows}}},
	}}
	direct := navSessionRef{projectID: "direct", id: "plain"}
	ref := navSessionRef{projectID: "project", worktreeID: "branch", id: rows[last].ID}
	list := d.listing()
	if len(list.parents) != 3 {
		t.Fatalf("indexed %d parents", len(list.parents))
	}
	if e := ref.entry(list); e.disabled() || e.session != &rows[last] {
		t.Fatal("missing last session")
	}
	if e := direct.entry(list); e.disabled() || e.session != &d.projects[0].Sessions[0] {
		t.Fatal("missing direct session")
	}
	// Keep the same backing storage and move both the row and its parent.
	rows[3], rows[last] = rows[last], rows[3]
	d.projects[0], d.projects[1] = d.projects[1], d.projects[0]
	d.filter.SearchQuery = "Selected"
	list = d.listing()
	if !list.filtering || len(list.displayed) != 1 {
		t.Fatal("expected a filtered tree")
	}
	if e := ref.entry(list); e.session != &rows[3] || e.disabled() {
		t.Fatal("filtered row resolved to a previous slot")
	}
	if e := direct.entry(list); e.session != &d.projects[1].Sessions[0] {
		t.Fatal("unfiltered parent was lost")
	}
	wt := &d.projects[0].Worktrees[0]
	wt.Sessions = []sidebar.WorkspaceSession{{ID: ref.id, Title: "Updated", Exiting: true}}
	if e := ref.entry(d.listing()); e.session != &wt.Sessions[0] || !e.disabled() {
		t.Fatal("replacement or disabled state was lost")
	}
	wt.Sessions = nil
	d.projects[1].Sessions = append(d.projects[1].Sessions, sidebar.WorkspaceSession{ID: ref.id, Title: "Moved"})
	if e := ref.entry(d.listing()); e.session != nil || !e.disabled() {
		t.Fatal("a retired row targeted a different parent")
	}
	d.hiddenProjects = map[string]bool{"direct": true}
	if e := direct.entry(d.listing()); e.session != nil || !e.disabled() {
		t.Fatal("a hidden parent was still actionable")
	}
}
