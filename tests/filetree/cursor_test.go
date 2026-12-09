package filetree_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func TestFileTreeCursorFollowsLargeSnapshotReorder(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		t.Run(fmt.Sprintf("multiple=%t", multiple), func(t *testing.T) {
			s := filetree.State{Ref: fileTestRef()}
			for i := range 1200 {
				s.Nodes = append(s.Nodes, &filetree.FileNode{
					ID: fmt.Sprint(i), Name: fmt.Sprintf("file-%04d.go", i), Path: fmt.Sprintf("/file-%04d.go", i),
				})
			}
			var activated []filetree.Item
			tt := ui.NewTester(func(c *ui.Context) {
				filetree.FileTree(c, &s, filetree.Options{
					Multiple:   multiple,
					OnActivate: func(item filetree.Item, _ bool) { activated = append(activated, item) },
				})
			}, 500, 400)
			if err := tt.Click("file-0000.go"); err != nil {
				t.Fatal(err)
			}
			original := s.Item(s.Nodes[0])
			next := slices.Clone(s.Nodes)
			slices.Reverse(next)
			s.Replace(next)
			tt.Frame()
			activated = nil
			tt.Key(0, ui.KeyEnter)
			if !slices.Equal(activated, []filetree.Item{original}) {
				t.Fatalf("reordered cursor lost its original activation: %v", activated)
			}
			if got := s.Selection(); !slices.Equal(got, []filetree.Item{original}) {
				t.Fatalf("reordered selection changed identity: %v", got)
			}
		})
	}
}

func TestFileTreeRemovedCursorDoesNotActivateNeighbor(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		for _, replacement := range []string{"removed", "other-source", "ambiguous-paths"} {
			t.Run(fmt.Sprintf("multiple=%t/%s", multiple, replacement), func(t *testing.T) {
				s := outlineTestTree()
				var activated []filetree.Item
				tt := ui.NewTester(func(c *ui.Context) {
					filetree.FileTree(c, &s, filetree.Options{
						Multiple:   multiple,
						OnActivate: func(item filetree.Item, _ bool) { activated = append(activated, item) },
					})
				}, 500, 400)
				if err := tt.Click("one.go"); err != nil {
					t.Fatal(err)
				}
				original := s.Nodes[0].Children[0]
				remaining := s.Nodes[0].Children[1:]
				switch replacement {
				case "removed":
					s.Nodes[0].Children = remaining
				case "other-source":
					next := *original
					next.Ref = s.Ref
					next.Ref.Source = "other"
					s.Nodes[0].Children = append([]*filetree.FileNode{&next}, remaining...)
				case "ambiguous-paths":
					first, second := *original, *original
					first.Path, second.Path = "/src/first.go", "/src/second.go"
					s.Nodes[0].Children = append([]*filetree.FileNode{&first, &second}, remaining...)
				}
				s.Invalidate()
				tt.Frame()
				activated = nil
				tt.Key(0, ui.KeyEnter)
				if len(activated) != 0 || len(s.Selection()) != 0 {
					t.Fatalf("removed cursor silently chose a neighbor: activated=%v selected=%v", activated, s.Selection())
				}
				if s.Selected != "" {
					t.Fatalf("removed cursor left a stale legacy ID: %q", s.Selected)
				}
			})
		}
	}
}

func TestFileTreeRemovedCursorKeepsOtherChoicesAndPendingDraft(t *testing.T) {
	s := outlineTestTree()
	var requests []filetree.FileTreeActionRequest
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{
			Multiple: true,
			OnAction: func(request filetree.FileTreeActionRequest) { requests = append(requests, request) },
		})
	}, 500, 400)
	if err := tt.Click("two.go"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ClickWith(ui.Ctrl, "one.go"); err != nil {
		t.Fatal(err)
	}
	original := s.Item(s.Nodes[0].Children[0])
	remaining := s.Item(s.Nodes[0].Children[1])
	tt.Key(0, ui.KeyF2)
	tt.Type("draft")
	tt.Key(0, ui.KeyEnter)
	if len(requests) != 1 || requests[0].Target != original || requests[0].Name != "draft.go" {
		t.Fatalf("original draft was not submitted: %v", requests)
	}
	s.Nodes[0].Children = s.Nodes[0].Children[1:]
	s.Invalidate()
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEnter)
	if len(requests) != 1 || !tt.HasText("名称") || !tt.HasText("此对象已不可用") {
		t.Fatal("cursor removal discarded or resubmitted an unknown pending operation")
	}
	if got := s.Selection(); !slices.Equal(got, []filetree.Item{remaining}) {
		t.Fatalf("cursor removal discarded unrelated choices: %v", got)
	}
	if !s.ResolveAction(requests[0], "not renamed") {
		t.Fatal("original pending receipt was lost with its cursor")
	}
	tt.Frame()
	if got := fileTreeDraft(t, tt); got != "draft.go" {
		t.Fatalf("failure lost its frozen draft: %q", got)
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("名称") {
		t.Fatal("resolved missing draft could not be cancelled")
	}
}

func TestFileTreeFilterDoesNotRetargetUnchosenCursor(t *testing.T) {
	s := filetree.State{Nodes: []*filetree.FileNode{
		{ID: "a", Name: "a.go", Path: "/a.go"}, {ID: "b", Name: "b.go", Path: "/b.go"},
	}}
	var activated []filetree.Item
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{
			Multiple:   true,
			OnActivate: func(item filetree.Item, _ bool) { activated = append(activated, item) },
		})
	}, 500, 400)
	if err := tt.Click("a.go"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ClickWith(ui.Ctrl, "a.go"); err != nil {
		t.Fatal(err)
	}
	if s.Selected != "a" || len(s.Selection()) != 0 {
		t.Fatalf("expected a cursor independent of choice: %q %v", s.Selected, s.Selection())
	}
	activated = nil
	s.Query = "b.go"
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if len(activated) != 0 || s.Selected != "" {
		t.Fatalf("hidden cursor was not cleared: selected=%q activated=%v", s.Selected, activated)
	}
}

func TestFileTreeSourceSwitchClearsRetainedCursor(t *testing.T) {
	s := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{
		{ID: "same", Name: "old.go", Path: "/old.go"},
	}}
	var activated []filetree.Item
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{
			OnActivate: func(item filetree.Item, _ bool) { activated = append(activated, item) },
		})
	}, 400, 300)
	if err := tt.Click("old.go"); err != nil {
		t.Fatal(err)
	}
	s.Ref.Source = "other"
	s.Replace([]*filetree.FileNode{{ID: "same", Name: "new.go", Path: "/new.go"}})
	tt.Frame()
	activated = nil
	tt.Key(0, ui.KeyEnter)
	if s.Selected != "" || len(s.Selection()) != 0 || len(activated) != 0 {
		t.Fatalf("retained cursor followed an ID across sources: selected=%q choices=%v activated=%v", s.Selected, s.Selection(), activated)
	}
	if err := tt.Click("new.go"); err != nil {
		t.Fatal(err)
	}
	if len(activated) != 1 || activated[0] != s.Item(s.Nodes[0]) {
		t.Fatalf("new source could not select its original file: %v", activated)
	}
}

func TestFileTreeSelectionRevalidatesFileAfterReplace(t *testing.T) {
	for _, change := range []string{"remove", "reorder", "source", "directory"} {
		t.Run(change, func(t *testing.T) {
			a := &filetree.FileNode{ID: "a", Name: "a.go", Path: "/a.go"}
			b := &filetree.FileNode{ID: "b", Name: "b.go", Path: "/b.go"}
			s := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{a, b}}
			original := s.Item(a)
			var selections int
			var activated []filetree.Item
			tt := ui.NewTester(func(c *ui.Context) {
				filetree.FileTree(c, &s, filetree.Options{
					OnSelection: func(items []filetree.Item) {
						if !slices.Equal(items, []filetree.Item{original}) {
							return
						}
						selections++
						switch change {
						case "remove":
							s.Replace([]*filetree.FileNode{b})
						case "reorder":
							s.Replace([]*filetree.FileNode{b, a})
						case "source":
							s.Ref.Source = "another-source"
							s.Replace([]*filetree.FileNode{a, b})
						case "directory":
							next := *a
							next.Directory = true
							s.Replace([]*filetree.FileNode{&next, b})
						}
					},
					OnActivate: func(item filetree.Item, _ bool) { activated = append(activated, item) },
				})
			}, 500, 400)
			if err := tt.Click("a.go"); err != nil {
				t.Fatal(err)
			}
			var want []filetree.Item
			if change == "reorder" {
				want = []filetree.Item{original}
			}
			if selections == 0 || !slices.Equal(activated, want) {
				t.Fatalf("selection callbacks=%d, activated %v, want %v", selections, activated, want)
			}
		})
	}
}

func TestFileTreeRenameAndSortAfterReadingSelection(t *testing.T) {
	old := &filetree.FileNode{ID: "work", Name: "draft.go", Path: "/draft.go"}
	other := &filetree.FileNode{ID: "other", Name: "other.go", Path: "/other.go"}
	s := filetree.State{Nodes: []*filetree.FileNode{old, other}}
	var sort filetree.FileTreeSort
	var opened []filetree.Item
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{
			Sort: sort, OnActivate: func(item filetree.Item, permanent bool) {
				if permanent {
					opened = append(opened, item)
				}
			},
		})
	}, 500, 400)
	if err := tt.Click("draft.go"); err != nil {
		t.Fatal(err)
	}

	renamed := &filetree.FileNode{ID: old.ID, Name: "work.go", Path: "/work.go"}
	s.Replace([]*filetree.FileNode{renamed, other})
	want := []filetree.Item{s.Item(renamed)}
	if got := s.Selection(); !slices.Equal(got, want) {
		t.Fatalf("selection after rename = %v, want %v", got, want)
	}
	sort = filetree.FileTreeSortName
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if s.Selected != renamed.ID || !slices.Equal(opened, want) {
		t.Fatalf("after sorting the rename: current %q, Enter opened %v, want %v", s.Selected, opened, want)
	}
}
