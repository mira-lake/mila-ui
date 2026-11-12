package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFilteredSidebarKeepsInteractiveDisclosureAndRestoresPriorState(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/button")
	*s.browserGroupOpen("基础控件") = false
	*s.browserModuleOpen("基础控件", "按钮") = false
	s.Query = "图文按钮"
	tt := ui.NewTester(s.View, 1440, 900)
	before := s.BrowserLocation()
	for _, identity := range []string{"按钮", "基础控件"} {
		name := navigationText("zh-Hans", identity)
		a, ok := tt.AccessByRole(ui.RoleTreeItem, name)
		if !ok || !a.Expanded {
			t.Fatalf("filtered heading %q is not expanded", name)
		}
		tt.Move(1400, 850)
		x, y := int(a.Bounds.X+4), int(a.Bounds.Y+a.Bounds.H/2)
		beforeHover := tt.Image().RGBAAt(x, y)
		tt.Move(a.Bounds.X+20, a.Bounds.Y+a.Bounds.H/2)
		if tt.Image().RGBAAt(x, y) == beforeHover {
			t.Fatalf("filtered heading %q has no hover background", name)
		}
		// The disclosure chevron remains interactive during filtering without navigating.
		tt.ClickAt(a.Bounds.X+a.Bounds.W-18, a.Bounds.Y+a.Bounds.H/2)
		a, _ = tt.AccessByRole(ui.RoleTreeItem, name)
		if a.Expanded || s.BrowserLocation() != before {
			t.Fatalf("heading %q did not fold independently", name)
		}
		tt.ClickAt(a.Bounds.X+a.Bounds.W-18, a.Bounds.Y+a.Bounds.H/2)
	}
	if *s.browserGroupOpen("基础控件") || *s.browserModuleOpen("基础控件", "按钮") {
		t.Fatal("search overwrote normal disclosure")
	}
	s.Query = ""
	tt.Frame()
	a, _ := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", "基础控件"))
	if a.Expanded {
		t.Fatal("clearing search did not restore saved fold")
	}
}

func TestCatalogSearchClearReturnsToUnfilteredResults(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=保持")
	tt := ui.NewTester(s.View, 1440, 900)
	// Clear follows the same routing update as native editor changes.
	a, ok := tt.AccessByRole(ui.RoleButton, "清空搜索")
	if !ok {
		t.Fatal("missing search clear")
	}
	tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
	if s.Query != "" || s.Mode != "catalog" || s.BrowserLocation() != "#components" {
		t.Fatalf("clear query=%q route=%q", s.Query, s.BrowserLocation())
	}
	tt.Type("输入")
	if s.Query != "输入" {
		t.Fatalf("clear lost input focus: %q", s.Query)
	}
}

func TestSearchSelectCanExplicitlyClearCurrentChoice(t *testing.T) {
	d := selectDemo{Single: "kimi"}
	tt := ui.NewTester(func(c *ui.Context) { renderSelect(c, 1, &d) }, 420, 300)
	if err := tt.Click("清空选择"); err != nil {
		t.Fatal(err)
	}
	if d.Single != "" || d.Query != "" {
		t.Fatal("clear retained selected ID or search text")
	}
}
