package filetree_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestTrailingSlotUsesOriginalCompactItemAndIndependentAction(t *testing.T) {
	st := filetree.State{
		Ref: fileTestRef(),
		Nodes: []*filetree.FileNode{{
			ID: "src", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: true,
			Children: []*filetree.FileNode{{
				ID: "review", Name: "review", Path: "/src/review", Directory: true, Loaded: true, Expanded: true,
				Children: []*filetree.FileNode{{ID: "file", Name: "view.go", Path: "/src/review/view.go"}},
			}},
		}},
	}
	var action filetree.Item
	activations := 0
	st.SetCompact(true)
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label: prop.Str("Changes"), HideHeader: true, FitContent: true,
			OnActivate:    func(filetree.Item, bool) { activations++ },
			TrailingWidth: 68,
			Trailing: func(item filetree.Item) {
				ui.Button("Stats").Label("Stats "+item.ID).Style(s.Width(68), s.Height(24)).OnClick(func() { action = item })
			},
		})
	}, testkit.WithSize(320, 200))
	if err := h.Click("Stats review"); err != nil {
		t.Fatal(err)
	}
	if action.Ref.Path != "/src/review" || action.ID != "review" || st.Selected != "" || activations != 0 {
		t.Fatalf("compact trailing action retargeted or selected the row: %+v, %q", action, st.Selected)
	}
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		h.SetDirection(direction)
		h.Resize(260, 200)
		b, ok := h.Find("Stats file")
		if !ok || b.W != 68 || b.X < 0 || b.X+b.W > 260 {
			t.Fatalf("reserved action escaped the narrow tree in %v: %+v", direction, b)
		}
		clickAt(h, b.X+b.W/2, b.Y+b.H/2)
		if action.Ref.Path != "/src/review/view.go" || st.Selected != "" || activations != 0 {
			t.Fatal("file accessory leaked into native selection/activation")
		}
		action = filetree.Item{}
		h.Key(0, ui.KeySpace)
		if action.ID != "file" || st.Selected != "" || activations != 0 {
			t.Fatal("focused accessory lost independent keyboard activation")
		}
	}
}

func TestHierarchyGuideMirrorsWithNativeDirection(t *testing.T) {
	st := filetree.State{Nodes: []*filetree.FileNode{{
		ID: "src", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: true,
		Children: []*filetree.FileNode{{ID: "leaf", Name: "leaf.go", Path: "/src/leaf.go"}},
	}}}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{HideHeader: true, FitContent: true, Frameless: true})
	}, testkit.WithSize(300, 100))
	leaf, ok := h.AccessByRole(ui.RoleTreeItem, "leaf.go")
	if !ok {
		t.Fatal("missing leaf")
	}
	x, y := int(leaf.Bounds.X+15), int(leaf.Bounds.Y+leaf.Bounds.H/2)
	ink := h.Image().RGBAAt(x, y)
	if ink == h.Image().RGBAAt(x+3, y) {
		t.Fatal("the LTR ancestor guide was not painted")
	}
	h.SetDirection(ui.RightToLeft)
	h.Frame()
	// Compare logical stroke centers; the software painter snaps a half-pixel
	// edge to the nearest device column in both directions.
	mirrored := h.Image().RGBAAt(300-x, y)
	if ink != mirrored {
		t.Fatalf("guide did not mirror: LTR=%v RTL=%v", ink, mirrored)
	}
}

func TestTrailingEnterDoesNotOpenAnotherSelectedFile(t *testing.T) {
	st := filetree.State{Selected: "a", Nodes: []*filetree.FileNode{
		{ID: "a", Name: "a.go", Path: "/a.go"}, {ID: "b", Name: "b.go", Path: "/b.go"},
	}}
	var opened []string
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			HideHeader: true, FitContent: true,
			OnActivate: func(item filetree.Item, permanent bool) {
				if permanent {
					opened = append(opened, item.ID)
				}
			},
			Trailing: func(item filetree.Item) {
				ui.Button("Action " + item.ID).OnClick(func() {})
			},
		})
	}, testkit.WithSize(320, 180))
	if err := h.Click("Action b"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyEnter)
	if len(opened) != 0 || st.Selected != "a" {
		t.Fatalf("a trailing control submitted the tree's unrelated cursor: %v", opened)
	}
}

func TestTrailingFocusDoesNotRenameAnotherSelectedFile(t *testing.T) {
	st := filetree.State{Selected: "a", Nodes: []*filetree.FileNode{
		{ID: "a", Name: "a.go", Path: "/a.go"}, {ID: "b", Name: "b.go", Path: "/b.go"},
	}}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			HideHeader: true, FitContent: true,
			OnAction: func(filetree.FileTreeActionRequest) {},
			Trailing: func(item filetree.Item) {
				ui.Button("Action " + item.ID).OnClick(func() {})
			},
		})
	}, testkit.WithSize(400, 200))
	if err := h.Click("Action b"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Shift, ui.KeyF10)
	if h.HasText("重命名") {
		t.Fatal("Shift+F10 from a trailing control opened the tree cursor's menu")
	}
	h.Key(0, ui.KeyF2)
	if h.HasText("名称") {
		t.Fatal("F2 from a trailing control edited the tree's unrelated cursor")
	}
	if err := h.Click("a.go"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyF2)
	if !h.HasText("名称") {
		t.Fatal("F2 on the outline stopped starting rename")
	}
}
