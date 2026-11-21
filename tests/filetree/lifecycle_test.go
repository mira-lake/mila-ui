package filetree_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func TestFileTreeDockedDraftIsNotAFileRow(t *testing.T) {
	s := outlineTestTree()
	var activated []string
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{
			Multiple: true,
			Action:   func(filetree.FileTreeActionRequest) {},
			Activate: func(item filetree.FileTreeItem, _ bool) { activated = append(activated, item.ID) },
		})
	}, 500, 400)
	target := s.Item(s.Nodes[0].Children[0])
	if !s.Edit(target, filetree.FileTreeRename) {
		t.Fatal("could not edit one.go")
	}
	s.Query = "two.go"
	tt.Frame()
	if err := tt.Click("two.go"); err != nil {
		t.Fatal(err)
	}
	activated = nil
	tt.Key(0, ui.KeyHome)
	tt.Key(ui.Cmd, ui.KeyA)
	if slices.Contains(s.Selection(), target) || slices.Contains(activated, target.ID) {
		t.Fatalf("docked editor was chosen as a file: selected=%q choices=%v activated=%v", s.Selected, s.Selection(), activated)
	}
}

func TestFileTreeUnknownSelectedClearsOldCursor(t *testing.T) {
	s := outlineTestTree()
	var activated []string
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{
			Activate: func(item filetree.FileTreeItem, _ bool) { activated = append(activated, item.ID) },
		})
	}, 500, 400)
	if err := tt.Click("one.go"); err != nil {
		t.Fatal(err)
	}
	activated = nil
	s.Selected = "unknown"
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if len(activated) != 0 || len(s.Selection()) != 0 {
		t.Fatalf("unresolved selection kept the old file current: choices=%v activated=%v", s.Selection(), activated)
	}
}

func TestFileTreeFinishingDraftReturnsOutlineFocus(t *testing.T) {
	for _, finish := range []string{"cancel", "confirm"} {
		t.Run(finish, func(t *testing.T) {
			s := outlineTestTree()
			var request filetree.FileTreeActionRequest
			tt := ui.NewTester(func(c *ui.Context) {
				filetree.FileTree(c, &s, filetree.FileTreeOptions{
					Label: "Files", Action: func(q filetree.FileTreeActionRequest) { request = q },
				})
				ui.Button(c, "Outside")
			}, 500, 400)
			if err := tt.Click("one.go"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyF2)
			if active, _ := tt.TextInputActive(); !active {
				t.Fatal("rename did not focus the input")
			}
			if finish == "confirm" {
				tt.Key(0, ui.KeyEnter)
				if !s.ResolveAction(request, "") {
					t.Fatal("could not resolve rename")
				}
				tt.Frame()
			} else {
				tt.Key(0, ui.KeyEscape)
			}
			if !tt.Focused("Files") {
				t.Fatal("finishing the focused edit lost the outline's keyboard focus")
			}
			tt.Key(0, ui.KeyDown)
			if s.Selected != "two" {
				t.Fatalf("Down after editing selected %q, want two", s.Selected)
			}
		})
	}
}

func TestFileTreeMenusCloseWhenHidden(t *testing.T) {
	for _, entry := range []string{"toolbar", "embedded", "row"} {
		t.Run(entry, func(t *testing.T) {
			s := outlineTestTree()
			tt := ui.NewTester(func(c *ui.Context) {
				filetree.FileTree(c, &s, filetree.FileTreeOptions{HideHeader: entry == "embedded"})
			}, 500, 400)
			if err := tt.Click("one.go"); err != nil {
				t.Fatal(err)
			}
			if entry == "row" {
				if err := tt.RightClick("one.go"); err != nil {
					t.Fatal(err)
				}
			} else {
				tt.Key(ui.Shift, ui.KeyF10)
			}
			if !tt.HasText("复制路径") {
				t.Fatal("could not open the file menu")
			}
			tt.SetWindowHidden(true)
			tt.SetWindowHidden(false)
			tt.Frame()
			if tt.HasText("复制路径") {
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
			s := outlineTestTree()
			shown := true
			tt := ui.NewTester(func(c *ui.Context) {
				if shown {
					filetree.FileTree(c, &s, filetree.FileTreeOptions{HideHeader: embedded})
				}
			}, 500, 400)
			if err := tt.Click("one.go"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Shift, ui.KeyF10)
			if !tt.HasText("复制路径") {
				t.Fatal("could not open the keyboard menu")
			}
			shown = false
			tt.Frame()
			shown = true
			tt.Frame()
			if tt.HasText("复制路径") {
				t.Fatal("keyboard menu survived unmount and remount")
			}
		})
	}
}

func TestFileTreeKeyboardMenuClosesOnTargetRemoval(t *testing.T) {
	s := outlineTestTree()
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{})
	}, 500, 400)
	if err := tt.Click("one.go"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyF10)
	if !tt.HasText("复制路径") {
		t.Fatal("could not open the keyboard menu")
	}
	s.Replace([]*filetree.FileNode{s.Nodes[1]})
	tt.Frame()
	if tt.HasText("复制路径") {
		t.Fatal("menu outlived its original target")
	}
}

func TestFileTreeUnrelatedWriteReceiptKeepsDraft(t *testing.T) {
	s := outlineTestTree()
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{Action: func(filetree.FileTreeActionRequest) {}})
	}, 500, 400)
	one, two := s.Item(s.Nodes[0].Children[0]), s.Item(s.Nodes[0].Children[1])
	if !s.Edit(one, filetree.FileTreeRename) {
		t.Fatal("could not begin rename")
	}
	tt.Frame()
	tt.Type("draft")
	req, ok := s.Request(filetree.FileTreeDelete, two, []filetree.FileTreeItem{two}, "")
	if !ok {
		t.Fatal("could not request deletion of the other file")
	}
	s.Nodes[0].Children = s.Nodes[0].Children[:1]
	s.Invalidate()
	if !s.ResolveAction(req, "") {
		t.Fatal("could not resolve deletion")
	}
	tt.Frame()
	if got := fileTreeDraft(t, tt); got != "draft.go" {
		t.Fatalf("deleting another file changed the draft to %q", got)
	}
}

func TestFileTreePublicStateObservesReplacementBeforeNextFrame(t *testing.T) {
	s := outlineTestTree()
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{})
	}, 500, 400)
	if err := tt.Click("one.go"); err != nil {
		t.Fatal(err)
	}
	target := s.Item(s.Nodes[0].Children[0])
	s.Replace([]*filetree.FileNode{s.Nodes[1]})
	if s.Edit(target, filetree.FileTreeRename) {
		t.Error("started a draft for a removed item")
	}
	if got := s.Selection(); len(got) != 0 {
		t.Errorf("replacement left stale choices available before the next frame: %v", got)
	}
}

func TestFileTreeReceiptsBelongToOriginalTree(t *testing.T) {
	t.Run("read", func(t *testing.T) {
		a, b := outlineTestTree(), outlineTestTree()
		first, second := a.Begin(a.Nodes[0]), b.Begin(b.Nodes[0])
		if b.Apply(first, nil, "") {
			t.Error("second tree adopted the first tree's read")
		}
		if !b.Apply(second, nil, "") || !a.Apply(first, nil, "") {
			t.Error("rejecting the foreign result invalidated an original read")
		}
	})
	t.Run("write", func(t *testing.T) {
		open := func(s *filetree.FileTreeState) *ui.Tester {
			return ui.NewTester(func(c *ui.Context) {
				filetree.FileTree(c, s, filetree.FileTreeOptions{})
			}, 500, 400)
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
		if b.ResolveAction(first, "") {
			t.Error("second tree accepted the first tree's write receipt")
		}
		if !b.ResolveAction(second, "") || !a.ResolveAction(first, "") {
			t.Error("rejecting the foreign result invalidated an original write")
		}
	})
}

func TestFileTreeDetachedNodeCannotSupersedeRetainedRead(t *testing.T) {
	s := outlineTestTree()
	old := s.Nodes[0]
	read := s.Begin(old)
	next := &filetree.FileNode{ID: old.ID, Name: old.Name, Path: old.Path, Directory: true}
	s.Replace([]*filetree.FileNode{next})
	if !next.Loading {
		t.Fatal("replacement did not retain the pending read")
	}
	s.Begin(old)
	if !s.Apply(read, nil, "") {
		t.Fatal("starting a read on the detached node superseded the live node's read")
	}
}

func TestFileTreeOffscreenRenameRevealsEditor(t *testing.T) {
	s := filetree.FileTreeState{Ref: fileTestRef()}
	for i := range 300 {
		name := fmt.Sprintf("file-%03d.go", i)
		s.Nodes = append(s.Nodes, &filetree.FileNode{ID: name, Name: name, Path: "/" + name})
	}
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{Action: func(filetree.FileTreeActionRequest) {}})
	}, 500, 400)
	target := s.Nodes[len(s.Nodes)-1]
	if tt.HasText(target.Name) || !s.Edit(s.Item(target), filetree.FileTreeRename) {
		t.Fatal("could not start rename for the offscreen file")
	}
	tt.Frame()
	if active, _ := tt.TextInputActive(); !active || s.Selected != "" {
		t.Fatalf("offscreen rename did not focus the name editor independently of selection: selected=%q", s.Selected)
	}
	if got := fileTreeDraft(t, tt); got != target.Name {
		t.Fatalf("offscreen editor name=%q, want %q", got, target.Name)
	}
}

func TestFileTreeRowMenuClosesWhenOwnerChanges(t *testing.T) {
	original, replacement := outlineTestTree(), outlineTestTree()
	current := &original
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, current, filetree.FileTreeOptions{})
	}, 500, 400)
	if err := tt.RightClick("one.go"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("复制路径") {
		t.Fatal("could not open the object menu")
	}
	current = &replacement
	tt.Frame()
	if tt.HasText("复制路径") {
		t.Fatal("row menu survived replacement with another original tree")
	}
	if err := tt.RightClick("one.go"); err != nil || !tt.HasText("复制路径") {
		t.Fatalf("replacement tree could not open its own menu: %v", err)
	}
}

func TestFileTreeRecursiveExpansionSkipsReadsCancelledByHost(t *testing.T) {
	root := &filetree.FileNode{ID: "root", Name: "Root", Path: "/root", Directory: true, Loaded: true, Children: []*filetree.FileNode{
		{ID: "first", Name: "First", Path: "/root/first", Directory: true},
		{ID: "second", Name: "Second", Path: "/root/second", Directory: true},
	}}
	s := filetree.FileTreeState{Ref: fileTestRef(), Nodes: []*filetree.FileNode{root}}
	var reads []string
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{
			Read: func(read filetree.FileTreeRead) {
				reads = append(reads, read.Node)
				s.Replace(nil)
			},
		})
	}, 500, 400)
	r, ok := tt.AccessByRole(ui.RoleTreeItem, "Root")
	if !ok {
		t.Fatal("missing Root")
	}
	tt.ClickAtWith(ui.Alt, r.Bounds.X+12, r.Bounds.Y+r.Bounds.H/2)
	if !slices.Equal(reads, []string{"first"}) {
		t.Fatalf("recursive expansion dispatched invalidated reads: %v", reads)
	}
}

func TestFileTreeRenameButtonsAcceptEnter(t *testing.T) {
	for _, action := range []string{"confirm", "cancel"} {
		t.Run(action, func(t *testing.T) {
			s := outlineTestTree()
			var request filetree.FileTreeActionRequest
			tt := ui.NewTester(func(c *ui.Context) {
				filetree.FileTree(c, &s, filetree.FileTreeOptions{
					HideHeader: true,
					Action:     func(q filetree.FileTreeActionRequest) { request = q },
				})
			}, 500, 400)
			if err := tt.Click("one.go"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyF2)
			tt.Type("draft")
			tt.Key(0, ui.KeyTab)
			label := "确认"
			if action == "cancel" {
				tt.Key(0, ui.KeyTab)
				label = "取消"
			}
			if !tt.Focused(label) {
				t.Fatalf("Tab did not reach %s", label)
			}
			tt.Key(0, ui.KeyEnter)
			if action == "confirm" && request.Name != "draft.go" {
				t.Errorf("Enter on Confirm did not submit the name: %+v", request)
			}
			if action == "cancel" && (tt.HasText("名称") || request.Request != 0) {
				t.Error("Enter on Cancel did not discard the draft")
			}
		})
	}
}

func TestFileTreeFocusedRetryAcceptsEnter(t *testing.T) {
	dir := &filetree.FileNode{ID: "src", Name: "Source", Path: "/src", Directory: true, Error: "Offline"}
	s := filetree.FileTreeState{Ref: fileTestRef(), Nodes: []*filetree.FileNode{dir}}
	var reads []filetree.FileTreeRead
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{
			HideHeader: true,
			Read:       func(read filetree.FileTreeRead) { reads = append(reads, read) },
		})
	}, 500, 400)
	if err := tt.Click("Source"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if len(reads) != 1 || reads[0].Item != s.Item(dir) {
		t.Fatalf("Enter on focused retry dispatched %v", reads)
	}
}

func TestFileTreeFileErrorDoesNotOfferDirectoryRetry(t *testing.T) {
	s := filetree.FileTreeState{Ref: fileTestRef(), Nodes: []*filetree.FileNode{
		{ID: "file", Name: "report.go", Path: "/report.go", Error: "Offline"},
	}}
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{Read: func(filetree.FileTreeRead) {}})
	}, 500, 400)
	if !tt.HasText("Offline") {
		t.Fatal("file read error was not shown")
	}
	if _, ok := tt.Find("重试"); ok {
		t.Fatal("a file offered a retry that can only read directories")
	}
}
