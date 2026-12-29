package filetree_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func TestRowActionsClipToViewport(t *testing.T) {
	st := filetree.State{}
	for i := range 9 {
		id := fmt.Sprintf("row%d", i)
		st.Nodes = append(st.Nodes, &filetree.FileNode{
			ID: id, Name: id, Path: "/" + id,
		})
	}

	var hit string

	h := testkit.New(t, func() {
		ui.Button("Before").
			Style(s.Width(360), s.Height(40)).
			OnClick(func() { hit = "Before" })

		filetree.FileTree(&st, filetree.Options{
			HideHeader: true,
			Height:     145,
			Trailing: func(filetree.Item) {
				ui.Text("meta")
			},
			HoverTrailing: func(i filetree.Item) bool {
				ui.Button("More " + i.ID).
					Style(s.Height(24)).
					OnClick(func() { hit = i.ID })
				return true
			},
		})
	}, testkit.WithSize(360, 290), testkit.WithReduceMotion(true))

	h.MustClick("row0")
	h.MoveTo(ui.Point{X: 10, Y: 15})
	h.Scroll(ui.Point{X: 55, Y: 110}, 0, 19)
	h.Advance(time.Second)

	b := h.MustFind("Before")
	h.ClickAt(ui.Point{
		X: b.X + 220,
		Y: b.Y + b.H - 5,
	})

	if hit != "Before" {
		t.Fatalf("outside click hit %q", hit)
	}
}

func TestRowActionsFollowNodeKind(t *testing.T) {
	n := &filetree.FileNode{ID: "a", Name: "a", Path: "/a"}
	st := filetree.State{Nodes: []*filetree.FileNode{n}}
	calls := 0

	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			HideHeader: true,
			FitContent: true,
			Trailing: func(filetree.Item) {
				ui.Text("info")
			},
			HoverTrailing: func(i filetree.Item) bool {
				if st.IsDirectory(i) {
					return false
				}
				ui.Button("Attach").OnClick(func() {
					calls++
				})
				return true
			},
		})
		ui.Button("After")
	}, testkit.WithSize(450, 200))

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyHome)
	h.Frame()

	if !h.HasText("Attach") {
		t.Fatal("file action missing")
	}

	n.Directory, n.Loaded = true, true
	st.Invalidate()
	h.SettleFrames(2)

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)

	if calls != 0 || !h.Focused("After") {
		t.Fatalf("attach=%d after=%t", calls, h.Focused("After"))
	}
}

func TestCursorActionsRemainTabbable(t *testing.T) {
	st := filetree.State{
		Selected: "b",
		Nodes: []*filetree.FileNode{
			{ID: "a", Name: "alpha", Path: "/a"},
			{ID: "b", Name: "beta", Path: "/b"},
		},
	}

	var hit string
	cursorMounts := 0

	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			HideHeader: true,
			FitContent: true,
			Label:      func() string { return "Files" },
			Trailing: func(filetree.Item) {
				ui.Text("meta")
			},
			HoverTrailing: func(i filetree.Item) bool {
				if i.ID == "b" {
					cursorMounts++
				}
				ui.Button("More " + i.ID).
					OnClick(func() { hit = i.ID })
				return true
			},
		})
		ui.Button("After")
	}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))

	h.MustFocus("Files")
	h.MoveTo(h.MustFind("alpha").Center())
	h.Frame()

	if st.Selected != "b" || !h.HasText("More b") {
		t.Fatal("cursor action missing")
	}

	for range 3 {
		h.Key(0, ui.KeyTab)
		if h.Focused("More a") && !h.HasText("More b") {
			t.Fatal("cursor action disappeared on Tab release")
		}
		if h.Focused("More b") {
			h.Key(0, ui.KeyEnter)
			break
		}
		if h.Focused("After") {
			t.Fatal("Tab skipped More b")
		}
	}

	if hit != "b" || cursorMounts != 1 {
		t.Fatalf("hit=%q cursor action mounts=%d", hit, cursorMounts)
	}
}
