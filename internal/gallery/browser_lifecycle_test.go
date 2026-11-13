package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDetailDoesNotBuildUnvisitedCatalog(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/input-text")
	tt := ui.NewTester(s.View, 1440, 844)
	if len(s.Browser.Images) != 0 || len(s.ButtonFamily.Previews) != 0 || len(s.InputFamily.Previews) != 0 {
		t.Fatal("direct detail constructed unseen catalog images or controls")
	}
	mustClick(t, tt, "项目名称")
	tt.Type("detail draft")
	detail := inputExampleState(&s.InputFamily.Examples, "plain")
	s.Query = "普通输入框"
	s.browserNavigate(-1, "~")
	tt.Frame()
	mustClick(t, tt, "项目名称")
	tt.Type("card draft")
	card := inputExampleState(&s.InputFamily.Previews, "input-text")
	if detail == card || detail.Value != "detail draft" || card.Value != "card draft" {
		t.Fatal("catalog and detail drafts crossed owners")
	}
	mustClick(t, tt, displayName("zh-Hans", catalogEntry(96)))
	mustClick(t, tt, "项目名称")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if detail.Value != "" || card.Value != "card draft" {
		t.Fatal("returning to detail lost native undo or changed the card")
	}
	s.browserNavigate(-1, "~")
	tt.Frame()
	mustClick(t, tt, "项目名称")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if card.Value != "" {
		t.Fatal("returning to a visited catalog discarded native undo")
	}
}

func TestEmptyBrowserLocationOpensCatalogAndPreservesLegacyRoutes(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	var tt *ui.Tester
	for _, location := range []string{"", "#", "#components"} {
		s.RestoreBrowserLocation(location)
		// These are route changes in one window. A retained native ListState
		// must not be mounted into several independent Tester runtimes.
		if tt == nil {
			tt = ui.NewTester(s.View, 390, 844)
		} else {
			tt.Frame()
		}
		if s.Mode != "catalog" || s.Browser.DetailBuilt {
			t.Fatalf("%q opened a hidden legacy detail", location)
		}
		if !tt.HasText("组件") {
			t.Fatal("default catalogue missing")
		}
	}
	s.RestoreBrowserLocation("#components/1")
	if s.Page != 1 || s.Mode != "" || !catalogEntry(s.Page).Legacy {
		t.Fatal("explicit old numeric route no longer works")
	}
}

func TestComponentsOnlyStartupSkipsArchivedDemos(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	if s.MessageFlow != nil || s.MessageHistory != nil || s.FullSettings != nil || s.Workbench != nil || len(s.Media.Items) != 0 {
		t.Fatal("New eagerly constructed lazy archived or synthetic bitmap models")
	}
	s.ConfigureHost(nil, func(fn func()) { fn() })
	if s.Workbench != nil || s.FullSettings != nil || s.MessageFlow != nil || s.MessageHistory != nil || len(s.Media.Items) != 0 {
		t.Fatal("ComponentsOnly ConfigureHost constructed unused workbench or archived models")
	}
	s.RestoreBrowserLocation("#components")
	tt := ui.NewTester(s.View, 1280, 900)
	s.RestoreBrowserLocation("#components/sidebar-navigation")
	tt.Frame()
	if s.Workbench != nil || s.FullSettings != nil || s.MessageFlow != nil || s.MessageHistory != nil || len(s.Media.Items) != 0 {
		t.Fatal("component browsing constructed archived demos")
	}
}

func TestHiddenCatalogRetainsStatefulPreviewsAndModelState(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	tt := ui.NewTester(s.View, 1440, 844)
	s.Browser.CatalogScroll.Y = 320
	s.Browser.PreviewCount = 3
	tt.Frame()
	if s.Browser.CatalogScroll.Y != 320 {
		t.Fatalf("initial catalog scroll clamped: %v", s.Browser.CatalogScroll.Y)
	}
	s.RestoreBrowserLocation("#components/button-primary")
	tt.Frame()
	if s.Browser.CatalogScroll.Y != 320 {
		t.Fatalf("hidden catalog clamped scroll offset: %v", s.Browser.CatalogScroll.Y)
	}
	s.RestoreBrowserLocation("#components")
	tt.Frame()
	if s.Browser.PreviewCount != 3 || s.Browser.CatalogScroll.Y != 320 {
		t.Fatalf("catalog model state lost across detail visit: count=%d scroll=%v", s.Browser.PreviewCount, s.Browser.CatalogScroll.Y)
	}
	s.RestoreBrowserLocation("#components?q=Slider-06")
	s.Browser.CatalogScroll.Y = 0
	tt.Frame()
	inp, ok := tt.AccessByRole(ui.RoleTextField, galleryText("zh-Hans", "sliderInputLabel"))
	if !ok {
		t.Fatal("missing slider-input preview text box")
	}
	tt.ClickAt(inp.Bounds.X+inp.Bounds.W/2, inp.Bounds.Y+inp.Bounds.H/2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("72")
	tt.Key(0, ui.KeyEnter)
	if s.Sliders.Previews[5].Value != 72 {
		t.Fatalf("slider-input preview did not commit typed value: %v", s.Sliders.Previews[5].Value)
	}
	s.RestoreBrowserLocation("#components/button-primary")
	tt.Frame()
	s.RestoreBrowserLocation("#components?q=Slider-06")
	tt.Frame()
	inp, ok = tt.AccessByRole(ui.RoleTextField, galleryText("zh-Hans", "sliderInputLabel"))
	if !ok {
		t.Fatal("slider-input preview missing on return")
	}
	tt.ClickAt(inp.Bounds.X+inp.Bounds.W/2, inp.Bounds.Y+inp.Bounds.H/2)
	tt.Key(ui.Ctrl, ui.KeyZ)
	tt.Key(0, ui.KeyEnter)
	if s.Sliders.Previews[5].Value == 72 {
		t.Fatal("hidden catalog discarded slider-input native editor undo")
	}
}

func BenchmarkBrowserDirectInput(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/input-text")
		b.StartTimer()
		ui.NewTester(s.View, 1440, 844)
		b.StopTimer()
		s.Close()
	}
}
