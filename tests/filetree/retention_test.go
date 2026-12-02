package filetree_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"testing"
)

func BenchmarkFileRetainWide(b *testing.B) {
	for _, n := range []int{2000, 8000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			old := make([]*filetree.FileNode, n)
			next := make([]*filetree.FileNode, n)
			for i := range old {
				id := fmt.Sprint(i)
				old[i] = &filetree.FileNode{ID: id, Path: id}
				next[i] = &filetree.FileNode{ID: id, Path: id}
			}
			b.ResetTimer()
			for b.Loop() {
				filetree.RetainFileNodes(old, next)
			}
		})
	}
}

func BenchmarkFileTreeSearch10000(b *testing.B) {
	root := &filetree.FileNode{ID: "root", Directory: true, Loaded: true}
	for i := range 10000 {
		id := fmt.Sprint(i)
		root.Children = append(root.Children, &filetree.FileNode{ID: id, Name: "file", Path: "/" + id})
	}
	root.Children[5000].Name = "needlefile"
	for _, tc := range []struct {
		name    string
		queries [2]string
	}{
		{"Miss", [2]string{"absent", "missing"}},
		{"One", [2]string{"needle", "needlef"}},
		{"All", [2]string{"fil", "file"}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			s := filetree.State{Nodes: []*filetree.FileNode{root}}
			s.Selection()
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				s.Query = tc.queries[i%2]
				s.Selection()
			}
		})
	}
}

func TestFileTreeMatchingAndRetentionIdentity(t *testing.T) {
	leaf := &filetree.FileNode{ID: "same", Name: "needle", Path: "/a"}
	other := &filetree.FileNode{ID: "same", Name: "other", Path: "/b"}
	parent := &filetree.FileNode{ID: "root", Directory: true, Children: []*filetree.FileNode{leaf, other}}
	state := filetree.State{Query: "needle", Nodes: []*filetree.FileNode{parent}}
	tt := ui.NewTester(func(c *ui.Context) { filetree.FileTree(c, &state, filetree.Options{}) }, 500, 400)
	if !tt.HasText("needle") || tt.HasText("other") || parent.Expanded {
		t.Fatal("match/expansion/identity changed")
	}
	next := []*filetree.FileNode{{ID: "same", Path: "/b"}, {ID: "same", Path: "/a"}}
	leaf.Expanded = true
	filetree.RetainFileNodes([]*filetree.FileNode{leaf, other}, next)
	if next[0].Expanded || !next[1].Expanded {
		t.Fatal("literal path identity lost")
	}
}

func TestFileTreeSearchProjectsMatchingRootsAndAncestors(t *testing.T) {
	s := outlineTestTree()
	docs := s.Nodes[1]
	match := &filetree.FileNode{ID: "readme", Name: "one.md", Path: "/docs/readme"}
	docs.Children = []*filetree.FileNode{match}
	s.Nodes = append(s.Nodes, &filetree.FileNode{ID: "remote", Name: "one-remote", Directory: true})
	for _, name := range []string{".cache", "ignored"} {
		s.Nodes = append(s.Nodes, &filetree.FileNode{
			ID: name, Name: name, Directory: true, Loaded: true, Ignored: name == "ignored",
			Children: []*filetree.FileNode{{ID: name + "-child", Name: "one.txt"}},
		})
	}
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{HideDotFiles: true, HideIgnored: true})
	}, 500, 460)
	clickFileControl(t, tt, "two.go")
	s.Query = "one"
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleTreeItem, "one-remote"); !ok || !row.Expandable {
		t.Fatal("matching unloaded directory lost its disclosure")
	}
	if !tt.HasText("src") || !tt.HasText("one.go") || !tt.HasText("docs") || !tt.HasText("one.md") ||
		tt.HasText("two.go") || tt.HasText(".cache") || tt.HasText("ignored") || tt.HasText("one.txt") {
		t.Fatalf("filtered tree shows %v", tt.Texts())
	}
	match.Name = "guide.md"
	s.Invalidate()
	tt.Frame()
	if tt.HasText("docs") || tt.HasText("one.md") || !tt.HasText("one.go") {
		t.Fatalf("filtered tree after rename shows %v", tt.Texts())
	}
	s.Query = ""
	tt.Frame()
	if !tt.HasText("docs") || !tt.HasText("two.go") || tt.HasText("guide.md") || docs.Expanded {
		t.Fatalf("cleared search changed directory expansion: %v", tt.Texts())
	}
	if chosen := s.Selection(); len(chosen) != 1 || chosen[0].ID != "two" {
		t.Fatalf("cleared search restored selection %v", chosen)
	}
}

func TestFileTreeReplaceUsesSnapshotSource(t *testing.T) {
	for _, tc := range []struct {
		name        string
		renderFirst bool
		nextSource  string
	}{
		{"switch before first frame", false, "B"},
		{"switch after first frame", true, "B"},
		{"refresh before first frame", false, "A"},
		{"refresh after first frame", true, "A"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			leaf := &filetree.FileNode{ID: "a", Name: "A-only.txt", Path: "/work/A-only.txt"}
			root := filetree.FileNode{ID: "root", Name: "work", Path: "/work", Directory: true}
			next := root
			root.Loaded, root.Expanded, root.Children = true, true, []*filetree.FileNode{leaf}
			s := filetree.State{Ref: filetree.FileRef{Source: "A"}, Nodes: []*filetree.FileNode{&root}}
			sub := s.Subscription(true, true, false, "")
			if sub.Ref != s.Ref || len(sub.Directories) != 1 || sub.Directories[0] != root.Path {
				t.Fatalf("initial subscription = %+v", sub)
			}
			view := func(c *ui.Context) { filetree.FileTree(c, &s, filetree.Options{}) }
			var tt *ui.Tester
			if tc.renderFirst {
				tt = ui.NewTester(view, 400, 300)
				if _, ok := tt.AccessByRole(ui.RoleTreeItem, leaf.Name); !ok {
					t.Fatal("initial tree is missing A-only.txt")
				}
			}

			s.Ref.Source = tc.nextSource
			s.Replace([]*filetree.FileNode{&next})
			wantRetained := tc.nextSource == sub.Ref.Source
			if next.Loaded != wantRetained || next.Expanded != wantRetained || (len(next.Children) != 0) != wantRetained {
				t.Errorf("replacement loaded=%t expanded=%t children=%d, want retained=%t", next.Loaded, next.Expanded, len(next.Children), wantRetained)
			}
			if tt == nil {
				tt = ui.NewTester(view, 400, 300)
			} else {
				tt.Frame()
			}
			row, hasRoot := tt.AccessByRole(ui.RoleTreeItem, root.Name)
			_, hasLeaf := tt.AccessByRole(ui.RoleTreeItem, leaf.Name)
			if !hasRoot || !row.Expandable || row.Expanded != wantRetained || hasLeaf != wantRetained {
				t.Errorf("tree root present=%t expandable=%t expanded=%t, A-only.txt visible=%t", hasRoot, row.Expandable, row.Expanded, hasLeaf)
			}
		})
	}
}

func TestFileTreeReplaceAfterReadingItemFromZeroSource(t *testing.T) {
	var s filetree.State
	old := &filetree.FileNode{ID: "root", Path: "/work", Directory: true, Loaded: true, Expanded: true}
	s.Nodes = []*filetree.FileNode{old}
	if got := s.Item(old); got.Ref != (filetree.FileRef{Path: old.Path}) {
		t.Fatalf("initial item = %+v", got)
	}
	s.Ref.Source = "other"
	next := &filetree.FileNode{ID: old.ID, Path: old.Path, Directory: true}
	s.Replace([]*filetree.FileNode{next})
	if next.Loaded || next.Expanded {
		t.Fatalf("new source retained the zero source's directory: %+v", next)
	}
}

func TestFileTreeRefreshMatchesMixedSources(t *testing.T) {
	root := filetree.FileNode{ID: "dir", Path: "/dir", Directory: true}
	local, mount := root, root
	local.Loaded, local.Expanded = true, true
	local.Children = []*filetree.FileNode{{ID: "local-file", Path: "/dir/local"}}
	mount.Ref, mount.Loaded = filetree.FileRef{Source: "mount"}, true
	mount.Children = []*filetree.FileNode{{ID: "mounted-file", Path: "/dir/mounted"}}
	s := filetree.State{Ref: fileTestRef()}
	s.Replace([]*filetree.FileNode{&local, &mount})

	s.Ref.Path = "/another/file"
	nextLocal, nextMount := root, root
	nextLocal.Ref, nextMount.Ref = s.Ref, mount.Ref
	s.Replace([]*filetree.FileNode{&nextMount, &nextLocal})
	if !nextLocal.Loaded || !nextLocal.Expanded || len(nextLocal.Children) != 1 || nextLocal.Children[0].ID != "local-file" {
		t.Fatalf("explicit default source lost its matching directory: %+v", nextLocal)
	}
	if !nextMount.Loaded || nextMount.Expanded || len(nextMount.Children) != 1 || nextMount.Children[0].ID != "mounted-file" {
		t.Fatalf("mounted source lost its matching directory: %+v", nextMount)
	}
	if local.Ref != (filetree.FileRef{}) || mount.Ref != nextMount.Ref {
		t.Fatal("refresh rewrote a host-supplied node source")
	}
}

func TestFileTreeReplacementReadAuthority(t *testing.T) {
	for _, kind := range []string{"complete", "complete-empty", "unloaded", "partial"} {
		t.Run(kind, func(t *testing.T) {
			old := &filetree.FileNode{ID: "dir", Path: "/work", Directory: true, Expanded: true}
			s := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{old}}
			read := s.Begin(old)
			next := &filetree.FileNode{ID: old.ID, Path: old.Path, Directory: true, Loaded: kind != "unloaded", Partial: kind == "partial"}
			if kind != "complete-empty" {
				next.Children = []*filetree.FileNode{{ID: "new", Path: "/work/new"}}
			}
			s.Replace([]*filetree.FileNode{next})
			if !next.Expanded {
				t.Fatal("replacement lost expansion")
			}
			authoritative := kind == "complete" || kind == "complete-empty"
			accepted := s.Apply(read, []*filetree.FileNode{{ID: "old", Path: "/work/old"}}, "")
			if accepted == authoritative {
				t.Fatalf("old read accepted=%t for %s replacement", accepted, kind)
			}
			if authoritative {
				if next.Loading || next.Request != 0 || (kind == "complete" && next.Children[0].ID != "new") || (kind == "complete-empty" && len(next.Children) != 0) {
					t.Fatal("complete replacement inherited stale read state or children")
				}
				if !s.Apply(s.Begin(next), nil, "") {
					t.Fatal("new read after replacement was rejected")
				}
			} else if next.Children[0].ID != "old" {
				t.Fatal("incomplete replacement did not retain the pending read")
			}
			if old.Request != read.Request || !old.Loading {
				t.Fatal("retention mutated the previous snapshot")
			}
		})
	}
}

func TestFileTreeCompleteParentRetainsUnloadedChildRead(t *testing.T) {
	child := &filetree.FileNode{ID: "child", Path: "/work/child", Directory: true}
	root := &filetree.FileNode{ID: "root", Path: "/work", Directory: true, Loaded: true, Children: []*filetree.FileNode{child}}
	s := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{root}}
	rootRead, childRead := s.Begin(root), s.Begin(child)
	nextChild := &filetree.FileNode{ID: child.ID, Path: child.Path, Directory: true}
	s.Replace([]*filetree.FileNode{{ID: root.ID, Path: root.Path, Directory: true, Loaded: true, Children: []*filetree.FileNode{nextChild}}})
	if s.Apply(rootRead, nil, "") || !s.Apply(childRead, nil, "") {
		t.Fatal("complete parent must invalidate its read without canceling an unread child")
	}
}

func TestFileTreeSourceReplacementDoesNotInheritAnotherSourcesRead(t *testing.T) {
	old := &filetree.FileNode{
		ID: "dir", Name: "dir", Path: "/work", Directory: true, Expanded: true,
		Loaded: true, Children: []*filetree.FileNode{{ID: "old", Name: "old.go", Path: "/work/old.go"}},
	}
	explicit := &filetree.FileNode{
		ID: "mount", Path: "/mount", Ref: filetree.FileRef{Source: "mount"}, Directory: true, Loaded: true,
		Children: []*filetree.FileNode{{ID: "inherited", Path: "/mount/inherited"}},
	}
	s := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{old, explicit}}
	late := s.Begin(old)
	s.Ref.Source = "other"
	next := &filetree.FileNode{ID: old.ID, Name: old.Name, Path: old.Path, Directory: true}
	nextExplicit := &filetree.FileNode{ID: explicit.ID, Path: explicit.Path, Ref: explicit.Ref, Directory: true}
	s.Replace([]*filetree.FileNode{next, nextExplicit})
	if s.Apply(late, nil, "") {
		t.Fatal("old source's result was accepted")
	}
	if next.Loaded || next.Loading || next.Expanded || len(next.Children) != 0 || next.Request != 0 {
		t.Fatalf("new source inherited old directory state: %+v", next)
	}
	if nextExplicit.Loaded || len(nextExplicit.Children) != 0 {
		t.Fatal("an explicit root carried cached descendants from the old default source")
	}
	if !old.Loading || len(old.Children) != 1 {
		t.Fatal("replacement modified the distinct previous snapshot")
	}
	if !s.Apply(s.Begin(next), nil, "") {
		t.Fatal("new source could not finish a new read")
	}
}

func TestFileTreeMovedDirectoryCanReadAgainAfterLateResult(t *testing.T) {
	dir := &filetree.FileNode{ID: "dir", Name: "dir", Path: "/work/dir", Directory: true}
	s := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{dir}}
	var reads []filetree.FileTreeRead
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{Read: func(q filetree.FileTreeRead) { reads = append(reads, q) }})
	}, 500, 400)
	if err := tt.Click("dir"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if len(reads) != 1 {
		t.Fatalf("expected one original read, got %v", reads)
	}
	dir.Name, dir.Path = "moved", "/work/moved"
	rewritten := reads[0]
	rewritten.Item = s.Item(dir)
	if s.Apply(rewritten, nil, "") {
		t.Fatal("rewriting the original item let a stale read settle")
	}
	s.Invalidate()
	tt.Frame()
	if s.Apply(reads[0], []*filetree.FileNode{{ID: "late", Path: "/work/dir/late"}}, "") {
		t.Fatal("late result published children from the original path")
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyRight)
	if len(reads) != 2 || reads[1].Item != s.Item(dir) || reads[1].Request == reads[0].Request {
		t.Fatalf("moved directory could not start its own read: %v", reads)
	}
	if !s.Apply(reads[1], nil, "") {
		t.Fatal("moved directory could not finish its new read")
	}
}

func TestFileTreeReadCannotTurnReplacementFileIntoDirectory(t *testing.T) {
	dir := &filetree.FileNode{ID: "object", Name: "object", Path: "/work/object", Directory: true}
	s := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{dir}}
	late := s.Begin(dir)
	file := &filetree.FileNode{ID: dir.ID, Name: dir.Name, Path: dir.Path}
	s.Replace([]*filetree.FileNode{file})
	if s.Apply(late, []*filetree.FileNode{{ID: "late", Path: "/work/object/late"}}, "") {
		t.Fatal("directory read settled on a replacement file")
	}
	if file.Loading || file.Loaded || len(file.Children) != 0 {
		t.Fatalf("replacement file inherited directory state: %+v", file)
	}
}
