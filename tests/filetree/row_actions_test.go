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

func TestRowActionsFollowRowGeometry(t *testing.T) {
	for _, query := range []string{"", "file"} {
		t.Run("query="+query, func(t *testing.T) {
			n := &filetree.FileNode{ID: "file", Name: "file.go", Path: "/src/file.go"}
			st := filetree.State{Selected: "file", Query: query, Nodes: []*filetree.FileNode{n}}
			var action, meta ui.Element
			var first ui.Rect
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{HideHeader: true, FitContent: true, Label: func() string { return "Files" },
					Trailing: func(filetree.Item) { meta = ui.Text("info").Style(s.Width(76)) },
					HoverTrailing: func(filetree.Item) bool {
						action = ui.Button("More").Style(s.Size(18, 18))
						ui.AfterFrame(func() {
							if first.Empty() {
								first = action.LayoutBounds()
							}
						})
						return true
					}})
			}, testkit.WithSize(420, 180), testkit.WithReduceMotion(true))
			h.MustFocus("Files")
			h.SettleFrames(2)
			check := func() {
				t.Helper()
				a, b := action.Bounds(), meta.Bounds()
				if a.Empty() || b.Empty() || a.X+a.W > b.X || a.Center().Y != b.Center().Y {
					t.Errorf("action %v not beside metadata %v", a, b)
				}
			}
			check()
			if query != "" && h.MustAccessByRole(ui.RoleTreeItem, "file.go").Bounds.H <= 24 {
				t.Fatal("missing subtitle")
			}
			if first.Empty() || first.X+first.W > meta.Bounds().X || first != action.LayoutBounds() {
				t.Errorf("first action %v settled %v metadata %v", first, action.LayoutBounds(), meta.Bounds())
			}
			n.ReadOnly = true
			st.Invalidate()
			h.Frame()
			check()
			if action.Bounds().X+action.Bounds().W > meta.Bounds().X-24 {
				t.Errorf("first frame covered read-only slot: action=%v metadata=%v", action.Bounds(), meta.Bounds())
			}
		})
	}
}

func TestRowActionsFitNarrowTree(t *testing.T) {
	st := filetree.State{Selected: "f", Nodes: []*filetree.FileNode{{Name: "file", ID: "f", Path: "/file"}}}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label: func() string { return "Files" }, HideHeader: true, FitContent: true,
			Trailing: func(filetree.Item) { ui.Text("info") },
			HoverTrailing: func(filetree.Item) bool {
				ui.Button("More").Style(s.Width(68))
				return true
			},
		})
	}, testkit.WithSize(120, 180), testkit.WithReduceMotion(true))
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		h.SetDirection(dir)
		h.MustFocus("Files")
		h.SettleFrames(2)
		row := h.MustAccessByRole(ui.RoleTreeItem, "file").Bounds
		action := h.MustFind("More")
		if action.X < row.X || action.X+action.W > row.X+row.W || action.W < 68 {
			t.Errorf("direction=%v action=%v row=%v", dir, action, row)
		}
	}
}
