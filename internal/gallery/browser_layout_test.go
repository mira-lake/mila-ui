package gallery

import (
	"fmt"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBrowserNavigationDrawerRetainsOriginalDraft(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.Page = 2
	tt := ui.NewTester(s.View, 390, 844)
	mustClick(t, tt, "示例名称")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("布局切换后保留的稿")
	mustClick(t, tt, "组件目录")
	if !s.Browser.NavigationOpen {
		t.Fatal("navigation did not open")
	}
	mustClick(t, tt, "按钮与动作组")
	if s.Browser.NavigationOpen || s.Page != 1 || s.Mode != "" {
		t.Fatal("navigation did not select and dismiss")
	}
	mustClick(t, tt, "主要动作")
	s.BrowserBack()
	tt.Frame()
	if s.Page != 2 || s.Fields.Name != "布局切换后保留的稿" {
		t.Fatal("back lost original example draft")
	}
	mustClick(t, tt, "组件目录")
	tt.Key(0, ui.KeyEscape)
	if s.Browser.NavigationOpen || !tt.Focused("组件目录") {
		t.Fatal("navigation dismissal did not restore focus")
	}
	for _, width := range []int{768, 1180, 1280, 1440, 390} {
		tt.SetSize(width, 844)
		tt.Frame()
	}
	if s.Fields.Name != "布局切换后保留的稿" || s.Page != 2 || s.Count != 1 {
		t.Fatal("layout changes lost original example state")
	}
}

func TestBrowserEmptyHistoryReturnsToInitialExample(t *testing.T) {
	s := New()
	defer s.Close()
	s.RestoreBrowserLocation("")
	if s.Mode != "" || s.Page != 1 {
		t.Fatal("empty URL did not restore the initial example")
	}
	s.RestoreBrowserLocation("#components")
	if s.Mode != "catalog" {
		t.Fatal("explicit overview deep link changed")
	}
}

func TestBrowserLayoutEvidence(t *testing.T) {
	if os.Getenv("MILA_EVIDENCE") == "" {
		t.Skip("explicit visual capture only")
	}
	for _, dark := range []bool{false, true} {
		for _, width := range []int{1440, 1180, 768, 390} {
			s := New()
			s.ComponentsOnly, s.Dark, s.Page = true, dark, 1
			height := 900
			if width == 390 {
				height = 844
			}
			tt := ui.NewTester(s.View, width, height)
			name := fmt.Sprintf("layout-dark%v-%d", dark, width)
			shot(t, tt, name+"-top")
			tt.Scroll(float32(width)/2, float32(height)-80, 0, 420)
			tt.Frame()
			shot(t, tt, name+"-middle")
			tt.Scroll(float32(width)/2, float32(height)-80, 0, 10000)
			tt.Frame()
			shot(t, tt, name+"-end")
			s.Close()
		}
	}
}
