package gallery

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCatalogModuleDisclosureStartsClosedAndRespondsToRowActivation(t *testing.T) {
	for _, width := range []int{390, 1440} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components")
			tt := ui.NewTesterWith(s.View, width, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			if width < 900 {
				mustClick(t, tt, "组件目录")
			}
			clickTree := func(label string) {
				t.Helper()
				row, ok := tt.AccessByRole(ui.RoleTreeItem, label)
				if !ok {
					t.Fatalf("missing navigation row %s", label)
				}
				tt.ClickAt(row.Bounds.X+60, row.Bounds.Y+row.Bounds.H/2)
			}
			if _, ok := tt.AccessByRole(ui.RoleTreeItem, sidebarName("zh-Hans", catalogEntry(0))); ok {
				t.Fatal("overview pre-expanded a third-level form")
			}
			clickTree(navigationText("zh-Hans", "基础控件"))
			if _, ok := tt.AccessByRole(ui.RoleTreeItem, sidebarName("zh-Hans", catalogEntry(86))); ok {
				t.Fatal("opening a group pre-expanded its first module")
			}
			clickTree(navigationText("zh-Hans", "按钮"))
			if s.Mode != "module" || !*s.browserModuleOpen("基础控件", "按钮") {
				t.Fatal("module title did not navigate and expand forms")
			}
			if width < 900 {
				mustClick(t, tt, "组件目录")
			}
			row, ok := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", "按钮"))
			if !ok {
				t.Fatal("module row missing")
			}
			location := s.BrowserLocation()
			clickTree(navigationText("zh-Hans", "按钮"))
			if *s.browserModuleOpen("基础控件", "按钮") || s.BrowserLocation() != location {
				t.Fatal("selected module row did not fold independently of navigation")
			}
			tt.ClickAt(row.Bounds.X+row.Bounds.W-16, row.Bounds.Y+row.Bounds.H/2)
			if !*s.browserModuleOpen("基础控件", "按钮") || s.BrowserLocation() != location {
				t.Fatal("disclosure changed navigation or did not expand")
			}
			tt.ClickAt(row.Bounds.X+row.Bounds.W-16, row.Bounds.Y+row.Bounds.H/2)
			if *s.browserModuleOpen("基础控件", "按钮") {
				t.Fatal("module did not collapse")
			}
			s.RestoreBrowserLocation("#components/module/button")
			tt.Frame()
			if !*s.browserModuleOpen("基础控件", "按钮") {
				t.Fatal("explicit module URL did not reveal its forms")
			}
		})
	}
}

func TestCatalogSearchAndDetailRevealDoNotSetModuleDefaults(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	tt := ui.NewTester(s.View, 1440, 900)
	s.Query = "Button-01"
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, sidebarName("zh-Hans", catalogEntry(86))); !ok {
		t.Fatal("search hid matching form")
	}
	if *s.browserModuleOpen("基础控件", "按钮") {
		t.Fatal("search changed normal disclosure")
	}
	s.Query = ""
	tt.Frame()
	if *s.browserModuleOpen("基础控件", "按钮") {
		t.Fatal("clearing search opened normal module")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	if !*s.browserModuleOpen("基础控件", "按钮") || !*s.browserGroupOpen("基础控件") {
		t.Fatal("explicit detail link did not reveal its parent path")
	}
	for _, module := range catalogModules {
		if module.group == "基础控件" && module.name == "按钮" {
			continue
		}
		if *s.browserModuleOpen(module.group, module.name) {
			t.Fatalf("unrelated module opened: %s", module.name)
		}
	}
}
