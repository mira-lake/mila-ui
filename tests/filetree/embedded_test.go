package filetree_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func TestEmbeddedTreeFitsAndKeepsNativeCommands(t *testing.T) {
	s := outlineTestTree()
	s.CollapseAll()
	options := filetree.FileTreeOptions{Label: "Artifacts", HideHeader: true, FitContent: true, Height: 160}
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, options)
	}, 360, 400)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "全部折叠"); ok {
		t.Fatal("embedded tree kept its toolbar")
	}
	outline, ok := tt.AccessByRole(ui.RoleTree, "Artifacts")
	if !ok || outline.Bounds.H < 48 || outline.Bounds.H > 52 {
		t.Fatalf("two collapsed roots did not fit: %+v", outline)
	}
	if err := tt.Click("src"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !tt.HasText("one.go") || !s.Nodes[0].Expanded {
		t.Fatal("embedded outline lost native disclosure")
	}
	outline, _ = tt.AccessByRole(ui.RoleTree, "Artifacts")
	if outline.Bounds.H < 96 || outline.Bounds.H > 100 {
		t.Fatalf("expansion did not grow the fitted tree: %+v", outline)
	}
	if err := tt.Click("one.go"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyF10)
	if err := tt.Click("复制路径"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "/src/one.go" {
		t.Fatal("hiding toolbar lost the original-object keyboard menu")
	}
	options.Search = true
	s.Query = "one.go"
	tt.Frame()
	if !tt.HasText("one.go") || !s.Nodes[0].Expanded {
		t.Fatal("search changed original expansion")
	}
	options.Search = false
	s.Query = ""
	s.CollapseAll()
	tt.Frame()
	outline, _ = tt.AccessByRole(ui.RoleTree, "Artifacts")
	if outline.Bounds.H > 52 {
		t.Fatalf("collapse retained an empty fixed viewport: %+v", outline)
	}
}

func TestFittedTreeCapsAndRevealsOffscreenRows(t *testing.T) {
	s := filetree.FileTreeState{Ref: fileTestRef()}
	for i := range 1000 {
		s.Nodes = append(s.Nodes, &filetree.FileNode{ID: fmt.Sprint(i), Name: fmt.Sprintf("file-%04d.go", i), Path: fmt.Sprintf("/file-%04d.go", i)})
	}
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.FileTreeOptions{Label: "Artifacts", HideHeader: true, FitContent: true, Height: 144})
	}, 360, 400)
	outline, _ := tt.AccessByRole(ui.RoleTree, "Artifacts")
	if outline.Bounds.H > 144 || tt.HasText("file-0999.go") {
		t.Fatal("fitted tree did not cap its native virtualized viewport")
	}
	if !s.Reveal(s.Item(s.Nodes[999])) {
		t.Fatal("could not reveal original last file")
	}
	tt.Frame()
	if !tt.HasText("file-0999.go") || s.Selected != "999" {
		t.Fatal("bounded fitted tree lost native reveal/scrolling")
	}
}
