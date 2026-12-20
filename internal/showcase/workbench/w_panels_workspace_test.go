package workbench

import (
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/x/sidebar"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestInspectorCheckoutInputs(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.nav.init("en")
	if s.panels() != nil || len(s.checkouts) != 0 {
		t.Error("reading the inspector before selection loaded a project")
	}
	target := navParentKey{"wb-proj-ui", "wb-wt-ui-nav"}
	s.commitWorktree("en", target)
	if s.panels() != nil || len(s.checkouts) != 0 {
		t.Error("a background commit mounted an inspector")
	}

	for _, tc := range []struct {
		id      string
		git     bool
		changed int
	}{
		{"wb-sess-plan", false, 0},
		{"wb-sess-clip", true, 0},
		{"wb-sess-shell", true, 4},
		{"wb-sess-review", true, 0},
	} {
		s.nav.selectID(tc.id)
		s.selectPanels(s.resolveActiveB1View())
		p := s.panels()
		got := p.gitData("en")
		if p.filesData("en").Document == nil || (len(got.Commits) > 0) != tc.git || got.ChangedCount != tc.changed {
			t.Errorf("%s: unexpected initial files or Git state", tc.id)
		}
		if !tc.git && (p.git.SelectedSHA != "" || p.selectedCommitSHA != "" || p.overview.Base != "") {
			t.Error("plain folder inherited a Git selection")
		}
		if p.location.parent == target && (len(got.Commits) == 0 || got.Commits[0].Subject != "Commit changes" ||
			len(got.Commits[0].Files) != 4 || p.git.SelectedSHA != got.Commits[0].SHA) {
			t.Error("first visit lost the background commit or selected stale history")
		}
		checkWorkspaceMarkers(t, p)
	}
}

func TestInspectorCommitAndDiscardUpdateFileTree(t *testing.T) {
	p := testCheckoutPanels(t)
	before := p.changesData("en")
	committed, reverted := before.Files[0], before.Files[1]
	p.commitChanges("en", "Commit staged")
	checkWorkspaceMarkers(t, p)
	p.gitAction("discard")
	checkWorkspaceMarkers(t, p)
	if len(p.gitData("en").CommitFiles) != 0 {
		t.Error("discard left changes in Git")
	}
	if p.files[committed.Path].content != committed.NewText || p.files[reverted.Path].content != reverted.OldText {
		t.Error("discard did not restore just the remaining working copies")
	}
}

func TestInspectorSampleChangesAreIndependent(t *testing.T) {
	first := testCheckoutPanels(t)
	change := first.changeFiles()[0]
	first.setFileStaged(change.Path, false)
	first.gitAction("discard")
	next := testCheckoutPanels(t)
	if got := next.changeFiles(); len(got) != 4 || got[0] != change {
		t.Fatal("a previous checkout mutated the initial changes")
	}
}

func TestInspectorPreviewFollowsSavedContent(t *testing.T) {
	p := testCheckoutPanels(t)
	const path = "assets/diagram.svg"
	rec := p.files[path]
	if rec.image != nil || !p.openFile(path) {
		t.Fatal("expected an unopened diagram")
	}
	doc := p.filesData("en").Document
	if doc.Image == nil || rec.document("tab").Image != doc.Image {
		t.Fatal("the inspector and file tab did not reuse the first preview")
	}
	p.saveFile(path, "<svg")
	broken := rec.document("tab")
	if broken.Image != nil || broken.ImageMetadata != "" || broken.SizeLabel != "4 B" || broken.Content != "<svg" {
		t.Error("invalid source retained a preview or metadata from the previous revision")
	}
	p.saveFile(path, "")
	if empty := p.filesData("en").Document; !empty.HasSource || empty.Kind != threadpanel.FileKindImage || empty.Image != nil || empty.SizeLabel != "0 B" {
		t.Error("clearing the diagram did not leave an editable source")
	}
	p.saveFile(path, `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><circle cx="4" cy="4" r="2"/></svg>`)
	saved := p.filesData("en").Document
	if saved.Image == nil || saved.Image == doc.Image || saved.ImageMetadata != "8 × 8 · SVG" || saved.SizeLabel != "96 B" {
		t.Error("the saved diagram did not refresh its preview, dimensions and byte count")
	}
	p.gitAction("discard")
	restored := rec.document("tab")
	if doc.Content != sampleDiagramSVG || doc.ImageMetadata != "320 × 160 · SVG" || restored.Content != doc.Content ||
		restored.ImageMetadata != doc.ImageMetadata || restored.SizeLabel != doc.SizeLabel || restored.Image == saved.Image {
		t.Error("discard did not restore the diagram or modified a published snapshot")
	}
}

func checkWorkspaceMarkers(t *testing.T, p *c1PanelsState) {
	t.Helper()
	changed := make(map[string]bool)
	for _, f := range p.changesData("en").Files {
		if rec := p.files[f.Path]; rec == nil || rec.content != f.NewText {
			t.Errorf("missing or stale working copy of %s", f.Path)
		}
		changed[f.Path] = true
	}
	if !slices.Equal(sampleFilePaths(), p.filePaths()) {
		t.Error("launcher and session file suggestions differ")
	}
	var visit func([]*filetree.FileNode) bool
	visit = func(nodes []*filetree.FileNode) bool {
		var anyChanged bool
		for _, node := range nodes {
			want, got := changed[node.Path], node.ContainsChanges
			if node.Directory {
				want = visit(node.Children)
			} else {
				if node.Modified || (node.Status == "M") != want {
					t.Errorf("%s: saved working copy has modified=%t, status=%q", node.Path, node.Modified, node.Status)
				}
				delete(changed, node.Path)
			}
			if want != got {
				t.Errorf("%v: %s marked %t, want %t", p.location.parent, node.Path, got, want)
			}
			anyChanged = anyChanged || want
		}
		return anyChanged
	}
	visit(p.filesData("en").Tree)
	if len(changed) != 0 {
		t.Errorf("changed files missing from tree: %v", changed)
	}
}

func TestInspectorSavedChangesFollowCheckout(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.nav.init("en")
	selectSession := func(id string) *c1PanelsState {
		s.nav.selectID(id)
		s.selectPanels(s.resolveActiveB1View())
		return s.panels()
	}
	const path = "internal/review/view.go"
	p := selectSession("wb-sess-clip")
	initial := p.files[path].content
	p.saveFile(path, initial+"// one\n")
	first := p.changesData("en")
	if len(first.Files) != 1 || first.Files[0].OldText != initial || first.Files[0].Added != 1 || first.Files[0].Deleted != 0 {
		t.Fatalf("first save = %+v", first.Files)
	}
	p.setFileStaged(path, true)
	p.saveFile(path, initial+"// two\n")
	second := p.changesData("en").Files[0]
	if !second.Staged || second.OldText != initial || second.NewText != initial+"// two\n" || second.Revision == first.Files[0].Revision {
		t.Fatalf("second save changed the baseline, staging or revision incorrectly: %+v", second)
	}
	if p.discardFileMatching(path, first.Files[0].Revision, true) || first.Files[0].NewText != initial+"// one\n" {
		t.Error("stale save could discard a newer revision or changed an earlier snapshot")
	}
	checkWorkspaceMarkers(t, p)
	if other := selectSession("wb-sess-shell"); other.files[path].content != initial || len(other.changeFiles()) != 4 {
		t.Error("saved changes leaked into a sibling checkout")
	}
	if again := selectSession("wb-sess-clip"); again != p || again.files[path].content != second.NewText {
		t.Fatal("switching back reloaded sample data over the saved file")
	}
	p.saveFile(path, initial)
	if len(p.changeFiles()) != 0 || p.gitData("en").ShowCommitBox {
		t.Error("saving the original baseline left pending changes")
	}
	checkWorkspaceMarkers(t, p)
	p.saveFile(path, "package first\n")
	p.commitChanges("en", "First")
	p.saveFile(path, "package second\n")
	change := p.changeFiles()[0]
	if !p.discardFileMatching(path, change.Revision, change.Staged) || p.files[path].content != "package first\n" {
		t.Error("discard did not return to the most recent commit")
	}
	folder := selectSession("wb-sess-plan")
	folder.saveFile(path, "package folder\n")
	if folder.files[path].content != "package folder\n" || len(folder.changeFiles()) != 0 {
		t.Error("plain folder edits require no Git metadata")
	}
	checkWorkspaceMarkers(t, folder)
}

func TestInspectorSameWorktreeIDInTwoProjects(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.nav.init("en")
	s.ensureProjectsInit("en")
	for _, id := range []string{"alpha", "beta"} {
		dir := "~/workspaces/" + id
		rec := projectRecord{
			ID: id, Name: id, Kind: projectKindGit, Scope: projectScopeGlobal,
			Nodes: []projectNodeBinding{{
				NodeID: "node-west", Path: dir, DefaultBranch: "main", Materialized: true,
				Worktrees: []projectWorktreeEntry{{ID: "main", Branch: "main", IsMain: true, Path: dir}},
			}},
		}
		s.projectRecords = append(s.projectRecords, rec)
		s.syncSavedProject("en", rec)
	}
	open := func(id string) *c1PanelsState {
		t.Helper()
		s.handleWorktreeAction(navParentKey{id, "main"}, sidebar.WorktreeActionOpenWorkspace)
		s.syncB1View("en")
		p := s.panels()
		if p.location.directory != "~/workspaces/"+id || p.location.parent.projectID != id {
			t.Errorf("opened %q, got %q in %q", id, p.location.directory, p.location.parent.projectID)
		}
		return p
	}
	first := open("alpha")
	first.saveFile("README.md", "saved in first")
	first.gitAction("stash")
	second := open("beta")
	second.gitAction("stash-pop")
	if first == second || first.worktree == second.worktree || len(second.changeFiles()) != 0 {
		t.Error("an equal worktree ID shared changes between projects")
	}
	second.saveFile("README.md", "saved in second")
	open("alpha").gitAction("stash-pop")
	if first.files["README.md"].content != "saved in first" || len(first.changeFiles()) != 1 {
		t.Fatal("an equal worktree ID consumed a different project's stash")
	}
	s.syncRemovedProject("alpha")
	if got := open("beta"); got != second || len(got.changeFiles()) != 1 || got.files["README.md"].content != "saved in second" {
		t.Fatal("removing one project affected the other checkout")
	}
}
