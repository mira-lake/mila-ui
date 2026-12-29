package filetree_test

import (
	"runtime"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMoveGestureOwnership(t *testing.T) {
	for _, mode := range []string{"inactive", "mutated"} {
		t.Run(mode, func(t *testing.T) {
			st := outlineTestTree()
			st.Nodes[1].Loaded = false
			var q filetree.FileTreeActionRequest
			reads := 0
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{
					OnAction: func(r filetree.FileTreeActionRequest) { q = r },
					Read:     func(filetree.FileTreeRead) { reads++ },
					CanMove: func(items []filetree.Item, target filetree.Item) bool {
						items[0] = st.Item(st.Nodes[0].Children[1])
						return true
					},
				})
			}, testkit.WithSize(500, 420))
			p := dragFileOver(h, "docs")
			if mode == "inactive" {
				h.SetWindowActive(false)
				h.Frame()
				h.SetWindowActive(true)
				h.Frame()
			}
			h.Advance(700 * time.Millisecond)
			h.Release(p)
			if mode == "inactive" {
				if reads != 0 || q.Request != 0 || st.Nodes[1].Expanded {
					t.Fatalf("stale drag read=%d move=%v", reads, q)
				}
			} else if len(q.Items) != 1 || q.Items[0].ID != "one" {
				t.Fatalf("move=%v", q)
			}
		})
	}
}

func TestRequestRejectsInvalidIntents(t *testing.T) {
	st := outlineTestTree()
	src := st.Nodes[0]
	one, two := st.Item(src.Children[0]), st.Item(src.Children[1])
	for _, action := range []filetree.FileTreeAction{filetree.FileTreeMove, "unknown"} {
		if q, ok := st.Request(action, two, []filetree.Item{one}, ""); ok {
			t.Errorf("accepted %v", q)
			st.ResolveAction(q, "")
		}
	}
}

func TestToolbarReleaseIdentity(t *testing.T) {
	for _, mode := range []string{"selection", "refresh", "inactive"} {
		t.Run(mode, func(t *testing.T) {
			st := outlineTestTree()
			st.SetSelected("src")
			refreshed := false
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{OnAction: func(filetree.FileTreeActionRequest) {}, OnRefresh: func(filetree.FileRef) { refreshed = true }})
			}, testkit.WithSize(500, 420))
			label := "新建文件"
			if mode == "refresh" {
				label = "刷新文件"
			}
			p := h.MustFind(label).Center()
			h.Press(p, 0)
			switch mode {
			case "refresh":
				st.CWD = "/changed"
			case "selection":
				st.SetSelected("docs")
			case "inactive":
				h.SetWindowActive(false)
				h.Frame()
				h.SetWindowActive(true)
			}
			h.Frame()
			h.Release(p)
			h.Frame()
			if refreshed || h.HasText("名称") {
				t.Error("activated a stale press")
			}
		})
	}
}

func TestSharedDraftAuthority(t *testing.T) {
	for _, mode := range []string{"read-only", "no-action", "writable"} {
		t.Run(mode, func(t *testing.T) {
			st := sharedOutline()
			var q filetree.FileTreeActionRequest
			h := testkit.New(t, func() {
				o := filetree.Options{HideHeader: true, Height: 180, OnAction: func(r filetree.FileTreeActionRequest) { q = r }}
				filetree.FileTree(st, o)
				switch mode {
				case "read-only":
					o.ReadOnly = prop.True
				case "no-action":
					o.OnAction = nil
				}
				filetree.FileTree(st, o)
			}, testkit.WithSize(480, 420))
			st.Edit(st.Item(st.Nodes[0]), filetree.FileTreeRename)
			h.SettleFrames(3)
			p := h.MustFind("名称").Center()
			h.ClickAt(p)
			h.Key(ui.Cmd, ui.KeyA)
			h.Type("changed.txt")
			if mode == "writable" {
				p.Y += 180
				h.ClickAt(p)
			}
			h.Key(0, ui.KeyEnter)
			if q.Name != "changed.txt" {
				t.Fatalf("submitted %q", q.Name)
			}
		})
	}
}

func TestDraftFocusAndValidation(t *testing.T) {
	st := outlineTestTree()
	var q filetree.FileTreeActionRequest
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{OnAction: func(r filetree.FileTreeActionRequest) { q = r }})
		ui.Button("Outside")
	}, testkit.WithSize(500, 420))
	h.MustClick("one.go")
	h.Key(0, ui.KeyF2)
	h.Frame()
	h.Type("/")
	h.Key(0, ui.KeyEnter)
	h.Frame()
	h.SetLocale("en")
	h.Frame()
	if !h.HasText("Enter a name without path separators.") {
		t.Error("local error not translated")
	}
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("ok")
	h.Frame()
	if h.HasText("名称不能为空，且不能包含路径分隔符。") || h.HasText("Enter a name without path separators.") {
		t.Error("stale local error")
	}
	h.Key(0, ui.KeyEnter)
	h.MustClick("Outside")
	if !h.Focused("Outside") || !st.ResolveAction(q, "") {
		t.Fatal("missing outside focus or request")
	}
	h.Frame()
	if !h.Focused("Outside") {
		t.Error("late receipt stole focus")
	}
}

func TestRenameCommittedPosition(t *testing.T) {
	st := filetree.State{Nodes: numberedFiles(100)}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{HideHeader: true, Height: 180, OnAction: func(filetree.FileTreeActionRequest) {}})
	}, testkit.WithSize(450, 300))
	st.Edit(st.Item(st.Nodes[3]), filetree.FileTreeRename)
	h.SettleFrames(3)
	h.Scroll(ui.Point{X: 30, Y: 90}, 0, 24)
	h.SettleFrames(3)
	row := h.MustAccessByRole(ui.RoleTreeItem, "node3")
	field := h.MustFind("名称")
	if y := field.Center().Y; y < row.Bounds.Y || y >= row.Bounds.Y+row.Bounds.H {
		t.Errorf("field %v outside row %v", field, row.Bounds)
	}
	st.Locate(st.Item(st.Nodes[99]), false)
	h.SettleFrames(4)
	if f, ok := h.AccessByRole(ui.RoleTextField, "名称"); ok && !f.Offscreen && f.Bounds.Y > 5 {
		t.Errorf("field still over another row %v", f.Bounds)
	}
}

func TestHoverActionsTrackAccessoriesAndKind(t *testing.T) {
	for _, mode := range []string{"retry", "kind"} {
		t.Run(mode, func(t *testing.T) {
			n := &filetree.FileNode{ID: "test", Name: "test"}
			if mode == "retry" {
				n.Directory = true
				n.Error = "failed"
			}
			st := filetree.State{Nodes: []*filetree.FileNode{n}}
			reads := 0
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{Read: func(filetree.FileTreeRead) { reads++ }, HoverTrailing: func(it filetree.Item) bool {
					if mode == "kind" && st.IsDirectory(it) {
						return false
					}
					ui.Button("x").Label("hover").Style(s.Width(28), s.Height(24))
					return true
				}})
			}, testkit.WithSize(450, 400))
			if mode == "kind" {
				h.MustClick("test")
			}
			h.MoveTo(h.MustFind("test").Center())
			h.SettleFrames(3)
			h.MustFind("hover")
			if mode == "retry" {
				h.ClickAt(h.MustFind("重试").Center())
				if reads != 1 {
					t.Fatal("retry blocked")
				}
			} else {
				st.Replace([]*filetree.FileNode{{ID: n.ID, Name: n.Name, Directory: true}})
				h.SettleFrames(3)
				if _, ok := h.Find("hover"); ok {
					t.Fatal("old file action remains")
				}
			}
		})
	}
}

func TestNavigationIntentOrder(t *testing.T) {
	for _, mode := range []string{"reveal", "select", "both"} {
		t.Run(mode, func(t *testing.T) {
			st := filetree.State{Nodes: numberedFiles(100)}
			if mode == "both" {
				st.Reveal(st.Item(st.Nodes[1]))
			}
			if mode == "reveal" {
				st.Reveal(st.Item(st.Nodes[99]))
			} else {
				st.SetSelected("node99")
			}
			h := testkit.New(t, func() { filetree.FileTree(&st, filetree.Options{Height: 160}) }, testkit.WithSize(440, 300))
			h.SettleFrames(3)
			if st.Selected != "node99" || !h.HasText("node99") {
				t.Fatalf("selected=%q last row absent or not selected", st.Selected)
			}
		})
	}
	st := outlineTestTree()
	st.Nodes[0].Expanded = false
	h := testkit.New(t, func() { filetree.FileTree(&st, filetree.Options{}) }, testkit.WithSize(500, 400))
	st.SetAutoReveal(true)
	runInBatch(func() { st.SetActive(st.Item(st.Nodes[0].Children[0])); st.Locate(st.Item(st.Nodes[1]), false) })
	h.Frame()
	st.SetRefreshing(true)
	h.Frame()
	if st.Nodes[0].Expanded {
		t.Error("obsolete auto locate ran")
	}
}

func TestKeyboardDisclosureTargets(t *testing.T) {
	st := outlineTestTree()
	src := st.Nodes[0]
	sub := &filetree.FileNode{ID: "sub", Name: "sub", Directory: true, Expanded: true, Loaded: true, Children: src.Children}
	src.Children = []*filetree.FileNode{sub}
	opened := ""
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{OnAction: func(filetree.FileTreeActionRequest) {}, OnActivate: func(it filetree.Item, permanent bool) {
			if permanent {
				opened = it.ID
			}
		}})
	}, testkit.WithSize(500, 400))
	h.MustClick("one.go")
	r := h.MustAccessByRole(ui.RoleTreeItem, "src").Bounds
	clickAt(h, r.X+12, r.Center().Y)
	h.Frame()
	if src.Expanded {
		t.Fatal("did not collapse")
	}
	h.Key(0, ui.KeyEnter)
	if opened != "" {
		t.Errorf("activated hidden %q", opened)
	}
	if !src.Expanded {
		clickAt(h, r.X+12, r.Center().Y)
	}
	st.SetSelected("src")
	h.Frame()
	mod := ui.Shift
	if runtime.GOOS == "darwin" {
		mod = ui.Alt
	}
	h.Key(mod, ui.KeyLeft)
	h.Frame()
	if sub.Expanded || src.Expanded {
		t.Errorf("recursive collapse left src=%t sub=%t", src.Expanded, sub.Expanded)
	}
}

func TestSourceSwapReleasesRows(t *testing.T) {
	st := outlineTestTree()
	old := weak.Make(st.Nodes[0])
	h := testkit.New(t, func() { filetree.FileTree(&st, filetree.Options{}) }, testkit.WithSize(500, 400))
	h.MustClick("one.go")
	h.MustClick("文件操作")
	h.Key(0, ui.KeyEscape)
	for _, source := range []string{"a", "b", "c"} {
		st.Ref.Source = source
		st.Replace(outlineTestTree().Nodes)
		h.SettleFrames(3)
	}
	runtime.GC()
	runtime.GC()
	if old.Value() != nil {
		t.Error("reused row retains old source")
	}
	runtime.KeepAlive(h)
}

func TestSharedDirectoryDepth(t *testing.T) {
	child := &filetree.FileNode{ID: "child", Directory: true}
	last := &filetree.FileNode{ID: "last", Directory: true, Children: []*filetree.FileNode{child}}
	chain := last
	for _, n := range numberedFiles(255) {
		n.Directory = true
		n.Children = []*filetree.FileNode{chain}
		chain = n
	}
	st := filetree.State{Nodes: []*filetree.FileNode{chain, last}}
	if !st.IsDirectory(st.Item(child)) || st.Begin(child).Request == 0 {
		t.Fatal("read and index disagree")
	}
}

func TestCopyNameWithoutPath(t *testing.T) {
	st := outlineTestTree()
	st.Nodes[0].Children[0].Path = ""
	h := testkit.New(t, func() { filetree.FileTree(&st, filetree.Options{}) }, testkit.WithSize(500, 400))
	h.SetLocale("en")
	h.Frame()
	if err := h.RightClick("one.go"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	h.MustClick("Copy")
	h.Frame()
	h.MustClick("File Name")
	if h.Clipboard() != "one.go" {
		t.Error("name not copied")
	}
}

func TestCompactInheritedSource(t *testing.T) {
	st := outlineTestTree()
	st.SetCompact(true)
	st.Nodes[0].Children = []*filetree.FileNode{{ID: "child", Directory: true, Name: "child", Ref: st.Ref}}
	h := testkit.New(t, func() { filetree.FileTree(&st, filetree.Options{}) }, testkit.WithSize(500, 400))
	if !h.HasText("src / child") {
		t.Fatal("equivalent sources not compacted")
	}
}

func TestDeleteMenuChecksAllTargets(t *testing.T) {
	st := outlineTestTree()
	st.Nodes[0].Children[1].ReadOnly = true
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Multiple: true, OnAction: func(filetree.FileTreeActionRequest) {}})
	}, testkit.WithSize(500, 400))
	h.MustClick("two.go")
	clickWith(t, h, ui.Cmd, "one.go")
	if len(st.Selection()) != 2 {
		t.Fatal("need two selections")
	}
	h.MustClick("文件操作")
	h.Frame()
	if !h.MustAccessNamed("删除…").Disabled {
		t.Fatal("delete enabled with read-only selection")
	}
}

func TestPreMountDraftWithReadOnlyFirst(t *testing.T) {
	st := sharedOutline()
	st.Edit(st.Item(st.Nodes[0]), filetree.FileTreeRename)
	h := testkit.New(t, func() {
		filetree.FileTree(st, filetree.Options{Height: 180, HideHeader: true})
		filetree.FileTree(st, filetree.Options{Height: 180, HideHeader: true, OnAction: func(filetree.FileTreeActionRequest) {}})
	}, testkit.WithSize(480, 420))
	h.SetLocale("en")
	h.SettleFrames(3)
	if !h.HasText("Name") {
		t.Fatal("missing writable sibling draft")
	}
}

func TestInvalidateRefreshesReadOnly(t *testing.T) {
	st := outlineTestTree()
	locked := false
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Height: 240, ReadOnly: func() bool { return locked }, OnAction: func(filetree.FileTreeActionRequest) {}})
	}, testkit.WithSize(460, 320))
	h.SetLocale("en")
	st.Edit(st.Item(st.Nodes[0]), filetree.FileTreeRename)
	h.SettleFrames(2)
	if !h.HasText("Name") {
		t.Fatal("missing initial draft")
	}
	locked = true
	st.Invalidate()
	h.SettleFrames(2)
	if h.HasText("Name") {
		t.Fatal("draft still visible after becoming read-only")
	}
}

func TestModifiedDoubleClickDoesNotCommitAfterModifierRelease(t *testing.T) {
	st := outlineTestTree()
	commits := 0
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Height: 240, Multiple: true, OnActivate: func(_ filetree.Item, commit bool) {
			if commit {
				commits++
			}
		}})
	}, testkit.WithSize(460, 320))
	p := h.MustFind("one.go").Center()
	h.ClickAt(p)
	h.HoldModifiers(ui.Ctrl)
	h.PressButton(p, 0, 2)
	h.HoldModifiers(0)
	h.ReleaseButton(p, 0)
	if commits != 0 {
		t.Fatal("modified double click committed file")
	}
	h.PressButton(p, 0, 2)
	h.ReleaseButton(p, 0)
	if commits != 1 {
		t.Fatalf("plain double click: %d commits", commits)
	}
}

func TestFileRowFastFingerTap(t *testing.T) {
	st := sharedOutline()
	dir := st.Nodes[0]
	dir.Directory = true
	dir.Loaded = true
	dir.Children = []*filetree.FileNode{{ID: "child", Name: "child"}}
	h := testkit.New(t, func() {
		filetree.FileTree(st, filetree.Options{Height: 180, HideHeader: true})
	}, testkit.WithSize(360, 240))
	p := h.MustAccessByRole(ui.RoleTreeItem, dir.Name).Bounds.Center()
	h.FingerDown(p)
	h.FingerUp(p)
	h.Frame()
	if !dir.Expanded {
		t.Fatal("quick tap did not expand the directory")
	}
}

func TestFileRowMiddleInterruptsPrimary(t *testing.T) {
	for _, name := range []string{"src", "one.go"} {
		t.Run(name, func(t *testing.T) {
			st := outlineTestTree()
			commits := 0
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{Height: 240, OnActivate: func(_ filetree.Item, commit bool) {
					if commit {
						commits++
					}
				}})
			}, testkit.WithSize(460, 320))
			p := h.MustFind(name).Center()
			clicks := 1
			if name == "one.go" {
				h.ClickAt(p)
				clicks = 2
			}
			h.PressButton(p, 0, clicks)
			h.PressButton(p, 2, 1)
			h.ReleaseButton(p, 0)
			h.ReleaseButton(p, 2)
			if !st.Nodes[0].Expanded || commits != 0 {
				t.Fatalf("interrupted press: expanded=%v commits=%d", st.Nodes[0].Expanded, commits)
			}
		})
	}
}
