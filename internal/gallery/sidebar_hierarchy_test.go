package gallery

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBrowserUsesFamilyModuleAndFormWithoutNavigatingOnDisclosure(t *testing.T) {
	for _, width := range []int{1440, 390} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/button")
			tt := ui.NewTester(s.View, width, 844)
			if width < 900 {
				mustClick(t, tt, "组件目录")
			}
			for _, name := range []string{navigationText("zh-Hans", "基础控件"), navigationText("zh-Hans", "按钮"), sidebarName("zh-Hans", catalogEntry(87))} {
				if _, ok := tt.AccessByRole(ui.RoleTreeItem, name); !ok {
					t.Fatalf("missing navigation level %q", name)
				}
			}
			before := s.BrowserLocation()
			mustClick(t, tt, navigationText("zh-Hans", "按钮"))
			if s.BrowserLocation() != before || *s.browserModuleOpen("基础控件", "按钮") {
				t.Fatal("module disclosure navigated")
			}
			mustClick(t, tt, navigationText("zh-Hans", "按钮"))
			mustClick(t, tt, sidebarName("zh-Hans", catalogEntry(87)))
			if s.Page != 87 || s.Browser.NavigationOpen {
				t.Fatal("leaf did not navigate to its own form")
			}
			if width < 900 {
				mustClick(t, tt, "组件目录")
			}
			*s.browserModuleOpen("基础控件", "按钮") = false
			s.Query = "图文按钮"
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleTreeItem, sidebarName("zh-Hans", catalogEntry(87))); !ok || *s.browserModuleOpen("基础控件", "按钮") {
				t.Fatal("search hid a match or overwrote saved disclosure")
			}
			s.Query = ""
			s.browserNavigate(86, "~")
			tt.Frame()
			if !*s.browserModuleOpen("基础控件", "按钮") {
				t.Fatal("route change did not reveal selected module")
			}
		})
	}
}
