package filetree_test

import (
	"fmt"
	"runtime"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func TestFileTreeCursorFollowsLargeSnapshotReorder(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		t.Run(fmt.Sprintf("multiple=%t", multiple), func(t *testing.T) {
			st := filetree.State{Ref: fileTestRef()}
			for i := range 1200 {
				st.Nodes = append(st.Nodes, &filetree.FileNode{
					ID: fmt.Sprint(i), Name: fmt.Sprintf("file-%04d.go", i), Path: fmt.Sprintf("/file-%04d.go", i),
				})
			}
			var activated []filetree.Item
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{
					Multiple:   multiple,
					OnActivate: func(item filetree.Item, _ bool) { activated = append(activated, item) },
				})
			}, testkit.WithSize(500, 400))
			if err := h.Click("file-0000.go"); err != nil {
				t.Fatal(err)
			}
			original := st.Item(st.Nodes[0])
			next := slices.Clone(st.Nodes)
			slices.Reverse(next)
			st.Replace(next)
			h.Frame()
			activated = nil
			h.Key(0, ui.KeyEnter)
			if !slices.Equal(activated, []filetree.Item{original}) {
				t.Fatalf("reordered cursor lost its original activation: %v", activated)
			}
			if got := st.Selection(); !slices.Equal(got, []filetree.Item{original}) {
				t.Fatalf("reordered selection changed identity: %v", got)
			}
		})
	}
}

func TestFileTreeRemovedCursorDoesNotActivateNeighbor(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		for _, replacement := range []string{"removed", "other-source", "ambiguous-paths"} {
			t.Run(fmt.Sprintf("multiple=%t/%s", multiple, replacement), func(t *testing.T) {
				st := outlineTestTree()
				var activated []filetree.Item
				h := testkit.New(t, func() {
					filetree.FileTree(&st, filetree.Options{
						Multiple:   multiple,
						OnActivate: func(item filetree.Item, _ bool) { activated = append(activated, item) },
					})
				}, testkit.WithSize(500, 400))
				if err := h.Click("one.go"); err != nil {
					t.Fatal(err)
				}
				original := st.Nodes[0].Children[0]
				remaining := st.Nodes[0].Children[1:]
				switch replacement {
				case "removed":
					st.Nodes[0].Children = remaining
				case "other-source":
					next := *original
					next.Ref = st.Ref
					next.Ref.Source = "other"
					st.Nodes[0].Children = append([]*filetree.FileNode{&next}, remaining...)
				case "ambiguous-paths":
					first, second := *original, *original
					first.Path, second.Path = "/src/first.go", "/src/second.go"
					st.Nodes[0].Children = append([]*filetree.FileNode{&first, &second}, remaining...)
				}
				st.Invalidate()
				h.Frame()
				activated = nil
				h.Key(0, ui.KeyEnter)
				if len(activated) != 0 || len(st.Selection()) != 0 {
					t.Fatalf("removed cursor silently chose a neighbor: activated=%v selected=%v", activated, st.Selection())
				}
				if st.Selected != "" {
					t.Fatalf("removed cursor left a stale legacy ID: %q", st.Selected)
				}
			})
		}
	}
}

func TestFileTreeRemovedCursorKeepsOtherChoicesAndPendingDraft(t *testing.T) {
	st := outlineTestTree()
	var requests []filetree.FileTreeActionRequest
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Multiple: true,
			OnAction: func(request filetree.FileTreeActionRequest) { requests = append(requests, request) },
		})
	}, testkit.WithSize(500, 400))
	if err := h.Click("two.go"); err != nil {
		t.Fatal(err)
	}
	clickWith(t, h, ui.Ctrl, "one.go")
	original := st.Item(st.Nodes[0].Children[0])
	remaining := st.Item(st.Nodes[0].Children[1])
	h.Key(0, ui.KeyF2)
	h.Frame()
	h.Type("draft")
	h.Key(0, ui.KeyEnter)
	if len(requests) != 1 || requests[0].Target != original || requests[0].Name != "draft.go" {
		t.Fatalf("original draft was not submitted: %v", requests)
	}
	st.Nodes[0].Children = st.Nodes[0].Children[1:]
	st.Invalidate()
	h.Frame()
	h.Key(0, ui.KeyEscape)
	h.Key(0, ui.KeyEnter)
	if len(requests) != 1 || !h.HasText("名称") || !h.HasText("此对象已不可用") {
		t.Fatal("cursor removal discarded or resubmitted an unknown pending operation")
	}
	if got := st.Selection(); !slices.Equal(got, []filetree.Item{remaining}) {
		t.Fatalf("cursor removal discarded unrelated choices: %v", got)
	}
	if !st.ResolveAction(requests[0], "not renamed") {
		t.Fatal("original pending receipt was lost with its cursor")
	}
	h.Frame()
	if got := fileTreeDraft(t, h); got != "draft.go" {
		t.Fatalf("failure lost its frozen draft: %q", got)
	}
	h.Key(0, ui.KeyEscape)
	if h.HasText("名称") {
		t.Fatal("resolved missing draft could not be cancelled")
	}
}

func TestFileTreeFilterDoesNotRetargetUnchosenCursor(t *testing.T) {
	st := filetree.State{Nodes: []*filetree.FileNode{
		{ID: "a", Name: "a.go", Path: "/a.go"}, {ID: "b", Name: "b.go", Path: "/b.go"},
	}}
	var activated []filetree.Item
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Multiple:   true,
			OnActivate: func(item filetree.Item, _ bool) { activated = append(activated, item) },
		})
	}, testkit.WithSize(500, 400))
	if err := h.Click("a.go"); err != nil {
		t.Fatal(err)
	}
	clickWith(t, h, ui.Ctrl, "a.go")
	if st.Selected != "a" || len(st.Selection()) != 0 {
		t.Fatalf("expected a cursor independent of choice: %q %v", st.Selected, st.Selection())
	}
	activated = nil
	st.SetQuery("b.go")
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if len(activated) != 0 || st.Selected != "" {
		t.Fatalf("hidden cursor was not cleared: selected=%q activated=%v", st.Selected, activated)
	}
}

func TestFileTreeSourceSwitchClearsRetainedCursor(t *testing.T) {
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{
		{ID: "same", Name: "old.go", Path: "/old.go"},
	}}
	var activated []filetree.Item
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			OnActivate: func(item filetree.Item, _ bool) { activated = append(activated, item) },
		})
	}, testkit.WithSize(400, 300))
	if err := h.Click("old.go"); err != nil {
		t.Fatal(err)
	}
	st.Ref.Source = "other"
	st.Replace([]*filetree.FileNode{{ID: "same", Name: "new.go", Path: "/new.go"}})
	h.Frame()
	activated = nil
	h.Key(0, ui.KeyEnter)
	if st.Selected != "" || len(st.Selection()) != 0 || len(activated) != 0 {
		t.Fatalf("retained cursor followed an ID across sources: selected=%q choices=%v activated=%v", st.Selected, st.Selection(), activated)
	}
	if err := h.Click("new.go"); err != nil {
		t.Fatal(err)
	}
	if len(activated) != 1 || activated[0] != st.Item(st.Nodes[0]) {
		t.Fatalf("new source could not select its original file: %v", activated)
	}
}

func TestFileTreeSelectionRevalidatesFileAfterReplace(t *testing.T) {
	for _, change := range []string{"remove", "reorder", "source", "directory"} {
		t.Run(change, func(t *testing.T) {
			a := &filetree.FileNode{ID: "a", Name: "a.go", Path: "/a.go"}
			b := &filetree.FileNode{ID: "b", Name: "b.go", Path: "/b.go"}
			st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{a, b}}
			original := st.Item(a)
			var selections int
			var activated []filetree.Item
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{
					OnSelection: func(items []filetree.Item) {
						if !slices.Equal(items, []filetree.Item{original}) {
							return
						}
						selections++
						switch change {
						case "remove":
							st.Replace([]*filetree.FileNode{b})
						case "reorder":
							st.Replace([]*filetree.FileNode{b, a})
						case "source":
							st.Ref.Source = "another-source"
							st.Replace([]*filetree.FileNode{a, b})
						case "directory":
							next := *a
							next.Directory = true
							st.Replace([]*filetree.FileNode{&next, b})
						}
					},
					OnActivate: func(item filetree.Item, _ bool) { activated = append(activated, item) },
				})
			}, testkit.WithSize(500, 400))
			if err := h.Click("a.go"); err != nil {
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
	st := filetree.State{Nodes: []*filetree.FileNode{old, other}}
	var opened []filetree.Item
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			OnActivate: func(item filetree.Item, permanent bool) {
				if permanent {
					opened = append(opened, item)
				}
			},
		})
	}, testkit.WithSize(500, 400))
	if err := h.Click("draft.go"); err != nil {
		t.Fatal(err)
	}

	renamed := &filetree.FileNode{ID: old.ID, Name: "work.go", Path: "/work.go"}
	st.Replace([]*filetree.FileNode{renamed, other})
	want := []filetree.Item{st.Item(renamed)}
	if got := st.Selection(); !slices.Equal(got, want) {
		t.Fatalf("selection after rename = %v, want %v", got, want)
	}
	st.SetSort(filetree.FileTreeSortName)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if st.Selected != renamed.ID || !slices.Equal(opened, want) {
		t.Fatalf("after sorting the rename: current %q, Enter opened %v, want %v", st.Selected, opened, want)
	}
}

func TestFileCursorOnlyMoveSurvivesInvalidate(t *testing.T) {
	st := outlineTestTree()
	var opened string
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Multiple: true, Height: 240, OnActivate: func(item filetree.Item, commit bool) {
			if commit {
				opened = item.ID
			}
		}})
	}, testkit.WithSize(460, 320))
	h.MustClick("one.go")
	h.Key(ui.Ctrl, ui.KeyDown)
	h.Frame()
	st.Invalidate()
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if opened != "two" {
		t.Fatalf("opened %q instead of cursor row", opened)
	}
}

func TestPendingSelectionStaysWithSource(t *testing.T) {
	for _, mode := range []string{"Reveal", "SetSelected"} {
		t.Run(mode, func(t *testing.T) {
			st := filetree.State{Ref: filetree.FileRef{Source: "A"}, Nodes: []*filetree.FileNode{
				{ID: "old", Name: "old.go", Path: "/old.go"},
				{ID: "n", Name: "next.go", Path: "/next.go"},
			}}
			var opened string
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{
					OnActivate: func(i filetree.Item, permanent bool) {
						if permanent {
							opened = i.Ref.Path
						}
					},
				})
			}, testkit.WithSize(500, 400))

			h.MustClick("old.go")
			if st.Selected != "old" {
				t.Fatal("missing initial cursor")
			}

			ui.NewStore(struct{}{}).Update(func(*struct{}) {
				if mode == "SetSelected" {
					st.SetSelected("n")
				} else if !st.Reveal(st.Item(st.Nodes[1])) {
					t.Fatal("Reveal failed")
				}
				st.Ref.Source = "B"
				st.Replace([]*filetree.FileNode{
					{ID: "n", Name: "new.go", Path: "/new.go"},
				})
			})

			h.Frame()
			h.Key(0, ui.KeyEnter)

			if st.Selected != "" || len(st.Selection()) != 0 || opened != "" {
				t.Fatalf("cursor=%q selection=%v opened=%q",
					st.Selected, st.Selection(), opened)
			}
		})
	}
}

func TestInitialSelectionAfterModelRead(t *testing.T) {
	n := &filetree.FileNode{ID: "a", Name: "a", Path: "/a", Directory: true}
	st := filetree.State{Nodes: []*filetree.FileNode{n}}
	if !st.IsDirectory(st.Item(n)) {
		t.Fatal("missing directory")
	}
	st.Selected = n.ID
	var seen []filetree.Item
	testkit.New(t, func() {
		ui.Effect(func() { seen = st.Selection() })
		filetree.FileTree(&st, filetree.Options{})
	}).Frame()
	if !slices.Equal(seen, st.Selection()) {
		t.Errorf("observer saw %v, selection=%v", seen, st.Selection())
	}
	if got := st.Selection(); len(got) != 1 || got[0] != st.Item(n) {
		t.Fatalf("selection=%v", got)
	}
}

func TestCursorMovePreservesMultiSelection(t *testing.T) {
	if runtime.GOOS == "darwin" || runtime.GOOS == "ios" {
		t.Skip("Ctrl+Down moves only the cursor on platforms without Mac key bindings")
	}
	st := outlineTestTree()
	var seen, opened string
	var notices, previews int
	h := testkit.New(t, func() {
		ui.Effect(func() { seen = st.SelectedValue() })
		filetree.FileTree(&st, filetree.Options{Multiple: true, OnSelection: func([]filetree.Item) { notices++ }, OnActivate: func(i filetree.Item, pin bool) {
			if pin {
				opened = i.ID
			} else {
				previews++
			}
		}})
	}, testkit.WithSize(500, 400))
	h.MustClick("one.go")
	h.Key(ui.Ctrl, ui.KeyDown)
	h.SettleFrames(3)
	if seen != "two" || st.Selected != "two" {
		t.Errorf("cursor=%q observed=%q", st.Selected, seen)
	}
	if !slices.Equal(st.Selection(), []filetree.Item{st.Item(st.Nodes[0].Children[0])}) || notices != 1 || previews != 1 {
		t.Fatalf("selection=%v notices=%d previews=%d", st.Selection(), notices, previews)
	}
	h.Key(0, ui.KeyEnter)
	if opened != "two" {
		t.Fatalf("opened %q", opened)
	}
}

func TestToolbarPublishesSelection(t *testing.T) {
	for _, label := range []string{"定位当前文件", "全部折叠"} {
		t.Run(label, func(t *testing.T) {
			st := outlineTestTree()
			src := st.Nodes[0]
			want := st.Item(src.Children[1])
			st.SetActive(want)
			if label == "全部折叠" {
				want = st.Item(src)
			}
			var cached []filetree.Item
			var calls int
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{OnSelection: func(items []filetree.Item) { calls++; cached = items }})
			}, testkit.WithSize(500, 400))
			h.SetLocale("zh-Hans")
			h.MustClick("one.go")
			h.MustClick(label)
			h.MustClick(label)
			h.SettleFrames(3)
			if calls != 2 || !slices.Equal(cached, []filetree.Item{want}) || !slices.Equal(cached, st.Selection()) || st.Selected != want.ID {
				t.Fatalf("calls=%d cached=%v selection=%v cursor=%q", calls, cached, st.Selection(), st.Selected)
			}
		})
	}
}
