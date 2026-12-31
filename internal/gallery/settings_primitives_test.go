package gallery

import (
	"bytes"
	"math"
	"testing"

	"github.com/egoist/mygo/style"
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
		{"Settings-01", "settings-sections", 761, "基础设置项"},
		{"Settings-02", "settings-subnav", 762, "基础设置项"},
		{"Appearance-02", "settings-appearance", 819, "外观设置"},
	}
	for _, w := range want {
		e, ok := LookupCatalogCode(w.code)
		if !ok {
			t.Fatalf("missing catalog entry %s", w.code)
		}
		if e.key != w.id || e.NavigationGroup != "布局、浮层与设置" || e.NavigationModule != w.module {
			t.Fatalf("unexpected metadata for %s: %+v", w.code, e)
		}
	}
}

func settingsTestTheme(dark bool) *ui.Theme {
	th := theme.Theme(dark)
	th.Font = galleryfont.Family
	return th
}

func TestSettings01SectionsAndInlineResets(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var d settingsPrimitivesDemo
	th := ui.NewSignal(settingsTestTheme(true))

	tt := newGalleryTester(t, func() {
		c := ui.Current()
		ui.Watch(th.Get, func(next, _ *ui.Theme) { c.SetTheme(next) })
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background), style.Padding(20)).Children(d.renderSectionsShowcase)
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
	tt.ClickAt(btn.Bounds.Center())
	if !d.autoSave.Peek() || d.generalModifiedCount() != 1 {
		t.Fatalf("inline row reset failed: autoSave=%v count=%d", d.autoSave.Peek(), d.generalModifiedCount())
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
	tt.ClickAt(flat.Bounds.Center())
	if d.surfaceMode.Peek() != "flat" {
		t.Fatalf("expected flat mode, got %q", d.surfaceMode.Peek())
	}
	th.Set(settingsTestTheme(false))
	tt.SetLocale("zh-Hans")
	tt.Frame()
	shot(t, tt, "settings01-light-flat-zh")

	tt.SetLocale("en")
	// Repeating the rebuild action keeps the queued receipt visible.
	for range 2 {
		mustClick(t, tt, "Rebuild index")
		if !tt.HasText(galleryText("en", "settingsDemoClearCacheDone")) {
			t.Fatal("rebuild action lost the queued receipt")
		}
	}
}

func TestSettings02SubNavAndPinnedStage(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var d settingsPrimitivesDemo
	th := ui.NewSignal(settingsTestTheme(true))

	tt := newGalleryTester(t, func() {
		c := ui.Current()
		ui.Watch(th.Get, func(next, _ *ui.Theme) { c.SetTheme(next) })
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background), style.Padding(20)).Children(d.renderSubNavShowcase)
	}, 960, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	if !tt.HasText("Models & runtime") || !tt.HasText("Reasoning & sampling") || !tt.HasText("Connection & retries") {
		t.Fatalf("missing Settings-02 initial tab copy: %v", tt.Texts())
	}
	// ContextSlot interactive profile toggle beside PageHeader title.
	mustClick(t, tt, "Default profile · Connected")
	if !d.altProfile.Peek() || !tt.HasText("Private gateway · Isolated") {
		t.Fatalf("Settings-02 ContextSlot switcher did not toggle profile: alt=%v texts=%v", d.altProfile.Peek(), tt.Texts())
	}
	// Pin nav toggle engages bounded SubNavLayout viewport.
	mustClick(t, tt, "Pin nav")
	if !d.pinSubNav.Peek() || !tt.HasText("Nav pinned") {
		t.Fatalf("Settings-02 Pin nav toggle failed: pin=%v texts=%v", d.pinSubNav.Peek(), tt.Texts())
	}
	mustClick(t, tt, "Nav pinned")
	shot(t, tt, "settings02-dark-vertical-models")

	// Switch to Appearance tab -> PinnedStage starts pinned.
	tab, ok := tt.AccessByRole(ui.RoleTab, "Appearance")
	if !ok {
		t.Fatal("missing Appearance subnav tab")
	}
	tt.ClickAt(tab.Bounds.Center())
	if d.activeTab.Peek() != "appearance" || !d.pinnedPreview.Peek() {
		t.Fatalf("expected appearance tab with pinned preview, tab=%q pinned=%v", d.activeTab.Peek(), d.pinnedPreview.Peek())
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
	tt.Press(ui.Point{X: startX, Y: sy}, 0)
	made := tt.Stats().Made
	tt.MoveTo(ui.Point{X: dragX, Y: sy})
	if n := tt.Stats().Made - made; n != 0 {
		t.Fatalf("font scale preview created %d nodes during drag", n)
	}
	if d.fontScale.Peek() != 100 || d.appearanceModifiedCount() != 0 {
		t.Fatalf("dragging Font scale committed early: committed=%g modified=%d", d.fontScale.Peek(), d.appearanceModifiedCount())
	}
	if !tt.HasText("Comfortable · 115%") {
		t.Fatalf("PinnedStage preview did not update live during Font scale drag: texts=%v", tt.Texts())
	}
	tt.Release(ui.Point{X: dragX, Y: sy})
	if math.Round(d.fontScale.Peek()) != 115 || d.appearanceModifiedCount() != 1 {
		t.Fatalf("releasing Font scale did not commit: committed=%g modified=%d", d.fontScale.Peek(), d.appearanceModifiedCount())
	}
	// Reset back to default before continuing the layout checks.
	d.resetAppearance()
	tt.Frame()

	// Default unbounded flow omits the inner Unpin preview toggle to avoid nested scrolling.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Unpin preview"); ok {
		t.Fatal("default flow Settings-02 Appearance tab must not lock an inner PinnedStage viewport")
	}

	// Switch to Horizontal pills and light theme zh-Hans.
	horiz, ok := tt.AccessByRole(ui.RoleRadio, "Horizontal pills")
	if !ok {
		t.Fatal("missing Horizontal pills orientation radio")
	}
	tt.ClickAt(horiz.Bounds.Center())
	if d.subNavMode.Peek() != "horizontal" {
		t.Fatalf("expected horizontal mode, got %q", d.subNavMode.Peek())
	}
	th.Set(settingsTestTheme(false))
	tt.SetLocale("zh-Hans")
	tt.Frame()
	shot(t, tt, "settings02-light-horizontal-zh")
}

func TestSettings02PinnedNavKeepsAppearancePreviewPinned(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var d settingsPrimitivesDemo
	th := ui.NewSignal(settingsTestTheme(true))

	tt := newGalleryTester(t, func() {
		c := ui.Current()
		ui.Watch(th.Get, func(next, _ *ui.Theme) { c.SetTheme(next) })
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background), style.Padding(20)).Children(d.renderSubNavShowcase)
	}, 960, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true, AlwaysShowScrollbars: true}})
	tt.SetLocale("en")

	// Enable Nav pinned, then switch to Appearance.
	mustClick(t, tt, "Pin nav")
	if !d.pinSubNav.Peek() {
		t.Fatal("Pin nav did not engage")
	}
	tab, ok := tt.AccessByRole(ui.RoleTab, "Appearance")
	if !ok {
		t.Fatal("missing Appearance tab")
	}
	tt.ClickAt(tab.Bounds.Center())
	tt.Frame()
	if d.activeTab.Peek() != "appearance" || !d.pinnedPreview.Peek() {
		t.Fatalf("expected appearance tab with pinned preview, tab=%q pinned=%v", d.activeTab.Peek(), d.pinnedPreview.Peek())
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
	tt.Scroll(ui.Point{X: densityBefore.Bounds.X + 10, Y: densityBefore.Bounds.Y + 10}, 0, 140)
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
	if tt.Animating() || tt.Timers() != 0 {
		t.Fatal("scrolling the pinned panel started an animation or timer")
	}
	// TrackScroll publishes the offset after layout. The top fade can
	// request one repaint when the panel leaves the top.
	before := tt.Stats()
	tt.Frame()
	after := tt.Stats()
	if after.Made != before.Made || after.Measured != before.Measured || after.Arranged != before.Arranged ||
		after.Shaped != before.Shaped || after.Bindings != before.Bindings {
		t.Fatalf("pinned panel did more than repaint the fade: before=%+v after=%+v", before, after)
	}
	if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
		t.Fatal("Settings-02 did not settle after scrolling pinned appearance panel")
	}
}

func TestSettingsPrimitivesModuleStageIsolatesDetailState(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Settings-01")
	tt := newGalleryTester(t, s.View, 1280, 960, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Mutate standalone Settings-01 and Settings-02 detail state.
	s.settingsPrimitives.surfaceMode.Set("flat")
	s.settingsPrimitives.contextBudget.Set(85)
	s.RestoreBrowserLocation("#components/Settings-02")
	tt.Frame()
	tab, ok := tt.AccessByRole(ui.RoleTab, "Appearance")
	if !ok {
		t.Fatal("missing Appearance tab on standalone Settings-02")
	}
	tt.ClickAt(tab.Bounds.Center())
	tt.Frame()
	s.settingsPrimitives.fontScale.Set(120)
	tt.Frame()
	detailPreviewApp := s.settingsPrimitives.previewApp
	if detailPreviewApp == nil {
		t.Fatal("standalone Settings-02 Appearance tab did not initialize previewApp")
	}

	// Navigate to the Settings module view and verify module state is isolated from detail state.
	s.browserNavigateModule(browserModuleKey("布局、浮层与设置", "基础设置项"))
	tt.Frame()
	// Target the section while its virtualized height is still an estimate.
	s.activeContentsState().jump("Settings-02")
	tt.Frame()
	if !s.moduleSettingsPrimitives.initialized {
		t.Fatal("Settings module view did not initialize moduleSettingsPrimitives")
	}
	if s.moduleSettingsPrimitives.surfaceMode.Peek() != "grouped" || s.moduleSettingsPrimitives.contextBudget.Peek() != 60 {
		t.Fatalf("module Settings-01 inherited detail state: surface=%q budget=%.1f",
			s.moduleSettingsPrimitives.surfaceMode.Peek(), s.moduleSettingsPrimitives.contextBudget.Peek())
	}
	if s.settingsPrimitives.surfaceMode.Peek() != "flat" || s.settingsPrimitives.contextBudget.Peek() != 85 {
		t.Fatalf("entering module view mutated detail Settings-01 state: surface=%q budget=%.1f",
			s.settingsPrimitives.surfaceMode.Peek(), s.settingsPrimitives.contextBudget.Peek())
	}

	// Open the module's own Appearance tab.
	tt.Frame()
	modTab, ok := tt.AccessByRole(ui.RoleTab, "Appearance")
	if !ok || modTab.Offscreen || modTab.Bounds.W <= 0 || modTab.Bounds.H <= 0 {
		t.Fatalf("module Settings-02 Appearance tab is not visible: %+v", modTab)
	}
	tt.ClickAt(modTab.Bounds.Center())
	tt.Frame()
	if s.moduleSettingsPrimitives.activeTab.Peek() != "appearance" || s.moduleSettingsPrimitives.previewApp == nil {
		t.Fatalf("module Settings-02 did not activate its own Appearance preview: tab=%q app=%v",
			s.moduleSettingsPrimitives.activeTab.Peek(), s.moduleSettingsPrimitives.previewApp)
	}
	if s.moduleSettingsPrimitives.previewApp == detailPreviewApp {
		t.Fatal("module Settings-02 aliased detail Settings-02 previewApp pointer")
	}
	if s.settingsPrimitives.fontScale.Peek() != 120 || s.moduleSettingsPrimitives.fontScale.Peek() != 100 {
		t.Fatalf("module/detail fontScale collided: detail=%.1f module=%.1f",
			s.settingsPrimitives.fontScale.Peek(), s.moduleSettingsPrimitives.fontScale.Peek())
	}
}

func TestSettingsActionsRequireTheirOwnPrimaryPress(t *testing.T) {
	var d settingsPrimitivesDemo
	disabled := ui.NewSignal(false)
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Disabled(disabled).Children(d.renderSectionsShowcase)
	}, 900, 1280, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	mustClick(t, tt, "Apply preset edits")
	apply, ok := tt.AccessByRole(ui.RoleButton, "Apply preset edits")
	if !ok {
		t.Fatal("missing preset button")
	}
	reset, ok := tt.AccessByRole(ui.RoleButton, "Reset all")
	if !ok || reset.Disabled {
		t.Fatal("missing active reset button")
	}

	for _, secondary := range []int{1, 2} {
		tt.PressButton(apply.Bounds.Center(), 0, 1)
		tt.PressButton(reset.Bounds.Center(), secondary, 1)
		tt.ReleaseButton(reset.Bounds.Center(), 0)
		tt.ReleaseButton(reset.Bounds.Center(), secondary)
		if !tt.HasText("Reset (2)") || !tt.HasText("Reset (1)") {
			t.Fatalf("button %d transferred the reset action", secondary)
		}
	}
	tt.Press(reset.Bounds.Center(), 0)
	disabled.Set(true)
	tt.Release(reset.Bounds.Center())
	if !tt.HasText("Reset (2)") || !tt.HasText("Reset (1)") {
		t.Fatal("reset ran after its parent was disabled")
	}
	disabled.Set(false)
	tt.Frame()
	if err := tt.Focus("Reset all"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	if after, ok := tt.AccessByRole(ui.RoleButton, "Reset all"); !ok || !after.Disabled || tt.HasText("Reset (2)") || tt.HasText("Reset (1)") {
		t.Fatalf("keyboard reset did not clear both sections: %v", tt.Texts())
	}
}

func TestSettingsActionCancelsPressOnFocusLoss(t *testing.T) {
	var d settingsPrimitivesDemo
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Children(d.renderSectionsShowcase)
	}, 900, 1280, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")

	mustClick(t, tt, "Apply preset edits")
	reset, ok := tt.AccessByRole(ui.RoleButton, "Reset all")
	if !ok || reset.Disabled {
		t.Fatal("missing active Reset all button")
	}

	// Pressing Reset all, moving focus away via Tab, and releasing in place must not reset.
	tt.Press(reset.Bounds.Center(), 0)
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Reset all") {
		t.Fatal("Tab did not move focus away from Reset all")
	}
	tt.Release(reset.Bounds.Center())
	if !tt.HasText("Reset (2)") || !tt.HasText("Reset (1)") {
		t.Fatal("releasing Reset all after Tab focus loss still reset settings")
	}

	// Moving focus back with Shift+Tab before release must not resurrect the canceled press.
	tt.Press(reset.Bounds.Center(), 0)
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Release(reset.Bounds.Center())
	if !tt.HasText("Reset (2)") || !tt.HasText("Reset (1)") {
		t.Fatal("refocusing Reset all before release resurrected a focus-lost press")
	}

	// Normal pointer click, Enter, and Space all still activate cleanly.
	tt.ClickAt(reset.Bounds.Center())
	if tt.HasText("Reset (2)") || tt.HasText("Reset (1)") {
		t.Fatal("normal click on Reset all failed after focus-loss cancellation")
	}

	mustClick(t, tt, "Apply preset edits")
	if err := tt.Focus("Reset all"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if tt.HasText("Reset (2)") || tt.HasText("Reset (1)") {
		t.Fatal("Enter on Reset all failed after focus-loss cancellation")
	}

	mustClick(t, tt, "Apply preset edits")
	if err := tt.Focus("Reset all"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	if tt.HasText("Reset (2)") || tt.HasText("Reset (1)") {
		t.Fatal("Space on Reset all failed after focus-loss cancellation")
	}
}

func TestSettingsSubNavReflectsEditsAndRetainsPreview(t *testing.T) {
	var d settingsPrimitivesDemo
	app := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(app)
		d.renderSubNavShowcase()
	}, 1000, 1100, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	mustClick(t, tt, "Appearance")
	mustClick(t, tt, "Compact")
	mustClick(t, tt, "High-contrast borders")
	mustClick(t, tt, "Show line numbers")
	if !tt.HasText("Compact · 100%") || !tt.HasText("Reset (3)") || tt.HasExactText("01") || !d.previewApp.Options.HighContrast {
		t.Fatalf("preview failed to reflect local settings: %v", tt.Texts())
	}
	if app.Peek().Options.HighContrast {
		t.Fatal("local preview changed the host contrast setting")
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceBlack, theme.AppearanceDark} {
		app.Set(theme.NewAppearance(theme.AppearanceOptions{Mode: mode, Typography: theme.TypographyOptions{ReadingSize: 19}}))
		tt.Frame()
		if o := d.previewApp.Options; o.Mode != mode || o.Typography.ReadingSize != 19 || !o.HighContrast {
			t.Fatalf("preview did not follow the active host: %+v", o)
		}
	}
	mustClick(t, tt, "Account")
	if !tt.HasText("Plan & region") || !tt.HasExactText("Pro") || !tt.HasExactText("US-West") {
		t.Fatalf("missing account details: %v", tt.Texts())
	}
	mustClick(t, tt, "CLI")
	mustClick(t, tt, "Auto-approve read-only scans")
	if !tt.HasText("Reset (1)") {
		t.Fatal("CLI reset count did not follow the switch")
	}
	mustClick(t, tt, "Appearance")
	if !tt.HasText("Compact · 100%") || !tt.HasText("Reset (3)") {
		t.Fatal("returning to the preview lost the appearance settings")
	}
	tt.SetLocale("zh-Hans")
	if !tt.HasText(galleryText("zh-Hans", "settingsDemoDensityCompact") + " · 100%") {
		t.Fatalf("preview label did not switch language: %v", tt.Texts())
	}
	tt.SetLocale("en")
	if !tt.HasText("Compact · 100%") {
		t.Fatal("restoring the language lost the active preview")
	}
}

func TestSettingsPreviewCancelsDragWhenWindowHides(t *testing.T) {
	var d settingsPrimitivesDemo
	tt := newGalleryTester(t, d.renderSubNavShowcase, 960, 940)
	tt.SetLocale("en")
	mustClick(t, tt, "Appearance")
	slider, ok := tt.AccessByRole(ui.RoleSlider, "Preview font scale")
	if !ok {
		t.Fatal("missing preview slider")
	}
	target := ui.Point{X: slider.Bounds.X + slider.Bounds.W*0.75, Y: slider.Bounds.Center().Y}
	tt.Press(target, 0)
	if !tt.HasText("Comfortable · 115%") || d.fontScale.Peek() != 100 {
		t.Fatalf("expected an uncommitted preview, got %v", tt.Texts())
	}
	tt.SetWindowHidden(true)
	tt.Frame()
	tt.Frame()
	if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("hidden settings preview kept scheduling work")
	}
	tt.SetWindowHidden(false)
	tt.Release(target)
	if !tt.HasText("Comfortable · 100%") || d.appearanceModifiedCount() != 0 {
		t.Fatalf("stale release changed the restored preview: %v", tt.Texts())
	}
	tt.ClickAt(target)
	if !tt.HasText("Comfortable · 115%") || !tt.HasText("Reset (1)") || d.fontScale.Peek() != 115 {
		t.Fatalf("new edit did not commit after restoring the window: %v", tt.Texts())
	}
}

func TestSettingsNonZeroPercentageSliderBoundsAndHorizontalVisibility(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}

	t.Run("settings01-budget-range-endpoints", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.ConfigureTypeface(galleryfont.Family)
		s.RestoreBrowserLocation("#components/Settings-01")
		tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

		for _, locale := range []string{"en", "zh-Hans"} {
			tt.SetLocale(locale)
			tt.Frame()

			sl, ok := tt.AccessByRole(ui.RoleSlider, galleryText(locale, "settingsDemoBudget"))
			if !ok {
				t.Fatalf("%s: missing Context summary budget slider", locale)
			}
			loRect, okLo := tt.Find("20%")
			hiRect, okHi := tt.Find("100%")
			if !okLo || !okHi {
				t.Fatalf("%s: missing non-zero percentage range endpoints on Settings-01: lo=%v hi=%v", locale, okLo, okHi)
			}
			if loRect.Y < sl.Bounds.Y+sl.Bounds.H-1 || hiRect.Y < sl.Bounds.Y+sl.Bounds.H-1 {
				t.Fatalf("%s: range endpoints should sit below slider track: slider=%+v lo=%+v hi=%+v", locale, sl.Bounds, loRect, hiRect)
			}
			if math.Abs(float64(loRect.X-sl.Bounds.X)) > 2 || math.Abs(float64((hiRect.X+hiRect.W)-(sl.Bounds.X+sl.Bounds.W))) > 2 {
				t.Fatalf("%s: range endpoints not aligned with slider edges: slider=%+v lo=%+v hi=%+v", locale, sl.Bounds, loRect, hiRect)
			}
			if math.Abs(float64(loRect.Y-hiRect.Y)) > 1 {
				t.Fatalf("%s: range endpoints not level: lo=%+v hi=%+v", locale, loRect, hiRect)
			}
		}

		// Clicking track endpoints commits the labeled 20% and 100% bounds.
		tt.SetLocale("en")
		tt.Frame()
		sl, _ := tt.AccessByRole(ui.RoleSlider, "Context summary budget")
		cy := sl.Bounds.Y + sl.Bounds.H/2
		tt.ClickAt(ui.Point{X: sl.Bounds.X + 2, Y: cy})
		if math.Round(s.settingsPrimitives.contextBudget.Peek()) != 20 {
			t.Fatalf("left endpoint click committed %g, want 20", s.settingsPrimitives.contextBudget.Peek())
		}
		tt.ClickAt(ui.Point{X: sl.Bounds.X + sl.Bounds.W - 2, Y: cy})
		if math.Round(s.settingsPrimitives.contextBudget.Peek()) != 100 {
			t.Fatalf("right endpoint click committed %g, want 100", s.settingsPrimitives.contextBudget.Peek())
		}
	})

	t.Run("settings02-horizontal-pills-first-screen-and-font-scale-endpoints", func(t *testing.T) {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			s := New()
			s.ComponentsOnly = true
			s.ConfigureTypeface(galleryfont.Family)
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
			s.RestoreBrowserLocation("#components/Settings-02")
			tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			tab, ok := tt.AccessByRole(ui.RoleTab, "Appearance")
			if !ok {
				t.Fatalf("mode %v: missing Appearance tab", mode)
			}
			tt.ClickAt(tab.Bounds.Center())
			tt.Frame()

			horiz, ok := tt.AccessByRole(ui.RoleRadio, "Horizontal pills")
			if !ok {
				t.Fatalf("mode %v: missing Horizontal pills radio", mode)
			}
			tt.ClickAt(horiz.Bounds.Center())
			tt.Frame()
			selected, ok := tt.AccessByRole(ui.RoleRadio, "Horizontal pills")
			if !ok || !selected.Checked || !selected.Focused || s.settingsPrimitives.subNavMode.Peek() != "horizontal" {
				t.Fatalf("orientation did not switch in place: %+v", selected)
			}

			for _, locale := range []string{"en", "zh-Hans"} {
				tt.SetLocale(locale)
				tt.Frame()

				sl, ok := tt.AccessByRole(ui.RoleSlider, galleryText(locale, "settingsDemoFontScale"))
				if !ok {
					t.Fatalf("mode %v (%s): missing Preview font scale slider", mode, locale)
				}
				loRect, okLo := tt.Find("85%")
				hiRect, okHi := tt.Find("125%")
				if !okLo || !okHi {
					t.Fatalf("mode %v (%s): missing font scale endpoints: lo=%v hi=%v", mode, locale, okLo, okHi)
				}
				if loRect.Y < sl.Bounds.Y+sl.Bounds.H-1 || hiRect.Y < sl.Bounds.Y+sl.Bounds.H-1 ||
					math.Abs(float64(loRect.X-sl.Bounds.X)) > 2 ||
					math.Abs(float64((hiRect.X+hiRect.W)-(sl.Bounds.X+sl.Bounds.W))) > 2 {
					t.Fatalf("mode %v (%s): font scale endpoints misaligned: slider=%+v lo=%+v hi=%+v", mode, locale, sl.Bounds, loRect, hiRect)
				}

				lnRow, okLN := tt.AccessByRole(ui.RoleSwitch, galleryText(locale, "settingsDemoLineNumbers"))
				lnDesc, okLNDesc := tt.Find(galleryText(locale, "settingsDemoLineNumbersDesc"))
				secGroup, okGrp := tt.AccessByRole(ui.RoleGroup, galleryText(locale, "settingsDemoTabAppearance"))
				if !okLN || !okLNDesc || !okGrp {
					t.Fatalf("mode %v (%s): missing Show line numbers row or Appearance group: sw=%v desc=%v grp=%v",
						mode, locale, okLN, okLNDesc, okGrp)
				}
				if y := s.documentState().Scroll.Y(); y != 0 {
					t.Fatalf("%s: orientation change scrolled the document to %v", locale, y)
				}
				title := displayName(locale, catalogEntry(s.Code))
				if _, ok := tt.AccessByRole(ui.RoleHeading, title); !ok {
					t.Fatalf("missing document heading %q", title)
				}
				if lnRow.Offscreen || lnRow.Bounds.Y+lnRow.Bounds.H > 900 {
					t.Fatalf("mode %v (%s): Show line numbers switch fell below 1440x900: bounds=%+v offscreen=%v",
						mode, locale, lnRow.Bounds, lnRow.Offscreen)
				}
				if lnDesc.Y+lnDesc.H > 900 {
					t.Fatalf("mode %v (%s): Show line numbers description fell below 1440x900: bounds=%+v",
						mode, locale, lnDesc)
				}
				if secGroup.Bounds.Y+secGroup.Bounds.H > 900 {
					t.Fatalf("mode %v (%s): Appearance section bottom exceeded 1440x900: bounds=%+v",
						mode, locale, secGroup.Bounds)
				}
			}

			// Clicking endpoints commits the labeled 85% and 125% bounds.
			tt.SetLocale("en")
			tt.Frame()
			sl, _ := tt.AccessByRole(ui.RoleSlider, "Preview font scale")
			cy := sl.Bounds.Y + sl.Bounds.H/2
			tt.ClickAt(ui.Point{X: sl.Bounds.X + 2, Y: cy})
			if math.Round(s.settingsPrimitives.fontScale.Peek()) != 85 {
				t.Fatalf("mode %v: left font scale click committed %g, want 85", mode, s.settingsPrimitives.fontScale.Peek())
			}
			tt.ClickAt(ui.Point{X: sl.Bounds.X + sl.Bounds.W - 2, Y: cy})
			if math.Round(s.settingsPrimitives.fontScale.Peek()) != 125 {
				t.Fatalf("mode %v: right font scale click committed %g, want 125", mode, s.settingsPrimitives.fontScale.Peek())
			}

			tt.Close()
			s.Close()
		}
	})
}

func TestSettings01ContextScopeAndSimulatedDangerCopy(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			var d settingsPrimitivesDemo
			tt := newGalleryTester(t, func() {
				ui.Current().SetTheme(theme.Theme(true))
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(d.renderSectionsShowcase)
			}, 860, 1080, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(lang)

			if tt.HasExactText("Workspace · Default") || tt.HasExactText("Workspace · 默认方案") {
				t.Fatalf("%s: context pill still reads as Default state", lang)
			}
			if tt.HasExactText("Irreversible") || tt.HasExactText("不可撤销") {
				t.Fatalf("%s: danger badge still claims irreversible on local simulated flag", lang)
			}
			if !tt.HasExactText(galleryText(lang, "settingsDemoPageContext")) || !tt.HasExactText(galleryText(lang, "settingsDemoBadgeDanger")) || !tt.HasText(galleryText(lang, "settingsDemoSecDangerDesc")) {
				t.Fatalf("%s: missing updated context, simulated danger badge, or danger description", lang)
			}
		})
	}
}

func TestResetAllKeepsKeyboardInSettings(t *testing.T) {
	var d settingsPrimitivesDemo
	tt := newGalleryTester(t, d.renderSectionsShowcase, 860, 1080, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	title, ok := tt.Find("Workspace preferences")
	if !ok {
		t.Fatal("missing page title")
	}
	tt.ClickAt(title.Center())
	if tt.Focused("Workspace preferences") {
		t.Error("clicking the page title focused the header")
	}
	tt.MoveTo(ui.Point{})
	tt.Frame()
	clean := bytes.Clone(tt.Image().Pix)
	mustClick(t, tt, "Apply preset edits")
	tt.MoveTo(ui.Point{})
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Reset all") {
		t.Fatal("Tab missed Reset all")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !bytes.Equal(clean, tt.Image().Pix) {
		t.Error("Reset all left a visible focus ring on the header")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Auto-save setting changes") {
		t.Fatal("Tab left settings after Reset all")
	}
}
