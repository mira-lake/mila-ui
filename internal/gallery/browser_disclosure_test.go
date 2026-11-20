package gallery

import (
	"fmt"
	"net/url"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCatalogRowsKeepDisclosureIndependentOfNavigation(t *testing.T) {
	for _, width := range []int{390, 1440} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components")
			const group, module = "基础控件", "按钮"
			groupOpen, moduleOpen := s.browserGroupOpen(group), s.browserModuleOpen(group, module)
			tt := ui.NewTesterWith(s.View, width, 844, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			openDrawer := func() {
				if width < 900 && !s.Browser.NavigationOpen {
					mustClick(t, tt, "组件目录")
				}
			}
			row := func(name string) ui.AccessInfo {
				t.Helper()
				node, ok := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", name))
				if !ok {
					t.Fatalf("missing navigation row %q", name)
				}
				return node
			}
			click := func(name string, x func(ui.Rect) float32) {
				t.Helper()
				r := row(name).Bounds
				tt.ClickAt(x(r), r.Y+r.H/2)
			}
			title := func(r ui.Rect) float32 { return r.X + 72 }
			blank := func(r ui.Rect) float32 { return r.X + r.W*.7 }
			marker := func(r ui.Rect) float32 { return r.X + 12 }
			moduleIcon := func(r ui.Rect) float32 { return r.X + 42 }
			arrow := func(r ui.Rect) float32 { return r.X + r.W - 16 }

			openDrawer()
			if *groupOpen || *moduleOpen {
				t.Fatal("basic group or its module started open")
			}
			click(group, marker)
			if s.Mode != "catalog" || s.Category != group || *groupOpen {
				t.Fatal("closed group marker did not open the group directory with disclosure intact")
			}
			openDrawer()
			if current := row(group); !current.Selected || current.Expanded {
				t.Fatalf("closed and selected group states were conflated: %+v", current)
			}
			history := len(s.Browser.History)
			click(group, title)
			if s.Browser.NavigationOpen {
				t.Fatal("reactivating the current group left its directory behind the drawer")
			}
			if *groupOpen || len(s.Browser.History) != history {
				t.Fatal("second group activation toggled disclosure or duplicated history")
			}
			openDrawer()
			before := s.BrowserLocation()
			click(group, arrow)
			if !*groupOpen || *moduleOpen || s.BrowserLocation() != before || len(s.Browser.History) != history {
				t.Fatal("group chevron changed the route or a child branch")
			}
			click(module, moduleIcon)
			if s.BrowserLocation() != "#components/module/button?group="+url.QueryEscape(group) || *moduleOpen {
				t.Fatal("closed module icon did not open its variants page with disclosure intact")
			}
			openDrawer()
			if current := row(module); !current.Selected || current.Expanded {
				t.Fatalf("closed and selected module states were conflated: %+v", current)
			}
			history = len(s.Browser.History)
			click(module, blank)
			if s.Browser.NavigationOpen {
				t.Fatal("reactivating the current module left its variants behind the drawer")
			}
			if *moduleOpen || len(s.Browser.History) != history {
				t.Fatal("second module activation toggled disclosure or duplicated history")
			}
			openDrawer()
			before = s.BrowserLocation()
			click(module, arrow)
			if !*moduleOpen || !*groupOpen || s.BrowserLocation() != before || !row(module).Selected {
				t.Fatal("module chevron changed the route, selection or parent branch")
			}
			click(group, blank)
			if !*groupOpen || !*moduleOpen || s.Mode != "catalog" || s.Category != group {
				t.Fatal("open group row changed disclosure or failed to navigate")
			}
			openDrawer()
			click(module, title)
			if !*groupOpen || !*moduleOpen || s.Mode != "module" {
				t.Fatal("open module row changed disclosure or failed to navigate")
			}
			openDrawer()
			click(module, arrow)
			click(group, arrow)
			if *groupOpen || *moduleOpen || s.BrowserLocation() != before {
				t.Fatal("closing branches did not preserve the module page")
			}
			s.BrowserBack()
			tt.Frame()
			if s.Mode != "catalog" || s.Category != group || *groupOpen || *moduleOpen {
				t.Fatal("back did not restore the group route and retain disclosure")
			}
			s.BrowserForward()
			tt.Frame()
			if s.BrowserLocation() != before || *groupOpen || *moduleOpen {
				t.Fatal("forward did not restore the module route and retain disclosure")
			}
			s.RestoreBrowserLocation("#components/module/button")
			tt.Frame()
			if !*groupOpen || !*moduleOpen {
				t.Fatal("explicit module link did not reveal its path")
			}
		})
	}
}

func TestCatalogBranchKeyboardActivationAndDisclosure(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	*s.browserGroupOpen("视觉标准") = false
	tt := ui.NewTester(s.View, 1440, 900)
	mustClick(t, tt, "全部组件")
	tt.Key(0, ui.KeyDown) // Visual Standards
	tt.Key(0, ui.KeyDown) // Basic Controls
	tt.Key(0, ui.KeyEnter)
	group, _ := tt.AccessByRole(ui.RoleTreeItem, "基础控件")
	if !group.Selected || group.Expanded || s.Category != "基础控件" {
		t.Fatalf("Enter did not select the closed group: %+v", group)
	}
	tt.Key(0, ui.KeyRight)
	group, _ = tt.AccessByRole(ui.RoleTreeItem, "基础控件")
	if !group.Selected || !group.Expanded || s.Category != "基础控件" {
		t.Fatalf("Right did not reveal the group with selection intact: %+v", group)
	}
	tt.Key(0, ui.KeyRight) // Focus Buttons.
	tt.Key(0, ui.KeyEnter)
	module, _ := tt.AccessByRole(ui.RoleTreeItem, "按钮")
	if !module.Selected || module.Expanded || s.Mode != "module" {
		t.Fatalf("Enter did not select the closed module: %+v", module)
	}
	history := len(s.Browser.History)
	before := s.BrowserLocation()
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyRight)
	module, _ = tt.AccessByRole(ui.RoleTreeItem, "按钮")
	if !module.Selected || !module.Expanded || len(s.Browser.History) != history {
		t.Fatalf("Right did not expand the module with selection intact: %+v", module)
	}
	tt.Key(0, ui.KeyLeft)
	module, _ = tt.AccessByRole(ui.RoleTreeItem, "按钮")
	if !module.Selected || module.Expanded || s.BrowserLocation() != before {
		t.Fatalf("Left did not fold the module with selection intact: %+v", module)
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
	module, ok := tt.AccessByRole(ui.RoleTreeItem, "按钮")
	if !ok || !module.Expanded || *s.browserModuleOpen("基础控件", "按钮") {
		t.Fatal("search did not open the module independently of normal disclosure")
	}
	tt.ClickAt(module.Bounds.X+module.Bounds.W-16, module.Bounds.Y+module.Bounds.H/2)
	if module, _ = tt.AccessByRole(ui.RoleTreeItem, "按钮"); module.Expanded || s.Mode != "catalog" {
		t.Fatal("search chevron did not change only the filtered branch")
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
