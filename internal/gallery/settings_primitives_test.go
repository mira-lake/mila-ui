package gallery

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSettingsPrimitivesCatalogEntries(t *testing.T) {
	want := []struct {
		code   string
		id     string
		idx    int
		module string
	}{
		{"Settings-01", "settings-sections", 761, "设置原语"},
		{"Settings-02", "settings-subnav", 762, "设置原语"},
		{"Settings-03", "settings-appearance", 819, "外观设置"},
	}
	for _, w := range want {
		e, ok := LookupCatalogCode(w.code)
		if !ok {
			t.Fatalf("missing catalog entry %s", w.code)
		}
		if e.ID != w.id || e.Index != w.idx || e.NavigationGroup != "布局、浮层与设置" || e.NavigationModule != w.module {
			t.Fatalf("unexpected metadata for %s: %+v", w.code, e)
		}
	}
}

func TestSettings01SectionsAndInlineResets(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var d settingsPrimitivesDemo
	th := theme.Theme(true)
	th.Font = galleryfont.Family

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(th)
		ui.Column(c).Fill().Background(th.Background).Padding(20).Children(func() {
			d.renderSectionsShowcase(c)
		})
	}, 860, 1080, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	if !tt.HasText("Workspace preferences") || !tt.HasText("General & behavior") || !tt.HasText("Danger zone") {
		t.Fatalf("missing Settings-01 copy: %v", tt.Texts())
	}
	grouped, groupedOK := tt.AccessByRole(ui.RoleRadio, "Grouped card")
	flat, flatOK := tt.AccessByRole(ui.RoleRadio, "Flat dividers")
	if !groupedOK || !flatOK || !grouped.Checked || grouped.Bounds.X >= flat.Bounds.X {
		t.Fatalf("Grouped card should be selected before Flat dividers: grouped=%+v flat=%+v", grouped, flat)
	}
	// Untouched defaults keep Reset all disabled (mounted so PageHeader never
	// jumps or squeezes) and keep inline/section resets hidden.
	resetAll, ok := tt.AccessByRole(ui.RoleButton, "Reset all")
	if !ok || !resetAll.Disabled {
		t.Fatalf("untouched Settings-01 should keep Reset all disabled: ok=%v node=%+v", ok, resetAll)
	}
	if tt.HasText("Reset (1)") || tt.HasText("Reset (2)") {
		t.Fatalf("untouched Settings-01 should hide section reset counts: %v", tt.Texts())
	}
	baseGen, ok := tt.AccessByRole(ui.RoleGroup, "General & behavior")
	if !ok {
		t.Fatal("missing General & behavior group")
	}
	baseAdv, ok := tt.AccessByRole(ui.RoleGroup, "Advanced overrides")
	if !ok {
		t.Fatal("missing Advanced overrides group")
	}
	shot(t, tt, "settings01-dark-default")

	// Apply preset edits -> Reset all activates, Reset (2) and Reset (1) appear
	// with zero vertical layout shift across sections.
	mustClick(t, tt, "Apply preset edits")
	resetAll, ok = tt.AccessByRole(ui.RoleButton, "Reset all")
	if !ok || resetAll.Disabled || !tt.HasText("Reset (2)") || !tt.HasText("Reset (1)") {
		t.Fatalf("expected active Reset all + section counts after Apply preset edits: disabled=%v texts=%v", resetAll.Disabled, tt.Texts())
	}
	modGen, _ := tt.AccessByRole(ui.RoleGroup, "General & behavior")
	modAdv, _ := tt.AccessByRole(ui.RoleGroup, "Advanced overrides")
	if math.Abs(float64(modGen.Bounds.Y-baseGen.Bounds.Y)) > 0.5 || math.Abs(float64(modAdv.Bounds.Y-baseAdv.Bounds.Y)) > 0.5 {
		t.Fatalf("Settings-01 sections jumped on modify: gen %.1f->%.1f, adv %.1f->%.1f",
			baseGen.Bounds.Y, modGen.Bounds.Y, baseAdv.Bounds.Y, modAdv.Bounds.Y)
	}
	shot(t, tt, "settings01-dark-modified")

	// Click inline reset on Auto-save row -> count drops from 2 to 1.
	btn, ok := tt.AccessByRole(ui.RoleButton, "Auto-save setting changes · Reset to default")
	if !ok {
		t.Fatal("missing Auto-save inline reset button")
	}
	tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
	if !d.autoSave || d.generalModifiedCount() != 1 {
		t.Fatalf("inline row reset failed: autoSave=%v count=%d", d.autoSave, d.generalModifiedCount())
	}
	afterInlineAdv, _ := tt.AccessByRole(ui.RoleGroup, "Advanced overrides")
	if math.Abs(float64(afterInlineAdv.Bounds.Y-baseAdv.Bounds.Y)) > 0.5 {
		t.Fatalf("Settings-01 jumped on inline reset: adv %.1f->%.1f", baseAdv.Bounds.Y, afterInlineAdv.Bounds.Y)
	}

	// Switch to Flat dividers surface and capture light theme screenshot too.
	flat, ok = tt.AccessByRole(ui.RoleRadio, "Flat dividers")
	if !ok {
		t.Fatal("missing Flat dividers radio")
	}
	tt.ClickAt(flat.Bounds.X+flat.Bounds.W/2, flat.Bounds.Y+flat.Bounds.H/2)
	if d.surfaceMode != "flat" {
		t.Fatalf("expected flat mode, got %q", d.surfaceMode)
	}
	th = theme.Theme(false)
	th.Font = galleryfont.Family
	tt.SetLocale("zh-Hans")
	tt.Frame()
	shot(t, tt, "settings01-light-flat-zh")

	tt.SetLocale("en")
	// Repeating the rebuild action keeps the queued receipt visible.
	for range 2 {
		mustClick(t, tt, "Rebuild index")
		if !tt.HasText("Local index queued for rebuild on next startup.") {
			t.Fatal("rebuild action lost the queued receipt")
		}
	}
}

func TestSettings02SubNavAndPinnedStage(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var d settingsPrimitivesDemo
	th := theme.Theme(true)
	th.Font = galleryfont.Family

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(th)
		ui.Column(c).Fill().Background(th.Background).Padding(20).Children(func() {
			d.renderSubNavShowcase(c)
		})
	}, 960, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	if !tt.HasText("Models & runtime") || !tt.HasText("Reasoning & sampling") || !tt.HasText("Connection & retries") {
		t.Fatalf("missing Settings-02 initial tab copy: %v", tt.Texts())
	}
	// ContextSlot interactive profile toggle beside PageHeader title.
	mustClick(t, tt, "Default profile · Connected")
	if !d.altProfile || !tt.HasText("Private gateway · Isolated") {
		t.Fatalf("Settings-02 ContextSlot switcher did not toggle profile: alt=%v texts=%v", d.altProfile, tt.Texts())
	}
	// Pin nav toggle engages bounded SubNavLayout viewport.
	mustClick(t, tt, "Pin nav")
	if !d.pinSubNav || !tt.HasText("Nav pinned") {
		t.Fatalf("Settings-02 Pin nav toggle failed: pin=%v texts=%v", d.pinSubNav, tt.Texts())
	}
	mustClick(t, tt, "Nav pinned")
	shot(t, tt, "settings02-dark-vertical-models")

	// Switch to Appearance tab -> PinnedStage starts pinned.
	tab, ok := tt.AccessByRole(ui.RoleTab, "Appearance")
	if !ok {
		t.Fatal("missing Appearance subnav tab")
	}
	tt.ClickAt(tab.Bounds.X+tab.Bounds.W/2, tab.Bounds.Y+tab.Bounds.H/2)
	if d.activeTab != "appearance" || !d.pinnedPreview {
		t.Fatalf("expected appearance tab with pinned preview, tab=%q pinned=%v", d.activeTab, d.pinnedPreview)
	}
	shot(t, tt, "settings02-dark-pinned-appearance")

	// Dragging the Font scale slider previews live in PinnedStage without
	// mutating committed state or modified counts until release.
	scaleSlider, ok := tt.AccessByRole(ui.RoleSlider, "Preview font scale")
	if !ok {
		t.Fatal("missing Font scale slider on Settings-02 Appearance")
	}
	sy := scaleSlider.Bounds.Y + scaleSlider.Bounds.H/2
	startX := scaleSlider.Bounds.X + scaleSlider.Bounds.W*0.375
	dragX := scaleSlider.Bounds.X + scaleSlider.Bounds.W*0.75
	tt.Press(startX, sy)
	tt.Move(dragX, sy)
	if d.fontScale != 100 || d.appearanceModifiedCount() != 0 {
		t.Fatalf("dragging Font scale committed early: committed=%g modified=%d", d.fontScale, d.appearanceModifiedCount())
	}
	if !tt.HasText("Comfortable · 115%") {
		t.Fatalf("PinnedStage preview did not update live during Font scale drag: texts=%v", tt.Texts())
	}
	tt.Release(dragX, sy)
	if math.Round(d.fontScale) != 115 || d.appearanceModifiedCount() != 1 {
		t.Fatalf("releasing Font scale did not commit: committed=%g modified=%d", d.fontScale, d.appearanceModifiedCount())
	}
	// Reset back to default before continuing the layout checks.
	d.resetAppearance()
	tt.Frame()

	// Release pinned preview with one click.
	unpin, ok := tt.AccessByRole(ui.RoleButton, "Unpin preview")
	if !ok {
		t.Fatal("missing Unpin preview button on Settings-02 Appearance")
	}
	tt.ClickAt(unpin.Bounds.X+unpin.Bounds.W/2, unpin.Bounds.Y+unpin.Bounds.H/2)
	if d.pinnedPreview {
		t.Fatal("expected preview to unpin on click")
	}

	// Switch to Horizontal pills and light theme zh-Hans.
	horiz, ok := tt.AccessByRole(ui.RoleRadio, "Horizontal pills")
	if !ok {
		t.Fatal("missing Horizontal pills orientation radio")
	}
	tt.ClickAt(horiz.Bounds.X+horiz.Bounds.W/2, horiz.Bounds.Y+horiz.Bounds.H/2)
	if d.subNavMode != "horizontal" {
		t.Fatalf("expected horizontal mode, got %q", d.subNavMode)
	}
	th = theme.Theme(false)
	th.Font = galleryfont.Family
	tt.SetLocale("zh-Hans")
	tt.Frame()
	shot(t, tt, "settings02-light-horizontal-zh")
}

func TestSettings02PinnedNavKeepsAppearancePreviewPinned(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var d settingsPrimitivesDemo
	th := theme.Theme(true)
	th.Font = galleryfont.Family

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(th)
		ui.Column(c).Fill().Background(th.Background).Padding(20).Children(func() {
			d.renderSubNavShowcase(c)
		})
	}, 960, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	// Enable Nav pinned, then switch to Appearance.
	mustClick(t, tt, "Pin nav")
	if !d.pinSubNav {
		t.Fatal("Pin nav did not engage")
	}
	tab, ok := tt.AccessByRole(ui.RoleTab, "Appearance")
	if !ok {
		t.Fatal("missing Appearance tab")
	}
	tt.ClickAt(tab.Bounds.X+tab.Bounds.W/2, tab.Bounds.Y+tab.Bounds.H/2)
	tt.Frame()
	if d.activeTab != "appearance" || !d.pinnedPreview {
		t.Fatalf("expected appearance tab with pinned preview, tab=%q pinned=%v", d.activeTab, d.pinnedPreview)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Unpin preview"); !ok {
		t.Fatalf("expected bounded PinnedStage toggle while Nav pinned is active; texts=%v", tt.Texts())
	}

	previewBefore, ok := tt.Find("Pinned at top while scrolling settings below.")
	if !ok {
		t.Fatalf("missing pinned preview hint: %v", tt.Texts())
	}
	densityBefore, ok := tt.AccessByRole(ui.RoleRadio, "Comfortable")
	if !ok {
		t.Fatal("missing Density radio inside Appearance body")
	}
	navBefore, _ := tt.AccessByRole(ui.RoleTab, "Appearance")

	// Scroll settings below the preview card: card and left nav stay fixed while rows scroll.
	tt.Wheel(densityBefore.Bounds.X+10, densityBefore.Bounds.Y+10, 0, 140)
	previewAfter, ok := tt.Find("Pinned at top while scrolling settings below.")
	if !ok {
		t.Fatal("pinned preview card scrolled out of view")
	}
	if math.Abs(float64(previewAfter.Y-previewBefore.Y)) > 0.5 {
		t.Fatalf("preview card moved while scrolling settings: before=%.1f after=%.1f", previewBefore.Y, previewAfter.Y)
	}
	navAfter, _ := tt.AccessByRole(ui.RoleTab, "Appearance")
	if math.Abs(float64(navAfter.Bounds.Y-navBefore.Bounds.Y)) > 0.5 {
		t.Fatalf("pinned nav moved while scrolling settings: before=%.1f after=%.1f", navBefore.Bounds.Y, navAfter.Bounds.Y)
	}
	densityAfter, ok := tt.AccessByRole(ui.RoleRadio, "Comfortable")
	if ok && densityAfter.Bounds.Y >= densityBefore.Bounds.Y {
		t.Fatalf("settings below preview did not scroll: before=%.1f after=%.1f", densityBefore.Bounds.Y, densityAfter.Bounds.Y)
	}
	if tt.FramePending() {
		t.Fatal("Settings-02 did not settle after scrolling pinned appearance panel")
	}
}

func TestSettingsPrimitivesModuleStageIsolatesDetailState(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Settings-01")
	tt := ui.NewTesterWith(s.View, 1280, 960, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Mutate standalone Settings-01 and Settings-02 detail state.
	s.settingsPrimitives.surfaceMode = "flat"
	s.settingsPrimitives.contextBudget = 85
	s.RestoreBrowserLocation("#components/Settings-02")
	tt.Frame()
	tab, ok := tt.AccessByRole(ui.RoleTab, "Appearance")
	if !ok {
		t.Fatal("missing Appearance tab on standalone Settings-02")
	}
	tt.ClickAt(tab.Bounds.X+tab.Bounds.W/2, tab.Bounds.Y+tab.Bounds.H/2)
	tt.Frame()
	s.settingsPrimitives.fontScale = 120
	tt.Frame()
	detailPreviewApp := s.settingsPrimitives.previewApp
	if detailPreviewApp == nil {
		t.Fatal("standalone Settings-02 Appearance tab did not initialize previewApp")
	}

	// Navigate to the Settings module view and verify module state is isolated from detail state.
	s.browserNavigateModule(browserModuleKey("布局、浮层与设置", "设置原语"))
	tt.Frame()
	tt.Frame()
	if !s.moduleSettingsPrimitives.initialized {
		t.Fatal("Settings module view did not initialize moduleSettingsPrimitives")
	}
	if s.moduleSettingsPrimitives.surfaceMode != "grouped" || s.moduleSettingsPrimitives.contextBudget != 60 {
		t.Fatalf("module Settings-01 inherited detail state: surface=%q budget=%.1f",
			s.moduleSettingsPrimitives.surfaceMode, s.moduleSettingsPrimitives.contextBudget)
	}
	if s.settingsPrimitives.surfaceMode != "flat" || s.settingsPrimitives.contextBudget != 85 {
		t.Fatalf("entering module view mutated detail Settings-01 state: surface=%q budget=%.1f",
			s.settingsPrimitives.surfaceMode, s.settingsPrimitives.contextBudget)
	}

	// Jump to Settings-02 inside the module view and open its Appearance tab.
	s.activeContentsState().Pending = settingsPrimitiveIDs[1]
	tt.Frame()
	s.activeContentsState().Pending = ""
	tt.Frame()
	modTab, ok := tt.AccessByRole(ui.RoleTab, "Appearance")
	if !ok {
		t.Fatal("missing Appearance tab on module Settings-02")
	}
	tt.ClickAt(modTab.Bounds.X+modTab.Bounds.W/2, modTab.Bounds.Y+modTab.Bounds.H/2)
	tt.Frame()
	if s.moduleSettingsPrimitives.activeTab != "appearance" || s.moduleSettingsPrimitives.previewApp == nil {
		t.Fatalf("module Settings-02 did not activate its own Appearance preview: tab=%q app=%v",
			s.moduleSettingsPrimitives.activeTab, s.moduleSettingsPrimitives.previewApp)
	}
	if s.moduleSettingsPrimitives.previewApp == detailPreviewApp {
		t.Fatal("module Settings-02 aliased detail Settings-02 previewApp pointer")
	}
	if s.settingsPrimitives.fontScale != 120 || s.moduleSettingsPrimitives.fontScale != 100 {
		t.Fatalf("module/detail fontScale collided: detail=%.1f module=%.1f",
			s.settingsPrimitives.fontScale, s.moduleSettingsPrimitives.fontScale)
	}
}
