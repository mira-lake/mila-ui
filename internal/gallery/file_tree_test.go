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
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFileTreeIconReferenceOpensFirst(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/file-tree")
	tt := newGalleryTester(t, s.View, 1440, 900)
	if !tt.HasText("main.go") || !tt.HasText("script.py") {
		t.Fatal("file tree module does not open on the icon reference")
	}
	entry, ok := LookupCatalogCode("FileTree-01")
	if !ok || entry.key != "file-tree-icons" || entry.NavigationOrder != 1 {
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
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(theme.Theme(dark))
			renderFileTypeIcons()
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

		tt.ClickAt(ui.Point{X: sliderCtrl.Bounds.X + 2, Y: sliderCtrl.Bounds.Y + sliderCtrl.Bounds.H/2})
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

		tt.ClickAt(ui.Point{X: sliderCtrl.Bounds.X + sliderCtrl.Bounds.W - 2, Y: sliderCtrl.Bounds.Y + sliderCtrl.Bounds.H/2})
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
		if !ok || entry.key != id || entry.NavigationOrder != index+2 || entry.NavigationModule != "文件树" {
			t.Fatalf("wrong file tree registration: %+v", entry)
		}
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%t", code, width, dark), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + code)
					tt := newGalleryTester(t, s.View, float32(width), 900)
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
	tt := newGalleryTester(t, func() { renderFileTree(2, d) }, 500, 400)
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

func TestFileTreeCompiledExamplesAreStaticAcrossConfigurations(t *testing.T) {
	s := New()
	defer s.Close()
	for index, code := range fileTreeCodes {
		want := compiledExample(code)
		detail := s.fileTreeSections(index)
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
		}
		if !strings.Contains(want, "filetree.FileTree(") {
			t.Fatalf("%s missing filetree.FileTree call:\n%s", code, want)
		}
	}
	d := s.FileTrees.form(5, false)
	d.ReadOnly.Set(true)
	if detail := s.fileTreeSections(5); detail.BuildCode != nil || detail.resolveCode() != compiledExample("FileTree-07") {
		t.Fatal("FileTree-07 snippet changed when ReadOnly toggled")
	}
}

func TestFileTreeRevealSettingUsesContentWidth(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/FileTree-05")
	tt := newGalleryTester(t, s.View, 1440, 900)
	r, ok := tt.Find("定位 accessibility.md")
	if !ok || r.W > 300 {
		t.Fatalf("compact reveal action stretched across settings: %v", r)
	}
	if err := tt.Click("定位 accessibility.md"); err != nil {
		t.Fatal(err)
	}
	if d := s.FileTrees.Forms[3]; d.Tree.Selected != "accessibility.md" || d.Last.Peek() != "" {
		t.Fatal("viewing action did not reveal its file or activated it")
	}
}

func TestFileTreeVisualScrollEdges(t *testing.T) {
	for _, index := range []int{7, 8} {
		for _, width := range []int{320, 620} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%d/%d/%t", index, width, dark), func(t *testing.T) {
					d := newFileTreeDemo(index)
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						c.SetTheme(theme.Theme(dark))
						renderFileTree(index, d)
					}, float32(width), 460)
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

func TestFileTreeExplorerSettingsUpdateLiveTreeWithStaticCode(t *testing.T) {
	s := New()
	defer s.Close()
	d := s.FileTrees.form(8, false)
	tt := newGalleryTester(t, func() { renderFileTree(8, d) }, 620, 480)
	d.Comfortable.Set(true)
	d.NoGuides.Set(true)
	d.FollowActive.Set(true)
	d.ClickToggle.Set(false)
	d.IconTint.Set(theme.TintPercent(0))
	d.SortNames.Set(false)
	d.HideIgnored.Set(true)
	d.HideDotFiles.Set(true)
	d.ReadOnly.Set(true)
	tt.Frame()
	if !d.Tree.AutoReveal() || !d.Tree.HideIgnored() || !d.Tree.HideDotFiles() || d.Tree.Sort() != filetree.FileTreeSortHost {
		t.Fatalf("explorer settings did not reach live tree state: autoReveal=%v hideIgnored=%v hideDot=%v sort=%v",
			d.Tree.AutoReveal(), d.Tree.HideIgnored(), d.Tree.HideDotFiles(), d.Tree.Sort())
	}
	if detail := s.fileTreeSections(8); detail.BuildCode != nil || detail.resolveCode() != compiledExample("FileTree-10") {
		t.Fatalf("FileTree-10 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
}

func TestFileTreeGalleryConcurrentReadsAndRefreshRetainRenameUndo(t *testing.T) {
	d := newFileTreeDemo(2)
	tt := newGalleryTester(t, func() { renderFileTree(2, d) }, 500, 500)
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
	tt = newGalleryTester(t, func() { renderFileTree(8, d) }, 500, 600)
	mustClick(t, tt, "basic-probes.test.mjs")
	tt.Key(0, ui.KeyF2)
	tt.Type("draft")
	checkDraft := func() {
		t.Helper()
		if editor, ok := tt.AccessByRole(ui.RoleTextField, "名称"); !ok || editor.Offscreen || editor.Value != "draft.mjs" {
			t.Fatalf("unexpected rename draft: %+v", editor)
		}
	}
	checkDraft()
	if err := tt.Click("刷新文件"); err != nil {
		t.Fatal(err)
	}
	if d.RefreshDue.Peek().IsZero() {
		t.Fatal("refresh was never scheduled")
	}
	tt.Advance(time.Second)
	if d.Last.Peek() != fileTreeCopy("", "Refreshed") {
		t.Fatal("refresh result was not published")
	}
	if !d.RefreshDue.Peek().IsZero() {
		t.Fatal("refresh remained pending")
	}
	checkDraft()
	mustClick(t, tt, "名称")
	tt.Key(ui.Ctrl, ui.KeyZ)
	tt.Key(0, ui.KeyEnter)
	if got := d.Tree.Nodes[0].Children[0].Name; got != "basic-probes.test.mjs" {
		t.Fatalf("refresh discarded native name undo: %s", got)
	}
	if want := "rename · " + d.Tree.Nodes[0].Children[0].Path; d.Last.Peek() != want {
		t.Fatalf("undo did not submit the restored name: got %q, want %q", d.Last.Peek(), want)
	}
	if d.Tree.Ref.Source != "memory" || *d.Active.Peek() == (filetree.Item{}) {
		t.Fatal("demo changed its original source or active document")
	}
}

func TestFileTreeCatalogRenameUndoSurvivesDetailVisit(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=FileTree-07")
	tt := newGalleryTester(t, s.View, 1440, 1000)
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
	if got := d.Tree.Nodes[0].Children[0].Name; got != "theme.go" || d.Last.Peek() != "rename · /workspace/mila-ui/src/theme.go" {
		t.Fatalf("catalog visit discarded native rename undo: %s; result=%s", got, d.Last.Peek())
	}
}

func TestFileTreeGalleryMoveRejectsNameCollision(t *testing.T) {
	d := newFileTreeDemo(5)
	tt := newGalleryTester(t, func() { renderFileTree(5, d) }, 500, 500)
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
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + 8, Y: y})
	tt.MoveTo(ui.Point{X: tx, Y: ty})
	tt.Release(ui.Point{X: tx, Y: ty})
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

func TestFileTreeHiddenReadAndSeparateViews(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduced=%t", reduced), func(t *testing.T) {
			opts := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}}
			var family fileTreeFamily
			d := family.form(2, false)
			preview := family.form(2, true)
			module := family.module(2)
			tt := newGalleryTester(t, func() { renderFileTree(2, d) }, 500, 460, opts)
			card := newGalleryTester(t, func() { renderFileTree(2, preview) }, 500, 460, opts)
			stage := newGalleryTester(t, func() { renderFileTree(2, module) }, 500, 460, opts)
			mustClick(t, tt, "remote-docs")
			tt.Key(0, ui.KeyRight)
			if len(d.Reads) != 1 || tt.Timers() == 0 {
				t.Fatal("directory read did not start")
			}
			tt.SetWindowHidden(true)
			if tt.Timers() != 0 {
				t.Fatalf("hidden tree kept %d timers", tt.Timers())
			}
			tt.Advance(time.Second)
			if len(d.Reads) != 1 {
				t.Fatal("hidden tree applied pending data")
			}
			tt.SetWindowHidden(false)
			tt.Frame()
			const failure = "模拟连接失败；可重试。"
			if !tt.HasText(failure) || len(d.Reads) != 0 {
				t.Fatal("read did not resume at the original deadline")
			}
			if card.HasText(failure) || stage.HasText(failure) || preview.Tree.Nodes[1].Expanded || module.Tree.Nodes[1].Expanded {
				t.Fatal("read or disclosure leaked across file trees")
			}
		})
	}
}

func TestFileTreeLargeSelectionStaysInWindow(t *testing.T) {
	d := newFileTreeDemo(7)
	tt := newGalleryTester(t, func() { renderFileTree(7, d) }, 620, 460)
	mustClick(t, tt, "component_0001.go")
	tt.Key(0, ui.KeyEnd)
	tt.Advance(time.Second)
	before := tt.Stats()
	name := "component_5000.go"
	if d.Tree.SelectedValue() != name || !tt.HasText(name) {
		t.Fatal("last file was not selected and revealed")
	}
	requireGalleryRowInView(t, tt, ui.RoleTree, name)
	d.NoGuides.Set(true)
	d.IconTint.Set(theme.TintPercent(0))
	tt.Frame()
	if d.Tree.SelectedValue() != name || !tt.HasText(name) {
		t.Fatal("appearance change reset the scrolled selection")
	}
	requireGalleryRowInView(t, tt, ui.RoleTree, name)
	tt.Key(0, ui.KeyUp)
	tt.Advance(time.Second)
	if d.Tree.SelectedValue() != "component_4999.go" || !tt.HasText("component_4999.go") {
		t.Fatal("lost keyboard position after a presentation update")
	}
	requireGalleryRowInView(t, tt, ui.RoleTree, "component_4999.go")
	if made := tt.Stats().Made - before.Made; made >= len(d.Tree.Nodes) {
		t.Fatalf("one selection change materialized %d nodes", made)
	}
	if tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatal("idle large tree continued scheduling work")
	}
}

func TestFileTreeRemovedSubtreeReleasesSourceSlot(t *testing.T) {
	for _, action := range []string{"delete", "move"} {
		t.Run(action, func(t *testing.T) {
			d := newFileTreeDemo(5)
			parent := d.Tree.Nodes[0]
			branch := &filetree.FileNode{ID: "nested", Name: "nested", Directory: true, Loaded: true, Path: parent.Path + "/nested"}
			child := &filetree.FileNode{ID: "leaf", Name: "leaf", Path: branch.Path + "/leaf"}
			branch.Children = []*filetree.FileNode{child}
			parent.Children = append(parent.Children, branch)
			storage := parent.Children
			tt := newGalleryTester(t, func() { renderFileTree(5, d) }, 620, 520)
			if action == "delete" {
				mustClick(t, tt, "nested")
				mustClick(t, tt, "文件操作")
				mustClick(t, tt, "删除…")
			} else {
				src, ok := tt.Find("nested")
				dst, found := tt.Find("assets")
				if !ok || !found {
					t.Fatal("missing folder drag endpoints")
				}
				from := ui.Point{X: src.X + 80, Y: src.Y + src.H/2}
				to := ui.Point{X: dst.X + 80, Y: dst.Y + dst.H/2}
				tt.Press(from, 0)
				tt.MoveTo(ui.Point{X: from.X + 8, Y: from.Y})
				tt.MoveTo(to)
				tt.Release(to)
				target := d.Tree.Nodes[2]
				if !slices.Contains(target.Children, branch) || len(branch.Children) != 1 || branch.Children[0] != child || child.Path != target.Path+"/nested/leaf" {
					t.Fatal("move lost the original subtree or child path")
				}
			}
			if !strings.HasPrefix(d.Last.Peek(), action+" · ") || len(parent.Children) != len(storage)-1 {
				t.Fatalf("folder operation was not applied: %q", d.Last.Peek())
			}
			if storage[len(storage)-1] != nil {
				t.Fatal("vacated slot still references the removed subtree")
			}
		})
	}
}

func TestFileTreeMultipleSelectionFeedbackAndShiftHint(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/FileTree-03")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	tree, ok := tt.AccessByRole(ui.RoleTree, "mila-ui")
	if !ok {
		t.Fatal("missing multiple-selection file tree")
	}
	hint := galleryText("en", "fileTreeMultipleHint")
	hintRect, ok := tt.Find(hint)
	if !ok || hintRect.Y < tree.Bounds.Y+tree.Bounds.H || hintRect.Y+hintRect.H > 900 {
		t.Fatalf("missing visible initial multi-select hint below tree: ok=%v rect=%+v tree=%+v", ok, hintRect, tree.Bounds)
	}

	mustClick(t, tt, "theme.go")
	tt.Frame()
	if want := "1 selected · preview · /workspace/mila-ui/src/theme.go"; !tt.HasText(want) {
		t.Fatalf("missing single-selection feedback %q in %v", want, tt.Texts())
	}

	toggle := func(name string) {
		t.Helper()
		row, found := tt.Find(name)
		if !found {
			t.Fatalf("missing file %q", name)
		}
		tt.Press(row.Center(), ui.Ctrl)
		tt.Release(row.Center())
		tt.Frame()
	}
	toggle("button.go")
	if _, ok := tt.AccessByRole(ui.RoleStatus, "2 selected · preview · /workspace/mila-ui/src/button.go"); !ok {
		t.Fatalf("missing added file in feedback: %v", tt.Texts())
	}
	toggle("button.go")
	if _, ok := tt.AccessByRole(ui.RoleStatus, "1 selected · /workspace/mila-ui/src/theme.go"); !ok {
		t.Fatalf("deselected file remained in feedback: %v", tt.Texts())
	}
	toggle("theme.go")
	if _, ok := tt.AccessByRole(ui.RoleStatus, hint); !ok {
		t.Fatalf("clearing the selection should restore the hint: %v", tt.Texts())
	}
	mustClick(t, tt, "theme.go")
	endRow, ok := tt.Find("file_tree.go")
	if !ok {
		t.Fatal("missing file_tree.go row")
	}
	pt := ui.Point{X: endRow.X + 40, Y: endRow.Y + endRow.H/2}
	tt.Press(pt, ui.Shift)
	tt.Release(pt)
	tt.Frame()
	if want := "3 selected · preview · /workspace/mila-ui/src/file_tree.go"; !tt.HasText(want) {
		t.Fatalf("missing Shift range selection feedback %q in %v", want, tt.Texts())
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	if want := "已选 3 项 · preview · /workspace/mila-ui/src/file_tree.go"; !tt.HasText(want) {
		t.Fatalf("missing localized selection count %q in %v", want, tt.Texts())
	}

	tt.SetLocale("en")
	tt.Frame()
	mustClick(t, tt, "docs")
	tt.Frame()
	if want := "1 selected · /workspace/mila-ui/docs"; !tt.HasText(want) {
		t.Fatalf("folder selection kept stale preview path; want %q in %v", want, tt.Texts())
	}
}

func TestFileTreeStatusRowMarkerSummary(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/FileTree-06")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	tree, ok := tt.AccessByRole(ui.RoleTree, "mila-ui")
	if !ok {
		t.Fatal("missing status file tree")
	}
	initHint := galleryText("en", "fileTreeStatusHint")
	initStatus, ok := tt.AccessByRole(ui.RoleStatus, initHint)
	if !ok || initStatus.Bounds.Y < tree.Bounds.Y+tree.Bounds.H || initStatus.Bounds.Y+initStatus.Bounds.H > 900 {
		t.Fatalf("status summary should sit below tree within first screen: ok=%v status=%+v tree=%+v", ok, initStatus, tree.Bounds)
	}

	cases := []struct {
		row  string
		want string
	}{
		{"src", "src · " + i18n.TextFor("en", "fileTreeContainsChanges", nil)},
		{"theme.go", "theme.go · " + i18n.TextFor("en", "fileTreeModified", nil) + " · M: " + i18n.TextFor("en", "codeEditorModified", nil)},
		{"button.go", "button.go · A: " + i18n.TextFor("en", "turnChangesAdded", nil)},
		{"file_tree.go", "file_tree.go · !: Diagnostic"},
		{"go.mod", "go.mod · " + i18n.TextFor("en", "fileTreeReadOnly", nil)},
		{"node_modules", "node_modules · " + i18n.TextFor("en", "fileTreeIgnored", nil)},
		{"shared", "shared · " + i18n.TextFor("en", "fileTreeLink", nil) + ": /workspace/shared"},
		{".env", ".env · " + fileTreeCopy("en", "StatusDotfile")},
	}
	for _, tc := range cases {
		// Re-expand src if clicking it collapsed its children.
		if tc.row == "theme.go" && !tt.HasText("theme.go") {
			mustClick(t, tt, "src")
			tt.Frame()
		}
		mustClick(t, tt, tc.row)
		tt.Frame()
		status, ok := tt.AccessByRole(ui.RoleStatus, tc.want)
		if !ok || status.Bounds.Y < tree.Bounds.Y+tree.Bounds.H || status.Bounds.Y+status.Bounds.H > 900 {
			t.Fatalf("row %q missing visible marker summary %q below tree (ok=%v status=%+v tree=%+v)", tc.row, tc.want, ok, status, tree.Bounds)
		}
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, ".env · "+fileTreeCopy("zh-Hans", "StatusDotfile")); !ok {
		t.Fatalf("marker summary did not update on locale switch: %v", tt.Texts())
	}
}

func TestFileTreeLargeHintAndRevealLast(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/FileTree-09")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	tree, ok := tt.AccessByRole(ui.RoleTree, "mila-ui")
	if !ok {
		t.Fatal("missing large file tree")
	}
	caption := galleryText("en", "fileTreeLargeEndHint")
	capRect, ok := tt.Find(caption)
	if !ok || capRect.Y < tree.Bounds.Y+tree.Bounds.H || capRect.Y+capRect.H > 900 {
		t.Fatalf("large tree scale caption should sit below tree within first screen: ok=%v rect=%+v tree=%+v", ok, capRect, tree.Bounds)
	}

	revealLabel := galleryText("en", "reorderListDemoLocateLast")
	btnRect, ok := tt.Find(revealLabel)
	if !ok || btnRect.W > 240 {
		t.Fatalf("reveal-last action missing or stretched: ok=%v rect=%+v", ok, btnRect)
	}
	mustClick(t, tt, revealLabel)
	tt.Advance(time.Second)

	d := s.FileTrees.Forms[7]
	if d.Tree.SelectedValue() != "component_5000.go" || d.Last.Peek() != "" {
		t.Fatalf("reveal-last selected=%q last=%q", d.Tree.SelectedValue(), d.Last.Peek())
	}
	rowRect, ok := tt.Find("component_5000.go")
	if !ok || rowRect.Y < tree.Bounds.Y || rowRect.Y+rowRect.H > tree.Bounds.Y+tree.Bounds.H {
		t.Fatalf("revealed row %+v is outside file tree viewport %+v", rowRect, tree.Bounds)
	}
}

func TestFileTreeSimulatedCreateFailureRetainsDraftAndRetries(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/FileTree-07")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	d := s.FileTrees.Forms[5]
	mustClick(t, tt, fileTreeCopy("en", "FailNext"))
	tt.Frame()
	if !d.FailAction.Peek() {
		t.Fatal("simulate failure checkbox did not toggle on")
	}
	mustClick(t, tt, "theme.go")
	tt.Frame()
	mustClick(t, tt, i18n.TextFor("en", "fileTreeNewFile", nil))
	tt.Frame()
	tt.Type("demo.go")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	if d.FailAction.Peek() {
		t.Fatal("simulate failure checkbox did not reset after failed submit")
	}
	if !tt.HasText(fileTreeCopy("en", "ErrorSimulatedAction")) {
		t.Fatal("missing simulated action failure message")
	}
	editor, ok := tt.AccessByRole(ui.RoleTextField, i18n.TextFor("en", "fileTreeName", nil))
	if !ok || editor.Offscreen || editor.Value != "demo.go" {
		t.Fatalf("draft was not retained after simulated failure: ok=%v editor=%+v", ok, editor)
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("demo.go") || d.Last.Peek() != "new-file · /workspace/mila-ui/src" {
		t.Fatalf("retry did not create demo.go: last=%q", d.Last.Peek())
	}
}

func TestFileTreeMoveFeedback(t *testing.T) {
	for _, fail := range []bool{false, true} {
		d := newFileTreeDemo(8)
		tt := newGalleryTester(t, func() { renderFileTree(8, d) }, 640, 600)
		tt.SetLocale("en")
		tt.Frame()
		source, target := d.Tree.Nodes[1], d.Tree.Nodes[2]
		moving := source.Children[0]
		last := source.Children[len(source.Children)-1]
		original := moving.Path
		d.FailAction.Set(fail)
		q, ok := d.Tree.Request(filetree.FileTreeMove, d.Tree.Item(target), []filetree.Item{d.Tree.Item(moving), d.Tree.Item(last)}, "")
		if !ok {
			t.Fatal("failed to request move")
		}
		d.apply("en", q)
		tt.Frame()
		if fail {
			if moving.Path != original || source.Children[0] != moving || !tt.HasText("Move failed. The item stays where it was.") {
				t.Error("failed move must retain the original and explain it")
			}
		} else {
			for _, node := range []*filetree.FileNode{moving, last} {
				if row, ok := tt.AccessByRole(ui.RoleTreeItem, node.Name); !ok || row.Offscreen {
					t.Errorf("moved item %s was not revealed: %v", node.Name, row.Bounds)
				}
			}
		}
		tt.Close()
	}
}

func TestFileTreeDraftErrorExpiresOnEdit(t *testing.T) {
	d := newFileTreeDemo(5)
	tt := newGalleryTester(t, func() { renderFileTree(5, d) }, 500, 500)
	mustClick(t, tt, "theme.go")
	tt.Key(0, ui.KeyF2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type(d.Tree.Nodes[0].Children[1].Name)
	tt.Key(0, ui.KeyEnter)
	msg := fileTreeCopy("zh-Hans", "ErrorDuplicateName")
	if !tt.HasText(msg) {
		t.Fatal("missing collision feedback")
	}
	tt.Type("2")
	if tt.HasText(msg) {
		t.Fatal("new draft retained collision feedback")
	}
}
