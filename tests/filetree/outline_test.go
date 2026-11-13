package filetree_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filetreecore"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
	"time"
)

func outlineTestTree() filetreecore.FileTreeState {
	return filetreecore.FileTreeState{Ref: fileTestRef(), Nodes: []*filetreecore.FileNode{
		{ID: "src", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: true, Children: []*filetreecore.FileNode{
			{ID: "one", Name: "one.go", Path: "/src/one.go"},
			{ID: "two", Name: "two.go", Path: "/src/two.go"},
		}},
		{ID: "docs", Name: "docs", Path: "/docs", Directory: true, Loaded: true},
	}}
}

func TestFileTreeOutlineKeyboardSelectionAndActivation(t *testing.T) {
	s := outlineTestTree()
	var activations []filetreecore.FileTreeItem
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		filetreecore.FileTree(c, &s, filetreecore.FileTreeOptions{Multiple: true, Activate: func(item filetreecore.FileTreeItem, fixed bool) {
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
	a := &filetreecore.FileNode{ID: "same", Path: "/same", Ref: filetreecore.FileRef{Server: "a"}, Expanded: true, Loaded: true}
	b := &filetreecore.FileNode{ID: "same", Path: "/same", Ref: filetreecore.FileRef{Server: "b"}}
	filetreecore.FileRetainNodes([]*filetreecore.FileNode{a}, []*filetreecore.FileNode{b})
	if b.Expanded || b.Loaded {
		t.Fatal("other source inherited loaded/expanded state")
	}
}

func TestFileTreeActionReceiptsAndOriginalDraft(t *testing.T) {
	s := outlineTestTree()
	m := s.Prepare(false)
	item := s.Item(s.Nodes[0].Children[0])
	if !s.Edit(item, filetreecore.FileTreeRename) {
		t.Fatal("could not begin rename")
	}
	m.Name = "renamed.go"
	s.Selected = "two"
	q, ok := s.Request(filetreecore.FileTreeRename, m.Edit, []filetreecore.FileTreeItem{m.Edit}, m.Name)
	if !ok || q.Target.ID != "one" || q.Target.Ref.Path != "/src/one.go" {
		t.Fatal("selection retargeted rename")
	}
	q.Items[0].ID = "two"
	if s.ResolveAction(q, "") {
		t.Fatal("mutable callback data corrupted the retained request")
	}
	q.Items[0] = item
	if !s.ResolveAction(q, "permission denied") || m.Name != "renamed.go" || m.Edit != item {
		t.Fatal("failure lost the name draft")
	}
	next, _ := s.Request(filetreecore.FileTreeRename, item, []filetreecore.FileTreeItem{item}, m.Name)
	if s.ResolveAction(q, "") || !s.ResolveAction(next, "") || m.Edit != (filetreecore.FileTreeItem{}) {
		t.Fatal("stale receipt resolved a different attempt")
	}
}

func TestFileTreeCompactSplitSearchAndReveal(t *testing.T) {
	s := outlineTestTree()
	leaf := s.Nodes[0].Children[0]
	inner := &filetreecore.FileNode{ID: "inner", Name: "components", Path: "/src/components", Directory: true, Loaded: true, Children: []*filetreecore.FileNode{leaf}}
	s.Nodes[0].Children = []*filetreecore.FileNode{inner}
	m := s.Prepare(true)
	if m.Rows[s.Item(inner)].Label != "src / components" {
		t.Fatal("loaded single directory chain was not compacted")
	}
	s.Query = "one.go"
	m = s.Prepare(true)
	if len(m.Roots) != 1 || !m.Outline.Open.Has(s.Item(s.Nodes[0])) || !m.Outline.Open.Has(s.Item(inner)) {
		t.Fatal("search did not expose matching ancestry")
	}
	inner.Expanded = false
	s.Query = ""
	s.Invalidate()
	if !s.Reveal(s.Item(leaf)) || !inner.Expanded || !s.Nodes[0].Expanded {
		t.Fatal("reveal did not open original ancestry")
	}
	s.Nodes[0].Children = append(s.Nodes[0].Children, &filetreecore.FileNode{ID: "other", Name: "other.go", Path: "/src/other.go"})
	s.Invalidate()
	m = s.Prepare(true)
	if m.Rows[s.Item(s.Nodes[0])].Label != "src" {
		t.Fatal("refreshed chain did not split")
	}
}

func TestFileTreeMoveRejectsCyclesNoOpsAndPermissions(t *testing.T) {
	s := outlineTestTree()
	s.Prepare(false)
	src, docs := s.Item(s.Nodes[0]), s.Item(s.Nodes[1])
	one := s.Item(s.Nodes[0].Children[0])
	if s.CanMove([]filetreecore.FileTreeItem{src}, one) || s.CanMove([]filetreecore.FileTreeItem{src}, src) || s.CanMove([]filetreecore.FileTreeItem{one}, src) {
		t.Fatal("invalid target or no-op accepted")
	}
	if !s.CanMove([]filetreecore.FileTreeItem{one}, docs) {
		t.Fatal("valid move refused")
	}
	s.Nodes[1].ReadOnly = true
	if s.CanMove([]filetreecore.FileTreeItem{one}, docs) {
		t.Fatal("read-only target accepted")
	}
	items := s.Model().TopItems([]filetreecore.FileTreeItem{src, one})
	if len(items) != 1 || items[0] != src {
		t.Fatal("selected descendant duplicated a parent operation")
	}
}

func TestFileTreeVirtualRevealAndIdle(t *testing.T) {
	s := filetreecore.FileTreeState{Ref: fileTestRef()}
	for i := range 3000 {
		s.Nodes = append(s.Nodes, &filetreecore.FileNode{ID: fmt.Sprint(i), Name: fmt.Sprintf("file-%04d.go", i), Path: fmt.Sprintf("/file-%d.go", i)})
	}
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) { builds++; filetreecore.FileTree(c, &s, filetreecore.FileTreeOptions{Height: 300}) }, 400, 340)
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
	var request filetreecore.FileTreeActionRequest
	tt := ui.NewTester(func(c *ui.Context) {
		filetreecore.FileTree(c, &s, filetreecore.FileTreeOptions{Action: func(q filetreecore.FileTreeActionRequest) { request = q }})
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
	request = filetreecore.FileTreeActionRequest{}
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
	if request.Action != filetreecore.FileTreeMove || request.Target.ID != "docs" || len(request.Items) != 1 || request.Items[0].ID != "one" {
		t.Fatalf("native drag did not emit original move intent: %+v", request)
	}
}

func TestFileTreeCompactKeepsChoiceAcrossProjectionChanges(t *testing.T) {
	s := outlineTestTree()
	inner := &filetreecore.FileNode{ID: "inner", Name: "inner", Path: "/src/inner", Directory: true, Loaded: true, Expanded: true, Children: s.Nodes[0].Children}
	s.Nodes[0].Children = []*filetreecore.FileNode{inner}
	compact := false
	tt := ui.NewTester(func(c *ui.Context) { filetreecore.FileTree(c, &s, filetreecore.FileTreeOptions{Compact: compact}) }, 500, 400)
	if err := tt.Click("src"); err != nil {
		t.Fatal(err)
	}
	compact = true
	tt.Frame()
	if s.Model().Current() != s.Item(inner) || !s.Model().Chosen.Has(s.Item(inner)) {
		t.Fatal("compaction lost the original directory choice")
	}
	s.Nodes[0].Children = append(s.Nodes[0].Children, &filetreecore.FileNode{ID: "extra", Name: "extra.go", Path: "/src/extra.go"})
	s.Invalidate()
	tt.Frame()
	if s.Model().Current() != s.Item(inner) || !s.Model().Chosen.Has(s.Item(inner)) {
		t.Fatal("splitting the compact chain retargeted the choice")
	}
}

func TestFileTreeRenameCancelAndReadOnlyTransition(t *testing.T) {
	s := outlineTestTree()
	requests := 0
	tt := ui.NewTester(func(c *ui.Context) {
		filetreecore.FileTree(c, &s, filetreecore.FileTreeOptions{Action: func(filetreecore.FileTreeActionRequest) { requests++ }})
	}, 500, 400)
	tt.Click("one.go")
	tt.Key(0, ui.KeyF2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("draft.go")
	s.Nodes[0].Children[0].ReadOnly = true
	s.Invalidate()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if requests != 0 || s.Model().Name != "draft.go" {
		t.Fatal("read-only transition submitted or discarded the draft")
	}
	tt.Key(0, ui.KeyEscape)
	if requests != 0 || s.Model().Edit != (filetreecore.FileTreeItem{}) || s.Nodes[0].Children[0].Name != "one.go" {
		t.Fatal("cancel changed the host object")
	}
}

func TestFileTreeContextActionKeepsOriginalTarget(t *testing.T) {
	s := outlineTestTree()
	var request filetreecore.FileTreeActionRequest
	tt := ui.NewTester(func(c *ui.Context) {
		filetreecore.FileTree(c, &s, filetreecore.FileTreeOptions{Multiple: true, Action: func(q filetreecore.FileTreeActionRequest) { request = q }})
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
			s := filetreecore.FileTreeState{Ref: fileTestRef()}
			for i := range size {
				s.Nodes = append(s.Nodes, &filetreecore.FileNode{ID: fmt.Sprint(i), Name: "file.go", Path: fmt.Sprint(i)})
			}
			tt := ui.NewTester(func(c *ui.Context) { filetreecore.FileTree(c, &s, filetreecore.FileTreeOptions{Height: 340}) }, 500, 400)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}
