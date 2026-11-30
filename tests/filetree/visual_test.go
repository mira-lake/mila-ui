package filetree_test

import (
	"bytes"
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFileTreeLoadingHonorsSystemReducedMotion(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduced=%t", reduced), func(t *testing.T) {
			s := filetree.State{Nodes: []*filetree.FileNode{
				{ID: "folder", Name: "Folder", Path: "/folder", Directory: true, Loading: true},
			}}
			tt := ui.NewTesterWith(func(c *ui.Context) {
				filetree.FileTree(c, &s, filetree.Options{HideHeader: true, Height: 120})
			}, 240, 140, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
			tt.SetLocale("en")
			if r, ok := tt.Find("Loading"); !ok || r.W != 12 || r.H != 12 {
				t.Fatalf("missing labeled 12-DIP loading indicator: %+v", r)
			}
			first := bytes.Clone(tt.Image().Pix)
			tt.Advance(250 * time.Millisecond)
			if moved := !bytes.Equal(first, tt.Image().Pix); moved == reduced {
				t.Fatalf("loading indicator animated=%t", moved)
			}
		})
	}
}

func TestFileTreeToolbarAndDecorationAlignment(t *testing.T) {
	for _, width := range []int{280, 390, 620} {
		for _, density := range []filetree.FileTreeDensity{filetree.FileTreeDensityCompact, filetree.FileTreeDensityComfortable} {
			t.Run(fmt.Sprintf("%d/%d", width, density), func(t *testing.T) {
				s := filetree.State{Nodes: []*filetree.FileNode{
					{ID: "modified", Name: "modified.go", Path: "/modified.go", Status: "M", StatusLabel: "changed", StatusTone: filetree.FileTreeStatusWarning},
					{ID: "added", Name: "added.go", Path: "/added.go", Status: "A", StatusLabel: "added", StatusTone: filetree.FileTreeStatusSuccess},
					{ID: "problem", Name: "problem.go", Path: "/problem.go", Status: "!", StatusLabel: "problem", StatusTone: filetree.FileTreeStatusDanger},
					{ID: "readonly", Name: "readonly.go", Path: "/readonly.go", ReadOnly: true},
					{ID: "link", Name: "link", Path: "/link", LinkTarget: "/target"},
					{ID: "unsaved", Name: "unsaved.go", Path: "/unsaved.go", Modified: true},
					{ID: "directory", Name: "directory", Path: "/directory", Directory: true, Loaded: true, ContainsChanges: true},
				}}
				tt := ui.NewTester(func(c *ui.Context) {
					filetree.FileTree(c, &s, filetree.Options{Label: "A long project name", Height: 400, Density: density, Action: func(filetree.FileTreeActionRequest) {}, Refresh: func(filetree.FileRef) {}})
				}, width, 440)
				find := func(label string) ui.Rect {
					t.Helper()
					r, ok := tt.Find(label)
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
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			theme := themeui.Theme(dark)
			tok := themeui.TokensFor(theme)
			wantInk := tok.TintColor(tok.Status.Warning.Mark, theme.TextMuted, themeui.Tint{}, themeui.DefaultTagTintAmount)
			s := filetree.State{Nodes: []*filetree.FileNode{{ID: "js", Name: "sample.js", Path: "/sample.js"}}}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme)
				filetree.FileTree(c, &s, filetree.Options{})
			}, 320, 380)
			glyph, ok := tt.Find("JS")
			if !ok {
				t.Fatal("missing type letters")
			}
			name, _ := tt.Find("sample.js")
			minY, maxY := 10000, -1
			for y := int(math.Floor(float64(glyph.Y))); y < int(math.Ceil(float64(glyph.Y+glyph.H))); y++ {
				for x := int(glyph.X); x < int(glyph.X+glyph.W); x++ {
					p := tt.Image().RGBAAt(x, y)
					distance := math.Abs(float64(p.R)-float64(wantInk.R)) + math.Abs(float64(p.G)-float64(wantInk.G)) + math.Abs(float64(p.B)-float64(wantInk.B))
					if distance < 80 {
						minY, maxY = min(minY, y), max(maxY, y)
					}
				}
			}
			fileTreeVisualSample(t, tt, "type-letters-"+fmt.Sprint(dark))
			if maxY < minY || math.Abs(float64(minY+maxY+1)/2-float64(name.Y+name.H/2)) > 1.5 {
				t.Fatalf("type letter ink sits off the row center: ink=%d..%d, filename=%v", minY, maxY, name)
			}
		})
	}
}

func TestFileTreeIconTintAndIgnoredMonochrome(t *testing.T) {
	for _, mode := range []themeui.AppearanceMode{themeui.AppearanceLight, themeui.AppearanceDark, themeui.AppearanceBlack} {
		app := themeui.NewAppearance(themeui.AppearanceOptions{Mode: mode})
		renderTree := func(o filetree.Options, ignored bool) []byte {
			s := filetree.State{Nodes: []*filetree.FileNode{
				{ID: "dir", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: true, Ignored: ignored, Children: []*filetree.FileNode{
					{ID: "go", Name: "main.go", Path: "/src/main.go", Ignored: ignored},
				}},
			}}
			o.HideHeader = true
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				filetree.FileTree(c, &s, o)
			}, 300, 120)
			return bytes.Clone(tt.Image().Pix)
		}

		mono := renderTree(filetree.Options{IconTint: themeui.TintPercent(0)}, false)
		def := renderTree(filetree.Options{}, false)
		vivid := renderTree(filetree.Options{IconTint: themeui.TintPercent(100)}, false)
		overrideMono := renderTree(filetree.Options{IconTint: themeui.TintPercent(100), MonochromeIcons: true}, false)
		if bytes.Equal(mono, def) || bytes.Equal(def, vivid) || bytes.Equal(mono, vivid) {
			t.Errorf("%s: FileTree 0%%/40%%/100%% IconTint should be visually distinct", mode)
		}
		if !bytes.Equal(overrideMono, mono) {
			t.Errorf("%s: MonochromeIcons must override explicit IconTint to 0%%", mode)
		}

		ignoredMono := renderTree(filetree.Options{IconTint: themeui.TintPercent(0)}, true)
		ignoredVivid := renderTree(filetree.Options{IconTint: themeui.TintPercent(100)}, true)
		if !bytes.Equal(ignoredMono, ignoredVivid) {
			t.Errorf("%s: ignored nodes must stay 0%% monochrome regardless of IconTint", mode)
		}
	}
}

func TestFileTreeVisualStates(t *testing.T) {
	for _, width := range []int{320, 620} {
		for _, dark := range []bool{false, true} {
			for _, state := range []string{"selected", "inactive", "menu", "search", "rename", "loading", "comfortable"} {
				t.Run(fmt.Sprintf("%s/%d/%t", state, width, dark), func(t *testing.T) {
					s := outlineTestTree()
					o := filetree.Options{Label: "A project with a long name", Height: 400, Multiple: true, Action: func(filetree.FileTreeActionRequest) {}, Refresh: func(filetree.FileRef) {}}
					s.Nodes[0].Children[0].Modified = true
					s.Nodes[0].Children[0].Status, s.Nodes[0].Children[0].StatusLabel = "M", "changed"
					s.Nodes[0].Children[0].StatusTone = filetree.FileTreeStatusWarning
					if state == "search" {
						s.Query, o.Search = "one", true
						s.Nodes[0].Children[0].Name = "one-很长的文件名称-with-details.tsx"
					}
					if state == "comfortable" {
						o.Density, o.MonochromeIcons, o.HideGuides = filetree.FileTreeDensityComfortable, true, true
					}
					if state == "loading" {
						s.Nodes = []*filetree.FileNode{
							{ID: "unread", Name: "unread", Path: "/unread", Directory: true},
							{ID: "loading", Name: "loading", Path: "/loading", Directory: true, Loading: true},
							{ID: "partial", Name: "partial", Path: "/partial", Directory: true, Loaded: true, Partial: true},
							{ID: "failed", Name: "failed", Path: "/failed", Directory: true, Error: "读取失败，请重试。"},
						}
						o.Read = func(filetree.FileTreeRead) {}
					}
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(themeui.Theme(dark))
						filetree.FileTree(c, &s, o)
					}, width, 440)
					switch state {
					case "selected", "inactive", "menu", "rename":
						if err := tt.Click("one.go"); err != nil {
							t.Fatal(err)
						}
						if state == "selected" || state == "inactive" {
							tt.Key(ui.Shift, ui.KeyDown)
						}
						if state == "inactive" {
							tt.SetWindowActive(false)
						}
						if state == "menu" {
							tt.Click("文件操作")
							copy, ok := tt.Find("复制路径")
							if !ok || copy.X < 0 || copy.X+copy.W > float32(width) {
								t.Fatal("toolbar popup exceeds the narrow window")
							}
						}
						if state == "rename" {
							tt.Key(0, ui.KeyF2)
							tt.Type("draft")
						}
					}
					if state == "loading" {
						more, _ := tt.Find("文件操作")
						for _, label := range []string{"读取中", "重试"} {
							r, ok := tt.Find(label)
							if !ok || math.Abs(float64(r.X+r.W/2-more.X-more.W/2)) > .5 {
								t.Fatalf("%s differs from the trailing centerline: %v vs %v", label, r, more)
							}
						}
					}
					fileTreeVisualSample(t, tt, fmt.Sprintf("%s-%d-dark-%t", state, width, dark))
				})
			}
		}
	}
}

// Optional native samples let a review inspect actual ink as well as boxes.
func fileTreeVisualSample(t *testing.T, tt *ui.Tester, name string) {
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
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestFileTreeInactiveOLEDSelectionHasBlackFaceAndVisibleEdge(t *testing.T) {
	for _, highContrast := range []bool{false, true} {
		t.Run(fmt.Sprintf("highContrast=%t", highContrast), func(t *testing.T) {
			appearance := themeui.NewAppearance(themeui.AppearanceOptions{Mode: themeui.AppearanceBlack, HighContrast: highContrast})
			tok := themeui.TokensForAppearance(appearance)
			s := outlineTestTree()
			host := ui.RGB(56, 52, 48)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(appearance.Theme)
				ui.Column(c).Fill().Background(host).Padding(12).Children(func() {
					filetree.FileTree(c, &s, filetree.Options{HideHeader: true, Multiple: true})
				})
			}, 400, 260)
			if err := tt.Click("one.go"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Shift, ui.KeyDown)
			tt.Move(1, 1)
			tt.SetWindowActive(false)
			img := tt.Image()
			wantSel := color.RGBA{R: tok.Selection.Surface.R, G: tok.Selection.Surface.G, B: tok.Selection.Surface.B, A: 255}
			for _, label := range []string{"one.go", "two.go"} {
				row, ok := tt.AccessByRole(ui.RoleTreeItem, label)
				if !ok || !row.Selected {
					t.Fatalf("missing selected row %q: %+v", label, row)
				}
				r := row.Bounds
				x, y := int(r.X+r.W-24), int(r.Y)
				if got := img.RGBAAt(x, y+int(r.H/2)); got != wantSel {
					t.Errorf("%s OLED face = %v, want %v", label, got, wantSel)
				}
				// The accessory body may be inset inside the native tree row.
				var borderVisible bool
				for offset := range 4 {
					got, want := img.RGBAAt(x, y+offset), tok.Selection.Border
					borderVisible = borderVisible || got.R == want.R && got.G == want.G && got.B == want.B
				}
				if !borderVisible {
					t.Errorf("%s has no semantic selection edge near the top of %v", label, r)
				}
			}
		})
	}
}

func TestFileTreeDeepSelectionOutlineFollowsNativeRow(t *testing.T) {
	const depth = 12
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, width := range []int{156, 360} {
			t.Run(fmt.Sprintf("direction=%d/width=%d", direction, width), func(t *testing.T) {
				a := themeui.NewAppearance(themeui.AppearanceOptions{Mode: themeui.AppearanceBlack})
				edge := themeui.TokensForAppearance(a).Selection.Border
				want := color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: edge.A}
				leaf := &filetree.FileNode{ID: "leaf", Name: "leaf.go", Path: "/leaf.go"}
				root := leaf
				for i := range depth {
					name := fmt.Sprintf("dir-%d", i)
					root = &filetree.FileNode{ID: name, Name: name, Path: "/" + name,
						Directory: true, Loaded: true, Expanded: true, Children: []*filetree.FileNode{root}}
				}
				s := filetree.State{Nodes: []*filetree.FileNode{root}, Selected: leaf.ID}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(a.Theme)
					ui.Column(c).Fill().Padding(16).Children(func() {
						filetree.FileTree(c, &s, filetree.Options{HideHeader: true, Height: 470,
							Density: filetree.FileTreeDensityComfortable})
					})
				}, width, 520)
				tt.SetDirection(direction)
				row, ok := tt.AccessByRole(ui.RoleTreeItem, leaf.Name)
				if !ok || !row.Selected || row.Level != depth+1 {
					t.Fatalf("could not read the selected depth-%d tree row: %+v", depth, row)
				}
				r := row.Bounds
				left, right := int(r.X), int(r.X+r.W)-1
				top, bottom := int(r.Y), int(r.Y+r.H)-1
				middleX, middleY := (left+right)/2, (top+bottom)/2
				img := tt.Image()
				for _, sample := range []struct {
					side string
					x, y int
				}{
					{"left", left, middleY}, {"right", right, middleY},
					{"top", middleX, top}, {"bottom", middleX, bottom},
				} {
					if got := img.RGBAAt(sample.x, sample.y); got != want {
						t.Errorf("%s edge of native row %v = %v, want %v", sample.side, r, got, want)
					}
				}
			})
		}
	}
}
