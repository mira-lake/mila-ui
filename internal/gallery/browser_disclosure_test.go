package gallery

import (
	"fmt"
	"net/url"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCatalogGroupRowsToggleAndModuleRowsNavigate(t *testing.T) {
	for _, width := range []int{390, 1440} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components")
			const group, module = "操作与导航", "按钮"
			groupOpen, moduleOpen := s.browserGroupOpen(group), s.browserModuleOpen(group, module)
			tt := newGalleryTester(t, s.View, float32(width), 844, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			narrow := float32(width) < browserNarrowWidth
			openDrawer := func() {
				if narrow && !s.Browser.NavigationOpen {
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
				tt.ClickAt(ui.Point{X: x(r), Y: r.Y + r.H/2})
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
			if s.Mode != "catalog" || s.Category != group || !*groupOpen || *moduleOpen {
				t.Fatal("group marker did not open its directory and reveal just its modules")
			}
			if s.Browser.NavigationOpen != narrow {
				t.Fatal("group activation hid navigation before a module could be chosen")
			}
			openDrawer()
			if current := row(group); !current.Selected || !current.Expanded {
				t.Fatalf("activated group is not both selected and expanded: %+v", current)
			}
			history := len(s.Browser.History)
			click(group, title)
			if *groupOpen || len(s.Browser.History) != history || s.Browser.NavigationOpen != narrow {
				t.Fatal("repeating the group title did not fold it in place with the tree still visible")
			}
			openDrawer()
			before := s.BrowserLocation()
			click(group, arrow)
			if !*groupOpen || *moduleOpen || s.BrowserLocation() != before || len(s.Browser.History) != history {
				t.Fatal("group chevron changed the route or a child branch")
			}
			click(module, moduleIcon)
			if s.BrowserLocation() != "#components/module/button?group="+url.QueryEscape(group) || *moduleOpen || s.Browser.NavigationOpen {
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
			if *groupOpen || !*moduleOpen || s.Mode != "catalog" || s.Category != group {
				t.Fatal("group row space did not fold its branch and preserve its child's expansion")
			}
			openDrawer()
			click(group, arrow)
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
			if s.Mode != "catalog" || s.Category != group || !*groupOpen || *moduleOpen {
				t.Fatal("back did not restore the group route and reveal its group branch")
			}
			*groupOpen = false
			s.BrowserForward()
			tt.Frame()
			if s.BrowserLocation() != before || !*groupOpen || *moduleOpen {
				t.Fatal("forward did not restore the module route and reveal its parent group without unfolding child variants")
			}
			*groupOpen = false
			s.RestoreBrowserLocation("#components/module/button")
			tt.Frame()
			if !*groupOpen || *moduleOpen {
				t.Fatal("explicit module link did not reveal its parent group while keeping child variants folded")
			}
		})
	}
}

func TestCatalogBranchKeyboardActivationAndDisclosure(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	*s.browserGroupOpen("视觉与动效") = false
	tt := newGalleryTester(t, s.View, 1440, 900)
	mustClick(t, tt, "全部组件")
	tt.Key(0, ui.KeyDown) // Foundations & Motion (skips non-interactive partition heading)
	tt.Key(0, ui.KeyDown) // Actions & Navigation
	tt.Key(0, ui.KeyEnter)
	group, _ := tt.AccessByRole(ui.RoleTreeItem, "操作与导航")
	if !group.Selected || !group.Expanded || s.Category != "操作与导航" {
		t.Fatalf("Enter did not select and expand the group: %+v", group)
	}
	tt.Key(0, ui.KeySpace)
	group, _ = tt.AccessByRole(ui.RoleTreeItem, "操作与导航")
	if !group.Selected || group.Expanded {
		t.Fatalf("Space did not fold the selected group: %+v", group)
	}
	tt.Key(0, ui.KeyRight)
	group, _ = tt.AccessByRole(ui.RoleTreeItem, "操作与导航")
	if !group.Selected || !group.Expanded || s.Category != "操作与导航" {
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
	tt := newGalleryTester(t, s.View, 1440, 900)
	s.Query = "Button-01"
	s.routeChanged()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, sidebarName("zh-Hans", catalogEntry("Button-01"))); !ok {
		t.Fatal("search hid matching form")
	}
	group, ok := tt.AccessByRole(ui.RoleTreeItem, "操作与导航")
	if !ok || !group.Expanded {
		t.Fatal("missing expanded search group")
	}
	tt.ClickAt(ui.Point{X: group.Bounds.X + 72, Y: group.Bounds.Y + group.Bounds.H/2})
	group, _ = tt.AccessByRole(ui.RoleTreeItem, "操作与导航")
	if group.Expanded || !group.Selected || *s.browserGroupOpen("操作与导航") {
		t.Fatal("toggling the search group did not fold just the filtered branch")
	}
	tt.ClickAt(ui.Point{X: group.Bounds.X + 72, Y: group.Bounds.Y + group.Bounds.H/2})
	module, ok := tt.AccessByRole(ui.RoleTreeItem, "按钮")
	if !ok || !module.Expanded || *s.browserModuleOpen("操作与导航", "按钮") {
		t.Fatal("search did not open the module independently of normal disclosure")
	}
	tt.ClickAt(ui.Point{X: module.Bounds.X + module.Bounds.W - 16, Y: module.Bounds.Y + module.Bounds.H/2})
	if module, _ = tt.AccessByRole(ui.RoleTreeItem, "按钮"); module.Expanded || s.Mode != "catalog" {
		t.Fatal("search chevron did not change only the filtered branch")
	}
	s.Query = ""
	s.routeChanged()
	tt.Frame()
	if *s.browserGroupOpen("操作与导航") || *s.browserModuleOpen("操作与导航", "按钮") {
		t.Fatal("clearing the search opened a saved branch")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	if !*s.browserModuleOpen("操作与导航", "按钮") || !*s.browserGroupOpen("操作与导航") {
		t.Fatal("explicit detail link did not reveal its parent path")
	}
	for _, module := range catalogModules {
		if module.group == "操作与导航" && module.name == "按钮" {
			continue
		}
		if *s.browserModuleOpen(module.group, module.name) {
			t.Fatalf("unrelated module opened: %s", module.name)
		}
	}
}
