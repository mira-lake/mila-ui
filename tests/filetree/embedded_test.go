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
	options := filetree.Options{Label: "Artifacts", HideHeader: true, FitContent: true, Height: 160}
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
	if err := tt.Click("复制"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("绝对路径"); err != nil {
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
	s := filetree.State{Ref: fileTestRef()}
	for i := range 1000 {
		s.Nodes = append(s.Nodes, &filetree.FileNode{ID: fmt.Sprint(i), Name: fmt.Sprintf("file-%04d.go", i), Path: fmt.Sprintf("/file-%04d.go", i)})
	}
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{Label: "Artifacts", HideHeader: true, FitContent: true, Height: 144})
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

func TestFramelessAndFillHeightEmbedding(t *testing.T) {
	s := outlineTestTree()
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ui.Box(c).FillWidth().Height(40).Shrink(0)
			filetree.FileTree(c.Key("embedded"), &s, filetree.Options{
				Label:      "Workspace files",
				HideHeader: true,
				Frameless:  true,
				FillHeight: true,
				Height:     120, // ignored when FillHeight is true and FitContent is false
			})
		})
	}, 260, 500)
	tt.Frame()

	outline, ok := tt.AccessByRole(ui.RoleTree, "Workspace files")
	if !ok {
		t.Fatal("missing embedded tree")
	}
	if outline.Bounds.H < 455 || outline.Bounds.H > 460 {
		t.Fatalf("FillHeight outline height = %.1f, want ~460 (500 - 40 header)", outline.Bounds.H)
	}
	if outline.Bounds.X != 0 || outline.Bounds.W != 260 {
		t.Fatalf("Frameless outline bounds = %+v, expected zero outer border inset (X=0, W=260)", outline.Bounds)
	}

	// Default framed tree keeps its 1-DIP border inset and fixed Height.
	framed := outlineTestTree()
	ttFramed := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			filetree.FileTree(c.Key("framed"), &framed, filetree.Options{
				Label:      "Framed files",
				HideHeader: true,
				Height:     200,
			})
		})
	}, 260, 500)
	ttFramed.Frame()
	framedOutline, ok := ttFramed.AccessByRole(ui.RoleTree, "Framed files")
	if !ok {
		t.Fatal("missing framed tree")
	}
	if framedOutline.Bounds.X < 1 || framedOutline.Bounds.W > 258 {
		t.Fatalf("default framed outline bounds = %+v, expected 1-DIP border inset", framedOutline.Bounds)
	}
	if framedOutline.Bounds.H < 196 || framedOutline.Bounds.H > 200 {
		t.Fatalf("default framed outline height = %.1f, want ~198", framedOutline.Bounds.H)
	}

	// FitContent takes precedence over FillHeight.
	fit := outlineTestTree()
	fit.CollapseAll()
	ttFit := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			filetree.FileTree(c.Key("fit"), &fit, filetree.Options{
				Label:      "Fitted files",
				HideHeader: true,
				Frameless:  true,
				FillHeight: true,
				FitContent: true,
				Height:     300,
			})
		})
	}, 260, 500)
	ttFit.Frame()
	fitOutline, _ := ttFit.AccessByRole(ui.RoleTree, "Fitted files")
	if fitOutline.Bounds.H > 60 {
		t.Fatalf("FitContent should take precedence over FillHeight, got H=%.1f", fitOutline.Bounds.H)
	}
}

func TestFileTreeCopySubmenuWithRootPath(t *testing.T) {
	s := filetree.State{
		Ref: filetree.FileRef{Source: "local", Window: "w1", Root: "/workspace/atlas"},
		Nodes: []*filetree.FileNode{
			{
				ID: "dir-src", Name: "src", Path: "src", Directory: true, Loaded: true, Expanded: true,
				Children: []*filetree.FileNode{
					{ID: "f-main", Name: "main.go", Path: "src/main.go"},
				},
			},
			{ID: "f-abs", Name: "abs.go", Path: "/workspace/atlas/pkg/abs.go"},
		},
	}
	opts := filetree.Options{
		Label:      "Project",
		RootPath:   "/workspace/atlas",
		HideHeader: true,
		Height:     240,
	}
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, opts)
	}, 420, 320)
	tt.SetLocale("en")
	tt.Frame()

	copyItem := func(rowLabel, subLabel string) string {
		t.Helper()
		if err := tt.RightClick(rowLabel); err != nil {
			t.Fatalf("right-click %s: %v", rowLabel, err)
		}
		tt.Frame()
		if err := tt.Click("Copy"); err != nil {
			t.Fatalf("open Copy submenu on %s: %v", rowLabel, err)
		}
		tt.Frame()
		if err := tt.Click(subLabel); err != nil {
			t.Fatalf("click %s on %s: %v", subLabel, rowLabel, err)
		}
		tt.Frame()
		return tt.Clipboard()
	}

	if got := copyItem("main.go", "Absolute Path"); got != "/workspace/atlas/src/main.go" {
		t.Fatalf("abs relative node = %q", got)
	}
	if got := copyItem("main.go", "Relative Path"); got != "src/main.go" {
		t.Fatalf("rel relative node = %q", got)
	}
	if got := copyItem("main.go", "File Name"); got != "main.go" {
		t.Fatalf("name relative node = %q", got)
	}

	// Already-absolute node path strips RootPath for Relative Path.
	if got := copyItem("abs.go", "Absolute Path"); got != "/workspace/atlas/pkg/abs.go" {
		t.Fatalf("abs absolute node = %q", got)
	}
	if got := copyItem("abs.go", "Relative Path"); got != "pkg/abs.go" {
		t.Fatalf("rel absolute node = %q", got)
	}
	if got := copyItem("abs.go", "File Name"); got != "abs.go" {
		t.Fatalf("name absolute node = %q", got)
	}

	// Empty RootPath falls back gracefully to the literal path.
	opts.RootPath = ""
	tt.Frame()
	if got := copyItem("main.go", "Absolute Path"); got != "src/main.go" {
		t.Fatalf("abs without RootPath = %q, want src/main.go", got)
	}
}
