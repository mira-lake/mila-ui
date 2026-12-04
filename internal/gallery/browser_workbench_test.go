package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBrowserWorkbenchShowcaseFullscreenRouteAndLazyMount(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Button-01")

	tt := ui.NewTesterWith(s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	if s.workbench != nil {
		t.Fatal("workbench showcase should remain lazily unallocated before entry")
	}

	// Click the special top-bar Workbench entry button from Button-01.
	if err := tt.Click(galleryText("zh-Hans", "shellWorkbench")); err != nil {
		t.Fatalf("click top-bar workbench entry: %v", err)
	}
	tt.Frame()
	tt.Frame()

	if s.Mode != "showcase" || s.BrowserLocation() != "#showcase/workbench" {
		t.Fatalf("entering workbench gave mode=%q loc=%q", s.Mode, s.BrowserLocation())
	}
	if s.workbench == nil {
		t.Fatal("entering workbench did not initialize workbench state")
	}
	if tt.HasText("mila-ui") {
		t.Fatal("fullscreen workbench leaked gallery header wordmark")
	}
	if !tt.HasText("atlas-engine") || !tt.HasText("返回组件库") {
		t.Fatal("fullscreen workbench did not mount expected workspace content")
	}

	// Open workbench palette, then navigate Back via history -> palette must be dismissed on Forward re-entry.
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	if !tt.HasText("工作台命令面板") {
		t.Fatal("Ctrl+K inside fullscreen workbench did not open workbench palette")
	}
	s.BrowserBack()
	tt.Frame()
	if s.Mode != "" || s.BrowserLocation() != "#components/Button-01" {
		t.Fatalf("BrowserBack from workbench gave mode=%q loc=%q", s.Mode, s.BrowserLocation())
	}
	s.BrowserForward()
	tt.Frame()
	if s.Mode != "showcase" || tt.HasText("工作台命令面板") {
		t.Fatal("BrowserForward back into workbench leaked previously open palette")
	}

	// Return to the exact prior Gallery detail page.
	if err := tt.Click("返回组件库"); err != nil {
		t.Fatalf("click return to gallery: %v", err)
	}
	tt.Frame()
	if s.Mode != "" || s.BrowserLocation() != "#components/Button-01" {
		t.Fatalf("returning from workbench gave mode=%q loc=%q, want #components/Button-01", s.Mode, s.BrowserLocation())
	}

	// Direct fragment deep-link clears stale return location and exits back to catalog overview.
	s.RestoreBrowserLocation("#showcase/workbench")
	tt.Frame()
	if s.Mode != "showcase" || !tt.HasText("atlas-engine") {
		t.Fatalf("deep-link #showcase/workbench failed: mode=%q", s.Mode)
	}
	if err := tt.Click("返回组件库"); err != nil {
		t.Fatalf("click return after direct deep-link: %v", err)
	}
	tt.Frame()
	if s.Mode != "catalog" {
		t.Fatalf("exiting direct deep-link workbench landed in mode=%q, want catalog", s.Mode)
	}

	// Even with ComponentsOnly=false, #showcase/workbench mounts the fullscreen workbench cleanly.
	s2 := New()
	defer s2.Close()
	s2.ComponentsOnly = false
	s2.RestoreBrowserLocation("#showcase/workbench")
	tt2 := ui.NewTesterWith(s2.View, 1280, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	if !tt2.HasText("atlas-engine") || !tt2.HasText("返回组件库") {
		t.Fatal("ComponentsOnly=false failed to render fullscreen workbench route")
	}
}
