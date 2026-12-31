package filetree_test

import (
	"fmt"
	"runtime"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestFileTreeDockedDraftIsNotAFileRow(t *testing.T) {
	st := outlineTestTree()
	var activated []string
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Multiple:   true,
			OnAction:   func(filetree.FileTreeActionRequest) {},
			OnActivate: func(item filetree.Item, _ bool) { activated = append(activated, item.ID) },
		})
	}, testkit.WithSize(500, 400))
	target := st.Item(st.Nodes[0].Children[0])
	if !st.Edit(target, filetree.FileTreeRename) {
		t.Fatal("could not edit one.go")
	}
	st.SetQuery("two.go")
	h.Frame()
	if err := h.Click("two.go"); err != nil {
		t.Fatal(err)
	}
	activated = nil
	h.Key(0, ui.KeyHome)
	h.Key(ui.Cmd, ui.KeyA)
	if slices.Contains(st.Selection(), target) || slices.Contains(activated, target.ID) {
		t.Fatalf("docked editor was chosen as a file: selected=%q choices=%v activated=%v", st.Selected, st.Selection(), activated)
	}
}

func TestFileTreeUnknownSelectedClearsOldCursor(t *testing.T) {
	st := outlineTestTree()
	var activated []string
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			OnActivate: func(item filetree.Item, _ bool) { activated = append(activated, item.ID) },
		})
	}, testkit.WithSize(500, 400))
	if err := h.Click("one.go"); err != nil {
		t.Fatal(err)
	}
	activated = nil
	st.SetSelected("unknown")
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if len(activated) != 0 || len(st.Selection()) != 0 {
		t.Fatalf("unresolved selection kept the old file current: choices=%v activated=%v", st.Selection(), activated)
	}
}

func TestFileTreeFinishingDraftReturnsOutlineFocus(t *testing.T) {
	for _, finish := range []string{"cancel", "confirm"} {
		t.Run(finish, func(t *testing.T) {
			st := outlineTestTree()
			var request filetree.FileTreeActionRequest
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{
					Label: prop.Str("Files"), OnAction: func(q filetree.FileTreeActionRequest) { request = q },
				})
				ui.Button("Outside")
			}, testkit.WithSize(500, 400))
			if err := h.Click("one.go"); err != nil {
				t.Fatal(err)
			}
			h.Key(0, ui.KeyF2)
			h.Frame()
			if active, _ := h.TextInputActive(); !active {
				t.Fatal("rename did not focus the input")
			}
			if finish == "confirm" {
				h.Key(0, ui.KeyEnter)
				if !st.ResolveAction(request, "") {
					t.Fatal("could not resolve rename")
				}
				h.Frame()
			} else {
				h.Key(0, ui.KeyEscape)
			}
			if !h.Focused("Files") {
				t.Fatal("finishing the focused edit lost the tree's keyboard focus")
			}
			h.Key(0, ui.KeyDown)
			if st.Selected != "two" {
				t.Fatalf("Down after editing selected %q, want two", st.Selected)
			}
		})
	}
}

func TestFileTreeMenusCloseWhenHidden(t *testing.T) {
	for _, entry := range []string{"toolbar", "embedded", "row"} {
		t.Run(entry, func(t *testing.T) {
			st := outlineTestTree()
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{HideHeader: entry == "embedded"})
			}, testkit.WithSize(500, 400))
			if err := h.Click("one.go"); err != nil {
				t.Fatal(err)
			}
			if entry == "row" {
				if err := h.RightClick("one.go"); err != nil {
					t.Fatal(err)
				}
			} else {
				h.Key(ui.Shift, ui.KeyF10)
			}
			if !h.HasText("复制") {
				t.Fatal("could not open the file menu")
			}
			h.SetWindowHidden(true)
			h.SetWindowHidden(false)
			h.Frame()
			if h.HasText("复制") {
				t.Fatal("file menu reopened after the window was shown")
			}
		})
	}
}

func TestFileTreeKeyboardMenuClosesOnUnmount(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		name := "toolbar"
		if embedded {
			name = "embedded"
		}
		t.Run(name, func(t *testing.T) {
			st := outlineTestTree()
			shown := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Show(shown.Get, func() {
					filetree.FileTree(&st, filetree.Options{HideHeader: embedded})
				})
			}, testkit.WithSize(500, 400))
			if err := h.Click("one.go"); err != nil {
				t.Fatal(err)
			}
			h.Key(ui.Shift, ui.KeyF10)
			if !h.HasText("复制") {
				t.Fatal("could not open the keyboard menu")
			}
			shown.Set(false)
			h.Frame()
			shown.Set(true)
			h.Frame()
			if h.HasText("复制") {
				t.Fatal("keyboard menu survived unmount and remount")
			}
		})
	}
}

func TestFileTreeKeyboardMenuClosesOnTargetRemoval(t *testing.T) {
	st := outlineTestTree()
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{})
	}, testkit.WithSize(500, 400))
	if err := h.Click("one.go"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Shift, ui.KeyF10)
	if !h.HasText("复制") {
		t.Fatal("could not open the keyboard menu")
	}
	st.Replace([]*filetree.FileNode{st.Nodes[1]})
	h.Frame()
	if h.HasText("复制") {
		t.Fatal("menu outlived its original target")
	}
}

func TestFileTreeUnrelatedWriteReceiptKeepsDraft(t *testing.T) {
	st := outlineTestTree()
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{OnAction: func(filetree.FileTreeActionRequest) {}})
	}, testkit.WithSize(500, 400))
	one, two := st.Item(st.Nodes[0].Children[0]), st.Item(st.Nodes[0].Children[1])
	if !st.Edit(one, filetree.FileTreeRename) {
		t.Fatal("could not begin rename")
	}
	h.Frame()
	h.Frame()
	h.Type("draft")
	req, ok := st.Request(filetree.FileTreeDelete, two, []filetree.Item{two}, "")
	if !ok {
		t.Fatal("could not request deletion of the other file")
	}
	st.Nodes[0].Children = st.Nodes[0].Children[:1]
	st.Invalidate()
	if !st.ResolveAction(req, "") {
		t.Fatal("could not resolve deletion")
	}
	h.Frame()
	if got := fileTreeDraft(t, h); got != "draft.go" {
		t.Fatalf("deleting another file changed the draft to %q", got)
	}
}

func TestFileTreePublicStateObservesReplacementBeforeNextFrame(t *testing.T) {
	st := outlineTestTree()
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{})
	}, testkit.WithSize(500, 400))
	if err := h.Click("one.go"); err != nil {
		t.Fatal(err)
	}
	target := st.Item(st.Nodes[0].Children[0])
	st.Replace([]*filetree.FileNode{st.Nodes[1]})
	if st.Edit(target, filetree.FileTreeRename) {
		t.Error("started a draft for a removed item")
	}
	if got := st.Selection(); len(got) != 0 {
		t.Errorf("replacement left stale choices available before the next frame: %v", got)
	}
}

func TestFileTreeReceiptsBelongToOriginalTree(t *testing.T) {
	t.Run("read", func(t *testing.T) {
		a, b := outlineTestTree(), outlineTestTree()
		first, second := a.Begin(a.Nodes[0]), b.Begin(b.Nodes[0])
		if first.Request == 0 || second.Request <= first.Request {
			t.Fatalf("cross-instance FileTreeRead.Request must be strictly monotonic: first=%d second=%d", first.Request, second.Request)
		}
		if b.Apply(first, nil, "") {
			t.Error("second tree adopted the first tree's read")
		}
		if !b.Apply(second, nil, "") || !a.Apply(first, nil, "") {
			t.Error("rejecting the foreign result invalidated an original read")
		}
	})
	t.Run("write", func(t *testing.T) {
		open := func(st *filetree.State) *testkit.Harness {
			return testkit.New(t, func() {
				filetree.FileTree(st, filetree.Options{})
			}, testkit.WithSize(500, 400))
		}
		a, b := outlineTestTree(), outlineTestTree()
		open(&a)
		open(&b)
		one := a.Item(a.Nodes[0].Children[0])
		first, firstOK := a.Request(filetree.FileTreeRename, one, nil, "other.go")
		second, secondOK := b.Request(filetree.FileTreeRename, one, nil, "other.go")
		if !firstOK || !secondOK {
			t.Fatal("could not request independent renames")
		}
		if first.Request == 0 || second.Request <= first.Request {
			t.Fatalf("cross-instance FileTreeActionRequest.Request must be strictly monotonic: first=%d second=%d", first.Request, second.Request)
		}
		if b.ResolveAction(first, "") {
			t.Error("second tree accepted the first tree's write receipt")
		}
		if !b.ResolveAction(second, "") || !a.ResolveAction(first, "") {
			t.Error("rejecting the foreign result invalidated an original write")
		}
	})
}

func TestFileTreeDetachedNodeCannotSupersedeRetainedRead(t *testing.T) {
	st := outlineTestTree()
	old := st.Nodes[0]
	read := st.Begin(old)
	next := &filetree.FileNode{ID: old.ID, Name: old.Name, Path: old.Path, Directory: true}
	st.Replace([]*filetree.FileNode{next})
	if !next.Loading {
		t.Fatal("replacement did not retain the pending read")
	}
	st.Begin(old)
	if !st.Apply(read, nil, "") {
		t.Fatal("starting a read on the detached node superseded the live node's read")
	}
}

func TestFileTreeOffscreenRenameRevealsEditor(t *testing.T) {
	st := filetree.State{Ref: fileTestRef()}
	for i := range 300 {
		name := fmt.Sprintf("file-%03d.go", i)
		st.Nodes = append(st.Nodes, &filetree.FileNode{ID: name, Name: name, Path: "/" + name})
	}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{OnAction: func(filetree.FileTreeActionRequest) {}})
	}, testkit.WithSize(500, 400))
	target := st.Nodes[len(st.Nodes)-1]
	if h.HasText(target.Name) || !st.Edit(st.Item(target), filetree.FileTreeRename) {
		t.Fatal("could not start rename for the offscreen file")
	}
	h.Frame()
	h.Frame()
	if active, _ := h.TextInputActive(); !active || st.Selected != "" {
		t.Fatalf("offscreen rename did not focus the name editor independently of selection: selected=%q", st.Selected)
	}
	if got := fileTreeDraft(t, h); got != target.Name {
		t.Fatalf("offscreen editor name=%q, want %q", got, target.Name)
	}
}

func TestFileTreeRowMenuClosesWhenOwnerChanges(t *testing.T) {
	original, replacement := outlineTestTree(), outlineTestTree()
	current := ui.NewSignal(&original)
	h := testkit.New(t, func() {
		ui.DynamicOn(current.Get, func(st *filetree.State) {
			filetree.FileTree(st, filetree.Options{})
		})
	}, testkit.WithSize(500, 400))
	if err := h.RightClick("one.go"); err != nil {
		t.Fatal(err)
	}
	if !h.HasText("复制") {
		t.Fatal("could not open the object menu")
	}
	current.Set(&replacement)
	h.Frame()
	if h.HasText("复制") {
		t.Fatal("row menu survived replacement with another original tree")
	}
	if err := h.RightClick("one.go"); err != nil || !h.HasText("复制") {
		t.Fatalf("replacement tree could not open its own menu: %v", err)
	}
}

func TestFileTreeRecursiveExpansionSkipsReadsCancelledByHost(t *testing.T) {
	root := &filetree.FileNode{ID: "root", Name: "Root", Path: "/root", Directory: true, Loaded: true, Children: []*filetree.FileNode{
		{ID: "first", Name: "First", Path: "/root/first", Directory: true},
		{ID: "second", Name: "Second", Path: "/root/second", Directory: true},
	}}
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{root}}
	var reads []string
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Read: func(read filetree.FileTreeRead) {
				reads = append(reads, read.Node)
				st.Replace(nil)
			},
		})
	}, testkit.WithSize(500, 400))
	r, ok := h.AccessByRole(ui.RoleTreeItem, "Root")
	if !ok {
		t.Fatal("missing Root")
	}
	allMod := ui.Shift
	if runtime.GOOS == "darwin" {
		allMod = ui.Alt
	}
	clickAtWith(h, allMod, r.Bounds.X+12, r.Bounds.Y+r.Bounds.H/2)
	if !slices.Equal(reads, []string{"first"}) {
		t.Fatalf("recursive expansion dispatched invalidated reads: %v", reads)
	}
}

func TestFileTreeRenameButtonsAcceptEnter(t *testing.T) {
	for _, action := range []string{"confirm", "cancel"} {
		t.Run(action, func(t *testing.T) {
			st := outlineTestTree()
			var request filetree.FileTreeActionRequest
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{
					HideHeader: true,
					OnAction:   func(q filetree.FileTreeActionRequest) { request = q },
				})
			}, testkit.WithSize(500, 400))
			if err := h.Click("one.go"); err != nil {
				t.Fatal(err)
			}
			h.Key(0, ui.KeyF2)
			h.Frame()
			h.Type("draft")
			h.Key(0, ui.KeyTab)
			label := "取消"
			if action == "confirm" {
				h.Key(0, ui.KeyTab)
				label = "确认"
			}
			if !h.Focused(label) {
				t.Fatalf("Tab did not reach %s", label)
			}
			h.Key(0, ui.KeyEnter)
			if action == "confirm" && request.Name != "draft.go" {
				t.Errorf("Enter on Confirm did not submit the name: %+v", request)
			}
			if action == "confirm" {
				h.Frame()
				if !h.Focused("名称") {
					t.Error("pending confirmation lost editor focus")
				}
				if !st.ResolveAction(request, "name conflict") {
					t.Fatal("request did not resolve")
				}
				h.Frame()
				if !h.Focused("名称") {
					t.Error("rejected rename lost editor focus")
				}
			}
			if action == "cancel" && (h.HasText("名称") || request.Request != 0) {
				t.Error("Enter on Cancel did not discard the draft")
			}
		})
	}
}

func TestFileTreeFocusedRetryAcceptsEnter(t *testing.T) {
	dir := &filetree.FileNode{ID: "src", Name: "Source", Path: "/src", Directory: true, Error: "Offline"}
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{dir}}
	var reads []filetree.FileTreeRead
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			HideHeader: true,
			Read:       func(read filetree.FileTreeRead) { reads = append(reads, read) },
		})
	}, testkit.WithSize(500, 400))
	if err := h.Click("Source"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	if len(reads) != 1 || reads[0].Item != st.Item(dir) {
		t.Fatalf("Enter on focused retry dispatched %v", reads)
	}
}

func TestFileTreeFileErrorDoesNotOfferDirectoryRetry(t *testing.T) {
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{
		{ID: "file", Name: "report.go", Path: "/report.go", Error: "Offline"},
	}}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Read: func(filetree.FileTreeRead) {}})
	}, testkit.WithSize(500, 400))
	if !h.HasText("Offline") {
		t.Fatal("file read error was not shown")
	}
	if _, ok := h.Find("重试"); ok {
		t.Fatal("a file offered a retry that can only read directories")
	}
}

func TestExternalCreateReceiptKeepsSiblingDraft(t *testing.T) {
	st := outlineTestTree()
	h := testkit.New(t, func() { filetree.FileTree(&st, filetree.Options{OnAction: func(filetree.FileTreeActionRequest) {}}) }, testkit.WithSize(500, 400))
	dir := st.Item(st.Nodes[0])
	st.Edit(dir, filetree.FileTreeNewFile)
	h.SettleFrames(3)
	h.Type("draft")
	req, ok := st.Request(filetree.FileTreeNewFile, dir, nil, "external")
	if !ok || !st.ResolveAction(req, "") {
		t.Fatal("external create failed")
	}
	h.Frame()
	if got := fileTreeDraft(t, h); got != "draft" {
		t.Fatalf("draft=%q", got)
	}
}

func TestFileTreePendingRenameAcrossUnmount(t *testing.T) {
	st := outlineTestTree()
	show := ui.NewSignal(true)
	var req filetree.FileTreeActionRequest
	h := testkit.New(t, func() {
		ui.Show(show.Get, func() {
			filetree.FileTree(&st, filetree.Options{OnAction: func(q filetree.FileTreeActionRequest) { req = q }})
		})
	}, testkit.WithSize(500, 400))
	h.MustClick("one.go")
	h.Key(0, ui.KeyF2)
	h.Frame()
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("draft.go")
	h.Key(0, ui.KeyEnter)
	show.Set(false)
	h.Frame()
	if req.Name != "draft.go" || !st.ResolveAction(req, "name conflict") {
		t.Fatalf("rename not resolved: %+v", req)
	}
	show.Set(true)
	h.Frame()
	if got := fileTreeDraft(t, h); got != "draft.go" {
		t.Fatalf("restored draft = %q", got)
	}
}

func TestRenameRejectsRepeatedEnter(t *testing.T) {
	for _, from := range []string{"Name", "Confirm"} {
		t.Run(from, func(t *testing.T) {
			st := outlineTestTree()
			calls := 0
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{HideHeader: true, OnAction: func(q filetree.FileTreeActionRequest) {
					calls++
					st.ResolveAction(q, "Conflict")
				}})
			}, testkit.WithSize(500, 400))
			h.SetLocale("en")
			clickControl(t, h, "one.go")
			h.Key(0, ui.KeyF2)
			h.Frame()
			h.Type("draft")
			if from == "Confirm" {
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyTab)
			}
			if !h.Focused(from) {
				t.Fatalf("missing focus on %s", from)
			}
			h.KeyPress(0, ui.KeyEnter)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)
			if calls != 1 {
				t.Errorf("held Enter submitted %d times", calls)
			}
			h.Key(0, ui.KeyEnter)
			if calls != 2 {
				t.Errorf("after retry got %d submissions", calls)
			}
		})
	}
}
