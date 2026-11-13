package mila

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestFileTreeNaturalSortAndFilteredAncestry(t *testing.T) {
	s := FileTreeState{Nodes: []*FileNode{
		{ID: "ten", Name: "item10.go", Path: "/item10.go"},
		{ID: "dir", Name: "folder", Path: "/folder", Directory: true, Loaded: true, Expanded: true, Children: []*FileNode{{ID: "hidden", Name: "needle.go", Path: "/folder/needle.go", Ignored: true}}},
		{ID: "two", Name: "item2.go", Path: "/item2.go"},
		{ID: "one", Name: "item1.go", Path: "/item1.go"},
	}}
	o := FileTreeOptions{Sort: FileTreeSortName}
	tt := ui.NewTester(func(c *ui.Context) { FileTree(c, &s, o) }, 400, 400)
	m := s.model()
	var got []string
	for _, key := range m.roots {
		got = append(got, key.ID)
	}
	if !slices.Equal(got, []string{"dir", "one", "two", "ten"}) || s.Nodes[0].ID != "ten" {
		t.Fatalf("sort mutated authority or sorted lexically: %v", got)
	}
	m.chosen.Add(s.item(s.Nodes[0]))
	m.chosen.Add(s.item(s.Nodes[2]))
	if selected := s.Selection(); len(selected) != 2 || selected[0].ID != "ten" || selected[1].ID != "two" {
		t.Fatal("projection sort changed selection source order")
	}
	tt.Click("item10.go")
	o.Sort = FileTreeSortHost
	tt.Frame()
	if s.model().current().ID != "ten" || s.Selected != "ten" {
		t.Fatal("sort change retargeted the native cursor")
	}
	s.Query = "needle"
	o.HideIgnored = true
	tt.Frame()
	if len(m.roots) != 0 {
		t.Fatal("a filtered-only match left an empty ancestor")
	}
	if s.Reveal(s.item(s.Nodes[1].Children[0])) {
		t.Fatal("reported a reveal into an excluded subtree")
	}
	o.HideIgnored = false
	tt.Frame()
	if len(m.roots) != 1 || !tt.HasText("needle.go") || s.Nodes[1].Children[0].Ignored != true {
		t.Fatal("filter failed to restore original data")
	}
	for _, pair := range [][2]string{{"part2", "part10"}, {"99999999999999999999", "100000000000000000000"}, {"000", "0x"}, {"a2z", "a10a"}} {
		if fileTreeNaturalCompare(pair[0], pair[1]) >= 0 {
			t.Fatalf("natural compare %q", pair)
		}
	}
}

func TestFileTreeGlyphsAndUnicodeHighlights(t *testing.T) {
	for _, dark := range []bool{false, true} {
		theme := Theme(dark)
		for _, name := range []string{"probe.mjs", "probe.cjs", "view.tsx", "main.go", "schema.json", "README.md", ".gitignore", "unknown.weird"} {
			g := fileTreeNodeGlyph(&FileNode{Name: name}, false, false, theme)
			if g.icon == nil && g.text == "" || g.color.A == 0 {
				t.Fatalf("missing glyph for %s", name)
			}
			mono := fileTreeNodeGlyph(&FileNode{Name: name}, false, true, theme)
			if mono.color != theme.TextMuted {
				t.Fatalf("monochrome ignored for %s", name)
			}
		}
		folder := &FileNode{Directory: true}
		if fileTreeNodeGlyph(folder, false, false, theme).icon == fileTreeNodeGlyph(folder, true, false, theme).icon {
			t.Fatal("open folder is not distinct")
		}
	}
	for _, example := range [][2]string{{"目录/测试.mjs", "测试"}, {"GoÖ.go", "ö"}, {"mJs.test.mjs", "mjs"}, {"中文.txt", "none"}} {
		spans := fileTreeSpans(example[0], example[1], ui.RGB(1, 2, 3))
		var b strings.Builder
		for _, span := range spans {
			b.WriteString(span.Text)
		}
		if b.String() != example[0] {
			t.Fatalf("highlight changed source text: %q", b.String())
		}
	}
}

func TestFileTreeRenameStemSelectionAndSnapshotFollowing(t *testing.T) {
	s := outlineTestTree()
	var q FileTreeActionRequest
	tt := ui.NewTester(func(c *ui.Context) {
		FileTree(c, &s, FileTreeOptions{Action: func(request FileTreeActionRequest) { q = request }})
	}, 500, 400)
	tt.Click("one.go")
	tt.Key(0, ui.KeyF2)
	tt.Type("renamed")
	tt.Key(0, ui.KeyEnter)
	if q.Name != "renamed.go" || q.Target.Ref.Path != "/src/one.go" {
		t.Fatalf("F2 did not select only the stem: %+v", q)
	}
	n := s.Nodes[0].Children[0]
	n.Name, n.Path = "renamed.go", "/src/renamed.go"
	s.Invalidate()
	s.ResolveAction(q, "")
	tt.Frame()
	if current := s.model().current(); current.ID != "one" || current.Ref.Path != n.Path || !s.model().chosen.Has(current) {
		t.Fatalf("rename lost stable choice: %+v", current)
	}
	if q.Target.Ref.Path != "/src/one.go" {
		t.Fatal("snapshot retargeted the frozen operation")
	}
}

func TestFileTreeHiddenAndRemovedDraftCanBeCancelled(t *testing.T) {
	s := outlineTestTree()
	tt := ui.NewTester(func(c *ui.Context) { FileTree(c, &s, FileTreeOptions{Action: func(FileTreeActionRequest) {}}) }, 500, 400)
	tt.Click("one.go")
	tt.Key(0, ui.KeyF2)
	tt.Type("draft")
	s.CollapseAll()
	tt.Frame()
	if !tt.HasText("名称") || s.model().name != "draft.go" {
		t.Fatal("collapse hid or discarded the name draft")
	}
	s.Replace([]*FileNode{s.Nodes[1]})
	tt.Frame()
	if !tt.HasText("此对象已不可用") || !tt.HasText("取消") {
		t.Fatal("removed target made its draft unreachable")
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if s.model().edit != (FileTreeItem{}) {
		t.Fatal("could not cancel original unavailable draft")
	}
}

func TestFileTreeToolbarOriginalSourceAndKeyboardMenu(t *testing.T) {
	s := outlineTestTree()
	active := s.item(s.Nodes[0].Children[1])
	var refresh FileRef
	busy := false
	tt := ui.NewTester(func(c *ui.Context) {
		FileTree(c, &s, FileTreeOptions{Active: active, Refreshing: busy, Refresh: func(ref FileRef) { refresh = ref }})
	}, 500, 400)
	tt.Click("one.go")
	tt.Key(ui.Shift, ui.KeyF10)
	if !tt.HasText("复制路径") {
		t.Fatal("native tree keyboard menu did not open")
	}
	tt.Key(0, ui.KeyEscape)
	if err := tt.Click("定位当前文件"); err != nil {
		t.Fatal(err)
	}
	if s.Selected != "two" {
		t.Fatal("reveal followed cursor rather than the host's active file")
	}
	tt.Click("刷新文件")
	if refresh.Server != s.Ref.Server || refresh.Session != s.Ref.Session || refresh.Path != s.Ref.Root {
		t.Fatalf("wrong refresh source: %+v", refresh)
	}
	refresh = FileRef{}
	busy = true
	tt.Frame()
	tt.Click("刷新文件")
	if refresh != (FileRef{}) {
		t.Fatal("busy refresh submitted twice")
	}
}

func TestFileTreeDragHoverExpandsWithoutDuplicateRead(t *testing.T) {
	s := outlineTestTree()
	s.Nodes[1].Loaded = false
	reads := 0
	var moved FileTreeActionRequest
	tt := ui.NewTester(func(c *ui.Context) {
		FileTree(c, &s, FileTreeOptions{Read: func(FileTreeRead) { reads++ }, Action: func(q FileTreeActionRequest) { moved = q }})
	}, 500, 400)
	from, _ := tt.Find("one.go")
	to, _ := tt.Find("docs")
	tt.Press(from.X+80, from.Y+from.H/2)
	tt.Move(from.X+90, from.Y+from.H/2)
	tt.Move(to.X+80, to.Y+to.H/2)
	tt.Advance(700 * time.Millisecond)
	if !s.Nodes[1].Expanded || reads != 1 {
		t.Fatalf("hover did not expand/read once: %d", reads)
	}
	tt.Advance(time.Second)
	if reads != 1 {
		t.Fatal("hover repeated a pending read")
	}
	tt.Release(to.X+80, to.Y+to.H/2)
	if moved.Action != FileTreeMove || moved.Target.ID != "docs" {
		t.Fatal("hover expansion lost the original drop target")
	}
	s.ResolveAction(moved, "")
	s.Nodes[1].LinkTarget = "/other"
	if s.canMove([]FileTreeItem{s.item(s.Nodes[0].Children[0])}, s.item(s.Nodes[1])) {
		t.Fatal("move entered a symbolic-link target")
	}
}

func TestFileTreeCompactCollapseAndRevealUseDisplayedOriginal(t *testing.T) {
	s := outlineTestTree()
	inner := &FileNode{ID: "inner", Name: "inner", Path: "/src/inner", Directory: true, Loaded: true, Expanded: true, Children: s.Nodes[0].Children}
	s.Nodes[0].Children = []*FileNode{inner}
	activations := 0
	tt := ui.NewTester(func(c *ui.Context) {
		FileTree(c, &s, FileTreeOptions{Compact: true, Activate: func(FileTreeItem, bool) { activations++ }})
	}, 500, 400)
	tt.Click("one.go")
	before := activations
	s.CollapseAll()
	tt.Frame()
	if s.Selected != "inner" || s.model().current() != s.item(inner) || activations != before {
		t.Fatal("compact collapse changed to a neighbor or activated a file")
	}
	if !s.Reveal(s.item(s.Nodes[0])) {
		t.Fatal("root reveal rejected")
	}
	tt.Frame()
	if s.Selected != "inner" || s.model().current() != s.item(inner) {
		t.Fatal("compact reveal failed to use the displayed original directory")
	}
}

func TestFileTreeAutoRevealWaitsForLoadedDataAndRespectsCollapse(t *testing.T) {
	s := outlineTestTree()
	ref := s.Ref
	ref.Path = "/docs/future.go"
	active := FileTreeItem{Ref: ref, ID: "future"}
	o := FileTreeOptions{Active: active, AutoReveal: true}
	tt := ui.NewTester(func(c *ui.Context) { FileTree(c, &s, o) }, 500, 400)
	if s.Selected != "" {
		t.Fatal("unavailable active file selected an unrelated row")
	}
	q := s.Begin(s.Nodes[1])
	s.Apply(q, []*FileNode{{ID: "future", Name: "future.go", Path: ref.Path}}, "")
	tt.Frame()
	if !tt.HasText("future.go") || s.Selected != "future" || !s.Nodes[1].Expanded {
		t.Fatal("pending active file was not revealed after its read")
	}
	s.CollapseAll()
	tt.Frame()
	tt.Frame()
	if s.Nodes[1].Expanded {
		t.Fatal("unchanged active file undid an explicit collapse")
	}
	o.AutoReveal = false
	tt.Frame()
	o.AutoReveal = true
	tt.Frame()
	if !s.Nodes[1].Expanded {
		t.Fatal("enabling follow did not reveal the current file")
	}
	s.Query = "future"
	tt.Frame()
	active.ID = "other"
	active.Ref.Path = "/docs/other.go"
	s.Nodes[1].Children = append(s.Nodes[1].Children, &FileNode{ID: active.ID, Name: "future-other.go", Path: active.Ref.Path})
	s.Invalidate()
	o.Active = active
	tt.Frame()
	if s.Query != "future" || s.Selected != "other" {
		t.Fatal("following a visible search result discarded the filter")
	}
}

func TestFileTreeCollapsedCompactSplitKeepsVisibleAncestor(t *testing.T) {
	s := outlineTestTree()
	inner := &FileNode{ID: "inner", Name: "inner", Path: "/src/inner", Directory: true, Loaded: true, Children: s.Nodes[0].Children}
	s.Nodes[0].Children = []*FileNode{inner}
	s.Nodes[0].Expanded = false
	tt := ui.NewTester(func(c *ui.Context) { FileTree(c, &s, FileTreeOptions{Compact: true}) }, 500, 400)
	tt.Click("src / inner")
	s.Nodes[0].Children = append(s.Nodes[0].Children, &FileNode{ID: "new", Name: "new.go", Path: "/src/new.go"})
	s.Invalidate()
	tt.Frame()
	if s.Selected != "src" || s.model().current() != s.item(s.Nodes[0]) || !s.model().chosen.Has(s.item(s.Nodes[0])) {
		t.Fatal("collapsed chain split chose a hidden row or neighboring root")
	}
}

func TestFileTreeCompleteEmptyAndUnreadHaveDifferentDisclosure(t *testing.T) {
	s := outlineTestTree()
	s.Nodes = append(s.Nodes, &FileNode{ID: "unread", Name: "unread", Path: "/unread", Directory: true})
	reads := 0
	tt := ui.NewTester(func(c *ui.Context) { FileTree(c, &s, FileTreeOptions{Read: func(FileTreeRead) { reads++ }}) }, 500, 400)
	empty, emptyOK := tt.AccessByRole(ui.RoleTreeItem, "docs")
	unread, unreadOK := tt.AccessByRole(ui.RoleTreeItem, "unread")
	if !emptyOK || !unreadOK || empty.Expandable || !unread.Expandable {
		t.Fatal("complete empty and unread directories share a disclosure state")
	}
	tt.Click("unread")
	tt.Key(0, ui.KeyRight)
	if reads != 1 {
		t.Fatal("unread directory did not dispatch its first read")
	}
}

func TestFileTreeDraftUndoSurvivesCollapse(t *testing.T) {
	for _, change := range []string{"collapse", "filter", "remove-and-return"} {
		t.Run(change, func(t *testing.T) { testFileTreeDraftUndoAfterProjectionChange(t, change) })
	}
}

func testFileTreeDraftUndoAfterProjectionChange(t *testing.T, change string) {
	s := outlineTestTree()
	var q FileTreeActionRequest
	tt := ui.NewTester(func(c *ui.Context) {
		FileTree(c, &s, FileTreeOptions{Action: func(request FileTreeActionRequest) { q = request }})
	}, 500, 400)
	tt.Click("one.go")
	tt.Key(0, ui.KeyF2)
	tt.Type("draft")
	switch change {
	case "collapse":
		s.CollapseAll()
	case "filter":
		s.Query = "unmatched"
	case "remove-and-return":
		children := s.Nodes[0].Children
		s.Nodes[0].Children = nil
		s.Invalidate()
		tt.Frame()
		if !tt.HasText("此对象已不可用，可取消草稿后重新选择。") {
			t.Fatal("missing target was not identified")
		}
		s.Nodes[0].Children = children
		s.Invalidate()
	}
	tt.Frame()
	if err := tt.Click("名称"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	tt.Key(0, ui.KeyEnter)
	if q.Name != "one.go" {
		t.Fatalf("%s discarded native name undo: %+v", change, q)
	}
}
