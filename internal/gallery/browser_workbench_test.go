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

	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
	if _, ok := tt.Find("关闭"); !ok {
		t.Fatal("fullscreen workbench did not mount window close control")
	}

	// Navigate Back via history and Forward back into the shell cleanly.
	s.BrowserBack()
	tt.Frame()
	if s.Mode != "" || s.BrowserLocation() != "#components/Button-01" {
		t.Fatalf("BrowserBack from workbench gave mode=%q loc=%q", s.Mode, s.BrowserLocation())
	}
	s.BrowserForward()
	tt.Frame()
	if s.Mode != "showcase" {
		t.Fatal("BrowserForward back into workbench did not restore fullscreen shell")
	}
	if _, ok := tt.Find("关闭"); !ok {
		t.Fatal("BrowserForward back into workbench missing window close control")
	}

	// Return to the exact prior Gallery detail page via window close control.
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("click window close control: %v", err)
	}
	tt.Frame()
	if s.Mode != "" || s.BrowserLocation() != "#components/Button-01" {
		t.Fatalf("returning from workbench gave mode=%q loc=%q, want #components/Button-01", s.Mode, s.BrowserLocation())
	}

	// Direct fragment deep-link clears stale return location and exits back to catalog overview.
	s.RestoreBrowserLocation("#showcase/workbench")
	tt.Frame()
	if s.Mode != "showcase" {
		t.Fatalf("deep-link #showcase/workbench failed: mode=%q", s.Mode)
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("click close after direct deep-link: %v", err)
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
	tt2 := newGalleryTester(t, s2.View, 1280, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	if _, ok := tt2.Find("关闭"); !ok {
		t.Fatal("ComponentsOnly=false failed to render fullscreen workbench route")
	}
}

func TestBrowserWorkbenchLongHistoryRoute(t *testing.T) {
	s := New()
	defer s.Close()
	s.RestoreBrowserLocation("#showcase/workbench?history=long")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	check := func() {
		t.Helper()
		if s.BrowserLocation() != workbenchLongLocation || !tt.HasText("Project checks · 10,000 turns") {
			t.Fatalf("long session missing at %q", s.BrowserLocation())
		}
	}
	check()
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if s.Mode != "catalog" {
		t.Fatalf("exit from long session returned to %q", s.Mode)
	}
	s.RestoreBrowserHistory(workbenchLongLocation)
	tt.Frame()
	check()
	s.RestoreBrowserLocation(workbenchReportLocation)
	tt.Frame()
	tt.Frame()
	if s.BrowserLocation() != workbenchReportLocation || !tt.HasText("Configuration report · 10,000 turns") {
		t.Fatalf("report session missing at %q", s.BrowserLocation())
	}
	s.RestoreBrowserLocation("#showcase/workbench?history=paging")
	tt.Frame()
	tt.Frame()
	if s.BrowserLocation() != workbenchPagingLocation || !tt.HasText("Lazy loading · 10,000 turns") || !tt.HasText("9953–10000") {
		t.Fatalf("paging example missing at %q", s.BrowserLocation())
	}
	s.RestoreBrowserHistory(workbenchLongLocation)
	tt.Frame()
	check()
	if tt.HasText("9953–10000") {
		t.Fatal("paging controls appeared in the ordinary long conversation")
	}
	s.RestoreBrowserLocation("#showcase/workbench?history=other")
	if s.BrowserLocation() != "#showcase/workbench" {
		t.Fatal("unknown history option changed the default route")
	}
}

func TestBrowserWorkbenchSkipsSupersededReport(t *testing.T) {
	s := New()
	defer s.Close()
	s.RestoreBrowserLocation(workbenchReportLocation)
	s.RestoreBrowserLocation("#showcase/workbench")
	if s.workbench != nil {
		t.Fatal("allocated a workbench before its route was mounted")
	}
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	if s.workbench == nil || tt.HasText("Report summary") || tt.HasText("Configuration report · 10,000 turns") {
		t.Fatal("the standard workbench should start without the report example")
	}
}

func TestBrowserWorkbenchAppearancePreviewTracksCenterWidth(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#showcase/workbench")
	tt := newGalleryTester(t, s.View, 1100, 1080, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyComma)
	tt.Frame()
	tt.Frame()
	clickTextCenter(t, tt, "Appearance & Display")
	clickNodeCenter(t, tt, ui.RoleButton, "Show")

	check := func(stacked bool) {
		t.Helper()
		tt.Frame()
		tt.Frame()
		nav, hasNav := tt.Find("Layouts")
		tool, hasTool := tt.Find("Scan")
		if !hasNav || !hasTool || !s.appearanceSettings.PreviewExpanded.Peek() {
			t.Fatalf("preview not visible, nav=%v tool=%v", hasNav, hasTool)
		}
		if stacked && tool.Y <= nav.Y+nav.H || !stacked && tool.X <= nav.X+nav.W {
			t.Fatalf("stacked=%v, sidebar=%+v tool=%+v", stacked, nav, tool)
		}
	}
	check(true)
	tt.Resize(1920, 1080)
	check(false)
	tt.Resize(1100, 1080)
	check(true)
}

func TestBrowserWorkbenchPausesPlaybackAndIsolatesGalleryToasts(t *testing.T) {
	t.Run("detail playback pauses across showcase", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/ToolCall-04")

		tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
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

		if err := tt.Click("关闭"); err != nil {
			t.Fatalf("click window close control: %v", err)
		}
		tt.Frame()
		if s.toolCall.story.elapsed != pausedAt {
			t.Fatalf("detail playback jumped on return from showcase: got %v, want %v", s.toolCall.story.elapsed, pausedAt)
		}
	})

	t.Run("session feedback closes on return to the gallery", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#showcase/workbench")
		tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		mustClick(t, tt, "桌面壳层与侧栏装配")
		tt.Key(ui.Alt, ui.KeyE)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleStatus, "导出会话"); !ok {
			t.Fatal("missing export feedback")
		}
		mustClick(t, tt, "MilaCode")
		tt.Frame()
		if s.Mode == "showcase" || tt.HasText("导出会话") {
			t.Fatal("session command feedback remained visible outside the workbench")
		}
	})

	t.Run("gallery toast does not overlay showcase", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Notification-01")

		tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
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

	tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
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

	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("click window close control after platform Forward: %v", err)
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

	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("click window close control from earlier workbench history entry: %v", err)
	}
	tt.Frame()
	if s.Mode != "" || s.BrowserLocation() != "#components/Button-01" {
		t.Fatalf("exiting earlier workbench entry gave mode=%q loc=%q, want #components/Button-01", s.Mode, s.BrowserLocation())
	}
}
