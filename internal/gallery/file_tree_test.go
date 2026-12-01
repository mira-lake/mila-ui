package gallery

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFileTreeIconReferenceOpensFirst(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/file-tree")
	tt := ui.NewTester(s.View, 1440, 900)
	if !tt.HasText("main.go") || !tt.HasText("script.py") {
		t.Fatal("file tree module does not open on the icon reference")
	}
	entry, ok := LookupCatalogCode("FileTree-01")
	if !ok || entry.ID != "file-tree-icons" || entry.NavigationOrder != 1 {
		t.Fatalf("wrong icon reference registration: %+v", entry)
	}
	s.RestoreBrowserLocation("#components/FileTree-01")
	tt.Frame()
	for _, label := range []string{"src/", "ui/composer/", "node_modules/", "main.go", "script.py", "go.mod",
		"deploy.sh", "schema.sql", "Dockerfile", ".gitignore", "data.unknown"} {
		if !tt.HasText(label) {
			t.Errorf("icon reference is missing %q", label)
		}
	}
}

func cropIconSample(img *image.RGBA, labelBounds ui.Rect) []byte {
	b := img.Bounds()
	x0 := max(b.Min.X, int(labelBounds.X)-28)
	y0 := max(b.Min.Y, int(labelBounds.Y)-4)
	x1 := min(b.Max.X, int(labelBounds.X)-2)
	y1 := min(b.Max.Y, int(labelBounds.Y+labelBounds.H)+4)
	out := make([]byte, 0, max(0, (x1-x0)*(y1-y0)*4))
	for y := y0; y < y1; y++ {
		off := img.PixOffset(x0, y)
		out = append(out, img.Pix[off:off+(x1-x0)*4]...)
	}
	return out
}

func TestFileTreeIconAppearanceToggle(t *testing.T) {
	for _, dark := range []bool{false, true} {
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			renderFileTypeIcons(c)
		}, 560, 680)
		tt.SetLocale("en")
		tt.Frame()
		if !tt.HasText("Folders") || !tt.HasText("File types") {
			t.Fatal("missing file and folder sections")
		}
		sliderCtrl, ok := tt.AccessByRole(ui.RoleSlider, "Color concentration")
		if !ok {
			t.Fatal("missing Color concentration elastic slider")
		}
		if sliderCtrl.Now != 40 || !slices.Contains(tt.Texts(), "Follow global 40%") {
			t.Fatalf("expected default slider value 40 and follow-global readout, got now=%v texts=%v", sliderCtrl.Now, tt.Texts())
		}
		srcRect, srcOK := tt.Find("src/")
		ignoredRect, ignoredOK := tt.Find("node_modules/")
		goRect, goOK := tt.Find("main.go")
		if !srcOK || !ignoredOK || !goOK {
			t.Fatal("missing icon sample labels")
		}
		capture := func() (srcPix, ignoredPix, goPix []byte) {
			img := tt.Image()
			return cropIconSample(img, srcRect), cropIconSample(img, ignoredRect), cropIconSample(img, goRect)
		}
		src40, ignored40, go40 := capture()

		tt.ClickAt(sliderCtrl.Bounds.X+2, sliderCtrl.Bounds.Y+sliderCtrl.Bounds.H/2)
		tt.Frame()
		sliderCtrl, _ = tt.AccessByRole(ui.RoleSlider, "Color concentration")
		if sliderCtrl.Now != 0 || !slices.Contains(tt.Texts(), "0%") {
			t.Fatalf("clicking slider left edge did not set 0%% tint, now=%v texts=%v", sliderCtrl.Now, tt.Texts())
		}
		src0, ignored0, go0 := capture()
		if bytes.Equal(src40, src0) || bytes.Equal(go40, go0) {
			t.Fatalf("changing tint from 40%% to 0%% did not update folder/file icon regions (dark=%t)", dark)
		}
		if !bytes.Equal(ignored40, ignored0) {
			t.Fatalf("ignored folder icon changed between 40%% and 0%% (dark=%t)", dark)
		}

		tt.ClickAt(sliderCtrl.Bounds.X+sliderCtrl.Bounds.W-2, sliderCtrl.Bounds.Y+sliderCtrl.Bounds.H/2)
		tt.Frame()
		sliderCtrl, _ = tt.AccessByRole(ui.RoleSlider, "Color concentration")
		if sliderCtrl.Now != 100 || !slices.Contains(tt.Texts(), "100%") {
			t.Fatalf("clicking slider right edge did not set 100%% tint, now=%v texts=%v", sliderCtrl.Now, tt.Texts())
		}
		src100, ignored100, go100 := capture()
		if bytes.Equal(src40, src100) || bytes.Equal(src0, src100) || bytes.Equal(go40, go100) || bytes.Equal(go0, go100) {
			t.Fatalf("changing tint to 100%% did not update folder/file icon regions (dark=%t)", dark)
		}
		if !bytes.Equal(ignored40, ignored100) {
			t.Fatalf("ignored folder icon changed between 40%% and 100%% (dark=%t)", dark)
		}
	}
}

func TestFileTreeGalleryCatalogBoundsAndNativeRenders(t *testing.T) {
	for index, id := range fileTreeIDs {
		code := fmt.Sprintf("FileTree-%02d", index+2)
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.ID != id || entry.Index != 307+index || entry.NavigationOrder != index+2 || entry.NavigationModule != "文件树" {
			t.Fatalf("wrong file tree registration: %+v", entry)
		}
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%t", code, width, dark), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + code)
					tt := ui.NewTester(s.View, width, 900)
					if !tt.HasText(code) {
						t.Fatal("missing component identity")
					}
					tree, ok := tt.AccessByRole(ui.RoleTree, "mila-ui")
					if !ok || tree.Bounds.W < 100 || tree.Bounds.X < 0 || tree.Bounds.X+tree.Bounds.W > float32(width)+1 {
						t.Fatalf("unreachable native tree: %+v", tree)
					}
					if dir := os.Getenv("MILA_FILE_TREE_EVIDENCE"); dir != "" {
						if err := os.MkdirAll(dir, 0755); err != nil {
							t.Fatal(err)
						}
						f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%d-dark-%t.png", code, width, dark)))
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(f, tt.Image())
						f.Close()
						if err != nil {
							t.Fatal(err)
						}
					}
				})
			}
		}
	}
}

func TestFileTreeGalleryReadFailureRetryAndIndependentState(t *testing.T) {
	family := fileTreeFamily{}
	d := family.form(2, false)
	preview := family.form(2, true)
	tt := ui.NewTester(func(c *ui.Context) { renderFileTree(c, 2, d) }, 500, 400)
	if err := tt.Click("remote-docs"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if len(d.Reads) != 1 {
		t.Fatal("expansion did not request original directory")
	}
	tt.Advance(time.Second)
	if len(d.Reads) != 0 || !tt.HasText("模拟连接失败；可重试。") {
		t.Fatal("failed read lost visible failure")
	}
	if err := tt.Click("重试"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("guide.md") || preview.Tree.Nodes[1].Loaded {
		t.Fatal("retry did not load, or detail changed independent preview")
	}
}

func TestFileTreeUsageFollowsConfiguration(t *testing.T) {
	d := newFileTreeDemo(5)
	first := fileTreeCode(5, d)
	d.ReadOnly = true
	next := fileTreeCode(5, d)
	if !strings.Contains(first, "ReadOnly: false") || !strings.Contains(next, "ReadOnly: true") || !strings.Contains(next, "Action:") {
		t.Fatal("usage did not follow the displayed form")
	}
}

func TestFileTreeRevealSettingUsesContentWidth(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/FileTree-05")
	tt := ui.NewTester(s.View, 1440, 900)
	r, ok := tt.Find("定位 accessibility.md")
	if !ok || r.W > 300 {
		t.Fatalf("compact reveal action stretched across settings: %v", r)
	}
	if err := tt.Click("定位 accessibility.md"); err != nil {
		t.Fatal(err)
	}
	if d := s.FileTrees.Forms[3]; d.Tree.Selected != "accessibility.md" || d.Last != "" {
		t.Fatal("viewing action did not reveal its file or activated it")
	}
}

func TestFileTreeVisualScrollEdges(t *testing.T) {
	for _, index := range []int{7, 8} {
		for _, width := range []int{320, 620} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%d/%d/%t", index, width, dark), func(t *testing.T) {
					d := newFileTreeDemo(index)
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(dark))
						renderFileTree(c, index, d)
					}, width, 460)
					name := "view.tsx"
					if index == 7 {
						tt.Click("component_0001.go")
						tt.Key(0, ui.KeyEnd)
						name = "component_5000.go"
					} else {
						ref := d.Tree.Ref
						ref.Path = ref.Root + "/src/components/tree/view.tsx"
						if !d.Tree.Reveal(filetree.Item{Ref: ref, ID: name}) {
							t.Fatal("could not reveal the nested original file")
						}
						tt.Frame()
					}
					r, ok := tt.Find(name)
					if !ok || r.Y < 0 || r.Y+r.H > 460 {
						t.Fatalf("revealed edge row is outside the viewport: %v", r)
					}
					if dir := os.Getenv("MILA_FILE_TREE_EVIDENCE"); dir != "" {
						if err := os.MkdirAll(dir, 0755); err != nil {
							t.Fatal(err)
						}
						f, err := os.Create(filepath.Join(dir, fmt.Sprintf("edge-%d-%d-dark-%t.png", index, width, dark)))
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(f, tt.Image())
						f.Close()
						if err != nil {
							t.Fatal(err)
						}
					}
				})
			}
		}
	}
}

func TestFileTreeExplorerSettingsUpdateMatchingUsage(t *testing.T) {
	d := newFileTreeDemo(8)
	initial := fileTreeCode(8, d)
	d.Comfortable, d.NoGuides, d.FollowActive, d.ClickToggle = true, true, true, false
	d.IconTint = theme.TintPercent(0)
	d.SortNames, d.HideIgnored, d.HideDotFiles, d.ReadOnly = false, true, true, true
	code := fileTreeCode(8, d)
	for _, want := range []string{"FileTreeDensityComfortable", "FileTreeSortHost", "FileTreeFolderClickSelectOnly", "HideGuides: true", "IconTint: theme.TintPercent(0)", "AutoReveal: true", "HideIgnored: true", "HideDotFiles: true", "ReadOnly: true", "Height: 416"} {
		if !strings.Contains(code, want) {
			t.Fatalf("usage missing %q", want)
		}
	}
	if initial == code || fileTreeCode(8, d) != code {
		t.Fatal("usage cache did not track the complete configuration")
	}
}

func TestFileTreeGalleryConcurrentReadsAndRefreshRetainRenameUndo(t *testing.T) {
	d := newFileTreeDemo(2)
	tt := ui.NewTester(func(c *ui.Context) { renderFileTree(c, 2, d) }, 500, 500)
	for _, label := range []string{"remote-docs", "partial-docs"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyRight)
	}
	if len(d.Reads) != 2 {
		t.Fatal("one directory read displaced another")
	}
	tt.Advance(time.Second)
	if len(d.Reads) != 0 || !tt.HasText("模拟连接失败；可重试。") || !tt.HasText("guide.md") {
		t.Fatal("independent read results did not settle")
	}
	d = newFileTreeDemo(8)
	tt = ui.NewTester(func(c *ui.Context) { renderFileTree(c, 8, d) }, 500, 600)
	tt.Click("basic-probes.test.mjs")
	tt.Key(0, ui.KeyF2)
	tt.Type("draft")
	if err := tt.Click("刷新文件"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !d.RefreshDue.IsZero() {
		t.Fatal("refresh remained pending")
	}
	tt.Click("名称")
	tt.Key(ui.Ctrl, ui.KeyZ)
	tt.Key(0, ui.KeyEnter)
	if got := d.Tree.Nodes[0].Children[0].Name; got != "basic-probes.test.mjs" {
		t.Fatalf("refresh discarded native name undo: %s", got)
	}
	if d.Tree.Ref.Source != "memory" || d.Active == (filetree.Item{}) {
		t.Fatal("demo changed its original source or active document")
	}
}

func TestFileTreeCatalogRenameUndoSurvivesDetailVisit(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=FileTree-07")
	tt := ui.NewTester(s.View, 1440, 1000)
	if err := tt.Click("theme.go"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyF2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("draft.go")
	if !tt.HasText("名称") {
		t.Fatal("missing rename editor before navigation")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	if s.Mode == "catalog" {
		t.Fatal("detail visit did not hide the catalog")
	}
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if s.FileTrees.Previews[7] != nil {
		t.Fatal("hidden catalog initialized an unvisited large file tree")
	}
	s.RestoreBrowserLocation("#components?q=FileTree-07")
	tt.Frame()
	if !tt.HasText("名称") {
		t.Fatal("catalog rename editor was not retained")
	}
	if err := tt.Click("名称"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	tt.Key(0, ui.KeyEnter)
	d := s.FileTrees.Previews[5]
	if got := d.Tree.Nodes[0].Children[0].Name; got != "theme.go" || d.Last != "rename · /workspace/mila-ui/src/theme.go" {
		t.Fatalf("catalog visit discarded native rename undo: %s; result=%s", got, d.Last)
	}
}

func TestFileTreeGalleryMoveRejectsNameCollision(t *testing.T) {
	d := newFileTreeDemo(5)
	tt := ui.NewTester(func(c *ui.Context) { renderFileTree(c, 5, d) }, 500, 500)
	if err := tt.Click("theme.go"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyF2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("logo.svg")
	tt.Key(0, ui.KeyEnter)
	moving, ok := tt.Find("logo.svg")
	target, targetOK := tt.Find("assets")
	if !ok || !targetOK {
		t.Fatal("missing drag endpoints after rename")
	}
	x, y := moving.X+80, moving.Y+moving.H/2
	tx, ty := target.X+80, target.Y+target.H/2
	tt.Press(x, y)
	tt.Move(x+8, y)
	tt.Move(tx, ty)
	tt.Release(tx, ty)
	if got := d.Tree.Nodes[0].Children[0].Path; got != "/workspace/mila-ui/src/logo.svg" {
		t.Fatalf("collision moved the source: %q", got)
	}
	if children := d.Tree.Nodes[2].Children; len(children) != 1 || children[0].ID != "logo.svg" {
		t.Fatalf("collision changed the destination: %v", children)
	}
	if !tt.HasText("已存在同名文件。") {
		t.Fatal("move did not surface the host rejection")
	}
}
