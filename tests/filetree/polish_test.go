package filetree_test

import (
	"bytes"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func TestFileTreeNaturalSortAndFilteredAncestry(t *testing.T) {
	st := filetree.State{Nodes: []*filetree.FileNode{
		{ID: "ten", Name: "item10.go", Path: "/item10.go"},
		{ID: "dir", Name: "folder", Path: "/folder", Directory: true, Loaded: true, Expanded: true, Children: []*filetree.FileNode{{ID: "hidden", Name: "needle.go", Path: "/folder/needle.go", Ignored: true}}},
		{ID: "two", Name: "item2.go", Path: "/item2.go"},
		{ID: "one", Name: "item1.go", Path: "/item1.go"},
	}}
	sortSig := ui.NewSignal(filetree.FileTreeSortName)
	hideIgnoredSig := ui.NewSignal(false)
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			SortFunc:        sortSig.Get,
			HideIgnoredFunc: hideIgnoredSig.Get,
			Multiple:        true,
		})
	}, testkit.WithSize(400, 400))
	var previous float32 = -1
	for _, label := range []string{"folder", "item1.go", "item2.go", "item10.go"} {
		row, ok := h.Find(label)
		if !ok || row.Y <= previous {
			t.Fatalf("natural order missing at %s", label)
		}
		previous = row.Y
	}
	if st.Nodes[0].ID != "ten" {
		t.Fatal("sort mutated authority")
	}
	clickControl(t, h, "item10.go")
	clickWith(t, h, ui.Ctrl, "item2.go")
	if selected := st.Selection(); len(selected) != 2 || selected[0].ID != "ten" || selected[1].ID != "two" {
		t.Fatal("projection sort changed selection source order")
	}
	clickControl(t, h, "item10.go")
	sortSig.Set(filetree.FileTreeSortHost)
	h.Frame()
	if st.Selected != "ten" || len(st.Selection()) != 1 || st.Selection()[0].ID != "ten" {
		t.Fatal("sort change retargeted the native cursor")
	}
	st.SetQuery("needle")
	hideIgnoredSig.Set(true)
	h.Frame()
	if h.HasText("folder") || h.HasText("needle.go") {
		t.Fatal("a filtered-only match left an empty ancestor")
	}
	if st.Reveal(st.Item(st.Nodes[1].Children[0])) {
		t.Fatal("reported a reveal into an excluded subtree")
	}
	hideIgnoredSig.Set(false)
	h.Frame()
	if !h.HasText("folder") || !h.HasText("needle.go") || st.Nodes[1].Children[0].Ignored != true {
		t.Fatal("filter failed to restore original data")
	}
	for _, pair := range [][2]string{{"part2", "part10"}, {"99999999999999999999", "100000000000000000000"}, {"000", "0x"}, {"a2z", "a10a"}} {
		if filetree.NaturalCompareFiles(pair[0], pair[1]) >= 0 {
			t.Fatalf("natural compare %q", pair)
		}
	}
}

func TestFileTreeGlyphsAndUnicodeHighlights(t *testing.T) {
	for _, mode := range []themeui.AppearanceMode{themeui.AppearanceLight, themeui.AppearanceDark} {
		for _, name := range []string{"probe.mjs", "probe.cjs", "view.tsx", "main.go", "schema.json", "README.md", ".gitignore", "unknown.weird"} {
			st := filetree.State{Nodes: []*filetree.FileNode{{ID: "file", Name: name, Path: "/" + name}}}
			monoSig := ui.NewSignal(false)
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{
					IconTintFunc: func() themeui.Tint {
						if monoSig.Get() {
							return themeui.TintPercent(0)
						}
						return themeui.Tint{}
					},
				})
			}, testkit.WithSize(400, 160), testkit.WithMode(mode))
			if _, ok := h.AccessByRole(ui.RoleTreeItem, name); !ok {
				t.Fatalf("missing file presentation for %s", name)
			}
			before := bytes.Clone(h.Image().Pix)
			monoSig.Set(true)
			h.Frame()
			if name == "main.go" && bytes.Equal(before, h.Image().Pix) {
				t.Fatal("monochrome option did not change the language glyph")
			}
		}
		st := outlineTestTree()
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{})
		}, testkit.WithSize(400, 300), testkit.WithMode(mode))
		before := bytes.Clone(h.Image().Pix)
		st.Nodes[0].Expanded = false
		st.Invalidate()
		h.Frame()
		row, ok := h.AccessByRole(ui.RoleTreeItem, "src")
		if !ok || row.Expanded || bytes.Equal(before, h.Image().Pix) {
			t.Fatal("open and closed folder presentation is indistinguishable")
		}
	}
	for _, example := range [][2]string{{"目录/测试.mjs", "测试"}, {"GoÖ.go", "ö"}, {"mJs.test.mjs", "mjs"}, {"中文.txt", "none"}} {
		st := filetree.State{Nodes: []*filetree.FileNode{{ID: "file", Name: example[0], Path: example[0]}}}
		h := testkit.New(t, func() { filetree.FileTree(&st, filetree.Options{}) }, testkit.WithSize(500, 200))
		if !h.HasText(example[0]) {
			t.Fatal("source text changed")
		}
		st.SetQuery(example[1])
		h.Frame()
		if (example[1] != "none") != h.HasText(example[0]) {
			t.Fatalf("Unicode highlight/filter changed source text: %q", example)
		}
	}
}

func TestFileTreeRenameStemSelectionAndSnapshotFollowing(t *testing.T) {
	st := outlineTestTree()
	var q filetree.FileTreeActionRequest
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{OnAction: func(request filetree.FileTreeActionRequest) { q = request }})
	}, testkit.WithSize(500, 400))
	clickControl(t, h, "one.go")
	h.Key(0, ui.KeyF2)
	h.Frame()
	h.Type("renamed")
	h.Key(0, ui.KeyEnter)
	if q.Name != "renamed.go" || q.Target.Ref.Path != "/src/one.go" {
		t.Fatalf("F2 did not select only the stem: %+v", q)
	}
	n := st.Nodes[0].Children[0]
	n.Name, n.Path = "renamed.go", "/src/renamed.go"
	st.Invalidate()
	st.ResolveAction(q, "")
	h.Frame()
	if current := st.Selection(); len(current) != 1 || current[0].ID != "one" || current[0].Ref.Path != n.Path {
		t.Fatalf("rename lost stable choice: %+v", current)
	}
	if q.Target.Ref.Path != "/src/one.go" {
		t.Fatal("snapshot retargeted the frozen operation")
	}
}

func TestFileTreeHiddenAndRemovedDraftCanBeCancelled(t *testing.T) {
	st := outlineTestTree()
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{OnAction: func(filetree.FileTreeActionRequest) {}})
	}, testkit.WithSize(500, 400))
	clickControl(t, h, "one.go")
	h.Key(0, ui.KeyF2)
	h.Frame()
	h.Type("draft")
	st.CollapseAll()
	h.Frame()
	if !h.HasText("名称") || fileTreeDraft(t, h) != "draft.go" {
		t.Fatal("collapse hid or discarded the name draft")
	}
	st.Replace([]*filetree.FileNode{st.Nodes[1]})
	h.Frame()
	if !h.HasText("此对象已不可用") || !h.HasText("取消") {
		t.Fatal("removed target made its draft unreachable")
	}
	if err := h.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if h.HasText("名称") {
		t.Fatal("could not cancel original unavailable draft")
	}
}

func TestFileTreeToolbarOriginalSourceAndKeyboardMenu(t *testing.T) {
	st := outlineTestTree()
	active := st.Item(st.Nodes[0].Children[1])
	var refresh filetree.FileRef
	busy := ui.NewSignal(false)
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Active:         active,
			RefreshingFunc: busy.Get,
			OnRefresh:      func(ref filetree.FileRef) { refresh = ref },
		})
	}, testkit.WithSize(500, 400))
	clickControl(t, h, "one.go")
	h.Key(ui.Shift, ui.KeyF10)
	if !h.HasText("复制") {
		t.Fatal("native tree keyboard menu did not open")
	}
	h.Key(0, ui.KeyEscape)
	if err := h.Click("定位当前文件"); err != nil {
		t.Fatal(err)
	}
	if st.Selected != "two" {
		t.Fatal("reveal followed cursor rather than the host's active file")
	}
	h.Click("刷新文件")
	if refresh.Server != st.Ref.Server || refresh.Session != st.Ref.Session || refresh.Path != st.Ref.Root {
		t.Fatalf("wrong refresh source: %+v", refresh)
	}
	refresh = filetree.FileRef{}
	busy.Set(true)
	h.Frame()
	h.Click("刷新文件")
	if refresh != (filetree.FileRef{}) {
		t.Fatal("busy refresh submitted twice")
	}
}

func TestFileTreeDragHoverExpandsWithoutDuplicateRead(t *testing.T) {
	st := outlineTestTree()
	st.Nodes[1].Loaded = false
	reads := 0
	var moved filetree.FileTreeActionRequest
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Read:     func(filetree.FileTreeRead) { reads++ },
			OnAction: func(q filetree.FileTreeActionRequest) { moved = q },
		})
	}, testkit.WithSize(500, 400))
	from, _ := h.Find("one.go")
	to, _ := h.Find("docs")
	pressAt(h, from.X+80, from.Y+from.H/2)
	moveAt(h, from.X+90, from.Y+from.H/2)
	moveAt(h, to.X+80, to.Y+to.H/2)
	h.Advance(700 * time.Millisecond)
	if !st.Nodes[1].Expanded || reads != 1 {
		t.Fatalf("hover did not expand/read once: %d", reads)
	}
	h.Advance(time.Second)
	if reads != 1 {
		t.Fatal("hover repeated a pending read")
	}
	releaseAt(h, to.X+80, to.Y+to.H/2)
	if moved.Action != filetree.FileTreeMove || moved.Target.ID != "docs" {
		t.Fatal("hover expansion lost the original drop target")
	}
	st.ResolveAction(moved, "")
	st.Nodes[1].LinkTarget = "/other"
	if st.CanMove([]filetree.Item{st.Item(st.Nodes[0].Children[0])}, st.Item(st.Nodes[1])) {
		t.Fatal("move entered a symbolic-link target")
	}
}

func TestFileTreeCompactCollapseAndRevealUseDisplayedOriginal(t *testing.T) {
	st := outlineTestTree()
	inner := &filetree.FileNode{ID: "inner", Name: "inner", Path: "/src/inner", Directory: true, Loaded: true, Expanded: true, Children: st.Nodes[0].Children}
	st.Nodes[0].Children = []*filetree.FileNode{inner}
	activations := 0
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Compact: true, OnActivate: func(filetree.Item, bool) { activations++ }})
	}, testkit.WithSize(500, 400))
	clickControl(t, h, "one.go")
	before := activations
	st.CollapseAll()
	h.Frame()
	if st.Selected != "inner" || len(st.Selection()) != 1 || st.Selection()[0] != st.Item(inner) || activations != before {
		t.Fatal("compact collapse changed to a neighbor or activated a file")
	}
	if !st.Reveal(st.Item(st.Nodes[0])) {
		t.Fatal("root reveal rejected")
	}
	h.Frame()
	if st.Selected != "inner" || len(st.Selection()) != 1 || st.Selection()[0] != st.Item(inner) {
		t.Fatal("compact reveal failed to use the displayed original directory")
	}
}

func TestFileTreeAutoRevealWaitsForLoadedDataAndRespectsCollapse(t *testing.T) {
	st := outlineTestTree()
	ref := st.Ref
	ref.Path = "/docs/future.go"
	activeSig := ui.NewSignal(filetree.Item{Ref: ref, ID: "future"})
	autoRevealSig := ui.NewSignal(true)
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{ActiveFunc: activeSig.Get, AutoRevealFunc: autoRevealSig.Get})
	}, testkit.WithSize(500, 400))
	if st.Selected != "" {
		t.Fatal("unavailable active file selected an unrelated row")
	}
	q := st.Begin(st.Nodes[1])
	st.Apply(q, []*filetree.FileNode{{ID: "future", Name: "future.go", Path: ref.Path}}, "")
	h.Frame()
	if !h.HasText("future.go") || st.Selected != "future" || !st.Nodes[1].Expanded {
		t.Fatal("pending active file was not revealed after its read")
	}
	st.CollapseAll()
	h.Frame()
	h.Frame()
	if st.Nodes[1].Expanded {
		t.Fatal("unchanged active file undid an explicit collapse")
	}
	autoRevealSig.Set(false)
	h.Frame()
	autoRevealSig.Set(true)
	h.Frame()
	if !st.Nodes[1].Expanded {
		t.Fatal("enabling follow did not reveal the current file")
	}
	st.SetQuery("future")
	h.Frame()
	nextActive := filetree.Item{Ref: ref, ID: "other"}
	nextActive.Ref.Path = "/docs/other.go"
	st.Nodes[1].Children = append(st.Nodes[1].Children, &filetree.FileNode{ID: nextActive.ID, Name: "future-other.go", Path: nextActive.Ref.Path})
	st.Invalidate()
	activeSig.Set(nextActive)
	h.Frame()
	if st.Query != "future" || st.Selected != "other" {
		t.Fatal("following a visible search result discarded the filter")
	}
}

func TestFileTreeCollapsedCompactSplitKeepsVisibleAncestor(t *testing.T) {
	st := outlineTestTree()
	inner := &filetree.FileNode{ID: "inner", Name: "inner", Path: "/src/inner", Directory: true, Loaded: true, Children: st.Nodes[0].Children}
	st.Nodes[0].Children = []*filetree.FileNode{inner}
	st.Nodes[0].Expanded = false
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Compact: true, FolderClick: filetree.FileTreeFolderClickSelectOnly})
	}, testkit.WithSize(500, 400))
	clickControl(t, h, "src / inner")
	st.Nodes[0].Children = append(st.Nodes[0].Children, &filetree.FileNode{ID: "new", Name: "new.go", Path: "/src/new.go"})
	st.Invalidate()
	h.Frame()
	if st.Selected != "src" || len(st.Selection()) != 1 || st.Selection()[0] != st.Item(st.Nodes[0]) {
		t.Fatal("collapsed chain split chose a hidden row or neighboring root")
	}
}

func TestFileTreeCompleteEmptyAndUnreadHaveDifferentDisclosure(t *testing.T) {
	st := outlineTestTree()
	st.Nodes = append(st.Nodes, &filetree.FileNode{ID: "unread", Name: "unread", Path: "/unread", Directory: true})
	reads := 0
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Read: func(filetree.FileTreeRead) { reads++ }})
	}, testkit.WithSize(500, 400))
	empty, emptyOK := h.AccessByRole(ui.RoleTreeItem, "docs")
	unread, unreadOK := h.AccessByRole(ui.RoleTreeItem, "unread")
	if !emptyOK || !unreadOK || empty.Expandable || !unread.Expandable {
		t.Fatal("complete empty and unread directories share a disclosure state")
	}
	clickControl(t, h, "unread")
	h.Key(0, ui.KeyRight)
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
	st := outlineTestTree()
	var q filetree.FileTreeActionRequest
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{OnAction: func(request filetree.FileTreeActionRequest) { q = request }})
	}, testkit.WithSize(500, 400))
	clickControl(t, h, "one.go")
	h.Key(0, ui.KeyF2)
	h.Frame()
	h.Type("draft")
	switch change {
	case "collapse":
		st.CollapseAll()
	case "filter":
		st.SetQuery("unmatched")
	case "remove-and-return":
		children := st.Nodes[0].Children
		st.Nodes[0].Children = nil
		st.Invalidate()
		h.Frame()
		if !h.HasText("此对象已不可用，可取消草稿后重新选择。") {
			t.Fatal("missing target was not identified")
		}
		st.Nodes[0].Children = children
		st.Invalidate()
	}
	h.Frame()
	if err := h.Click("名称"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	h.Key(0, ui.KeyEnter)
	if q.Name != "one.go" {
		t.Fatalf("%s discarded native name undo: %+v", change, q)
	}
}

func TestFileTreeCompactDragHoverReadsOnceAfterSynchronousFailure(t *testing.T) {
	st := outlineTestTree()
	dest := &filetree.FileNode{ID: "dest", Name: "dest", Path: "/docs/dest", Directory: true}
	st.Nodes[1].Children = []*filetree.FileNode{dest}
	var reads []filetree.FileTreeRead
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Compact: true,
			Read: func(q filetree.FileTreeRead) {
				reads = append(reads, q)
				if !st.Apply(q, nil, "Read failed") {
					t.Fatal("synchronous read receipt was rejected")
				}
			},
			OnAction: func(filetree.FileTreeActionRequest) {},
		})
	}, testkit.WithSize(500, 400))
	from, fromOK := h.Find("one.go")
	to, toOK := h.Find("docs / dest")
	if !fromOK || !toOK {
		t.Fatal("missing drag endpoints")
	}
	x, y := from.X+80, from.Y+from.H/2
	tx, ty := to.X+80, to.Y+to.H/2
	pressAt(h, x, y)
	moveAt(h, x+8, y)
	moveAt(h, tx, ty)
	h.Advance(700 * time.Millisecond)
	if len(reads) != 1 || reads[0].Item != st.Item(dest) {
		t.Fatalf("hover did not issue exactly one read of the original compact target: %v", reads)
	}
}

func TestFileTreeFolderClickToggleAndSelectOnly(t *testing.T) {
	st := outlineTestTree()
	st.Nodes[0].Expanded = false
	unread := &filetree.FileNode{ID: "lazy", Name: "lazy", Path: "/lazy", Directory: true}
	st.Nodes = append(st.Nodes, unread)
	var reads []filetree.FileTreeRead
	trailingClicks := 0
	folderClickSig := ui.NewSignal(filetree.FileTreeFolderClickToggle)
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Multiple:        true,
			FolderClickFunc: folderClickSig.Get,
			Read:            func(q filetree.FileTreeRead) { reads = append(reads, q) },
			Trailing: func(item filetree.Item) {
				if item.ID == "src" {
					ui.Button("Info").OnClick(func() { trailingClicks++ })
				}
			},
		})
	}, testkit.WithSize(520, 420))

	// 1. Plain click on closed folder expands it and selects it.
	if err := h.Click("src"); err != nil {
		t.Fatal(err)
	}
	if !st.Nodes[0].Expanded || !h.HasText("one.go") {
		t.Fatal("default plain click did not expand folder")
	}

	// 2. Rapid second click (within double-click window) collapses it cleanly once.
	h.Advance(20 * time.Millisecond)
	if err := h.Click("src"); err != nil {
		t.Fatal(err)
	}
	if st.Nodes[0].Expanded || h.HasText("one.go") {
		t.Fatal("rapid second click did not collapse folder cleanly")
	}

	// 3. Clicking the trailing control does not toggle the folder.
	if err := h.Click("Info"); err != nil {
		t.Fatal(err)
	}
	if trailingClicks != 1 || st.Nodes[0].Expanded {
		t.Fatalf("trailing click=%d expanded=%t, want 1 and false", trailingClicks, st.Nodes[0].Expanded)
	}

	// 4. Clicking the left disclosure arrow toggles once without double-firing.
	srcRow, ok := h.AccessByRole(ui.RoleTreeItem, "src")
	if !ok {
		t.Fatal("missing src tree item")
	}
	h.Advance(500 * time.Millisecond)
	clickAt(h, srcRow.Bounds.X+14, srcRow.Bounds.Y+srcRow.Bounds.H/2)
	if !st.Nodes[0].Expanded || !h.HasText("one.go") {
		t.Fatal("arrow click failed or double-toggled folder")
	}

	// 5. Ctrl+click (even rapid double Ctrl+click) does not collapse the folder.
	h.Advance(500 * time.Millisecond)
	clickWith(t, h, ui.Ctrl, "src")
	h.Advance(20 * time.Millisecond)
	clickWith(t, h, ui.Ctrl, "src")
	if !st.Nodes[0].Expanded {
		t.Fatal("Ctrl+click unexpectedly toggled folder expansion")
	}

	// 6. Plain click on an unread directory expands it and starts exactly one read.
	if err := h.Click("lazy"); err != nil {
		t.Fatal(err)
	}
	if !unread.Expanded || len(reads) != 1 || reads[0].Node != "lazy" {
		t.Fatalf("plain click on unread dir: expanded=%t reads=%v", unread.Expanded, reads)
	}

	// 7. Complete empty directory does not expand on click.
	if err := h.Click("docs"); err != nil {
		t.Fatal(err)
	}
	if st.Nodes[1].Expanded {
		t.Fatal("complete empty directory should not expand on click")
	}

	// 8. Arrow navigation over a directory does not expand it; Enter toggles it.
	st.Nodes[0].Expanded = false
	st.Invalidate()
	h.Frame()
	h.Key(0, ui.KeyUp)
	if st.Nodes[0].Expanded {
		t.Fatal("keyboard Up over collapsed folder should not auto-expand it")
	}
	h.Key(0, ui.KeyEnter)
	if !st.Nodes[0].Expanded {
		t.Fatal("Enter on focused folder did not toggle expansion")
	}

	// 9. SelectOnly mode restores classic click-to-select-only behavior.
	st.Nodes[0].Expanded = false
	st.Invalidate()
	folderClickSig.Set(filetree.FileTreeFolderClickSelectOnly)
	h.Frame()
	h.Advance(500 * time.Millisecond)
	if err := h.Click("src"); err != nil {
		t.Fatal(err)
	}
	if st.Nodes[0].Expanded || h.HasText("one.go") {
		t.Fatal("FileTreeFolderClickSelectOnly unexpectedly expanded folder on click")
	}
	h.Key(0, ui.KeyEnter)
	if st.Nodes[0].Expanded {
		t.Fatal("FileTreeFolderClickSelectOnly unexpectedly expanded folder on Enter")
	}
	h.Key(0, ui.KeyRight)
	if !st.Nodes[0].Expanded || !h.HasText("one.go") {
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
		st := filetree.State{Nodes: []*filetree.FileNode{src, docs, lazy}}
		var reads []filetree.FileTreeRead
		var actions []filetree.FileTreeActionRequest
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{
				Read:     func(q filetree.FileTreeRead) { reads = append(reads, q) },
				OnAction: func(q filetree.FileTreeActionRequest) { actions = append(actions, q) },
			})
		}, testkit.WithSize(520, 420))

		rowCenter := func(label string) (float32, float32) {
			r, ok := h.Find(label)
			if !ok {
				t.Fatalf("missing row %q", label)
			}
			return r.X + 80, r.Y + r.H/2
		}

		// 1. Expand src, then hold rapid 2nd press: must not collapse before release or after cancel.
		sx, sy := rowCenter("src")
		clickAt(h, sx, sy)
		if !src.Expanded {
			t.Fatal("first click did not expand src")
		}
		h.Advance(20 * time.Millisecond)
		pressAt(h, sx, sy)
		if !src.Expanded {
			t.Fatal("rapid second press collapsed src before release")
		}
		h.CancelPress()
		if !src.Expanded {
			t.Fatal("canceled rapid second press collapsed src")
		}

		// 1b. A rapid 3rd click after a canceled 2nd press still collapses src cleanly.
		h.Advance(20 * time.Millisecond)
		clickAt(h, sx, sy)
		if src.Expanded {
			t.Fatal("rapid third click after cancel did not collapse src")
		}

		// 2. Rapid second press followed by drag onto docs must move without collapsing src.
		h.Advance(600 * time.Millisecond)
		clickAt(h, sx, sy)
		if !src.Expanded {
			t.Fatal("slow click did not re-expand src")
		}
		dx, dy := rowCenter("docs")
		h.Advance(20 * time.Millisecond)
		pressAt(h, sx, sy)
		if !src.Expanded {
			t.Fatal("rapid second press before drag collapsed src")
		}
		moveAt(h, sx+10, sy)
		moveAt(h, dx, dy)
		releaseAt(h, dx, dy)
		if !src.Expanded {
			t.Fatal("dragging from rapid second press collapsed src")
		}
		if len(actions) != 1 || actions[0].Action != filetree.FileTreeMove || actions[0].Target != st.Item(docs) {
			t.Fatalf("drag from rapid second press did not issue expected move: %+v", actions)
		}
		st.ResolveAction(actions[0], "")
		h.Frame()

		// 3. Unread directory: collapse, rapid 2nd press + move outside + release must neither expand nor read.
		lx, ly := rowCenter("lazy")
		h.Advance(600 * time.Millisecond)
		clickAt(h, lx, ly)
		if lazy.Expanded || len(reads) != 0 {
			t.Fatalf("collapsing unread lazy: expanded=%t reads=%v", lazy.Expanded, reads)
		}
		h.Advance(20 * time.Millisecond)
		pressAt(h, lx, ly)
		if lazy.Expanded || len(reads) != 0 {
			t.Fatalf("rapid second press on collapsed unread dir triggered expansion/read before release: expanded=%t reads=%v", lazy.Expanded, reads)
		}
		dx, dy = rowCenter("docs")
		moveAt(h, dx, dy)
		releaseAt(h, dx, dy)
		if lazy.Expanded || len(reads) != 0 {
			t.Fatalf("releasing rapid second press outside unread dir triggered expansion/read: expanded=%t reads=%v", lazy.Expanded, reads)
		}

		// 4. Cursor shifts to docs between 1st click and rapid 2nd press+release on src: must toggle src, not docs.
		h.Advance(600 * time.Millisecond)
		sx, sy = rowCenter("src")
		if !src.Expanded {
			clickAt(h, sx, sy)
			h.Advance(600 * time.Millisecond)
		}
		clickAt(h, sx, sy)
		if src.Expanded {
			t.Fatal("click did not collapse src before shift check")
		}
		h.Advance(600 * time.Millisecond)
		clickAt(h, sx, sy)
		if !src.Expanded {
			t.Fatal("click did not expand src before shift check")
		}
		st.SetSelected("docs")
		h.Frame()
		h.Advance(20 * time.Millisecond)
		pressAt(h, sx, sy)
		if !src.Expanded || docs.Expanded {
			t.Fatalf("press after cursor shift toggled early: src=%t docs=%t", src.Expanded, docs.Expanded)
		}
		releaseAt(h, sx, sy)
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
		st := filetree.State{Nodes: []*filetree.FileNode{root}}
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{})
		}, testkit.WithSize(480, 360))

		deepRow, ok := h.AccessByRole(ui.RoleTreeItem, "deep")
		if !ok {
			t.Fatal("missing deep tree item")
		}
		indentX := deepRow.Bounds.X + 12
		indentY := deepRow.Bounds.Y + deepRow.Bounds.H/2
		clickAt(h, indentX, indentY)
		if !deep.Expanded || !h.HasText("leaf.go") {
			t.Fatal("first click on deep folder indent area did not expand it")
		}
		h.Advance(20 * time.Millisecond)
		clickAt(h, indentX, indentY)
		if deep.Expanded || h.HasText("leaf.go") {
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
		st := filetree.State{Nodes: []*filetree.FileNode{readme, src}}
		var callbacks [][]filetree.Item
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{
				Multiple:    true,
				OnSelection: func(items []filetree.Item) { callbacks = append(callbacks, items) },
			})
		}, testkit.WithSize(480, 360))

		if err := h.Click("README.md"); err != nil {
			t.Fatal(err)
		}
		h.Key(ui.Ctrl, ui.KeyDown)
		before := st.Selection()
		if len(before) != 1 || before[0].ID != "readme" || src.Expanded {
			t.Fatalf("Ctrl+Down should move cursor without selecting or expanding src: sel=%v expanded=%t", before, src.Expanded)
		}
		callbacks = nil
		h.Key(0, ui.KeyEnter)
		after := st.Selection()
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
	st := outlineTestTree()
	var opened []filetree.Item
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			ReadOnly:    true,
			OnOpenInTab: func(item filetree.Item) { opened = append(opened, item) },
		})
	}, testkit.WithSize(480, 360))
	h.SetLocale("en")
	h.Frame()

	// Right-clicking a file exposes "Open in tab" and fires OpenInTab.
	if err := h.RightClick("one.go"); err != nil {
		t.Fatalf("right-click one.go: %v", err)
	}
	h.Frame()
	if err := h.Click("Open in tab"); err != nil {
		t.Fatalf("click Open in tab on file context menu: %v", err)
	}
	h.Frame()
	if len(opened) != 1 || opened[0].Ref.Path != "/src/one.go" {
		t.Fatalf("OpenInTab = %+v, want [/src/one.go]", opened)
	}

	// Right-clicking a directory omits "Open in tab".
	if err := h.RightClick("docs"); err != nil {
		t.Fatalf("right-click docs: %v", err)
	}
	h.Frame()
	if h.HasText("Open in tab") {
		t.Fatal("directory context menu must not show Open in tab")
	}
}
