package filetree_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filetreecore"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestFileTreeToolbarAndDecorationAlignment(t *testing.T) {
	for _, width := range []int{280, 390, 620} {
		for _, density := range []filetreecore.FileTreeDensity{filetreecore.FileTreeDensityCompact, filetreecore.FileTreeDensityComfortable} {
			t.Run(fmt.Sprintf("%d/%d", width, density), func(t *testing.T) {
				s := filetreecore.FileTreeState{Nodes: []*filetreecore.FileNode{
					{ID: "modified", Name: "modified.go", Path: "/modified.go", Status: "M", StatusLabel: "changed", StatusTone: filetreecore.FileTreeStatusWarning},
					{ID: "added", Name: "added.go", Path: "/added.go", Status: "A", StatusLabel: "added", StatusTone: filetreecore.FileTreeStatusSuccess},
					{ID: "problem", Name: "problem.go", Path: "/problem.go", Status: "!", StatusLabel: "problem", StatusTone: filetreecore.FileTreeStatusDanger},
					{ID: "readonly", Name: "readonly.go", Path: "/readonly.go", ReadOnly: true},
					{ID: "link", Name: "link", Path: "/link", LinkTarget: "/target"},
					{ID: "unsaved", Name: "unsaved.go", Path: "/unsaved.go", Modified: true},
					{ID: "directory", Name: "directory", Path: "/directory", Directory: true, Loaded: true, ContainsChanges: true},
				}}
				tt := ui.NewTester(func(c *ui.Context) {
					filetreecore.FileTree(c, &s, filetreecore.FileTreeOptions{Label: "A long project name", Height: 400, Density: density, Action: func(filetreecore.FileTreeActionRequest) {}, Refresh: func(filetreecore.FileRef) {}})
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
			s := filetreecore.FileTreeState{Nodes: []*filetreecore.FileNode{{ID: "js", Name: "sample.js", Path: "/sample.js"}}}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme)
				filetreecore.FileTree(c, &s, filetreecore.FileTreeOptions{})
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
					distance := math.Abs(float64(p.R)-float64(theme.Warning.R)) + math.Abs(float64(p.G)-float64(theme.Warning.G)) + math.Abs(float64(p.B)-float64(theme.Warning.B))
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

func TestFileTreeVisualStates(t *testing.T) {
	for _, width := range []int{320, 620} {
		for _, dark := range []bool{false, true} {
			for _, state := range []string{"selected", "inactive", "menu", "search", "rename", "loading", "comfortable"} {
				t.Run(fmt.Sprintf("%s/%d/%t", state, width, dark), func(t *testing.T) {
					s := outlineTestTree()
					o := filetreecore.FileTreeOptions{Label: "A project with a long name", Height: 400, Multiple: true, Action: func(filetreecore.FileTreeActionRequest) {}, Refresh: func(filetreecore.FileRef) {}}
					s.Nodes[0].Children[0].Modified = true
					s.Nodes[0].Children[0].Status, s.Nodes[0].Children[0].StatusLabel = "M", "changed"
					s.Nodes[0].Children[0].StatusTone = filetreecore.FileTreeStatusWarning
					if state == "search" {
						s.Query, o.Search = "one", true
						s.Nodes[0].Children[0].Name = "one-很长的文件名称-with-details.tsx"
					}
					if state == "comfortable" {
						o.Density, o.MonochromeIcons, o.HideGuides = filetreecore.FileTreeDensityComfortable, true, true
					}
					if state == "loading" {
						s.Nodes = []*filetreecore.FileNode{
							{ID: "unread", Name: "unread", Path: "/unread", Directory: true},
							{ID: "loading", Name: "loading", Path: "/loading", Directory: true, Loading: true},
							{ID: "partial", Name: "partial", Path: "/partial", Directory: true, Loaded: true, Partial: true},
							{ID: "failed", Name: "failed", Path: "/failed", Directory: true, Error: "读取失败，请重试。"},
						}
						o.Read = func(filetreecore.FileTreeRead) {}
					}
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(themeui.Theme(dark))
						filetreecore.FileTree(c, &s, o)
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
