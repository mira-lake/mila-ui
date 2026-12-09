package filetree_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
	"time"
)

func outlineTestTree() filetree.State {
	return filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{
		{ID: "src", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: true, Children: []*filetree.FileNode{
			{ID: "one", Name: "one.go", Path: "/src/one.go"},
			{ID: "two", Name: "two.go", Path: "/src/two.go"},
		}},
		{ID: "docs", Name: "docs", Path: "/docs", Directory: true, Loaded: true},
	}}
}

func TestFileTreeOutlineKeyboardSelectionAndActivation(t *testing.T) {
	s := outlineTestTree()
	var activations []filetree.Item
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		filetree.FileTree(c, &s, filetree.Options{Multiple: true, OnActivate: func(item filetree.Item, fixed bool) {
			activations = append(activations, item)
		}})
	}, 500, 400)
	if err := tt.Click("one.go"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyDown)
	if got := s.Selection(); len(got) != 2 || got[0].ID != "one" || got[1].ID != "two" {
		t.Fatalf("native range selection: %#v", got)
	}
	tt.Key(0, ui.KeyEnter)
	if len(activations) == 0 || activations[len(activations)-1].ID != "two" {
		t.Fatal("Enter did not activate the original selected file")
	}
	tt.Key(0, ui.KeyLeft)
	if s.Selected != "src" {
		t.Fatalf("native parent navigation: %s", s.Selected)
	}
}

func TestFileTreeReadsRejectMovedAndOtherSourceNodes(t *testing.T) {
	s := outlineTestTree()
	n := s.Nodes[1]
	q := s.Begin(n)
	n.Path = "/moved-docs"
	if s.Apply(q, nil, "") {
		t.Fatal("old path read applied to moved node")
	}
	n.Path = "/docs"
	q = s.Begin(n)
	s.CancelReads()
	if s.Apply(q, nil, "") {
		t.Fatal("cancelled read applied")
	}
	a := &filetree.FileNode{ID: "same", Path: "/same", Ref: filetree.FileRef{Server: "a"}, Expanded: true, Loaded: true}
	b := &filetree.FileNode{ID: "same", Path: "/same", Ref: filetree.FileRef{Server: "b"}}
	filetree.RetainFileNodes([]*filetree.FileNode{a}, []*filetree.FileNode{b})
	if b.Expanded || b.Loaded {
		t.Fatal("other source inherited loaded/expanded state")
	}
}

func TestFileTreeActionReceiptsAndOriginalDraft(t *testing.T) {
	s := outlineTestTree()
	var q filetree.FileTreeActionRequest
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{OnAction: func(request filetree.FileTreeActionRequest) { q = request }})
	}, 500, 400)
	item := s.Item(s.Nodes[0].Children[0])
	if !s.Edit(item, filetree.FileTreeRename) {
		t.Fatal("could not begin rename")
	}
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("renamed.go")
	s.Selected = "two"
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if q.Target != item || q.Name != "renamed.go" {
		t.Fatalf("selection retargeted rename: %+v", q)
	}
	q.Items[0].ID = "two"
	if s.ResolveAction(q, "") {
		t.Fatal("mutable callback data corrupted the retained request")
	}
	q.Items[0] = item
	if !s.ResolveAction(q, "permission denied") {
		t.Fatal("matching failure rejected")
	}
	tt.Frame()
	if fileTreeDraft(t, tt) != "renamed.go" || !tt.HasText("permission denied") {
		t.Fatal("failure lost the original draft or error")
	}
	old := q
	if err := tt.Click("名称"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if q.Request == old.Request || q.Target != item || q.Name != "renamed.go" {
		t.Fatal("retry lost draft identity")
	}
	if s.ResolveAction(old, "") || !s.ResolveAction(q, "") {
		t.Fatal("stale receipt resolved a different attempt")
	}
	tt.Frame()
	if _, ok := tt.Find("名称"); ok {
		t.Fatal("confirmed operation kept its editor")
	}
}

func fileTreeDraft(t *testing.T, tt *ui.Tester) string {
	t.Helper()
	// MyGo's native Outline exposes each TreeItem as an accessibility leaf.
	// Inspect its nested editor through real focus and clipboard operations.
	if err := tt.Click("名称"); err != nil {
		t.Fatal(err)
	}
	tt.SetClipboard("not copied")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	return tt.Clipboard()
}

func TestFileTreeCompactSplitSearchAndReveal(t *testing.T) {
	s := outlineTestTree()
	leaf := s.Nodes[0].Children[0]
	inner := &filetree.FileNode{ID: "inner", Name: "components", Path: "/src/components", Directory: true, Loaded: true, Children: []*filetree.FileNode{leaf}}
	s.Nodes[0].Children = []*filetree.FileNode{inner}
	tt := ui.NewTester(func(c *ui.Context) { filetree.FileTree(c, &s, filetree.Options{Compact: true}) }, 500, 400)
	if !tt.HasText("src / components") {
		t.Fatal("loaded single directory chain was not compacted")
	}
	s.Query = "one.go"
	tt.Frame()
	if !tt.HasText("one.go") || !tt.HasText("src") || !tt.HasText("components") {
		t.Fatal("search did not expose matching ancestry")
	}
	inner.Expanded = false
	s.Query = ""
	s.Invalidate()
	if !s.Reveal(s.Item(leaf)) || !inner.Expanded || !s.Nodes[0].Expanded {
		t.Fatal("reveal did not open original ancestry")
	}
	tt.Frame()
	if !tt.HasText("one.go") || s.Selected != leaf.ID {
		t.Fatal("revealed original row missing")
	}
	s.Nodes[0].Children = append(s.Nodes[0].Children, &filetree.FileNode{ID: "other", Name: "other.go", Path: "/src/other.go"})
	s.Invalidate()
	tt.Frame()
	if !tt.HasText("src") || tt.HasText("src / components") {
		t.Fatal("refreshed chain did not split")
	}
}

func TestFileTreeMoveRejectsCyclesNoOpsAndPermissions(t *testing.T) {
	s := outlineTestTree()
	options := filetree.Options{}
	tt := ui.NewTester(func(c *ui.Context) { filetree.FileTree(c, &s, options) }, 500, 400)
	src, docs := s.Item(s.Nodes[0]), s.Item(s.Nodes[1])
	one := s.Item(s.Nodes[0].Children[0])
	if s.CanMove([]filetree.Item{src}, one) || s.CanMove([]filetree.Item{src}, src) || s.CanMove([]filetree.Item{one}, src) {
		t.Fatal("invalid target or no-op accepted")
	}
	if !s.CanMove([]filetree.Item{one}, docs) {
		t.Fatal("valid move refused")
	}
	s.Nodes[1].ReadOnly = true
	if s.CanMove([]filetree.Item{one}, docs) {
		t.Fatal("read-only target accepted")
	}
	// Parent/descendant selection is deduplicated by the real delete action.
	var request filetree.FileTreeActionRequest
	options.Multiple = true
	options.OnAction = func(q filetree.FileTreeActionRequest) { request = q }
	tt.Frame()
	if err := tt.Click("one.go"); err != nil {
		t.Fatal(err)
	}
	r, ok := tt.Find("src")
	if !ok {
		t.Fatal("parent row missing")
	}
	tt.ClickAtWith(ui.Ctrl, r.X+r.W/2, r.Y+r.H/2)
	if chosen := s.Selection(); len(chosen) != 2 || s.Selected != src.ID {
		t.Fatalf("native parent/child selection did not reach the action fixture: selected=%q items=%v", s.Selected, chosen)
	}
	if err := tt.Click("文件操作"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("删除…"); err != nil {
		t.Fatal(err)
	}
	if len(request.Items) != 1 || request.Items[0] != src {
		t.Fatalf("selected descendant duplicated a parent operation: %+v", request)
	}

}

func TestFileTreeVirtualRevealAndIdle(t *testing.T) {
	s := filetree.State{Ref: fileTestRef()}
	for i := range 3000 {
		s.Nodes = append(s.Nodes, &filetree.FileNode{ID: fmt.Sprint(i), Name: fmt.Sprintf("file-%04d.go", i), Path: fmt.Sprintf("/file-%d.go", i)})
	}
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) { builds++; filetree.FileTree(c, &s, filetree.Options{Height: 300}) }, 400, 340)
	if tt.HasText("file-2999.go") {
		t.Fatal("offscreen rows were built")
	}
	s.Reveal(s.Item(s.Nodes[2999]))
	tt.Frame()
	if !tt.HasText("file-2999.go") || s.Selected != "2999" {
		t.Fatal("far reveal did not reach virtual row")
	}
	tt.Advance(time.Second)
	before := builds
	tt.Advance(2 * time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("idle tree requests frames")
	}
}

func TestFileTreeInlineRenameAndNativeDrag(t *testing.T) {
	s := outlineTestTree()
	var request filetree.FileTreeActionRequest
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{OnAction: func(q filetree.FileTreeActionRequest) { request = q }})
	}, 500, 400)
	tt.Click("one.go")
	tt.Key(0, ui.KeyF2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("new.go")
	tt.Key(0, ui.KeyEnter)
	if request.Target.ID != "one" || request.Name != "new.go" {
		t.Fatalf("rename did not bind native editing: %+v", request)
	}
	s.ResolveAction(request, "")
	tt.Frame()
	request = filetree.FileTreeActionRequest{}
	from, fromOK := tt.Find("one.go")
	to, toOK := tt.Find("docs")
	if !fromOK || !toOK {
		t.Fatalf("missing drag endpoints: %v %v", fromOK, toOK)
	}
	x, y := from.X+80, from.Y+from.H/2
	tt.Press(x, y)
	tt.Move(x+8, y)
	tt.Move(to.X+80, to.Y+to.H/2)
	tt.Release(to.X+80, to.Y+to.H/2)
	if request.Action != filetree.FileTreeMove || request.Target.ID != "docs" || len(request.Items) != 1 || request.Items[0].ID != "one" {
		t.Fatalf("native drag did not emit original move intent: %+v", request)
	}
}

func TestFileTreeCompactKeepsChoiceAcrossProjectionChanges(t *testing.T) {
	s := outlineTestTree()
	inner := &filetree.FileNode{ID: "inner", Name: "inner", Path: "/src/inner", Directory: true, Loaded: true, Expanded: true, Children: s.Nodes[0].Children}
	s.Nodes[0].Children = []*filetree.FileNode{inner}
	compact := false
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{Compact: compact, FolderClick: filetree.FileTreeFolderClickSelectOnly})
	}, 500, 400)
	if err := tt.Click("src"); err != nil {
		t.Fatal(err)
	}
	compact = true
	tt.Frame()
	if len(s.Selection()) != 1 || s.Selection()[0] != s.Item(inner) {
		t.Fatal("compaction lost the original directory choice")
	}
	s.Nodes[0].Children = append(s.Nodes[0].Children, &filetree.FileNode{ID: "extra", Name: "extra.go", Path: "/src/extra.go"})
	s.Invalidate()
	tt.Frame()
	if len(s.Selection()) != 1 || s.Selection()[0] != s.Item(inner) {
		t.Fatal("splitting the compact chain retargeted the choice")
	}
}

func TestFileTreeRenameCancelAndReadOnlyTransition(t *testing.T) {
	s := outlineTestTree()
	requests := 0
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{OnAction: func(filetree.FileTreeActionRequest) { requests++ }})
	}, 500, 400)
	tt.Click("one.go")
	tt.Key(0, ui.KeyF2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("draft.go")
	s.Nodes[0].Children[0].ReadOnly = true
	s.Invalidate()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if requests != 0 || fileTreeDraft(t, tt) != "draft.go" {
		t.Fatal("read-only transition submitted or discarded the draft")
	}
	tt.Key(0, ui.KeyEscape)
	if requests != 0 || tt.HasText("名称") || s.Nodes[0].Children[0].Name != "one.go" {
		t.Fatal("cancel changed the host object")
	}
}

func TestFileTreeContextActionKeepsOriginalTarget(t *testing.T) {
	s := outlineTestTree()
	var request filetree.FileTreeActionRequest
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{Multiple: true, OnAction: func(q filetree.FileTreeActionRequest) { request = q }})
	}, 500, 400)
	tt.Click("one.go")
	row, _ := tt.Find("two.go")
	tt.RightClickAt(row.X+100, row.Y+row.H/2)
	if s.Selected != "one" {
		t.Fatal("context menu changed the current file")
	}
	if err := tt.Click("重命名"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("other.go")
	tt.Key(0, ui.KeyEnter)
	if request.Target.ID != "two" || request.Name != "other.go" || s.Selected != "one" {
		t.Fatalf("context action followed the current selection: %+v", request)
	}
}

func BenchmarkFileTreeExpanded(b *testing.B) {
	for _, size := range []int{30, 5000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			s := filetree.State{Ref: fileTestRef()}
			for i := range size {
				s.Nodes = append(s.Nodes, &filetree.FileNode{ID: fmt.Sprint(i), Name: "file.go", Path: fmt.Sprint(i)})
			}
			tt := ui.NewTester(func(c *ui.Context) { filetree.FileTree(c, &s, filetree.Options{Height: 340}) }, 500, 400)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func TestOperationsUseReplacementBeforeRender(t *testing.T) {
	s := outlineTestTree()
	one, docs := s.Item(s.Nodes[0].Children[0]), s.Item(s.Nodes[1])
	if !s.CanMove([]filetree.Item{one}, docs) {
		t.Fatal("valid move refused")
	}
	s.Replace([]*filetree.FileNode{s.Nodes[1]})
	if s.CanMove([]filetree.Item{one}, docs) {
		t.Fatal("removed source remains movable")
	}
	if _, ok := s.Request(filetree.FileTreeDelete, one, nil, ""); ok {
		t.Fatal("removed source remains writable")
	}
}
