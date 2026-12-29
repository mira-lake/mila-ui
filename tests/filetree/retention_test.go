package filetree_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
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
			st := filetree.State{Nodes: []*filetree.FileNode{root}}
			st.Selection()
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				st.Query = tc.queries[i%2]
				st.Selection()
			}
		})
	}
}

func TestFileTreeMatchingAndRetentionIdentity(t *testing.T) {
	leaf := &filetree.FileNode{ID: "same", Name: "needle", Path: "/a"}
	other := &filetree.FileNode{ID: "same", Name: "other", Path: "/b"}
	parent := &filetree.FileNode{ID: "root", Directory: true, Children: []*filetree.FileNode{leaf, other}}
	state := filetree.State{Query: "needle", Nodes: []*filetree.FileNode{parent}}
	h := testkit.New(t, func() { filetree.FileTree(&state, filetree.Options{}) }, testkit.WithSize(500, 400))
	if !h.HasText("needle") || h.HasText("other") || parent.Expanded {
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
	st := outlineTestTree()
	docs := st.Nodes[1]
	match := &filetree.FileNode{ID: "readme", Name: "one.md", Path: "/docs/readme"}
	docs.Children = []*filetree.FileNode{match}
	st.Nodes = append(st.Nodes, &filetree.FileNode{ID: "remote", Name: "one-remote", Directory: true})
	for _, name := range []string{".cache", "ignored"} {
		st.Nodes = append(st.Nodes, &filetree.FileNode{
			ID: name, Name: name, Directory: true, Loaded: true, Ignored: name == "ignored",
			Children: []*filetree.FileNode{{ID: name + "-child", Name: "one.txt"}},
		})
	}
	st.SetHideDotFiles(true)
	st.SetHideIgnored(true)
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{})
	}, testkit.WithSize(500, 460))
	clickControl(t, h, "two.go")
	st.SetQuery("one")
	h.Frame()
	if row, ok := h.AccessByRole(ui.RoleTreeItem, "one-remote"); !ok || !row.Expandable {
		t.Fatal("matching unloaded directory lost its disclosure")
	}
	if !h.HasText("src") || !h.HasText("one.go") || !h.HasText("docs") || !h.HasText("one.md") ||
		h.HasText("two.go") || h.HasText(".cache") || h.HasText("ignored") || h.HasText("one.txt") {
		t.Fatalf("filtered tree shows %v", h.Texts())
	}
	match.Name = "guide.md"
	st.Invalidate()
	h.Frame()
	if h.HasText("docs") || h.HasText("one.md") || !h.HasText("one.go") {
		t.Fatalf("filtered tree after rename shows %v", h.Texts())
	}
	st.SetQuery("")
	h.Frame()
	if !h.HasText("docs") || !h.HasText("two.go") || h.HasText("guide.md") || docs.Expanded {
		t.Fatalf("cleared search changed directory expansion: %v", h.Texts())
	}
	if chosen := st.Selection(); len(chosen) != 1 || chosen[0].ID != "two" {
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
			st := filetree.State{Ref: filetree.FileRef{Source: "A"}, Nodes: []*filetree.FileNode{&root}}
			sub := st.Subscription(true, true, false, "")
			if sub.Ref != st.Ref || len(sub.Directories) != 1 || sub.Directories[0] != root.Path {
				t.Fatalf("initial subscription = %+v", sub)
			}
			view := func() { filetree.FileTree(&st, filetree.Options{}) }
			var h *testkit.Harness
			if tc.renderFirst {
				h = testkit.New(t, view, testkit.WithSize(400, 300))
				if _, ok := h.AccessByRole(ui.RoleTreeItem, leaf.Name); !ok {
					t.Fatal("initial tree is missing A-only.txt")
				}
			}

			st.Ref.Source = tc.nextSource
			st.Replace([]*filetree.FileNode{&next})
			wantRetained := tc.nextSource == sub.Ref.Source
			if next.Loaded != wantRetained || next.Expanded != wantRetained || (len(next.Children) != 0) != wantRetained {
				t.Errorf("replacement loaded=%t expanded=%t children=%d, want retained=%t", next.Loaded, next.Expanded, len(next.Children), wantRetained)
			}
			if h == nil {
				h = testkit.New(t, view, testkit.WithSize(400, 300))
			} else {
				h.Frame()
			}
			row, hasRoot := h.AccessByRole(ui.RoleTreeItem, root.Name)
			_, hasLeaf := h.AccessByRole(ui.RoleTreeItem, leaf.Name)
			if !hasRoot || !row.Expandable || row.Expanded != wantRetained || hasLeaf != wantRetained {
				t.Errorf("tree root present=%t expandable=%t expanded=%t, A-only.txt visible=%t", hasRoot, row.Expandable, row.Expanded, hasLeaf)
			}
		})
	}
}

func TestFileTreeReplaceAfterReadingItemFromZeroSource(t *testing.T) {
	var st filetree.State
	old := &filetree.FileNode{ID: "root", Path: "/work", Directory: true, Loaded: true, Expanded: true}
	st.Nodes = []*filetree.FileNode{old}
	if got := st.Item(old); got.Ref != (filetree.FileRef{Path: old.Path}) {
		t.Fatalf("initial item = %+v", got)
	}
	st.Ref.Source = "other"
	next := &filetree.FileNode{ID: old.ID, Path: old.Path, Directory: true}
	st.Replace([]*filetree.FileNode{next})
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
	st := filetree.State{Ref: fileTestRef()}
	st.Replace([]*filetree.FileNode{&local, &mount})

	st.Ref.Path = "/another/file"
	nextLocal, nextMount := root, root
	nextLocal.Ref, nextMount.Ref = st.Ref, mount.Ref
	st.Replace([]*filetree.FileNode{&nextMount, &nextLocal})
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
			st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{old}}
			read := st.Begin(old)
			next := &filetree.FileNode{ID: old.ID, Path: old.Path, Directory: true, Loaded: kind != "unloaded", Partial: kind == "partial"}
			if kind != "complete-empty" {
				next.Children = []*filetree.FileNode{{ID: "new", Path: "/work/new"}}
			}
			st.Replace([]*filetree.FileNode{next})
			if !next.Expanded {
				t.Fatal("replacement lost expansion")
			}
			authoritative := kind == "complete" || kind == "complete-empty"
			accepted := st.Apply(read, []*filetree.FileNode{{ID: "old", Path: "/work/old"}}, "")
			if accepted == authoritative {
				t.Fatalf("old read accepted=%t for %s replacement", accepted, kind)
			}
			if authoritative {
				if next.Loading || next.Request != 0 || (kind == "complete" && next.Children[0].ID != "new") || (kind == "complete-empty" && len(next.Children) != 0) {
					t.Fatal("complete replacement inherited stale read state or children")
				}
				if !st.Apply(st.Begin(next), nil, "") {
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
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{root}}
	rootRead, childRead := st.Begin(root), st.Begin(child)
	nextChild := &filetree.FileNode{ID: child.ID, Path: child.Path, Directory: true}
	st.Replace([]*filetree.FileNode{{ID: root.ID, Path: root.Path, Directory: true, Loaded: true, Children: []*filetree.FileNode{nextChild}}})
	if st.Apply(rootRead, nil, "") || !st.Apply(childRead, nil, "") {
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
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{old, explicit}}
	late := st.Begin(old)
	st.Ref.Source = "other"
	next := &filetree.FileNode{ID: old.ID, Name: old.Name, Path: old.Path, Directory: true}
	nextExplicit := &filetree.FileNode{ID: explicit.ID, Path: explicit.Path, Ref: explicit.Ref, Directory: true}
	st.Replace([]*filetree.FileNode{next, nextExplicit})
	if st.Apply(late, nil, "") {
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
	if !st.Apply(st.Begin(next), nil, "") {
		t.Fatal("new source could not finish a new read")
	}
}

func TestFileTreeMovedDirectoryCanReadAgainAfterLateResult(t *testing.T) {
	dir := &filetree.FileNode{ID: "dir", Name: "dir", Path: "/work/dir", Directory: true}
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{dir}}
	var reads []filetree.FileTreeRead
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Read: func(q filetree.FileTreeRead) { reads = append(reads, q) }})
	}, testkit.WithSize(500, 400))
	if err := h.Click("dir"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyRight)
	if len(reads) != 1 {
		t.Fatalf("expected one original read, got %v", reads)
	}
	dir.Name, dir.Path = "moved", "/work/moved"
	rewritten := reads[0]
	rewritten.Item = st.Item(dir)
	if st.Apply(rewritten, nil, "") {
		t.Fatal("rewriting the original item let a stale read settle")
	}
	st.Invalidate()
	h.Frame()
	if st.Apply(reads[0], []*filetree.FileNode{{ID: "late", Path: "/work/dir/late"}}, "") {
		t.Fatal("late result published children from the original path")
	}
	h.Key(0, ui.KeyLeft)
	h.Key(0, ui.KeyRight)
	if len(reads) != 2 || reads[1].Item != st.Item(dir) || reads[1].Request == reads[0].Request {
		t.Fatalf("moved directory could not start its own read: %v", reads)
	}
	if !st.Apply(reads[1], nil, "") {
		t.Fatal("moved directory could not finish its new read")
	}
}

func TestFileTreeReadCannotTurnReplacementFileIntoDirectory(t *testing.T) {
	dir := &filetree.FileNode{ID: "object", Name: "object", Path: "/work/object", Directory: true}
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{dir}}
	late := st.Begin(dir)
	file := &filetree.FileNode{ID: dir.ID, Name: dir.Name, Path: dir.Path}
	st.Replace([]*filetree.FileNode{file})
	if st.Apply(late, []*filetree.FileNode{{ID: "late", Path: "/work/object/late"}}, "") {
		t.Fatal("directory read settled on a replacement file")
	}
	if file.Loading || file.Loaded || len(file.Children) != 0 {
		t.Fatalf("replacement file inherited directory state: %+v", file)
	}
}

func TestReplaceMovesCachedChildToRoot(t *testing.T) {
	st := outlineTestTree()
	old := st.Nodes[0]
	moved := *old.Children[0]
	next := &filetree.FileNode{ID: old.ID, Path: old.Path, Directory: true}
	st.Replace([]*filetree.FileNode{next, &moved})
	_ = st.Selection()
	if len(old.Children) != 2 || len(next.Children) != 1 || next.Children[0] != old.Children[1] {
		t.Fatal("retention changed the old snapshot or kept the moved child")
	}
}

func TestReplaceMovesChildToPartialDirectory(t *testing.T) {
	st := outlineTestTree()
	old := st.Nodes[0]
	moved := *old.Children[0]
	next := &filetree.FileNode{ID: old.ID, Path: old.Path, Directory: true, Children: old.Children[1:]}
	dest := &filetree.FileNode{ID: "partial", Directory: true, Partial: true, Children: []*filetree.FileNode{&moved}}
	st.Replace([]*filetree.FileNode{next, dest})
	_ = st.Selection()
	if len(next.Children) != 1 || next.Children[0] != old.Children[1] || len(dest.Children) != 1 || dest.Children[0] != &moved {
		t.Fatal("lost retained sibling or moved child")
	}
}

func BenchmarkRetainPlaceholders(b *testing.B) {
	old := make([]*filetree.FileNode, 50)
	for i := range old {
		dir := &filetree.FileNode{ID: fmt.Sprint(i), Directory: true, Loaded: true}
		for j := range 100 {
			dir.Children = append(dir.Children, &filetree.FileNode{ID: fmt.Sprintf("%d/%d", i, j)})
		}
		old[i] = dir
	}
	for _, tc := range []struct {
		name  string
		moved *filetree.FileNode
	}{
		{"unchanged", nil},
		{"move-first", old[0].Children[0]},
		{"move-last", old[49].Children[99]},
	} {
		b.Run(tc.name, func(b *testing.B) {
			size := len(old)
			if tc.moved != nil {
				size++
			}
			b.ReportAllocs()
			for b.Loop() {
				next := make([]*filetree.FileNode, size)
				for i, dir := range old {
					next[i] = &filetree.FileNode{ID: dir.ID, Directory: true}
				}
				if tc.moved != nil {
					next[len(old)] = &filetree.FileNode{ID: tc.moved.ID}
				}
				filetree.RetainFileNodes(old, next)
			}
		})
	}
}
