package filetree_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFileTreeOutlineKeyboardSelectionAndActivation(t *testing.T) {
	st := outlineTestTree()
	var activations []filetree.Item
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Multiple: true, OnActivate: func(item filetree.Item, fixed bool) {
			activations = append(activations, item)
		}})
	}, testkit.WithSize(500, 400), testkit.WithMode(theme.AppearanceLight))
	if err := h.Click("one.go"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Shift, ui.KeyDown)
	if got := st.Selection(); len(got) != 2 || got[0].ID != "one" || got[1].ID != "two" {
		t.Fatalf("native range selection: %#v", got)
	}
	h.Key(0, ui.KeyEnter)
	if len(activations) == 0 || activations[len(activations)-1].ID != "two" {
		t.Fatal("Enter did not activate the original selected file")
	}
	h.Key(0, ui.KeyLeft)
	if st.Selected != "src" {
		t.Fatalf("native parent navigation: %s", st.Selected)
	}
}

func TestFileTreeReadsRejectMovedAndOtherSourceNodes(t *testing.T) {
	st := outlineTestTree()
	n := st.Nodes[1]
	q := st.Begin(n)
	n.Path = "/moved-docs"
	if st.Apply(q, nil, "") {
		t.Fatal("old path read applied to moved node")
	}
	n.Path = "/docs"
	q = st.Begin(n)
	st.CancelReads()
	if st.Apply(q, nil, "") {
		t.Fatal("cancelled read applied")
	}
	a := &filetree.FileNode{ID: "same", Path: "/same", Ref: filetree.FileRef{Server: "a"}, Expanded: true, Loaded: true}
	b := &filetree.FileNode{ID: "same", Path: "/same", Ref: filetree.FileRef{Server: "b"}}
	filetree.RetainFileNodes([]*filetree.FileNode{a}, []*filetree.FileNode{b})
	if b.Expanded || b.Loaded {
		t.Fatal("other source inherited loaded/expanded state")
	}
}

func TestCancelReadsOnlyPublishesChanges(t *testing.T) {
	st := outlineTestTree()
	st.SetSelected("one")
	runs := 0
	h := testkit.New(t, func() {
		ui.Effect(func() {
			_ = st.SelectedValue()
			runs++
		})
		filetree.FileTree(&st, filetree.Options{})
	}, testkit.WithSize(500, 400))
	dir := st.Nodes[1]
	read := st.Begin(dir)
	h.Frame()
	if runs == 0 || !dir.Loading || read.Request == 0 {
		t.Fatal("directory read did not start with a mounted subscriber")
	}
	before := runs
	st.CancelReads()
	h.Frame()
	if dir.Loading || dir.Request != 0 || runs == before || st.Apply(read, nil, "") {
		t.Fatal("cancel did not publish the reset and reject the old result")
	}
	before = runs
	st.CancelReads()
	st.Subscription(false, true, false, "")
	h.Frame()
	if runs != before {
		t.Errorf("idle cancellation reran subscribers %d times", runs-before)
	}
	if st.Selected != "one" || !st.Nodes[0].Expanded || !h.HasText("one.go") {
		t.Fatal("cancellation discarded loaded rows or selection")
	}

	// A host snapshot can have a loading indicator without a local attempt.
	dir.Loading = true
	st.Invalidate()
	h.Frame()
	before = runs
	st.CancelReads()
	h.Frame()
	if dir.Loading || runs == before {
		t.Fatal("cancellation overlooked a host-supplied loading indicator")
	}
}

func TestFileTreeActionReceiptsAndOriginalDraft(t *testing.T) {
	st := outlineTestTree()
	var q filetree.FileTreeActionRequest
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{OnAction: func(request filetree.FileTreeActionRequest) { q = request }})
	}, testkit.WithSize(500, 400))
	item := st.Item(st.Nodes[0].Children[0])
	if !st.Edit(item, filetree.FileTreeRename) {
		t.Fatal("could not begin rename")
	}
	h.Frame()
	h.Frame()
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("renamed.go")
	st.SetSelected("two")
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if q.Target != item || q.Name != "renamed.go" {
		t.Fatalf("selection retargeted rename: %+v", q)
	}
	q.Items[0].ID = "two"
	if st.ResolveAction(q, "") {
		t.Fatal("mutable callback data corrupted the retained request")
	}
	q.Items[0] = item
	if !st.ResolveAction(q, "permission denied") {
		t.Fatal("matching failure rejected")
	}
	h.Frame()
	if fileTreeDraft(t, h) != "renamed.go" || !h.HasText("permission denied") {
		t.Fatal("failure lost the original draft or error")
	}
	old := q
	if err := h.Click("名称"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyEnter)
	if q.Request == old.Request || q.Target != item || q.Name != "renamed.go" {
		t.Fatal("retry lost draft identity")
	}
	if st.ResolveAction(old, "") || !st.ResolveAction(q, "") {
		t.Fatal("stale receipt resolved a different attempt")
	}
	h.Frame()
	if _, ok := h.Find("名称"); ok {
		t.Fatal("confirmed operation kept its editor")
	}
}

func TestFileTreeCompactSplitSearchAndReveal(t *testing.T) {
	st := outlineTestTree()
	leaf := st.Nodes[0].Children[0]
	inner := &filetree.FileNode{ID: "inner", Name: "components", Path: "/src/components", Directory: true, Loaded: true, Children: []*filetree.FileNode{leaf}}
	st.Nodes[0].Children = []*filetree.FileNode{inner}
	st.SetCompact(true)
	h := testkit.New(t, func() { filetree.FileTree(&st, filetree.Options{}) }, testkit.WithSize(500, 400))
	if !h.HasText("src / components") {
		t.Fatal("loaded single directory chain was not compacted")
	}
	st.SetQuery("one.go")
	h.Frame()
	if !h.HasText("one.go") || !h.HasText("src") || !h.HasText("components") {
		t.Fatal("search did not expose matching ancestry")
	}
	inner.Expanded = false
	st.SetQuery("")
	st.Invalidate()
	if !st.Reveal(st.Item(leaf)) || !inner.Expanded || !st.Nodes[0].Expanded {
		t.Fatal("reveal did not open original ancestry")
	}
	h.Frame()
	if !h.HasText("one.go") || st.Selected != leaf.ID {
		t.Fatal("revealed original row missing")
	}
	st.Nodes[0].Children = append(st.Nodes[0].Children, &filetree.FileNode{ID: "other", Name: "other.go", Path: "/src/other.go"})
	st.Invalidate()
	h.Frame()
	if !h.HasText("src") || h.HasText("src / components") {
		t.Fatal("refreshed chain did not split")
	}
}

func TestFileTreeMoveRejectsCyclesNoOpsAndPermissions(t *testing.T) {
	st := outlineTestTree()
	multiple := ui.NewSignal(false)
	var request filetree.FileTreeActionRequest
	h := testkit.New(t, func() {
		ui.DynamicOn(multiple.Get, func(m bool) {
			filetree.FileTree(&st, filetree.Options{
				Multiple: m,
				OnAction: func(q filetree.FileTreeActionRequest) { request = q },
			})
		})
	}, testkit.WithSize(500, 400))
	src, docs := st.Item(st.Nodes[0]), st.Item(st.Nodes[1])
	one := st.Item(st.Nodes[0].Children[0])
	if st.CanMove([]filetree.Item{src}, one) || st.CanMove([]filetree.Item{src}, src) || st.CanMove([]filetree.Item{one}, src) {
		t.Fatal("invalid target or no-op accepted")
	}
	if !st.CanMove([]filetree.Item{one}, docs) {
		t.Fatal("valid move refused")
	}
	st.Nodes[1].ReadOnly = true
	if st.CanMove([]filetree.Item{one}, docs) {
		t.Fatal("read-only target accepted")
	}
	// Parent/descendant selection is deduplicated by the real delete action.
	multiple.Set(true)
	h.Frame()
	if err := h.Click("one.go"); err != nil {
		t.Fatal(err)
	}
	r, ok := h.Find("src")
	if !ok {
		t.Fatal("parent row missing")
	}
	clickAtWith(h, ui.Ctrl, r.X+r.W/2, r.Y+r.H/2)
	if chosen := st.Selection(); len(chosen) != 2 || st.Selected != src.ID {
		t.Fatalf("native parent/child selection did not reach the action fixture: selected=%q items=%v", st.Selected, chosen)
	}
	if err := h.Click("文件操作"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("删除…"); err != nil {
		t.Fatal(err)
	}
	if len(request.Items) != 1 || request.Items[0] != src {
		t.Fatalf("selected descendant duplicated a parent operation: %+v", request)
	}
}

func TestFileTreeVirtualRevealAndIdle(t *testing.T) {
	st := filetree.State{Ref: fileTestRef()}
	for i := range 3000 {
		st.Nodes = append(st.Nodes, &filetree.FileNode{ID: fmt.Sprint(i), Name: fmt.Sprintf("file-%04d.go", i), Path: fmt.Sprintf("/file-%d.go", i)})
	}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Height: 300})
	}, testkit.WithSize(400, 340))
	if h.HasText("file-2999.go") {
		t.Fatal("offscreen rows were built")
	}
	st.Reveal(st.Item(st.Nodes[2999]))
	h.Frame()
	if !h.HasText("file-2999.go") || st.Selected != "2999" {
		t.Fatal("far reveal did not reach virtual row")
	}
	h.Advance(time.Second)
	h.Frame()
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("idle tree requests frames=%t timers=%d", h.FrameRequested(), h.Timers())
	}
}

func TestFileTreeInlineRenameAndNativeDrag(t *testing.T) {
	st := outlineTestTree()
	var request filetree.FileTreeActionRequest
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{OnAction: func(q filetree.FileTreeActionRequest) { request = q }})
	}, testkit.WithSize(500, 400))
	clickControl(t, h, "one.go")
	h.Key(0, ui.KeyF2)
	h.Frame()
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("new.go")
	h.Key(0, ui.KeyEnter)
	if request.Target.ID != "one" || request.Name != "new.go" {
		t.Fatalf("rename did not bind native editing: %+v", request)
	}
	st.ResolveAction(request, "")
	h.Frame()
	request = filetree.FileTreeActionRequest{}
	from, fromOK := h.Find("one.go")
	to, toOK := h.Find("docs")
	if !fromOK || !toOK {
		t.Fatalf("missing drag endpoints: %v %v", fromOK, toOK)
	}
	x, y := from.X+80, from.Y+from.H/2
	pressAt(h, x, y)
	moveAt(h, x+8, y)
	moveAt(h, to.X+80, to.Y+to.H/2)
	releaseAt(h, to.X+80, to.Y+to.H/2)
	if request.Action != filetree.FileTreeMove || request.Target.ID != "docs" || len(request.Items) != 1 || request.Items[0].ID != "one" {
		t.Fatalf("native drag did not emit original move intent: %+v", request)
	}
}

func TestFileTreeCompactKeepsChoiceAcrossProjectionChanges(t *testing.T) {
	st := outlineTestTree()
	inner := &filetree.FileNode{ID: "inner", Name: "inner", Path: "/src/inner", Directory: true, Loaded: true, Expanded: true, Children: st.Nodes[0].Children}
	st.Nodes[0].Children = []*filetree.FileNode{inner}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{FolderClick: filetree.FileTreeFolderClickSelectOnly})
	}, testkit.WithSize(500, 400))
	if err := h.Click("src"); err != nil {
		t.Fatal(err)
	}
	st.SetCompact(true)
	h.Frame()
	if len(st.Selection()) != 1 || st.Selection()[0] != st.Item(inner) {
		t.Fatal("compaction lost the original directory choice")
	}
	st.Nodes[0].Children = append(st.Nodes[0].Children, &filetree.FileNode{ID: "extra", Name: "extra.go", Path: "/src/extra.go"})
	st.Invalidate()
	h.Frame()
	if len(st.Selection()) != 1 || st.Selection()[0] != st.Item(inner) {
		t.Fatal("splitting the compact chain retargeted the choice")
	}
}

func TestFileTreeRenameCancelAndReadOnlyTransition(t *testing.T) {
	st := outlineTestTree()
	requests := 0
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{OnAction: func(filetree.FileTreeActionRequest) { requests++ }})
	}, testkit.WithSize(500, 400))
	clickControl(t, h, "one.go")
	h.Key(0, ui.KeyF2)
	h.Frame()
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("draft.go")
	st.Nodes[0].Children[0].ReadOnly = true
	st.Invalidate()
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if requests != 0 || fileTreeDraft(t, h) != "draft.go" {
		t.Fatal("read-only transition submitted or discarded the draft")
	}
	h.Key(0, ui.KeyEscape)
	if requests != 0 || h.HasText("名称") || st.Nodes[0].Children[0].Name != "one.go" {
		t.Fatal("cancel changed the host object")
	}
}

func TestFileTreeContextActionKeepsOriginalTarget(t *testing.T) {
	st := outlineTestTree()
	var request filetree.FileTreeActionRequest
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Multiple: true, OnAction: func(q filetree.FileTreeActionRequest) { request = q }})
	}, testkit.WithSize(500, 400))
	clickControl(t, h, "one.go")
	row, _ := h.Find("two.go")
	h.RightClickAt(ui.Point{X: row.X + 100, Y: row.Y + row.H/2})
	if st.Selected != "one" {
		t.Fatal("context menu changed the current file")
	}
	if err := h.Click("重命名"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("other.go")
	h.Key(0, ui.KeyEnter)
	if request.Target.ID != "two" || request.Name != "other.go" || st.Selected != "one" {
		t.Fatalf("context action followed the current selection: %+v", request)
	}
}

func BenchmarkFileTreeExpanded(b *testing.B) {
	for _, size := range []int{30, 5000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			st := filetree.State{Ref: fileTestRef()}
			for i := range size {
				st.Nodes = append(st.Nodes, &filetree.FileNode{ID: fmt.Sprint(i), Name: "file.go", Path: fmt.Sprint(i)})
			}
			tt := ui.NewTester(func() { filetree.FileTree(&st, filetree.Options{Height: 340}) }, 500, 400)
			defer tt.Close()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func TestOperationsUseReplacementBeforeRender(t *testing.T) {
	st := outlineTestTree()
	one, docs := st.Item(st.Nodes[0].Children[0]), st.Item(st.Nodes[1])
	if !st.CanMove([]filetree.Item{one}, docs) {
		t.Fatal("valid move refused")
	}
	st.Replace([]*filetree.FileNode{st.Nodes[1]})
	if st.CanMove([]filetree.Item{one}, docs) {
		t.Fatal("removed source remains movable")
	}
	if _, ok := st.Request(filetree.FileTreeDelete, one, nil, ""); ok {
		t.Fatal("removed source remains writable")
	}
}

func TestRenameAtBottom(t *testing.T) {
	t.Run("input", func(t *testing.T) { renameAtBottom(t, false) })
	t.Run("confirm", func(t *testing.T) { renameAtBottom(t, true) })
}

func renameAtBottom(t *testing.T, confirm bool) {
	st := filetree.State{Ref: fileTestRef()}
	for i := range 30 {
		name := fmt.Sprintf("file-%d", i)
		st.Nodes = append(st.Nodes, &filetree.FileNode{ID: name, Name: name, Path: "/" + name})
	}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Height: 416, Multiple: true, Search: true, OnAction: func(filetree.FileTreeActionRequest) { t.Fatal("invalid rename") }})
		ui.Button("Other")
	}, testkit.WithSize(240, 480))
	clickControl(t, h, "file-13")
	h.Key(0, ui.KeyF2)
	h.Frame()
	h.Type("bad/name")
	if confirm {
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyTab)
	}
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(3)
	ed, ok := h.AccessByRole(ui.RoleTextField, "名称")
	issue := h.MustFind("名称不能为空，且不能包含路径分隔符。")
	focused := ed.Focused
	if confirm {
		focused = h.MustAccessByRole(ui.RoleButton, "确认").Focused
	}
	if !ok || ed.Disabled || !focused || ed.Value != "bad/name" || ed.Bounds.Y+ed.Bounds.H > issue.Y {
		t.Errorf("rename lost after validation: focused=%t text=%q", focused, ed.Value)
	}
	h.Key(0, ui.KeyEscape)
	if _, open := h.AccessByRole(ui.RoleTextField, "名称"); open || !h.HasText("file-13") {
		t.Error("Escape did not restore the original row")
	}
}

func TestRenameClearsAdjacentPathHint(t *testing.T) {
	st := outlineTestTree()
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{OnAction: func(filetree.FileTreeActionRequest) {}})
	}, testkit.WithSize(500, 400))
	h.MustClick("one.go")
	h.MoveTo(h.MustFind("two.go").Center())
	h.Advance(time.Second)
	if !h.HasText("/src/two.go") {
		t.Fatal("missing adjacent path hint")
	}
	h.Key(0, ui.KeyF2)
	h.Frame()
	h.Type("renamed")
	if h.HasText("/src/two.go") {
		t.Fatal("path hint obscures rename")
	}
}

func TestCollapseDoubleClickKeepsTarget(t *testing.T) {
	st := outlineTestTree()
	st.Nodes = st.Nodes[:1]
	for i := range 20 {
		name := fmt.Sprintf("file-%d", i)
		st.Nodes = append([]*filetree.FileNode{{ID: name, Name: name, Path: "/" + name}}, st.Nodes...)
	}
	h := testkit.New(t, func() { filetree.FileTree(&st, filetree.Options{Height: 240, Multiple: true}) }, testkit.WithSize(500, 320))
	h.Scroll(h.MustFind("file-19").Center(), 0, 1200)
	h.Frame()
	p := h.MustAccessByRole(ui.RoleTreeItem, "src").Bounds.Center()
	h.ClickCount(p, 1)
	h.Frame()
	if st.Nodes[20].Expanded || st.Selected != "src" {
		t.Fatalf("collapse selected %q", st.Selected)
	}
	h.ClickCount(p, 2)
	h.Frame()
	if st.Selected != "src" {
		t.Fatalf("second click selected %q", st.Selected)
	}
}

func TestHiddenActiveSelection(t *testing.T) {
	for _, compact := range []bool{false, true} {
		st := outlineTestTree()
		src := st.Nodes[0]
		src.Expanded = false
		target := src.Children[0]
		want := target
		if compact {
			want = &filetree.FileNode{ID: "end", Name: "end", Path: "/src/mid/end", Directory: true, Loaded: true}
			target = &filetree.FileNode{ID: "mid", Name: "mid", Path: "/src/mid", Directory: true, Loaded: true, Children: []*filetree.FileNode{want}}
			src.Children[0] = target
			st.SetCompact(true)
		}
		h := testkit.New(t, func() { filetree.FileTree(&st, filetree.Options{}) }, testkit.WithSize(500, 320))
		if compact {
			st.SetActive(st.Item(target))
			st.SetSelected(target.ID)
		} else {
			st.SetSelected(target.ID)
			h.Frame()
			st.SetActive(st.Item(target))
		}
		h.Frame()
		if len(st.Selection()) != 0 || src.Expanded {
			t.Fatal("hidden item selected before expansion")
		}
		r := h.MustAccessByRole(ui.RoleTreeItem, "src").Bounds
		h.ClickAt(ui.Point{X: r.X + 15, Y: r.Center().Y})
		h.Frame()
		if got := st.Selection(); st.Selected != want.ID || len(got) != 1 || got[0] != st.Item(want) {
			t.Errorf("compact %t: selected %q, choice %v, want %q", compact, st.Selected, got, want.ID)
		}
	}
}
