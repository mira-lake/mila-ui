package filetree_test

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func TestFileTreeFiniteDimensions(t *testing.T) {
	for _, value := range []float32{0, -2, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), 128} {
		t.Run(fmt.Sprint(value), func(t *testing.T) {
			st := filetree.State{Nodes: []*filetree.FileNode{{ID: "file", Name: "file"}}}
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{
					Height: value, TrailingWidth: value,
					Trailing: func(_ filetree.Item) {
						ui.Box().Style(s.Width(s.Fill), s.Height(4)).Label("Metadata")
					},
				}).Label("Tree frame")
			}, testkit.WithSize(500, 420))
			height, width := float32(340), float32(76)
			if value == 128 {
				height, width = value, value
			}
			frame, ok := h.Find("Tree frame")
			slot, found := h.Find("Metadata")
			if !ok || !found || frame.H != height || slot.W != width {
				t.Fatalf("frame height %v, trailing width %v, want %v and %v", frame.H, slot.W, height, width)
			}
		})
	}
}

func TestFileTreeIndexChangesDuringRowConstruction(t *testing.T) {
	st := outlineTestTree()
	remove := ui.NewSignal(false).OwnedWrite()
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			TrailingFunc: func() func(filetree.Item) {
				doRemove := remove.Get()
				return func(key filetree.Item) {
					if doRemove && key.ID == "src" {
						remove.Set(false)
						st.Replace(st.Nodes[:1])
						st.Selection()
					}
				}
			},
		})
	}, testkit.WithSize(500, 400))
	if !h.HasText("docs") {
		t.Fatal("expected original directory")
	}
	remove.Set(true)
	h.Frame()
	if remove.Peek() || h.HasText("docs") || !h.HasText("two.go") {
		t.Fatal("outline did not reconcile a row removed while building")
	}
}

func TestFileTreeProjectionSkipsUnindexedRowUntilInvalidated(t *testing.T) {
	st := outlineTestTree()
	sortMode := ui.NewSignal(filetree.FileTreeSortHost)
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{SortFunc: sortMode.Get})
	}, testkit.WithSize(500, 400))
	if !h.HasText("one.go") {
		t.Fatal("indexed child missing")
	}
	st.Nodes[0].Children[0] = &filetree.FileNode{ID: "new", Name: "new.go", Path: "/src/new.go"}
	sortMode.Set(filetree.FileTreeSortName)
	h.Frame()
	if h.HasText("new.go") || !h.HasText("two.go") {
		t.Fatal("projected an unindexed node or lost its indexed sibling")
	}
	st.Invalidate()
	h.Frame()
	if !h.HasText("new.go") {
		t.Fatal("newly indexed child missing")
	}
}

func TestRenameWithCollapsedViewportSettlesAndResumes(t *testing.T) {
	st := filetree.State{}
	for i := range 150 {
		name := fmt.Sprintf("file-%d", i)
		st.Nodes = append(st.Nodes, &filetree.FileNode{ID: name, Name: name, Path: name})
	}
	height := ui.NewSignal(float32(1))
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			HeightFunc: height.Get,
			Search:     true,
			OnAction:   func(filetree.FileTreeActionRequest) {},
		})
	}, testkit.WithSize(450, 400))
	h.SetLocale("en")
	if !st.Edit(st.Item(st.Nodes[len(st.Nodes)-1]), filetree.FileTreeRename) {
		t.Fatal("could not open distant draft")
	}
	h.Frame()
	h.Frame()
	if h.FrameRequested() || h.Focused("Name") {
		t.Fatalf("collapsed viewport frameRequested=%t editor focused=%t", h.FrameRequested(), h.Focused("Name"))
	}
	height.Set(340)
	h.Frame()
	h.Frame()
	if !h.Focused("Name") {
		t.Fatal("expanded viewport did not reveal and focus the distant draft")
	}
}
