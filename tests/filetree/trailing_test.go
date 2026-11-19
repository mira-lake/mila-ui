package filetree_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func TestTrailingSlotUsesOriginalCompactItemAndIndependentAction(t *testing.T) {
	s := filetree.FileTreeState{
		Ref: fileTestRef(),
		Nodes: []*filetree.FileNode{{
			ID: "src", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: true,
			Children: []*filetree.FileNode{{
				ID: "review", Name: "review", Path: "/src/review", Directory: true, Loaded: true, Expanded: true,
				Children: []*filetree.FileNode{{ID: "file", Name: "view.go", Path: "/src/review/view.go"}},
			}},
		}},
	}
	var action filetree.FileTreeItem
	activations := 0
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{
			Label: "Changes", HideHeader: true, FitContent: true, Compact: true,
			Activate:      func(filetree.FileTreeItem, bool) { activations++ },
			TrailingWidth: 68,
			Trailing: func(c *ui.Context, item filetree.FileTreeItem) {
				ui.Button(c, "Stats").Label("Stats "+item.ID).Size(68, 24).OnClick(func() { action = item })
			},
		})
	}, 320, 200)
	if err := tt.Click("Stats review"); err != nil {
		t.Fatal(err)
	}
	if action.Ref.Path != "/src/review" || action.ID != "review" || s.Selected != "" || activations != 0 {
		t.Fatalf("compact trailing action retargeted or selected the row: %+v, %q", action, s.Selected)
	}
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		tt.SetDirection(direction)
		tt.SetSize(260, 200)
		b, ok := tt.Find("Stats file")
		if !ok || b.W != 68 || b.X < 0 || b.X+b.W > 260 {
			t.Fatalf("reserved action escaped the narrow tree in %v: %+v", direction, b)
		}
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		if action.Ref.Path != "/src/review/view.go" || s.Selected != "" || activations != 0 {
			t.Fatal("file accessory leaked into native selection/activation")
		}
		action = filetree.FileTreeItem{}
		tt.Key(0, ui.KeySpace)
		if action.ID != "file" || s.Selected != "" || activations != 0 {
			t.Fatal("focused accessory lost independent keyboard activation")
		}
	}
}

func TestHierarchyGuideMirrorsWithNativeDirection(t *testing.T) {
	s := filetree.FileTreeState{Nodes: []*filetree.FileNode{{
		ID: "src", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: true,
		Children: []*filetree.FileNode{{ID: "leaf", Name: "leaf.go", Path: "/src/leaf.go"}},
	}}}
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{HideHeader: true, FitContent: true}).BorderWidth(0)
	}, 300, 100)
	leaf, ok := tt.AccessByRole(ui.RoleTreeItem, "leaf.go")
	if !ok {
		t.Fatal("missing leaf")
	}
	x, y := int(leaf.Bounds.X+15), int(leaf.Bounds.Y+leaf.Bounds.H/2)
	ink := tt.Image().RGBAAt(x, y)
	if ink == tt.Image().RGBAAt(x+3, y) {
		t.Fatal("the LTR ancestor guide was not painted")
	}
	tt.SetDirection(ui.RightToLeft)
	// Compare logical stroke centers; the software painter snaps a half-pixel
	// edge to the nearest device column in both directions.
	mirrored := tt.Image().RGBAAt(300-x, y)
	if ink != mirrored {
		t.Fatalf("guide did not mirror: LTR=%v RTL=%v", ink, mirrored)
	}
}

func TestTrailingEnterDoesNotOpenAnotherSelectedFile(t *testing.T) {
	s := filetree.FileTreeState{Selected: "a", Nodes: []*filetree.FileNode{
		{ID: "a", Name: "a.go", Path: "/a.go"}, {ID: "b", Name: "b.go", Path: "/b.go"},
	}}
	var opened []string
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{
			HideHeader: true, FitContent: true,
			Activate: func(item filetree.FileTreeItem, permanent bool) {
				if permanent {
					opened = append(opened, item.ID)
				}
			},
			Trailing: func(c *ui.Context, item filetree.FileTreeItem) {
				ui.Button(c, "Action "+item.ID).OnClick(func() {})
			},
		})
	}, 320, 180)
	if err := tt.Click("Action b"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if len(opened) != 0 || s.Selected != "a" {
		t.Fatalf("a trailing control submitted the tree's unrelated cursor: %v", opened)
	}
}

func TestTrailingFocusDoesNotRenameAnotherSelectedFile(t *testing.T) {
	s := filetree.FileTreeState{Selected: "a", Nodes: []*filetree.FileNode{
		{ID: "a", Name: "a.go", Path: "/a.go"}, {ID: "b", Name: "b.go", Path: "/b.go"},
	}}
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{
			HideHeader: true, FitContent: true,
			Action: func(filetree.FileTreeActionRequest) {},
			Trailing: func(c *ui.Context, item filetree.FileTreeItem) {
				ui.Button(c, "Action "+item.ID).OnClick(func() {})
			},
		})
	}, 400, 200)
	if err := tt.Click("Action b"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyF10)
	if tt.HasText("重命名") {
		t.Fatal("Shift+F10 from a trailing control opened the tree cursor's menu")
	}
	tt.Key(0, ui.KeyF2)
	if tt.HasText("名称") {
		t.Fatal("F2 from a trailing control edited the tree's unrelated cursor")
	}
	if err := tt.Click("a.go"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyF2)
	if !tt.HasText("名称") {
		t.Fatal("F2 on the outline stopped starting rename")
	}
}
