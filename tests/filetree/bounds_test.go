package filetree_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func TestFileTreeFiniteDimensions(t *testing.T) {
	for _, value := range []float32{0, -2, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), 128} {
		t.Run(fmt.Sprint(value), func(t *testing.T) {
			s := filetree.State{Nodes: []*filetree.FileNode{{ID: "file", Name: "file"}}}
			tt := ui.NewTester(func(c *ui.Context) {
				filetree.FileTree(c, &s, filetree.Options{
					Height: value, TrailingWidth: value,
					Trailing: func(c *ui.Context, _ filetree.Item) {
						ui.Box(c).FillWidth().Height(4).Label("Metadata")
					},
				}).Label("Tree frame")
			}, 500, 420)
			height, width := float32(340), float32(76)
			if value == 128 {
				height, width = value, value
			}
			frame, ok := tt.Find("Tree frame")
			slot, found := tt.Find("Metadata")
			if !ok || !found || frame.H != height || slot.W != width {
				t.Fatalf("frame height %v, trailing width %v, want %v and %v", frame.H, slot.W, height, width)
			}
		})
	}
}

func TestFileTreeIndexChangesDuringRowConstruction(t *testing.T) {
	s := outlineTestTree()
	remove := false
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{
			Trailing: func(c *ui.Context, key filetree.Item) {
				if remove && key.ID == "src" {
					remove = false
					s.Replace(s.Nodes[:1])
					s.Selection()
					c.Invalidate()
				}
			},
		})
	}, 500, 400)
	if !tt.HasText("docs") {
		t.Fatal("expected original directory")
	}
	remove = true
	tt.Frame()
	if remove || tt.HasText("docs") || !tt.HasText("two.go") {
		t.Fatal("outline did not reconcile a row removed while building")
	}
}

func TestFileTreeProjectionSkipsUnindexedRowUntilInvalidated(t *testing.T) {
	s := outlineTestTree()
	sortMode := filetree.FileTreeSortHost
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{Sort: sortMode})
	}, 500, 400)
	if !tt.HasText("one.go") {
		t.Fatal("indexed child missing")
	}
	s.Nodes[0].Children[0] = &filetree.FileNode{ID: "new", Name: "new.go", Path: "/src/new.go"}
	sortMode = filetree.FileTreeSortName
	tt.Frame()
	if tt.HasText("new.go") || !tt.HasText("two.go") {
		t.Fatal("projected an unindexed node or lost its indexed sibling")
	}
	s.Invalidate()
	tt.Frame()
	if !tt.HasText("new.go") {
		t.Fatal("newly indexed child missing")
	}
}

func TestRenameWithCollapsedViewportSettlesAndResumes(t *testing.T) {
	s := filetree.State{}
	for i := range 150 {
		name := fmt.Sprintf("file-%d", i)
		s.Nodes = append(s.Nodes, &filetree.FileNode{ID: name, Name: name, Path: name})
	}
	height, builds := float32(1), 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		filetree.FileTree(c, &s, filetree.Options{Height: height, Search: true, Action: func(filetree.FileTreeActionRequest) {}})
	}, 450, 400)
	tt.SetLocale("en")
	if !s.Edit(s.Item(s.Nodes[len(s.Nodes)-1]), filetree.FileTreeRename) {
		t.Fatal("could not open distant draft")
	}
	tt.Frame()
	builds = 0
	tt.Frame()
	if tt.FramePending() || builds > 3 || tt.Focused("Name") {
		t.Fatalf("collapsed viewport built %d frames, editor focused=%t", builds, tt.Focused("Name"))
	}
	height = 340
	tt.Frame()
	if !tt.Focused("Name") {
		t.Fatal("expanded viewport did not reveal and focus the distant draft")
	}
}
