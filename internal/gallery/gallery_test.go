package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func shot(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("MILA_EVIDENCE")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, tt.Image()); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
func TestGallerySizesAndThemes(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, width := range []float32{1280, 390} {
			t.Run(fmt.Sprintf("dark%v-width%.0f", dark, width), func(t *testing.T) {
				s := New()
				s.Dark = dark
				s.Page = 1
				height := float32(900)
				if width == 390 {
					height = 844
				}
				tt := ui.NewTester(s.View, int(width), int(height))
				heading, found := tt.Find("按钮与动作组")
				if !found || heading.Y < 0 {
					t.Fatalf("heading outside viewport: %+v", heading)
				}
				name := fmt.Sprintf("buttons-dark%v-%.0f", dark, width)
				shot(t, tt, name)
				if err := tt.Click("主要动作"); err != nil {
					t.Fatal(err)
				}
				if s.Count != 1 {
					t.Fatalf("click count=%d", s.Count)
				}
				r, ok := tt.Find("添加一项中文示例")
				if !ok || r.X < 0 || r.X+r.W > width {
					t.Fatalf("long CJK clipped: %+v", r)
				}
				// Scroll until the controls and usage below the preview are reachable.
				tt.Scroll(width-20, height-80, 0, 440)
				tt.Frame()
				shot(t, tt, name+"-controls")
				if err := tt.Click("处理中（手动切换）"); err != nil {
					t.Fatal(err)
				}
				if !s.Busy {
					t.Fatal("busy checkbox not bound")
				}
				tt.Scroll(width-20, 300, 0, -1000)
				tt.Frame()
				shot(t, tt, name+"-busy")
				_ = tt.Click("主要动作")
				if s.Count != 1 {
					t.Fatal("busy demo activated")
				}
				if width == 390 {
					if err := tt.Click("组件目录"); err != nil {
						t.Fatal(err)
					}
					if err := tt.Click(catalogLabel(catalogEntry(0), catalogEntry(0).Name)); err != nil {
						t.Fatal(err)
					}
				} else if err := tt.Click(catalogLabel(catalogEntry(0), catalogEntry(0).Name)); err != nil {
					t.Fatal(err)
				}
				if s.Page != 0 {
					t.Fatal("navigation failed")
				}
				shot(t, tt, fmt.Sprintf("foundation-dark%v-%.0f", dark, width))
				if width == 390 {
					if err := tt.Click("组件目录"); err != nil {
						t.Fatal(err)
					}
					if err := tt.Click(catalogLabel(catalogEntry(1), catalogEntry(1).Name)); err != nil {
						t.Fatal(err)
					}
				} else if err := tt.Click(catalogLabel(catalogEntry(1), catalogEntry(1).Name)); err != nil {
					t.Fatal(err)
				}
				if !s.Busy {
					t.Fatal("navigation lost demo state")
				}
			})
		}
	}
}

func TestGalleryControls(t *testing.T) {
	s := New()
	s.Page = 1
	tt := ui.NewTester(s.View, 390, 844)
	for _, label := range []string{"紧凑 28", "触屏 44", "标准 36"} {
		tt.Scroll(375, 700, 0, 440)
		tt.Frame()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Scroll(375, 300, 0, -1000)
		tt.Frame()
		for _, action := range []string{"普通动作", "弱操作", "移除示例", "增加示例计数", "添加一项中文示例"} {
			before := s.Count
			if err := tt.Click(action); err != nil {
				t.Fatal(err)
			}
			if s.Count != before+1 {
				t.Fatalf("%s did not increment", action)
			}
		}
	}
	tt.Scroll(375, 700, 0, 440)
	tt.Frame()
	if err := tt.Click("禁用示例按钮"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("减少按压动效"); err != nil {
		t.Fatal(err)
	}
	tt.Scroll(375, 300, 0, -1000)
	tt.Frame()
	before := s.Count
	_ = tt.Click("普通动作")
	if s.Count != before {
		t.Fatal("disabled action fired")
	}
	if !s.Reduced {
		t.Fatal("reduce motion control not bound")
	}
	if err := tt.Click("浅色主题"); err != nil {
		t.Fatal(err)
	}
	if s.Dark {
		t.Fatal("theme switch failed")
	}
}
