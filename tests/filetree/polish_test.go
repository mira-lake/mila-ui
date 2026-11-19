package filetree_test

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
	"testing"
	"time"
)

func TestFileTreeNaturalSortAndFilteredAncestry(t *testing.T) {
	s := filetree.FileTreeState{Nodes: []*filetree.FileNode{
		{ID: "ten", Name: "item10.go", Path: "/item10.go"},
		{ID: "dir", Name: "folder", Path: "/folder", Directory: true, Loaded: true, Expanded: true, Children: []*filetree.FileNode{{ID: "hidden", Name: "needle.go", Path: "/folder/needle.go", Ignored: true}}},
		{ID: "two", Name: "item2.go", Path: "/item2.go"},
		{ID: "one", Name: "item1.go", Path: "/item1.go"},
	}}
	o := filetree.FileTreeOptions{Sort: filetree.FileTreeSortName, Multiple: true}
	tt := ui.NewTester(func(c *ui.Context) { filetree.FileTree(c, &s, o) }, 400, 400)
	var previous float32 = -1
	for _, label := range []string{"folder", "item1.go", "item2.go", "item10.go"} {
		row, ok := tt.Find(label)
		if !ok || row.Y <= previous {
			t.Fatalf("natural order missing at %s", label)
		}
		previous = row.Y
	}
	if s.Nodes[0].ID != "ten" {
		t.Fatal("sort mutated authority")
	}
	tt.Click("item10.go")
	tt.ClickWith(ui.Ctrl, "item2.go")
	if selected := s.Selection(); len(selected) != 2 || selected[0].ID != "ten" || selected[1].ID != "two" {
		t.Fatal("projection sort changed selection source order")
	}
	tt.Click("item10.go")
	o.Sort = filetree.FileTreeSortHost
	tt.Frame()
	if s.Selected != "ten" || len(s.Selection()) != 1 || s.Selection()[0].ID != "ten" {
		t.Fatal("sort change retargeted the native cursor")
	}
	s.Query = "needle"
	o.HideIgnored = true
	tt.Frame()
	if tt.HasText("folder") || tt.HasText("needle.go") {
		t.Fatal("a filtered-only match left an empty ancestor")
	}
	if s.Reveal(s.Item(s.Nodes[1].Children[0])) {
		t.Fatal("reported a reveal into an excluded subtree")
	}
	o.HideIgnored = false
	tt.Frame()
	if !tt.HasText("folder") || !tt.HasText("needle.go") || s.Nodes[1].Children[0].Ignored != true {
		t.Fatal("filter failed to restore original data")
	}
	for _, pair := range [][2]string{{"part2", "part10"}, {"99999999999999999999", "100000000000000000000"}, {"000", "0x"}, {"a2z", "a10a"}} {
		if filetree.NaturalCompareFiles(pair[0], pair[1]) >= 0 {
			t.Fatalf("natural compare %q", pair)
		}
	}
}

func TestFileTreeGlyphsAndUnicodeHighlights(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, name := range []string{"probe.mjs", "probe.cjs", "view.tsx", "main.go", "schema.json", "README.md", ".gitignore", "unknown.weird"} {
			s := filetree.FileTreeState{Nodes: []*filetree.FileNode{{ID: "file", Name: name, Path: "/" + name}}}
			mono := false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(themeui.Theme(dark))
				filetree.FileTree(c, &s, filetree.FileTreeOptions{MonochromeIcons: mono})
			}, 400, 160)
			if _, ok := tt.AccessByRole(ui.RoleTreeItem, name); !ok {
				t.Fatalf("missing file presentation for %s", name)
			}
			before := bytes.Clone(tt.Image().Pix)
			mono = true
			tt.Frame()
			if name == "main.go" && bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("monochrome option did not change the language glyph")
			}
		}
		s := outlineTestTree()
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(themeui.Theme(dark))
			filetree.FileTree(c, &s, filetree.FileTreeOptions{})
		}, 400, 300)
		before := bytes.Clone(tt.Image().Pix)
		s.Nodes[0].Expanded = false
		s.Invalidate()
		tt.Frame()
		row, ok := tt.AccessByRole(ui.RoleTreeItem, "src")
		if !ok || row.Expanded || bytes.Equal(before, tt.Image().Pix) {
			t.Fatal("open and closed folder presentation is indistinguishable")
		}
	}
	for _, example := range [][2]string{{"目录/测试.mjs", "测试"}, {"GoÖ.go", "ö"}, {"mJs.test.mjs", "mjs"}, {"中文.txt", "none"}} {
		s := filetree.FileTreeState{Nodes: []*filetree.FileNode{{ID: "file", Name: example[0], Path: example[0]}}}
		tt := ui.NewTester(func(c *ui.Context) { filetree.FileTree(c, &s, filetree.FileTreeOptions{}) }, 500, 200)
		if !tt.HasText(example[0]) {
			t.Fatal("source text changed")
		}
		s.Query = example[1]
		tt.Frame()
		if (example[1] != "none") != tt.HasText(example[0]) {
			t.Fatalf("Unicode highlight/filter changed source text: %q", example)
		}
	}
}

func TestFileTreeRenameStemSelectionAndSnapshotFollowing(t *testing.T) {
	s := outlineTestTree()
	var q filetree.FileTreeActionRequest
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{Action: func(request filetree.FileTreeActionRequest) { q = request }})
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
	if current := s.Selection(); len(current) != 1 || current[0].ID != "one" || current[0].Ref.Path != n.Path {
		t.Fatalf("rename lost stable choice: %+v", current)
	}
	if q.Target.Ref.Path != "/src/one.go" {
		t.Fatal("snapshot retargeted the frozen operation")
	}
}

func TestFileTreeHiddenAndRemovedDraftCanBeCancelled(t *testing.T) {
	s := outlineTestTree()
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{Action: func(filetree.FileTreeActionRequest) {}})
	}, 500, 400)
	tt.Click("one.go")
	tt.Key(0, ui.KeyF2)
	tt.Type("draft")
	s.CollapseAll()
	tt.Frame()
	if !tt.HasText("名称") || fileTreeDraft(t, tt) != "draft.go" {
		t.Fatal("collapse hid or discarded the name draft")
	}
	s.Replace([]*filetree.FileNode{s.Nodes[1]})
	tt.Frame()
	if !tt.HasText("此对象已不可用") || !tt.HasText("取消") {
		t.Fatal("removed target made its draft unreachable")
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("名称") {
		t.Fatal("could not cancel original unavailable draft")
	}
}

func TestFileTreeToolbarOriginalSourceAndKeyboardMenu(t *testing.T) {
	s := outlineTestTree()
	active := s.Item(s.Nodes[0].Children[1])
	var refresh filetree.FileRef
	busy := false
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{Active: active, Refreshing: busy, Refresh: func(ref filetree.FileRef) { refresh = ref }})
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
	refresh = filetree.FileRef{}
	busy = true
	tt.Frame()
	tt.Click("刷新文件")
	if refresh != (filetree.FileRef{}) {
		t.Fatal("busy refresh submitted twice")
	}
}

func TestFileTreeDragHoverExpandsWithoutDuplicateRead(t *testing.T) {
	s := outlineTestTree()
	s.Nodes[1].Loaded = false
	reads := 0
	var moved filetree.FileTreeActionRequest
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{Read: func(filetree.FileTreeRead) { reads++ }, Action: func(q filetree.FileTreeActionRequest) { moved = q }})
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
	if moved.Action != filetree.FileTreeMove || moved.Target.ID != "docs" {
		t.Fatal("hover expansion lost the original drop target")
	}
	s.ResolveAction(moved, "")
	s.Nodes[1].LinkTarget = "/other"
	if s.CanMove([]filetree.FileTreeItem{s.Item(s.Nodes[0].Children[0])}, s.Item(s.Nodes[1])) {
		t.Fatal("move entered a symbolic-link target")
	}
}

func TestFileTreeCompactCollapseAndRevealUseDisplayedOriginal(t *testing.T) {
	s := outlineTestTree()
	inner := &filetree.FileNode{ID: "inner", Name: "inner", Path: "/src/inner", Directory: true, Loaded: true, Expanded: true, Children: s.Nodes[0].Children}
	s.Nodes[0].Children = []*filetree.FileNode{inner}
	activations := 0
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{Compact: true, Activate: func(filetree.FileTreeItem, bool) { activations++ }})
	}, 500, 400)
	tt.Click("one.go")
	before := activations
	s.CollapseAll()
	tt.Frame()
	if s.Selected != "inner" || len(s.Selection()) != 1 || s.Selection()[0] != s.Item(inner) || activations != before {
		t.Fatal("compact collapse changed to a neighbor or activated a file")
	}
	if !s.Reveal(s.Item(s.Nodes[0])) {
		t.Fatal("root reveal rejected")
	}
	tt.Frame()
	if s.Selected != "inner" || len(s.Selection()) != 1 || s.Selection()[0] != s.Item(inner) {
		t.Fatal("compact reveal failed to use the displayed original directory")
	}
}

func TestFileTreeAutoRevealWaitsForLoadedDataAndRespectsCollapse(t *testing.T) {
	s := outlineTestTree()
	ref := s.Ref
	ref.Path = "/docs/future.go"
	active := filetree.FileTreeItem{Ref: ref, ID: "future"}
	o := filetree.FileTreeOptions{Active: active, AutoReveal: true}
	tt := ui.NewTester(func(c *ui.Context) { filetree.FileTree(c, &s, o) }, 500, 400)
	if s.Selected != "" {
		t.Fatal("unavailable active file selected an unrelated row")
	}
	q := s.Begin(s.Nodes[1])
	s.Apply(q, []*filetree.FileNode{{ID: "future", Name: "future.go", Path: ref.Path}}, "")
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
	s.Nodes[1].Children = append(s.Nodes[1].Children, &filetree.FileNode{ID: active.ID, Name: "future-other.go", Path: active.Ref.Path})
	s.Invalidate()
	o.Active = active
	tt.Frame()
	if s.Query != "future" || s.Selected != "other" {
		t.Fatal("following a visible search result discarded the filter")
	}
}

func TestFileTreeCollapsedCompactSplitKeepsVisibleAncestor(t *testing.T) {
	s := outlineTestTree()
	inner := &filetree.FileNode{ID: "inner", Name: "inner", Path: "/src/inner", Directory: true, Loaded: true, Children: s.Nodes[0].Children}
	s.Nodes[0].Children = []*filetree.FileNode{inner}
	s.Nodes[0].Expanded = false
	tt := ui.NewTester(func(c *ui.Context) { filetree.FileTree(c, &s, filetree.FileTreeOptions{Compact: true}) }, 500, 400)
	tt.Click("src / inner")
	s.Nodes[0].Children = append(s.Nodes[0].Children, &filetree.FileNode{ID: "new", Name: "new.go", Path: "/src/new.go"})
	s.Invalidate()
	tt.Frame()
	if s.Selected != "src" || len(s.Selection()) != 1 || s.Selection()[0] != s.Item(s.Nodes[0]) {
		t.Fatal("collapsed chain split chose a hidden row or neighboring root")
	}
}

func TestFileTreeCompleteEmptyAndUnreadHaveDifferentDisclosure(t *testing.T) {
	s := outlineTestTree()
	s.Nodes = append(s.Nodes, &filetree.FileNode{ID: "unread", Name: "unread", Path: "/unread", Directory: true})
	reads := 0
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{Read: func(filetree.FileTreeRead) { reads++ }})
	}, 500, 400)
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
	var q filetree.FileTreeActionRequest
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{Action: func(request filetree.FileTreeActionRequest) { q = request }})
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

func TestFileTreeCompactDragHoverReadsOnceAfterSynchronousFailure(t *testing.T) {
	s := outlineTestTree()
	dest := &filetree.FileNode{ID: "dest", Name: "dest", Path: "/docs/dest", Directory: true}
	s.Nodes[1].Children = []*filetree.FileNode{dest}
	var reads []filetree.FileTreeRead
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{
			Compact: true,
			Read: func(q filetree.FileTreeRead) {
				reads = append(reads, q)
				if !s.Apply(q, nil, "Read failed") {
					t.Fatal("synchronous read receipt was rejected")
				}
			},
			Action: func(filetree.FileTreeActionRequest) {},
		})
	}, 500, 400)
	from, fromOK := tt.Find("one.go")
	to, toOK := tt.Find("docs / dest")
	if !fromOK || !toOK {
		t.Fatal("missing drag endpoints")
	}
	x, y := from.X+80, from.Y+from.H/2
	tx, ty := to.X+80, to.Y+to.H/2
	tt.Press(x, y)
	tt.Move(x+8, y)
	tt.Move(tx, ty)
	tt.Advance(700 * time.Millisecond)
	if len(reads) != 1 || reads[0].Item != s.Item(dest) {
		t.Fatalf("hover did not issue exactly one read of the original compact target: %v", reads)
	}
}
