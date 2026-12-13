package filetree_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestEmbeddedTreeFitsAndKeepsNativeCommands(t *testing.T) {
	st := outlineTestTree()
	st.CollapseAll()
	searchSig := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.DynamicOn(searchSig.Get, func(search bool) {
			filetree.FileTree(&st, filetree.Options{
				Label:      prop.Str("Artifacts"),
				HideHeader: true,
				FitContent: true,
				Height:     160,
				Search:     search,
			})
		})
	}, testkit.WithSize(360, 400))
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "全部折叠"); ok {
		t.Fatal("embedded tree kept its toolbar")
	}
	outline, ok := h.AccessByRole(ui.RoleTree, "Artifacts")
	if !ok || outline.Bounds.H < 48 || outline.Bounds.H > 52 {
		t.Fatalf("two collapsed roots did not fit: %+v", outline)
	}
	if err := h.Click("src"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyRight)
	h.Frame()
	if !h.HasText("one.go") || !st.Nodes[0].Expanded {
		t.Fatal("embedded outline lost native disclosure")
	}
	outline, _ = h.AccessByRole(ui.RoleTree, "Artifacts")
	if outline.Bounds.H < 96 || outline.Bounds.H > 100 {
		t.Fatalf("expansion did not grow the fitted tree: %+v", outline)
	}
	if err := h.Click("one.go"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Shift, ui.KeyF10)
	if err := h.Click("复制"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("绝对路径"); err != nil {
		t.Fatal(err)
	}
	if h.Clipboard() != "/src/one.go" {
		t.Fatal("hiding toolbar lost the original-object keyboard menu")
	}
	searchSig.Set(true)
	st.SetQuery("one.go")
	h.Frame()
	if !h.HasText("one.go") || !st.Nodes[0].Expanded {
		t.Fatal("search changed original expansion")
	}
	searchSig.Set(false)
	st.SetQuery("")
	st.CollapseAll()
	h.Frame()
	outline, _ = h.AccessByRole(ui.RoleTree, "Artifacts")
	if outline.Bounds.H > 52 {
		t.Fatalf("collapse retained an empty fixed viewport: %+v", outline)
	}
}

func TestFittedTreeCapsAndRevealsOffscreenRows(t *testing.T) {
	st := filetree.State{Ref: fileTestRef()}
	for i := range 1000 {
		st.Nodes = append(st.Nodes, &filetree.FileNode{ID: fmt.Sprint(i), Name: fmt.Sprintf("file-%04d.go", i), Path: fmt.Sprintf("/file-%04d.go", i)})
	}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Label: prop.Str("Artifacts"), HideHeader: true, FitContent: true, Height: 144})
	}, testkit.WithSize(360, 400))
	outline, _ := h.AccessByRole(ui.RoleTree, "Artifacts")
	if outline.Bounds.H > 144 || h.HasText("file-0999.go") {
		t.Fatal("fitted tree did not cap its native virtualized viewport")
	}
	if !st.Reveal(st.Item(st.Nodes[999])) {
		t.Fatal("could not reveal original last file")
	}
	h.Frame()
	if !h.HasText("file-0999.go") || st.Selected != "999" {
		t.Fatal("bounded fitted tree lost native reveal/scrolling")
	}
}

func TestFramelessAndFillHeightEmbedding(t *testing.T) {
	st := outlineTestTree()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(40), s.NoShrink(true))
			filetree.FileTree(&st, filetree.Options{
				Label:      prop.Str("Workspace files"),
				HideHeader: true,
				Frameless:  true,
				FillHeight: true,
				Height:     120, // ignored when FillHeight is true and FitContent is false
			})
		})
	}, testkit.WithSize(260, 500))
	h.Frame()

	outline, ok := h.AccessByRole(ui.RoleTree, "Workspace files")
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
	hFramed := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			filetree.FileTree(&framed, filetree.Options{
				Label:      prop.Str("Framed files"),
				HideHeader: true,
				Height:     200,
			})
		})
	}, testkit.WithSize(260, 500))
	hFramed.Frame()
	framedOutline, ok := hFramed.AccessByRole(ui.RoleTree, "Framed files")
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
	hFit := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			filetree.FileTree(&fit, filetree.Options{
				Label:      prop.Str("Fitted files"),
				HideHeader: true,
				Frameless:  true,
				FillHeight: true,
				FitContent: true,
				Height:     300,
			})
		})
	}, testkit.WithSize(260, 500))
	hFit.Frame()
	fitOutline, _ := hFit.AccessByRole(ui.RoleTree, "Fitted files")
	if fitOutline.Bounds.H > 60 {
		t.Fatalf("FitContent should take precedence over FillHeight, got H=%.1f", fitOutline.Bounds.H)
	}
}

func TestFileTreeCopySubmenuWithRootPath(t *testing.T) {
	st := filetree.State{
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
	rootPath := ui.NewSignal("/workspace/atlas")
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:      prop.Str("Project"),
			RootPath:   rootPath.Get,
			HideHeader: true,
			Height:     240,
		})
	}, testkit.WithSize(420, 320))
	h.SetLocale("en")
	h.Frame()

	copyItem := func(rowLabel, subLabel string) string {
		t.Helper()
		if err := h.RightClick(rowLabel); err != nil {
			t.Fatalf("right-click %s: %v", rowLabel, err)
		}
		h.Frame()
		if err := h.Click("Copy"); err != nil {
			t.Fatalf("open Copy submenu on %s: %v", rowLabel, err)
		}
		h.Frame()
		if err := h.Click(subLabel); err != nil {
			t.Fatalf("click %s on %s: %v", subLabel, rowLabel, err)
		}
		h.Frame()
		return h.Clipboard()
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
	rootPath.Set("")
	h.Frame()
	if got := copyItem("main.go", "Absolute Path"); got != "src/main.go" {
		t.Fatalf("abs without RootPath = %q, want src/main.go", got)
	}
}
