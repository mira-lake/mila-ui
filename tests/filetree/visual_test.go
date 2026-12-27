package filetree_test

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func TestFileTreeLazyDirectoryIndicators(t *testing.T) {
	dir := &filetree.FileNode{ID: "src", Name: "Source", Path: "/src", Directory: true}
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{dir}}
	var read filetree.FileTreeRead
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			HideHeader: true,
			Read:       func(r filetree.FileTreeRead) { read = r },
		})
	}, testkit.WithSize(320, 180), testkit.WithReduceMotion(true))
	h.SetLocale("zh-Hans")
	if h.MustAccessByRole(ui.RoleTreeItem, "Source").Expanded || h.HasExactText("未加载") {
		t.Fatalf("collapsed directory should omit the unloaded label: %v", h.Texts())
	}
	h.MustClick("Source")
	h.MustFind("读取中")
	st.CancelReads()
	h.Frame()
	if !h.MustAccessByRole(ui.RoleTreeItem, "Source").Expanded || !h.HasExactText("未加载") || h.HasExactText("读取中") {
		t.Fatalf("expanded directory should show unloaded after cancellation: %v", h.Texts())
	}
	h.MustClick("Source")
	if h.MustAccessByRole(ui.RoleTreeItem, "Source").Expanded || h.HasExactText("未加载") {
		t.Fatalf("unloaded label remained after collapse: %v", h.Texts())
	}
	h.MustClick("Source")
	h.MustFind("读取中")
	if !st.Apply(read, nil, "Offline") {
		t.Fatal("directory read was not dispatched")
	}
	h.Frame()
	if !h.HasExactText("Offline") {
		t.Fatal("directory read failure missing")
	}
	h.MustClick("重试")
	h.MustFind("读取中")
	if !st.Apply(read, []*filetree.FileNode{{ID: "a", Name: "a.go", Path: "/src/a.go"}}, "") {
		t.Fatal("retry was not dispatched")
	}
	dir.Partial = true
	st.Invalidate()
	h.Frame()
	if !h.HasExactText("a.go") || !h.HasExactText("未取全") {
		t.Fatalf("missing partial directory contents or indicator: %v", h.Texts())
	}
}

func TestFileTreeLoadingHonorsSystemReducedMotion(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduced=%t", reduced), func(t *testing.T) {
			st := filetree.State{Nodes: []*filetree.FileNode{
				{ID: "folder", Name: "Folder", Path: "/folder", Directory: true, Loading: true},
			}}
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{HideHeader: true, Height: 120})
			}, testkit.WithSize(240, 140), testkit.WithPreferences(ui.Preferences{ReduceMotion: reduced}))
			h.SetLocale("en")
			if r, ok := h.Find("Loading"); !ok || r.W != 12 || r.H != 12 {
				t.Fatalf("missing labeled 12-DIP loading indicator: %+v", r)
			}
			first := bytes.Clone(h.Image().Pix)
			h.Advance(250 * time.Millisecond)
			if moved := !bytes.Equal(first, h.Image().Pix); moved == reduced {
				t.Fatalf("loading indicator animated=%t", moved)
			}
		})
	}
}

func TestFileTreeToolbarAndDecorationAlignment(t *testing.T) {
	for _, width := range []float32{280, 390, 620} {
		for _, density := range []filetree.FileTreeDensity{filetree.FileTreeDensityCompact, filetree.FileTreeDensityComfortable} {
			t.Run(fmt.Sprintf("%.0f/%d", width, density), func(t *testing.T) {
				st := filetree.State{Nodes: []*filetree.FileNode{
					{ID: "modified", Name: "modified.go", Path: "/modified.go", Status: "M", StatusLabel: "changed", StatusTone: filetree.FileTreeStatusWarning},
					{ID: "added", Name: "added.go", Path: "/added.go", Status: "A", StatusLabel: "added", StatusTone: filetree.FileTreeStatusSuccess},
					{ID: "problem", Name: "problem.go", Path: "/problem.go", Status: "!", StatusLabel: "problem", StatusTone: filetree.FileTreeStatusDanger},
					{ID: "readonly", Name: "readonly.go", Path: "/readonly.go", ReadOnly: true},
					{ID: "link", Name: "link", Path: "/link", LinkTarget: "/target"},
					{ID: "unsaved", Name: "unsaved.go", Path: "/unsaved.go", Modified: true},
					{ID: "directory", Name: "directory", Path: "/directory", Directory: true, Loaded: true, ContainsChanges: true},
				}}
				h := testkit.New(t, func() {
					filetree.FileTree(&st, filetree.Options{
						Label: prop.Str("A long project name"), Height: 400, Density: density,
						OnAction:  func(filetree.FileTreeActionRequest) {},
						OnRefresh: func(filetree.FileRef) {},
					})
				}, testkit.WithSize(width, 440))
				find := func(label string) ui.Rect {
					t.Helper()
					r, ok := h.Find(label)
					if !ok {
						t.Fatalf("missing %q", label)
					}
					return r
				}
				refresh := find("刷新文件")
				for _, label := range []string{"新建文件", "新建文件夹", "定位当前文件", "全部折叠", "文件操作"} {
					r := find(label)
					if r.W != refresh.W || r.H != refresh.H || math.Abs(float64(r.Y+r.H/2-refresh.Y-refresh.H/2)) > .5 {
						t.Errorf("toolbar %q differs from refresh: %v vs %v", label, r, refresh)
					}
				}
				more := find("文件操作")
				for _, label := range []string{"changed", "added", "problem", "只读", "符号链接: /target", "未保存修改", "包含变化的文件"} {
					r := find(label)
					if math.Abs(float64(r.X+r.W/2-more.X-more.W/2)) > .5 {
						t.Errorf("trailing %q is not on the toolbar centerline: %v vs %v", label, r, more)
					}
				}
			})
		}
	}
}

func TestFileTreeTypeLetterInkIsCentered(t *testing.T) {
	for _, mode := range []themeui.AppearanceMode{themeui.AppearanceLight, themeui.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			app := themeui.NewAppearance(themeui.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			wantInk := tok.TintColor(tok.Accent.Amber.Mark, tok.Text.Muted, themeui.Tint{})
			st := filetree.State{Nodes: []*filetree.FileNode{{ID: "js", Name: "sample.js", Path: "/sample.js"}}}
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{})
			}, testkit.WithSize(320, 380), testkit.WithMode(mode))
			glyph, ok := h.Find("JS")
			if !ok {
				t.Fatal("missing type letters")
			}
			name, _ := h.Find("sample.js")
			minY, maxY := 10000, -1
			for y := int(math.Floor(float64(glyph.Y))); y < int(math.Ceil(float64(glyph.Y+glyph.H))); y++ {
				for x := int(glyph.X); x < int(glyph.X+glyph.W); x++ {
					p := h.Image().RGBAAt(x, y)
					distance := math.Abs(float64(p.R)-float64(wantInk.R)) + math.Abs(float64(p.G)-float64(wantInk.G)) + math.Abs(float64(p.B)-float64(wantInk.B))
					if distance < 80 {
						minY, maxY = min(minY, y), max(maxY, y)
					}
				}
			}
			fileTreeVisualSample(t, h, "type-letters-"+string(mode))
			if maxY < minY || math.Abs(float64(minY+maxY+1)/2-float64(name.Y+name.H/2)) > 1.5 {
				t.Fatalf("type letter ink sits off the row center: ink=%d..%d, filename=%v", minY, maxY, name)
			}
		})
	}
}

func TestFileTreeIconTintAndIgnoredMonochrome(t *testing.T) {
	for _, mode := range []themeui.AppearanceMode{themeui.AppearanceLight, themeui.AppearanceDark, themeui.AppearanceBlack} {
		renderTree := func(o filetree.Options, ignored bool) []byte {
			st := filetree.State{Nodes: []*filetree.FileNode{
				{ID: "dir", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: true, Ignored: ignored, Children: []*filetree.FileNode{
					{ID: "go", Name: "main.go", Path: "/src/main.go", Ignored: ignored},
				}},
			}}
			o.HideHeader = true
			h := testkit.New(t, func() {
				filetree.FileTree(&st, o)
			}, testkit.WithSize(300, 120), testkit.WithMode(mode))
			return bytes.Clone(h.Image().Pix)
		}

		mono := renderTree(filetree.Options{IconTint: themeui.TintPercent(0)}, false)
		def := renderTree(filetree.Options{}, false)
		vivid := renderTree(filetree.Options{IconTint: themeui.TintPercent(100)}, false)
		if bytes.Equal(mono, def) || bytes.Equal(def, vivid) || bytes.Equal(mono, vivid) {
			t.Errorf("%s: FileTree 0%%/40%%/100%% IconTint should be visually distinct", mode)
		}

		ignoredMono := renderTree(filetree.Options{IconTint: themeui.TintPercent(0)}, true)
		ignoredVivid := renderTree(filetree.Options{IconTint: themeui.TintPercent(100)}, true)
		if !bytes.Equal(ignoredMono, ignoredVivid) {
			t.Errorf("%s: ignored nodes must stay 0%% monochrome regardless of IconTint", mode)
		}
	}
}

func TestFileTreeVisualStates(t *testing.T) {
	for _, width := range []float32{320, 620} {
		for _, mode := range []themeui.AppearanceMode{themeui.AppearanceLight, themeui.AppearanceDark} {
			for _, state := range []string{"selected", "inactive", "menu", "search", "rename", "loading", "comfortable"} {
				t.Run(fmt.Sprintf("%s/%.0f/%s", state, width, mode), func(t *testing.T) {
					st := outlineTestTree()
					o := filetree.Options{
						Label: prop.Str("A project with a long name"), Height: 400, Multiple: true,
						OnAction:  func(filetree.FileTreeActionRequest) {},
						OnRefresh: func(filetree.FileRef) {},
					}
					st.Nodes[0].Children[0].Modified = true
					st.Nodes[0].Children[0].Status, st.Nodes[0].Children[0].StatusLabel = "M", "changed"
					st.Nodes[0].Children[0].StatusTone = filetree.FileTreeStatusWarning
					if state == "search" {
						st.Query, o.Search = "one", true
						st.Nodes[0].Children[0].Name = "one-很长的文件名称-with-details.tsx"
					}
					if state == "comfortable" {
						o.Density, o.IconTint, o.HideGuides = filetree.FileTreeDensityComfortable, themeui.TintPercent(0), true
					}
					if state == "loading" {
						st.Nodes = []*filetree.FileNode{
							{ID: "unread", Name: "unread", Path: "/unread", Directory: true},
							{ID: "loading", Name: "loading", Path: "/loading", Directory: true, Loading: true},
							{ID: "partial", Name: "partial", Path: "/partial", Directory: true, Loaded: true, Partial: true},
							{ID: "failed", Name: "failed", Path: "/failed", Directory: true, Error: "读取失败，请重试。"},
						}
						o.Read = func(filetree.FileTreeRead) {}
					}
					h := testkit.New(t, func() {
						filetree.FileTree(&st, o)
					}, testkit.WithSize(width, 440), testkit.WithMode(mode))
					switch state {
					case "selected", "inactive", "menu", "rename":
						if err := h.Click("one.go"); err != nil {
							t.Fatal(err)
						}
						if state == "selected" || state == "inactive" {
							h.Key(ui.Shift, ui.KeyDown)
						}
						if state == "inactive" {
							h.SetWindowActive(false)
						}
						if state == "menu" {
							h.Click("文件操作")
							cp, ok := h.Find("复制")
							if !ok || cp.X < 0 || cp.X+cp.W > width {
								t.Fatal("toolbar popup exceeds the narrow window")
							}
						}
						if state == "rename" {
							h.Key(0, ui.KeyF2)
							h.Frame()
							h.Type("draft")
						}
					}
					if state == "loading" {
						more, _ := h.Find("文件操作")
						for _, label := range []string{"读取中", "重试"} {
							r, ok := h.Find(label)
							if !ok || math.Abs(float64(r.X+r.W/2-more.X-more.W/2)) > .5 {
								t.Fatalf("%s differs from the trailing centerline: %v vs %v", label, r, more)
							}
						}
					}
					fileTreeVisualSample(t, h, fmt.Sprintf("%s-%.0f-%s", state, width, mode))
				})
			}
		}
	}
}

func fileTreeVisualSample(t *testing.T, h *testkit.Harness, name string) {
	t.Helper()
	dir := os.Getenv("MILA_FILE_TREE_EVIDENCE")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, h.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestFileTreeInactiveOLEDSelectionHasBlackFaceAndVisibleEdge(t *testing.T) {
	for _, highContrast := range []bool{false, true} {
		t.Run(fmt.Sprintf("highContrast=%t", highContrast), func(t *testing.T) {
			opts := themeui.AppearanceOptions{Mode: themeui.AppearanceBlack, HighContrast: highContrast}
			appearance := themeui.NewAppearance(opts)
			tok := appearance.Tokens()
			st := outlineTestTree()
			host := s.RGB(56, 52, 48)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(12)).Children(func() {
					filetree.FileTree(&st, filetree.Options{HideHeader: true, Multiple: true})
				})
			}, testkit.WithSize(400, 260), testkit.WithAppearanceOptions(opts))
			if err := h.Click("one.go"); err != nil {
				t.Fatal(err)
			}
			h.Key(ui.Shift, ui.KeyDown)
			moveAt(h, 1, 1)
			h.SetWindowActive(false)
			img := h.Image()
			wantSel := color.RGBA{R: tok.Selection.Surface.R, G: tok.Selection.Surface.G, B: tok.Selection.Surface.B, A: 255}
			for _, label := range []string{"one.go", "two.go"} {
				row, ok := h.AccessByRole(ui.RoleTreeItem, label)
				if !ok || !row.Selected {
					t.Fatalf("missing selected row %q: %+v", label, row)
				}
				r := row.Bounds
				x, y := int(r.X+r.W-24), int(r.Y)
				if got := img.RGBAAt(x, y+int(r.H/2)); got != wantSel {
					t.Errorf("%s OLED face = %v, want %v", label, got, wantSel)
				}
				if highContrast {
					var borderVisible bool
					for offset := range 4 {
						got, want := img.RGBAAt(x, y+offset), tok.Selection.Border
						borderVisible = borderVisible || got.R == want.R && got.G == want.G && got.B == want.B
					}
					if !borderVisible {
						t.Errorf("%s high-contrast selected row has no selection border near top of %v", label, r)
					}
				} else if got := img.RGBAAt(x, y); got != wantSel {
					// Standard OLED selected rows use charcoal fill plus leading vertical mark, without an outer box border.
					t.Errorf("%s top edge of unfocused OLED selected row = %v, want %v (no outer selection box)", label, got, wantSel)
				}
				mark := tok.Selection.Mark
				wantMark := color.RGBA{R: mark.R, G: mark.G, B: mark.B, A: 255}
				var markVisible bool
				for dx := 1; dx <= 5; dx++ {
					if img.RGBAAt(int(r.X)+dx, y+int(r.H/2)) == wantMark {
						markVisible = true
						break
					}
				}
				if !markVisible {
					t.Errorf("%s has no leading Selection.Mark bar near %v", label, r)
				}
			}
		})
	}
}

func TestFileTreeDeepSelectionOutlineFollowsNativeRow(t *testing.T) {
	const depth = 12
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, width := range []float32{156, 360} {
			t.Run(fmt.Sprintf("direction=%d/width=%.0f", direction, width), func(t *testing.T) {
				a := themeui.NewAppearance(themeui.AppearanceOptions{Mode: themeui.AppearanceBlack})
				tok := a.Tokens()
				wantMark := color.RGBA{R: tok.Selection.Mark.R, G: tok.Selection.Mark.G, B: tok.Selection.Mark.B, A: 255}
				wantSel := color.RGBA{R: tok.Selection.Surface.R, G: tok.Selection.Surface.G, B: tok.Selection.Surface.B, A: 255}
				leaf := &filetree.FileNode{ID: "leaf", Name: "leaf.go", Path: "/leaf.go"}
				root := leaf
				for i := range depth {
					name := fmt.Sprintf("dir-%d", i)
					root = &filetree.FileNode{ID: name, Name: name, Path: "/" + name,
						Directory: true, Loaded: true, Expanded: true, Children: []*filetree.FileNode{root}}
				}
				st := filetree.State{Nodes: []*filetree.FileNode{root}, Selected: leaf.ID}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
						filetree.FileTree(&st, filetree.Options{HideHeader: true, Height: 470,
							Density: filetree.FileTreeDensityComfortable})
					})
				}, testkit.WithSize(width, 520), testkit.WithMode(themeui.AppearanceBlack))
				h.SetDirection(direction)
				h.Frame()
				row, ok := h.AccessByRole(ui.RoleTreeItem, leaf.Name)
				if !ok || !row.Selected || row.Level != depth+1 {
					t.Fatalf("could not read the selected depth-%d tree row: %+v", depth, row)
				}
				r := row.Bounds
				left, right := int(r.X), int(r.X+r.W)-1
				top, bottom := int(r.Y), int(r.Y+r.H)-1
				middleX, middleY := (left+right)/2, (top+bottom)/2
				img := h.Image()
				// Unfocused OLED selected row keeps leading vertical bar on reading-start edge and no outer box.
				var markVisible bool
				if direction == ui.RightToLeft {
					for dx := 1; dx <= 5; dx++ {
						if img.RGBAAt(right-dx, middleY) == wantMark {
							markVisible = true
							break
						}
					}
				} else {
					for dx := 1; dx <= 5; dx++ {
						if img.RGBAAt(left+dx, middleY) == wantMark {
							markVisible = true
							break
						}
					}
				}
				if !markVisible {
					t.Errorf("native row %v missing leading Selection.Mark bar for direction=%d", r, direction)
				}
				if got := img.RGBAAt(middleX, top); got != wantSel {
					t.Errorf("top edge of unfocused native row %v = %v, want %v (no outer selection box)", r, got, wantSel)
				}
				if got := img.RGBAAt(middleX, bottom); got != wantSel {
					t.Errorf("bottom edge of unfocused native row %v = %v, want %v (no outer selection box)", r, got, wantSel)
				}
			})
		}
	}
}
