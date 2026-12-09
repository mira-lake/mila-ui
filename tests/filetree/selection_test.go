package filetree_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func TestFileTreeSelectionAcrossSourcesFilterAndRemount(t *testing.T) {
	ten := &filetree.FileNode{ID: "part", Name: "part10.go", Path: "/part.go"}
	two := &filetree.FileNode{ID: "part", Name: "part2.go", Path: "/part.go", Ref: filetree.FileRef{Source: "mounted"}}
	dir := &filetree.FileNode{
		ID: "dir", Name: "files", Path: "/files", Directory: true, Expanded: true, Loaded: true,
		Children: []*filetree.FileNode{ten, two},
	}
	s := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{
		dir, {ID: "readme", Name: "README", Path: "/README"},
	}}
	var callback []filetree.Item
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		if mounted {
			filetree.FileTree(c, &s, filetree.Options{
				Multiple: true, Sort: filetree.FileTreeSortName,
				OnSelection: func(items []filetree.Item) { callback = items },
			})
		}
	}, 500, 400)
	if got := s.Selection(); got != nil {
		t.Fatalf("initial selection = %v, want nil", got)
	}
	if err := tt.Click("part2.go"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyDown)
	want := []filetree.Item{s.Item(ten), s.Item(two)}
	if !slices.Equal(callback, want) {
		t.Fatalf("OnSelection = %v, want %v", callback, want)
	}
	first := s.Selection()
	second := s.Selection()
	if !slices.Equal(second, want) {
		t.Fatalf("selection = %v, want %v", second, want)
	}
	callback[0], second[1] = filetree.Item{}, filetree.Item{}
	if !slices.Equal(first, want) {
		t.Fatalf("editing other results changed the first read to %v, want %v", first, want)
	}

	s.Query = "README"
	tt.Frame()
	if s.Selected != "" || tt.HasText("part10.go") || tt.HasText("part2.go") {
		t.Fatal("filter kept a hidden row or cursor")
	}
	if got := s.Selection(); !slices.Equal(got, want) {
		t.Fatalf("hidden selection = %v, want %v", got, want)
	}
	mounted = false
	tt.Frame()
	dir.Children = []*filetree.FileNode{two, ten}
	s.Invalidate()
	slices.Reverse(want)
	if got := s.Selection(); !slices.Equal(got, want) {
		t.Fatalf("selection after unmounted reorder = %v, want %v", got, want)
	}
	mounted, s.Query = true, ""
	tt.Frame()
	for _, name := range []string{two.Name, ten.Name} {
		if row, ok := tt.AccessByRole(ui.RoleTreeItem, name); !ok || !row.Selected {
			t.Fatalf("remounted row %q is not selected: %+v", name, row)
		}
	}
	if got := s.Selection(); !slices.Equal(got, want) {
		t.Fatalf("remounted selection = %v, want %v", got, want)
	}
	s.Replace(s.Nodes[1:])
	if got := s.Selection(); got != nil {
		t.Fatalf("selection after removing the chosen files = %v, want nil", got)
	}
}

func TestFileTreeSelectAllAndDeleteInSourceOrder(t *testing.T) {
	s := outlineTestTree()
	var request filetree.FileTreeActionRequest
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{
			Multiple: true, Sort: filetree.FileTreeSortName,
			OnAction: func(q filetree.FileTreeActionRequest) { request = q },
		})
	}, 500, 400)
	if err := tt.Click("one.go"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	src, docs := s.Nodes[0], s.Nodes[1]
	want := []filetree.Item{s.Item(src), s.Item(src.Children[0]), s.Item(src.Children[1]), s.Item(docs)}
	chosen := s.Selection()
	if !slices.Equal(chosen, want) {
		t.Fatalf("Select All = %v, want %v", chosen, want)
	}
	clear(chosen)
	if err := tt.Click("文件操作"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("删除…"); err != nil {
		t.Fatal(err)
	}
	roots := []filetree.Item{s.Item(src), s.Item(docs)}
	if request.Action != filetree.FileTreeDelete || !slices.Equal(request.Items, roots) {
		t.Fatalf("delete = %+v, want roots %v", request, roots)
	}
}
