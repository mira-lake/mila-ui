package workbench

import (
	"fmt"
	"testing"

	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestNavSessionParentsAreScopedToProject(t *testing.T) {
	d := navState{projects: []sidebar.WorkspaceProject{
		{ID: "main", Sessions: []sidebar.WorkspaceSession{{ID: "direct"}}},
		{ID: "one", Worktrees: []sidebar.WorkspaceWorktree{
			{ID: "main", Sessions: []sidebar.WorkspaceSession{{ID: "first", Title: "Selected"}}},
		}},
		{ID: "two", Worktrees: []sidebar.WorkspaceWorktree{
			{ID: "main", Disabled: true, Sessions: []sidebar.WorkspaceSession{{ID: "second"}}},
		}},
	}}
	d.filter.SearchQuery = "Selected"
	list := d.listing()
	for _, test := range []struct {
		project, tree, id string
		disabled          bool
	}{
		{"main", "", "direct", false},
		{"one", "main", "first", false},
		{"two", "main", "second", true},
	} {
		ref := navSessionRef{projectID: test.project, worktreeID: test.tree, id: test.id}
		e := ref.entry(list)
		if e.session == nil || e.session.ID != test.id || e.project.ID != test.project || e.disabled() != test.disabled {
			t.Errorf("wrong parent or permissions for %q", test.id)
		}
	}
}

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

func TestNavSessionLookupAfterReverseJump(t *testing.T) {
	rows := make([]sidebar.WorkspaceSession, 128)
	for i := range rows {
		rows[i].ID = fmt.Sprintf("row-%d", i)
	}
	d := navState{projects: []sidebar.WorkspaceProject{{ID: "project", Sessions: rows}}}
	list := d.listing()
	for _, i := range []int{81, 85, 123, 2, 12, 125, 8, 4, 118, 29} {
		ref := navSessionRef{projectID: "project", id: rows[i].ID}
		if ref.entry(list).session != &rows[i] {
			t.Fatalf("lost session %d after a jump", i)
		}
	}
	ref := navSessionRef{projectID: "project", id: rows[81].ID}
	rows[81], rows[93] = rows[93], rows[81]
	if e := ref.entry(list); e.session != nil && e.session.ID != ref.id {
		t.Fatal("a stale index targeted another session")
	}
	if ref.entry(d.listing()).session != &rows[93] {
		t.Fatal("a new listing reused a stale position")
	}
}

func BenchmarkNavSessionSparseJump(b *testing.B) {
	rows := make([]sidebar.WorkspaceSession, 100000)
	for i := range rows {
		rows[i] = sidebar.WorkspaceSession{ID: fmt.Sprintf("row-%d", i), Title: "Other"}
		if i%2 == 0 {
			rows[i].Title = "Match"
		}
	}
	d := navState{projects: []sidebar.WorkspaceProject{{ID: "project", Sessions: rows}}}
	d.filter.SearchQuery = "Match"
	list := d.listing()
	matches := list.displayed[0].Sessions
	// Isolate newly mounted rows at the end of an already filtered tree.
	b.ReportAllocs()
	for b.Loop() {
		group := list.parents[navParentKey{projectID: "project"}]
		*group = navGroup{navEntry: group.navEntry}
		for _, match := range matches[len(matches)-30:] {
			ref := navSessionRef{projectID: "project", id: match.ID}
			if ref.entry(list).session == nil {
				b.Fatal("missing match")
			}
		}
	}
}
