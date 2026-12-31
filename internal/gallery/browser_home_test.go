package gallery

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func assertRecessedTrack(t *testing.T, tt *ui.Tester, label string, mode theme.AppearanceMode) {
	t.Helper()
	// The comparison card also contains a clipped copy of the same group.
	for _, group := range tt.AccessAll() {
		if group.Role != ui.RoleRadioGroup || group.Name != label || group.Bounds.W == 0 {
			continue
		}
		r := group.Bounds
		img := tt.Image()
		x, y := int(r.Center().X), int(r.Y)
		track, host := img.RGBAAt(x, y+2), img.RGBAAt(x, y-2)
		wash, _, _, _, _ := theme.Resolve(mode, false).SegmentedRecess()
		want := theme.Composite(wash, style.RGB(host.R, host.G, host.B))
		if track.R != want.R || track.G != want.G || track.B != want.B {
			t.Errorf("%q track %v, want recessed %v over card %v at %v", label, track, want, host, r)
		}
		return
	}
	t.Fatalf("missing visible segment group %q", label)
}

func TestBrowserHomeOverviewComparisonAndNavigation(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.PreviewVersion = "build-42"
	s.RestoreBrowserLocation("#")

	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("zh-Hans")
	tt.Advance(2 * time.Second)

	// Zero idle frames at rest on the home overview.
	if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
		t.Fatalf("home overview scheduled idle frames at rest: frameRequested=%v animating=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}

	// 1. Default home overview hides the 264 DIP component sidebar tree and filter field.
	if _, ok := tt.AccessByRole(ui.RoleTree, galleryText("zh-Hans", "shellBrowse")); ok {
		t.Fatal("home overview unexpectedly mounted the left component tree")
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, galleryText("zh-Hans", "shellSearchLabel")); ok {
		t.Fatal("home overview unexpectedly showed the component directory filter input")
	}

	// 2. Center 4-channel segmented capsule is mathematically centered at 1440 DIP.
	nav, ok := tt.AccessByRole(ui.RoleRadioGroup, galleryText("zh-Hans", "shellPrimaryNav"))
	if !ok {
		t.Fatal("missing centered primary navigation segmented capsule")
	}
	navMid := nav.Bounds.X + nav.Bounds.W/2
	if math.Abs(float64(navMid-720)) > 4 {
		t.Fatalf("primary navigation capsule not centered at 1440: mid=%.1f bounds=%+v", navMid, nav.Bounds)
	}
	// build N must not leak into top bar; it belongs in footer and appearance drawer.
	if buildRect, found := tt.Find("build 42"); found && buildRect.Y < browserToolbarHeight {
		t.Fatalf("build version leaked into top bar: %+v", buildRect)
	}

	// 3. Hero install command copies cleanly and settles to zero idle frames.
	mustClick(t, tt, galleryText("zh-Hans", "homeCopyInstall"))
	if tt.Clipboard() != homeInstallCommand {
		t.Fatalf("copy install button wrote %q, want %q", tt.Clipboard(), homeInstallCommand)
	}
	tt.Advance(4 * time.Second)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatalf("home overview kept scheduling frames after copy receipt settled: frameRequested=%v animating=%v", tt.FrameRequested(), tt.Animating())
	}

	// 4. Drag-to-compare appearance stage renders real Light/Dark and Dark/OLED pixels and stays idle.
	slider, ok := tt.AccessByRole(ui.RoleSlider, galleryText("zh-Hans", "homePair"))
	if !ok || slider.Bounds.H < 370 {
		t.Fatalf("missing comparison stage at 1440: %+v", slider)
	}
	sample := func() (uint8, uint8) {
		img := tt.Image()
		y := int(slider.Bounds.Y + slider.Bounds.H/2)
		return img.RGBAAt(int(slider.Bounds.X+32), y).R, img.RGBAAt(int(slider.Bounds.X+slider.Bounds.W-32), y).R
	}
	assertRecessedTrack(t, tt, galleryText("zh-Hans", "homeRange"), theme.AppearanceLight)
	lightR, darkR := sample()
	if lightR <= darkR || darkR == 0 {
		t.Fatalf("light/dark comparison pixels unexpected: light=%v dark=%v", lightR, darkR)
	}
	assertButtonStageIdle(t, tt, time.Second)
	mustClick(t, tt, galleryText("zh-Hans", "homePairBlack"))
	tt.Advance(2 * time.Second)
	assertRecessedTrack(t, tt, galleryText("zh-Hans", "homeRange"), theme.AppearanceDark)
	leftR, rightR := sample()
	if leftR != darkR || rightR != 0 {
		t.Fatalf("dark/OLED comparison pixels = (%v, %v), want (%v, 0)", leftR, rightR, darkR)
	}
	assertButtonStageIdle(t, tt, time.Second)

	// 5. All three partitions, and no nonexistent /llms.txt copy.
	for _, want := range []string{
		"Mila UI",
		navigationText("zh-Hans", "基础界面"),
		navigationText("zh-Hans", "专业与工程"),
		navigationText("zh-Hans", "AI 工作台"),
	} {
		if !tt.HasText(want) {
			t.Fatalf("home overview missing expected content %q", want)
		}
	}
	if tt.HasText("/llms.txt") {
		t.Fatal("home overview must not advertise nonexistent /llms.txt endpoint")
	}

	// 6. Top-bar OLED switch updates window appearance.
	oledRadio, ok := tt.AccessByRole(ui.RoleRadio, galleryText("zh-Hans", "shellBlack"))
	if !ok {
		t.Fatal("missing Pure Black OLED appearance segment")
	}
	tt.ClickAt(oledRadio.Bounds.Center())
	tt.Frame()
	if theme.ModeOf(s.Appearance.Theme) != theme.AppearanceBlack {
		t.Fatalf("appearance mode = %s, want black", theme.ModeOf(s.Appearance.Theme))
	}

	// 7. Clicking Components dropdown chevron opens centered 3-column menu and jumps to a group.
	menuTrigger, ok := tt.AccessByRole(ui.RoleMenuButton, galleryText("zh-Hans", "shellBrowseGroups"))
	if !ok {
		t.Fatal("missing Components dropdown menu trigger")
	}
	tt.ClickAt(menuTrigger.Bounds.Center())
	tt.Frame()
	menuNode, ok := tt.AccessByRole(ui.RoleMenu, galleryText("zh-Hans", "shellBrowseGroups"))
	if !ok {
		t.Fatal("Components 3-column menu did not open")
	}
	menuMid := menuNode.Bounds.X + menuNode.Bounds.W/2
	triggerMid := menuTrigger.Bounds.X + menuTrigger.Bounds.W/2
	if math.Abs(float64(menuMid-triggerMid)) > 4 {
		t.Fatalf("Components menu not centered under trigger: menuMid=%.1f triggerMid=%.1f", menuMid, triggerMid)
	}
	aiGroup, ok := tt.AccessByRole(ui.RoleMenuItem, navigationText("zh-Hans", "AI 协同与编排"))
	if !ok {
		t.Fatal("missing AI 协同与编排 group in Components menu")
	}
	tt.ClickAt(aiGroup.Bounds.Center())
	tt.Frame()
	if s.Mode != "catalog" || s.Category != "AI 协同与编排" {
		t.Fatalf("menu group jump landed on mode=%q category=%q", s.Mode, s.Category)
	}
	// Sidebar directory filter is visible in component domain.
	if _, ok := tt.AccessByRole(ui.RoleTextField, galleryText("zh-Hans", "shellSearchLabel")); !ok {
		t.Fatal("component catalog missing sidebar filter input")
	}

	// 8. Brand click returns to home overview; Foundations opens design-foundations module.
	mustClick(t, tt, galleryText("zh-Hans", "shellBrandHome"))
	if s.Mode != "home" || s.BrowserLocation() != "#" {
		t.Fatalf("brand click did not return to home overview: mode=%q loc=%q", s.Mode, s.BrowserLocation())
	}
	foundationsRadio, ok := tt.AccessByRole(ui.RoleRadio, galleryText("zh-Hans", "shellNavFoundations"))
	if !ok {
		t.Fatal("missing Foundations segment")
	}
	tt.ClickAt(foundationsRadio.Bounds.Center())
	tt.Frame()
	if s.Mode != "module" || s.Browser.Module != browserModuleKey("视觉与动效", "设计基础") {
		t.Fatalf("Foundations nav landed on mode=%q module=%q", s.Mode, s.Browser.Module)
	}

	// 9. Narrow (<900) hides center capsule, shrinks comparison height to 312, and exposes 4 channels in drawer.
	s.RestoreBrowserLocation("#")
	tt.Resize(860, 900)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, galleryText("zh-Hans", "shellPrimaryNav")); ok {
		t.Fatal("center capsule stayed mounted at 860 DIP")
	}
	slider, ok = tt.AccessByRole(ui.RoleSlider, galleryText("zh-Hans", "homePair"))
	if !ok || slider.Bounds.H > 312 || slider.Bounds.H < 300 {
		t.Fatalf("narrow comparison stage height unexpected: %+v", slider)
	}
	mustClick(t, tt, galleryText("zh-Hans", "shellDirectory"))
	mustClick(t, tt, galleryText("zh-Hans", "shellNavForAI"))
	if s.Mode != "ai" || s.BrowserLocation() != "#ai" {
		t.Fatalf("narrow drawer For AI failed: mode=%q loc=%q", s.Mode, s.BrowserLocation())
	}
}

func TestBrowserHomePartitionCardFiltersByPartition(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#")

	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")
	tt.Frame()

	s.navigateBrowser("", "AI 工作台", true)
	tt.Frame()
	if s.Mode != "catalog" || s.Category != "AI 工作台" {
		t.Fatalf("partition filter failed: mode=%q cat=%q", s.Mode, s.Category)
	}
	loc := s.BrowserLocation()
	s.RestoreBrowserLocation("#")
	tt.Frame()
	s.RestoreBrowserLocation(loc)
	tt.Frame()
	if s.Mode != "catalog" || s.Category != "AI 工作台" {
		t.Fatalf("restoring partition URL %q yielded mode=%q cat=%q", loc, s.Mode, s.Category)
	}
}

func TestBrowserHomeLivePreviews(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if tt.HasExactText(galleryText("en", "homeStatPackages")) || tt.HasExactText(galleryText("en", "homeStatForms")) {
		t.Error("overview should open the partitions directly after comparison")
	}
	for _, label := range []string{"Moon bright / Moon dark", "Moon dark / Pure Black OLED", "Daily requests", "Build with AI", "7 days", "14 days"} {
		if !tt.HasExactText(label) {
			t.Errorf("missing overview text %q", label)
		}
	}
	for _, label := range pieModelNames {
		if !tt.HasExactText(label) {
			t.Errorf("missing donut legend %q", label)
		}
	}
	focused := 0
	for _, control := range tt.AccessAll() {
		if control.Role == ui.RoleGroup && control.Value == "11/13, Daily requests: 76" {
			focused++
		}
	}
	if focused != 2 {
		t.Errorf("expected both charts to inspect the same point clear of the divider, got %d", focused)
	}
	mustClick(t, tt, "7 days")
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "Show points")
	if !ok || !sw.Checked || sw.Offscreen {
		t.Fatalf("missing visible chart switch: %+v", sw)
	}
	tt.ClickAt(sw.Bounds.Center())
	tt.Frame()
	for _, control := range tt.AccessAll() {
		if control.Role == ui.RoleSwitch && control.Name == "Show points" && control.Checked {
			t.Error("point switch did not update both panes")
		}
		if control.Role == ui.RoleRadio && control.Name == "7 days" && !control.Checked {
			t.Error("time range did not update both panes")
		}
	}
	assertButtonStageIdle(t, tt, time.Second)
	for _, code := range []string{"Table-03", "BarChart-04", "Compare-01", "PieChart-03", "Composer-01", "CodeEditor-01"} {
		e, ok := LookupCatalogCode(code)
		if !ok || !e.LivePreview || !tt.HasText(displayName("en", e)) {
			t.Errorf("missing live preview %s", code)
		}
	}
}
