package filetree_test

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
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
	st.Nodes[0].Expanded = false
	removed := false
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Trailing: func(key filetree.Item) {
				if !removed && key.ID == "one" {
					removed = true
					st.Replace(st.Nodes[:1])
					st.Selection()
				}
			},
		})
	}, testkit.WithSize(500, 400))
	if !h.HasText("docs") {
		t.Fatal("expected original directory")
	}
	clickControl(t, h, "src")
	h.Frame()
	if !removed || h.HasText("docs") || !h.HasText("two.go") {
		t.Fatal("outline did not reconcile a row removed while building")
	}
}

func TestFileTreeProjectionSkipsUnindexedRowUntilInvalidated(t *testing.T) {
	st := outlineTestTree()
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{})
	}, testkit.WithSize(500, 400))
	if !h.HasText("one.go") {
		t.Fatal("indexed child missing")
	}
	st.Nodes[0].Children[0] = &filetree.FileNode{ID: "new", Name: "new.go", Path: "/src/new.go"}
	st.SetSort(filetree.FileTreeSortName)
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
		ui.Column().Style(s.Width(s.Fill), s.Height(func() s.Length { return s.Length(height.Get()) })).Children(func() {
			filetree.FileTree(&st, filetree.Options{
				FillHeight: true,
				Search:     true,
				OnAction:   func(filetree.FileTreeActionRequest) {},
			})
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

func TestErrorRowVerticalClearanceInsideFocusRing(t *testing.T) {
	const errMsg = "Connection failed; retry."
	st := filetree.State{
		CWD: "/workspace",
		Nodes: []*filetree.FileNode{
			{ID: "src", Name: "src", Path: "/workspace/src", Directory: true, Loaded: true},
			{ID: "docs", Name: "remote-docs", Path: "/workspace/remote-docs", Directory: true, Loaded: false},
			{ID: "assets", Name: "assets", Path: "/workspace/assets", Directory: true, Loaded: true},
		},
	}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Height: 260,
			Read: func(q filetree.FileTreeRead) {
				st.Apply(q, nil, errMsg)
			},
		})
	}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	rowBefore := h.MustAccessByRole(ui.RoleTreeItem, "remote-docs")
	h.ClickAt(rowBefore.Bounds.Center())
	h.SettleFrames(3)

	row := h.MustAccessByRole(ui.RoleTreeItem, "remote-docs")
	errRect := h.MustFind(errMsg)

	bottomGap := (row.Bounds.Y + row.Bounds.H) - (errRect.Y + errRect.H)
	if bottomGap < 3.5 {
		t.Fatalf("error caption too close to row bottom focus ring: row=%+v err=%+v bottomGap=%.2f (want >= 3.5)",
			row.Bounds, errRect, bottomGap)
	}
	// Top padding above primary label must also leave clear room inside the 2-DIP focus ring.
	img := h.Image()
	tok := h.Tokens().Peek()
	bg := testkit.ColorFromStyle(theme.Composite(tok.Selection.Surface, tok.Surface.Canvas))
	topInnerStrip := ui.Rect{X: errRect.X, Y: row.Bounds.Y + 2, W: errRect.W, H: 2}
	if peak := testkit.PeakContrast(img, h.PixelRect(topInnerStrip), bg); peak > 1.3 {
		t.Fatalf("primary label crowds top focus ring in error row: topInnerStrip contrast=%.2f (row=%+v err=%+v)",
			peak, row.Bounds, errRect)
	}
}
