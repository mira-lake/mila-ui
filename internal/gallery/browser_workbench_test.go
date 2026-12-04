package gallery

import (
	"testing"
	"time"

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

func TestBrowserWorkbenchPausesPlaybackAndIsolatesGalleryToasts(t *testing.T) {
	t.Run("detail playback pauses across showcase", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/ToolCall-04")

		tt := ui.NewTesterWith(s.View, 1440, 900, reducedMotionTesterOptions)
		tt.SetLocale("zh-Hans")
		tt.Advance(200 * time.Millisecond)
		if s.toolCall.story.elapsed <= 0 {
			t.Fatal("ToolCall-04 narrative did not start playing")
		}

		if err := tt.Click(galleryText("zh-Hans", "shellWorkbench")); err != nil {
			t.Fatalf("click top-bar workbench entry: %v", err)
		}
		tt.Frame()
		if s.Browser.DetailBuilt || s.Browser.CatalogBuilt || s.Browser.paletteMounted || s.Browser.lastRenderedModule != "" {
			t.Fatalf("entering showcase did not reset browser mount flags: detail=%v catalog=%v palette=%v mod=%q",
				s.Browser.DetailBuilt, s.Browser.CatalogBuilt, s.Browser.paletteMounted, s.Browser.lastRenderedModule)
		}
		pausedAt := s.toolCall.story.elapsed
		tt.Advance(10 * time.Second)
		if s.toolCall.story.elapsed != pausedAt {
			t.Fatalf("detail playback advanced while inside showcase: %v -> %v", pausedAt, s.toolCall.story.elapsed)
		}

		if err := tt.Click("返回组件库"); err != nil {
			t.Fatalf("click return to gallery: %v", err)
		}
		tt.Frame()
		if s.toolCall.story.elapsed != pausedAt {
			t.Fatalf("detail playback jumped on return from showcase: got %v, want %v", s.toolCall.story.elapsed, pausedAt)
		}
	})

	t.Run("gallery toast does not overlay showcase", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Notification-01")

		tt := ui.NewTesterWith(s.View, 1440, 900, reducedMotionTesterOptions)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		mustClick(t, tt, noticeCopy("zh-Hans", "Open"))
		tt.Frame()
		toastTitle := noticeCopy("zh-Hans", "BasicTitle")
		if !tt.HasText(toastTitle) {
			t.Fatalf("gallery toast %q did not appear before entering showcase", toastTitle)
		}

		if err := tt.Click(galleryText("zh-Hans", "shellWorkbench")); err != nil {
			t.Fatalf("click top-bar workbench entry: %v", err)
		}
		tt.Frame()
		if tt.HasText(toastTitle) {
			t.Fatalf("gallery toast %q leaked over fullscreen showcase", toastTitle)
		}
	})
}

func TestBrowserWorkbenchPlatformHistoryRoundTripPreservesReturnAnchor(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Button-01")

	history := []string{s.BrowserLocation()}
	at := 0
	s.ConfigureBrowserNavigation(func(loc string, replace bool) {
		if replace {
			history[at] = loc
			return
		}
		if history[at] != loc {
			history = append(history[:at+1], loc)
			at++
		}
	}, func(delta int) {
		next := at + delta
		if next < 0 || next >= len(history) {
			return
		}
		at = next
		s.RestoreBrowserHistory(history[at])
	})

	tt := ui.NewTesterWith(s.View, 1440, 900, reducedMotionTesterOptions)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if err := tt.Click(galleryText("zh-Hans", "shellWorkbench")); err != nil {
		t.Fatalf("click top-bar workbench entry: %v", err)
	}
	tt.Frame()
	if s.Mode != "showcase" {
		t.Fatalf("mode = %q, want showcase", s.Mode)
	}

	s.BrowserBack()
	tt.Frame()
	if s.Mode != "" || s.BrowserLocation() != "#components/Button-01" {
		t.Fatalf("platform Back gave mode=%q loc=%q, want #components/Button-01", s.Mode, s.BrowserLocation())
	}

	s.BrowserForward()
	tt.Frame()
	if s.Mode != "showcase" || s.BrowserLocation() != "#showcase/workbench" {
		t.Fatalf("platform Forward gave mode=%q loc=%q, want #showcase/workbench", s.Mode, s.BrowserLocation())
	}

	if err := tt.Click("返回组件库"); err != nil {
		t.Fatalf("click return to gallery after platform Forward: %v", err)
	}
	tt.Frame()
	if s.Mode != "" || s.BrowserLocation() != "#components/Button-01" {
		t.Fatalf("exiting showcase after platform Back->Forward gave mode=%q loc=%q, want #components/Button-01", s.Mode, s.BrowserLocation())
	}

	// Multi-entry flow: Button-01 -> workbench -> exit to Button-01 -> Input-01 -> workbench
	// -> 3x Back to the first workbench entry -> exit must return to Button-01 (not stale Input-01).
	inputEntry, ok := LookupCatalogCode("Input-01")
	if !ok {
		t.Fatal("missing Input-01 catalog entry")
	}
	s.browserNavigate(inputEntry.Index, "~")
	tt.Frame()
	if s.BrowserLocation() != "#components/Input-01" {
		t.Fatalf("navigating to Input-01 gave loc=%q", s.BrowserLocation())
	}

	if err := tt.Click(galleryText("zh-Hans", "shellWorkbench")); err != nil {
		t.Fatalf("click workbench entry from Input-01: %v", err)
	}
	tt.Frame()
	if s.Mode != "showcase" || s.BrowserLocation() != "#showcase/workbench" {
		t.Fatalf("second workbench entry gave mode=%q loc=%q", s.Mode, s.BrowserLocation())
	}

	// Back x3: #components/Input-01 -> #components/Button-01 -> first #showcase/workbench.
	s.BrowserBack()
	tt.Frame()
	if s.BrowserLocation() != "#components/Input-01" {
		t.Fatalf("1st Back gave %q, want #components/Input-01", s.BrowserLocation())
	}
	s.BrowserBack()
	tt.Frame()
	if s.BrowserLocation() != "#components/Button-01" {
		t.Fatalf("2nd Back gave %q, want #components/Button-01", s.BrowserLocation())
	}
	s.BrowserBack()
	tt.Frame()
	if s.Mode != "showcase" || s.BrowserLocation() != "#showcase/workbench" {
		t.Fatalf("3rd Back gave mode=%q loc=%q, want #showcase/workbench", s.Mode, s.BrowserLocation())
	}

	if err := tt.Click("返回组件库"); err != nil {
		t.Fatalf("click return to gallery from earlier workbench history entry: %v", err)
	}
	tt.Frame()
	if s.Mode != "" || s.BrowserLocation() != "#components/Button-01" {
		t.Fatalf("exiting earlier workbench entry gave mode=%q loc=%q, want #components/Button-01", s.Mode, s.BrowserLocation())
	}
}
