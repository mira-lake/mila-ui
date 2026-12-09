package filetree_test

import (
	"bytes"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func TestFileTreeNaturalSortAndFilteredAncestry(t *testing.T) {
	s := filetree.State{Nodes: []*filetree.FileNode{
		{ID: "ten", Name: "item10.go", Path: "/item10.go"},
		{ID: "dir", Name: "folder", Path: "/folder", Directory: true, Loaded: true, Expanded: true, Children: []*filetree.FileNode{{ID: "hidden", Name: "needle.go", Path: "/folder/needle.go", Ignored: true}}},
		{ID: "two", Name: "item2.go", Path: "/item2.go"},
		{ID: "one", Name: "item1.go", Path: "/item1.go"},
	}}
	o := filetree.Options{Sort: filetree.FileTreeSortName, Multiple: true}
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
			s := filetree.State{Nodes: []*filetree.FileNode{{ID: "file", Name: name, Path: "/" + name}}}
			mono := false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(themeui.Theme(dark))
				var tint themeui.Tint
				if mono {
					tint = themeui.TintPercent(0)
				}
				filetree.FileTree(c, &s, filetree.Options{IconTint: tint})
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
			filetree.FileTree(c, &s, filetree.Options{})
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
		s := filetree.State{Nodes: []*filetree.FileNode{{ID: "file", Name: example[0], Path: example[0]}}}
		tt := ui.NewTester(func(c *ui.Context) { filetree.FileTree(c, &s, filetree.Options{}) }, 500, 200)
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
		filetree.FileTree(c, &s, filetree.Options{OnAction: func(request filetree.FileTreeActionRequest) { q = request }})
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
		filetree.FileTree(c, &s, filetree.Options{OnAction: func(filetree.FileTreeActionRequest) {}})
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
		filetree.FileTree(c, &s, filetree.Options{Active: active, Refreshing: busy, OnRefresh: func(ref filetree.FileRef) { refresh = ref }})
	}, 500, 400)
	tt.Click("one.go")
	tt.Key(ui.Shift, ui.KeyF10)
	if !tt.HasText("复制") {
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
		filetree.FileTree(c, &s, filetree.Options{Read: func(filetree.FileTreeRead) { reads++ }, OnAction: func(q filetree.FileTreeActionRequest) { moved = q }})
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
	if s.CanMove([]filetree.Item{s.Item(s.Nodes[0].Children[0])}, s.Item(s.Nodes[1])) {
		t.Fatal("move entered a symbolic-link target")
	}
}

func TestFileTreeCompactCollapseAndRevealUseDisplayedOriginal(t *testing.T) {
	s := outlineTestTree()
	inner := &filetree.FileNode{ID: "inner", Name: "inner", Path: "/src/inner", Directory: true, Loaded: true, Expanded: true, Children: s.Nodes[0].Children}
	s.Nodes[0].Children = []*filetree.FileNode{inner}
	activations := 0
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{Compact: true, OnActivate: func(filetree.Item, bool) { activations++ }})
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
	active := filetree.Item{Ref: ref, ID: "future"}
	o := filetree.Options{Active: active, AutoReveal: true}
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
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{Compact: true, FolderClick: filetree.FileTreeFolderClickSelectOnly})
	}, 500, 400)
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
		filetree.FileTree(c, &s, filetree.Options{Read: func(filetree.FileTreeRead) { reads++ }})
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
		filetree.FileTree(c, &s, filetree.Options{OnAction: func(request filetree.FileTreeActionRequest) { q = request }})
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
		filetree.FileTree(c, &s, filetree.Options{
			Compact: true,
			Read: func(q filetree.FileTreeRead) {
				reads = append(reads, q)
				if !s.Apply(q, nil, "Read failed") {
					t.Fatal("synchronous read receipt was rejected")
				}
			},
			OnAction: func(filetree.FileTreeActionRequest) {},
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

func TestFileTreeFolderClickToggleAndSelectOnly(t *testing.T) {
	// Default (zero value) toggles expandable directories on plain primary click
	// and Enter, while protecting modifier multi-select, arrows, trailing buttons,
	// and keyboard cursor moves.
	s := outlineTestTree()
	s.Nodes[0].Expanded = false
	unread := &filetree.FileNode{ID: "lazy", Name: "lazy", Path: "/lazy", Directory: true}
	s.Nodes = append(s.Nodes, unread)
	var reads []filetree.FileTreeRead
	trailingClicks := 0
	opts := filetree.Options{
		Multiple: true,
		Read:     func(q filetree.FileTreeRead) { reads = append(reads, q) },
	}
	tt := ui.NewTester(func(c *ui.Context) {
		o := opts
		o.Trailing = func(item filetree.Item) {
			if item.ID == "src" {
				ui.Button(c.Key("info"), "Info").OnClick(func() { trailingClicks++ })
			}
		}
		filetree.FileTree(c, &s, o)
	}, 520, 420)

	// 1. Plain click on closed folder expands it and selects it.
	if err := tt.Click("src"); err != nil {
		t.Fatal(err)
	}
	if !s.Nodes[0].Expanded || !tt.HasText("one.go") {
		t.Fatal("default plain click did not expand folder")
	}

	// 2. Rapid second click (within double-click window) collapses it cleanly once.
	tt.Advance(20 * time.Millisecond)
	if err := tt.Click("src"); err != nil {
		t.Fatal(err)
	}
	if s.Nodes[0].Expanded || tt.HasText("one.go") {
		t.Fatal("rapid second click did not collapse folder cleanly")
	}

	// 3. Clicking the trailing control does not toggle the folder.
	if err := tt.Click("Info"); err != nil {
		t.Fatal(err)
	}
	if trailingClicks != 1 || s.Nodes[0].Expanded {
		t.Fatalf("trailing click=%d expanded=%t, want 1 and false", trailingClicks, s.Nodes[0].Expanded)
	}

	// 4. Clicking the left disclosure arrow toggles once without double-firing.
	srcRow, ok := tt.AccessByRole(ui.RoleTreeItem, "src")
	if !ok {
		t.Fatal("missing src tree item")
	}
	tt.Advance(500 * time.Millisecond)
	tt.ClickAt(srcRow.Bounds.X+14, srcRow.Bounds.Y+srcRow.Bounds.H/2)
	if !s.Nodes[0].Expanded || !tt.HasText("one.go") {
		t.Fatal("arrow click failed or double-toggled folder")
	}

	// 5. Ctrl+click (even rapid double Ctrl+click) does not collapse the folder.
	tt.Advance(500 * time.Millisecond)
	if err := tt.ClickWith(ui.Ctrl, "src"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(20 * time.Millisecond)
	if err := tt.ClickWith(ui.Ctrl, "src"); err != nil {
		t.Fatal(err)
	}
	if !s.Nodes[0].Expanded {
		t.Fatal("Ctrl+click unexpectedly toggled folder expansion")
	}

	// 6. Plain click on an unread directory expands it and starts exactly one read.
	if err := tt.Click("lazy"); err != nil {
		t.Fatal(err)
	}
	if !unread.Expanded || len(reads) != 1 || reads[0].Node != "lazy" {
		t.Fatalf("plain click on unread dir: expanded=%t reads=%v", unread.Expanded, reads)
	}

	// 7. Complete empty directory does not expand on click.
	if err := tt.Click("docs"); err != nil {
		t.Fatal(err)
	}
	if s.Nodes[1].Expanded {
		t.Fatal("complete empty directory should not expand on click")
	}

	// 8. Arrow navigation over a directory does not expand it; Enter toggles it.
	s.Nodes[0].Expanded = false
	s.Invalidate()
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	if s.Nodes[0].Expanded {
		t.Fatal("keyboard Up over collapsed folder should not auto-expand it")
	}
	tt.Key(0, ui.KeyEnter)
	if !s.Nodes[0].Expanded {
		t.Fatal("Enter on focused folder did not toggle expansion")
	}

	// 9. SelectOnly mode restores classic click-to-select-only behavior.
	s.Nodes[0].Expanded = false
	s.Invalidate()
	opts.FolderClick = filetree.FileTreeFolderClickSelectOnly
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	if err := tt.Click("src"); err != nil {
		t.Fatal(err)
	}
	if s.Nodes[0].Expanded || tt.HasText("one.go") {
		t.Fatal("FileTreeFolderClickSelectOnly unexpectedly expanded folder on click")
	}
	tt.Key(0, ui.KeyEnter)
	if s.Nodes[0].Expanded {
		t.Fatal("FileTreeFolderClickSelectOnly unexpectedly expanded folder on Enter")
	}
	tt.Key(0, ui.KeyRight)
	if !s.Nodes[0].Expanded || !tt.HasText("one.go") {
		t.Fatal("FileTreeFolderClickSelectOnly broke keyboard Right disclosure")
	}
}

func TestFileTreeFolderClickReleaseIndentAndMultiSelectEnter(t *testing.T) {
	t.Run("RapidSecondPressWaitsForReleaseAndRespectsCancelDragAndCursorShift", func(t *testing.T) {
		src := &filetree.FileNode{
			ID: "src", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: false,
			Children: []*filetree.FileNode{{ID: "one", Name: "one.go", Path: "/src/one.go"}},
		}
		docs := &filetree.FileNode{
			ID: "docs", Name: "docs", Path: "/docs", Directory: true, Loaded: true, Expanded: false,
			Children: []*filetree.FileNode{{ID: "guide", Name: "guide.md", Path: "/docs/guide.md"}},
		}
		lazy := &filetree.FileNode{ID: "lazy", Name: "lazy", Path: "/lazy", Directory: true, Expanded: true}
		s := filetree.State{Nodes: []*filetree.FileNode{src, docs, lazy}}
		var reads []filetree.FileTreeRead
		var actions []filetree.FileTreeActionRequest
		tt := ui.NewTester(func(c *ui.Context) {
			filetree.FileTree(c, &s, filetree.Options{
				Read:     func(q filetree.FileTreeRead) { reads = append(reads, q) },
				OnAction: func(q filetree.FileTreeActionRequest) { actions = append(actions, q) },
			})
		}, 520, 420)

		rowCenter := func(label string) (float32, float32) {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("missing row %q", label)
			}
			// Stay clearly right of the indent + 18px disclosure arrow.
			return r.X + 80, r.Y + r.H/2
		}

		// 1. Expand src, then hold rapid 2nd press: must not collapse before release or after cancel.
		sx, sy := rowCenter("src")
		tt.ClickAt(sx, sy)
		if !src.Expanded {
			t.Fatal("first click did not expand src")
		}
		tt.Advance(20 * time.Millisecond)
		tt.Press(sx, sy)
		if !src.Expanded {
			t.Fatal("rapid second press collapsed src before release")
		}
		tt.CancelPress()
		if !src.Expanded {
			t.Fatal("canceled rapid second press collapsed src")
		}

		// 1b. A rapid 3rd click after a canceled 2nd press still collapses src cleanly.
		tt.Advance(20 * time.Millisecond)
		tt.ClickAt(sx, sy)
		if src.Expanded {
			t.Fatal("rapid third click after cancel did not collapse src")
		}

		// 2. Rapid second press followed by drag onto docs must move without collapsing src.
		tt.Advance(600 * time.Millisecond)
		tt.ClickAt(sx, sy)
		if !src.Expanded {
			t.Fatal("slow click did not re-expand src")
		}
		dx, dy := rowCenter("docs")
		tt.Advance(20 * time.Millisecond)
		tt.Press(sx, sy)
		if !src.Expanded {
			t.Fatal("rapid second press before drag collapsed src")
		}
		tt.Move(sx+10, sy)
		tt.Move(dx, dy)
		tt.Release(dx, dy)
		if !src.Expanded {
			t.Fatal("dragging from rapid second press collapsed src")
		}
		if len(actions) != 1 || actions[0].Action != filetree.FileTreeMove || actions[0].Target != s.Item(docs) {
			t.Fatalf("drag from rapid second press did not issue expected move: %+v", actions)
		}
		s.ResolveAction(actions[0], "")
		tt.Frame()

		// 3. Unread directory: collapse, rapid 2nd press + move outside + release must neither expand nor read.
		lx, ly := rowCenter("lazy")
		tt.Advance(600 * time.Millisecond)
		tt.ClickAt(lx, ly)
		if lazy.Expanded || len(reads) != 0 {
			t.Fatalf("collapsing unread lazy: expanded=%t reads=%v", lazy.Expanded, reads)
		}
		tt.Advance(20 * time.Millisecond)
		tt.Press(lx, ly)
		if lazy.Expanded || len(reads) != 0 {
			t.Fatalf("rapid second press on collapsed unread dir triggered expansion/read before release: expanded=%t reads=%v", lazy.Expanded, reads)
		}
		dx, dy = rowCenter("docs")
		tt.Move(dx, dy)
		tt.Release(dx, dy)
		if lazy.Expanded || len(reads) != 0 {
			t.Fatalf("releasing rapid second press outside unread dir triggered expansion/read: expanded=%t reads=%v", lazy.Expanded, reads)
		}

		// 4. Cursor shifts to docs between 1st click and rapid 2nd press+release on src: must toggle src, not docs.
		tt.Advance(600 * time.Millisecond)
		sx, sy = rowCenter("src")
		if !src.Expanded {
			tt.ClickAt(sx, sy)
			tt.Advance(600 * time.Millisecond)
		}
		tt.ClickAt(sx, sy)
		if src.Expanded {
			t.Fatal("click did not collapse src before shift check")
		}
		tt.Advance(600 * time.Millisecond)
		tt.ClickAt(sx, sy)
		if !src.Expanded {
			t.Fatal("click did not expand src before shift check")
		}
		s.Selected = "docs"
		tt.Frame()
		tt.Advance(20 * time.Millisecond)
		tt.Press(sx, sy)
		if !src.Expanded || docs.Expanded {
			t.Fatalf("press after cursor shift toggled early: src=%t docs=%t", src.Expanded, docs.Expanded)
		}
		tt.Release(sx, sy)
		if src.Expanded || docs.Expanded {
			t.Fatalf("release after cursor shift toggled wrong folder: src=%t docs=%t", src.Expanded, docs.Expanded)
		}
	})

	t.Run("DeepIndentClickTogglesFolder", func(t *testing.T) {
		deep := &filetree.FileNode{
			ID: "deep", Name: "deep", Path: "/root/mid/deep", Directory: true, Loaded: true, Expanded: false,
			Children: []*filetree.FileNode{{ID: "leaf", Name: "leaf.go", Path: "/root/mid/deep/leaf.go"}},
		}
		mid := &filetree.FileNode{
			ID: "mid", Name: "mid", Path: "/root/mid", Directory: true, Loaded: true, Expanded: true,
			Children: []*filetree.FileNode{deep},
		}
		root := &filetree.FileNode{
			ID: "root", Name: "root", Path: "/root", Directory: true, Loaded: true, Expanded: true,
			Children: []*filetree.FileNode{mid},
		}
		s := filetree.State{Nodes: []*filetree.FileNode{root}}
		tt := ui.NewTester(func(c *ui.Context) {
			filetree.FileTree(c, &s, filetree.Options{})
		}, 480, 360)

		deepRow, ok := tt.AccessByRole(ui.RoleTreeItem, "deep")
		if !ok {
			t.Fatal("missing deep tree item")
		}
		// Depth 2 indent spans [0..30) left of the disclosure arrow at [30..48).
		indentX := deepRow.Bounds.X + 12
		indentY := deepRow.Bounds.Y + deepRow.Bounds.H/2
		tt.ClickAt(indentX, indentY)
		if !deep.Expanded || !tt.HasText("leaf.go") {
			t.Fatal("first click on deep folder indent area did not expand it")
		}
		tt.Advance(20 * time.Millisecond)
		tt.ClickAt(indentX, indentY)
		if deep.Expanded || tt.HasText("leaf.go") {
			t.Fatal("rapid second click on deep folder indent area did not collapse it")
		}
	})

	t.Run("MultipleModeEnterOnUnselectedDirectoryUpdatesSelection", func(t *testing.T) {
		if runtime.GOOS == "darwin" {
			t.Skip("Ctrl+Down cursor-only navigation is non-macOS native list behavior")
		}
		readme := &filetree.FileNode{ID: "readme", Name: "README.md", Path: "/README.md"}
		src := &filetree.FileNode{
			ID: "src", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: false,
			Children: []*filetree.FileNode{{ID: "one", Name: "one.go", Path: "/src/one.go"}},
		}
		s := filetree.State{Nodes: []*filetree.FileNode{readme, src}}
		var callbacks [][]filetree.Item
		tt := ui.NewTester(func(c *ui.Context) {
			filetree.FileTree(c, &s, filetree.Options{
				Multiple:    true,
				OnSelection: func(items []filetree.Item) { callbacks = append(callbacks, items) },
			})
		}, 480, 360)

		if err := tt.Click("README.md"); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyDown)
		before := s.Selection()
		if len(before) != 1 || before[0].ID != "readme" || src.Expanded {
			t.Fatalf("Ctrl+Down should move cursor without selecting or expanding src: sel=%v expanded=%t", before, src.Expanded)
		}
		callbacks = nil
		tt.Key(0, ui.KeyEnter)
		after := s.Selection()
		if !src.Expanded {
			t.Fatal("Enter on unselected cursor directory did not expand it")
		}
		if len(after) != 1 || after[0].ID != "src" {
			t.Fatalf("Enter on unselected cursor directory did not update Selection(): got %v", after)
		}
		if len(callbacks) != 1 || len(callbacks[0]) != 1 || callbacks[0][0].ID != "src" {
			t.Fatalf("Enter on unselected cursor directory should emit one OnSelection([src]): got %v", callbacks)
		}
	})
}

func TestFileTreeContextMenuOpenInTabFilesOnly(t *testing.T) {
	s := outlineTestTree()
	var opened []filetree.Item
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{
			ReadOnly:    true,
			OnOpenInTab: func(item filetree.Item) { opened = append(opened, item) },
		})
	}, 480, 360)
	tt.SetLocale("en")
	tt.Frame()

	// Right-clicking a file exposes "Open in tab" and fires OpenInTab.
	if err := tt.RightClick("one.go"); err != nil {
		t.Fatalf("right-click one.go: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Open in tab"); err != nil {
		t.Fatalf("click Open in tab on file context menu: %v", err)
	}
	tt.Frame()
	if len(opened) != 1 || opened[0].Ref.Path != "/src/one.go" {
		t.Fatalf("OpenInTab = %+v, want [/src/one.go]", opened)
	}

	// Right-clicking a directory omits "Open in tab".
	if err := tt.RightClick("docs"); err != nil {
		t.Fatalf("right-click docs: %v", err)
	}
	tt.Frame()
	if tt.HasText("Open in tab") {
		t.Fatal("directory context menu must not show Open in tab")
	}
}
