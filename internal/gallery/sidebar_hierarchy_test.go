package gallery

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBrowserUsesFamilyModuleAndFormWithModulePageAndIndependentDisclosure(t *testing.T) {
	for _, width := range []int{1440, 390} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Button-01")
			tt := newGalleryTester(t, s.View, float32(width), 844)
			if width < 900 {
				mustClick(t, tt, "组件目录")
			}
			for _, name := range []string{navigationText("zh-Hans", "操作与导航"), navigationText("zh-Hans", "按钮"), sidebarName("zh-Hans", catalogEntry("Button-02"))} {
				if _, ok := tt.AccessByRole(ui.RoleTreeItem, name); !ok {
					t.Fatalf("missing navigation level %q", name)
				}
			}
			before := s.BrowserLocation()
			modRow, ok := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", "按钮"))
			if !ok {
				t.Fatal("missing button module row")
			}
			// Clicking the trailing chevron folds and unfolds in place without navigating.
			tt.ClickAt(ui.Point{X: modRow.Bounds.X + modRow.Bounds.W - 16, Y: modRow.Bounds.Y + modRow.Bounds.H/2})
			if s.BrowserLocation() != before || *s.browserModuleOpen("操作与导航", "按钮") {
				t.Fatalf("module chevron navigated or failed to fold: loc=%s open=%v", s.BrowserLocation(), *s.browserModuleOpen("操作与导航", "按钮"))
			}
			tt.ClickAt(ui.Point{X: modRow.Bounds.X + modRow.Bounds.W - 16, Y: modRow.Bounds.Y + modRow.Bounds.H/2})
			if s.BrowserLocation() != before || !*s.browserModuleOpen("操作与导航", "按钮") {
				t.Fatal("module chevron failed to unfold")
			}

			// Clicking the Level-2 module row itself opens the all-variants module page.
			mustClick(t, tt, navigationText("zh-Hans", "按钮"))
			if s.Mode != "module" || s.BrowserLocation() != "#components/module/button" || s.Browser.NavigationOpen {
				t.Fatalf("clicking module row did not open Level-2 module page: mode=%q loc=%q drawer=%v", s.Mode, s.BrowserLocation(), s.Browser.NavigationOpen)
			}
			if !tt.HasText("Button-01") {
				t.Fatal("module did not mount its first button variant")
			}
			entry, _ := LookupCatalogCode("Button-09")
			s.activeContentsState().jump(entry.Code)
			tt.Frame()
			if !tt.HasText(entry.Code) {
				t.Fatal("module contents could not reveal a later button variant")
			}

			if width < 900 {
				mustClick(t, tt, "组件目录")
			}
			mustClick(t, tt, sidebarName("zh-Hans", catalogEntry("Button-02")))
			if s.Code != "Button-02" || s.Mode != "" || s.Browser.NavigationOpen {
				t.Fatal("leaf did not navigate to its own form")
			}
			if width < 900 {
				mustClick(t, tt, "组件目录")
			}
			*s.browserModuleOpen("操作与导航", "按钮") = false
			s.Query = "图文按钮"
			s.routeChanged()
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleTreeItem, sidebarName("zh-Hans", catalogEntry("Button-02"))); !ok || *s.browserModuleOpen("操作与导航", "按钮") {
				t.Fatal("search hid a match or overwrote saved disclosure")
			}
			s.Query = ""
			s.browserNavigate("Button-01", "~")
			tt.Frame()
			if !*s.browserModuleOpen("操作与导航", "按钮") {
				t.Fatal("route change did not reveal selected module")
			}
		})
	}
}
