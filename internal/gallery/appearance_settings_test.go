package gallery

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func clickNodeCenter(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) {
	t.Helper()
	node, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing control role=%v name=%q (texts=%v)", role, name, tt.Texts())
	}
	tt.ClickAt(node.Bounds.Center())
	tt.Frame()
}

func clickTextCenter(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	rect, ok := tt.Find(text)
	if !ok {
		t.Fatalf("missing text %q (texts=%v)", text, tt.Texts())
	}
	tt.ClickAt(rect.Center())
	tt.Frame()
}

func TestAppearanceSettings03FullControlMatrixAndLiveEffects(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.Browser.ModuleStageOnly = true
	s.RestoreBrowserLocation("#components/Appearance-02")

	var observedZoom float32
	tt := newGalleryTester(t, func() {
		s.View()
		ui.Watch(ui.Current().Zoom, func(z, _ float32) { observedZoom = z })
	}, 1180, 3600, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")
	tt.Frame()

	// Default header summary, disabled Restore defaults, and collapsed disclosures.
	if !tt.HasText("Appearance & Display") || !tt.HasText("Moon dark · Warm Charcoal · Compact · 100% · Regular · Auto FPS") {
		t.Fatalf("missing initial Appearance-02 header summary: %v", tt.Texts())
	}
	restoreBtn, ok := tt.AccessByRole(ui.RoleButton, "Restore defaults")
	if !ok || !restoreBtn.Disabled {
		t.Fatalf("Restore defaults should start disabled: ok=%v node=%+v", ok, restoreBtn)
	}
	if tt.HasText("High contrast interface") || tt.HasText("Interface base font size") || tt.HasText("Background auto-throttle") {
		t.Fatal("all three Appearance-02 disclosure rows must start collapsed")
	}
	if s.moduleAppearanceSettings.PreviewExpanded.Peek() || tt.HasText("Scan") {
		t.Fatal("Appearance-02 live preview must start collapsed")
	}

	// --- Section 1: Theme, Color & Shape ---
	// Polarity-independent Light & Dark presets.
	clickNodeCenter(t, tt, ui.RoleRadio, "Moon bright")
	if s.Appearance.Options.Mode != theme.AppearanceLight {
		t.Fatalf("mode = %v, want Light", s.Appearance.Options.Mode)
	}
	lightPresets := theme.PresetsFor(theme.AppearanceLight)
	if len(lightPresets) < 2 {
		t.Fatalf("expected at least 2 light presets, got %d", len(lightPresets))
	}
	altLight := lightPresets[1]
	clickNodeCenter(t, tt, ui.RoleRadio, foundationPresetLabel("en", altLight))
	if s.Appearance.Options.LightPreset != altLight.ID {
		t.Fatalf("light preset = %v, want %v", s.Appearance.Options.LightPreset, altLight.ID)
	}

	clickNodeCenter(t, tt, ui.RoleRadio, "Moon dark")
	darkPresets := theme.PresetsFor(theme.AppearanceDark)
	if len(darkPresets) < 2 {
		t.Fatalf("expected at least 2 dark presets, got %d", len(darkPresets))
	}
	altDark := darkPresets[1]
	clickNodeCenter(t, tt, ui.RoleRadio, foundationPresetLabel("en", altDark))
	if s.Appearance.Options.DarkPreset != altDark.ID {
		t.Fatalf("dark preset = %v, want %v", s.Appearance.Options.DarkPreset, altDark.ID)
	}

	// Returning to Light preserves the chosen Light preset.
	clickNodeCenter(t, tt, ui.RoleRadio, "Moon bright")
	if s.Appearance.Options.LightPreset != altLight.ID || s.Appearance.Options.DarkPreset != altDark.ID {
		t.Fatalf("presets did not remain polarity-independent: light=%v dark=%v",
			s.Appearance.Options.LightPreset, s.Appearance.Options.DarkPreset)
	}

	// Pure Black OLED locks Preset cards and Floating Panel Material with clear helper notices.
	clickNodeCenter(t, tt, ui.RoleRadio, "Translucent")
	if s.Appearance.Options.PanelMaterial != theme.PanelTranslucent {
		t.Fatalf("material = %v, want Translucent", s.Appearance.Options.PanelMaterial)
	}
	clickNodeCenter(t, tt, ui.RoleRadio, "Pure Black OLED")
	if s.Appearance.Options.Mode != theme.AppearanceBlack {
		t.Fatalf("mode = %v, want Black", s.Appearance.Options.Mode)
	}
	if !tt.HasText("Pure Black OLED uses its own bespoke palette instead of light or dark presets.") {
		t.Fatal("missing OLED preset explanation notice")
	}
	if !tt.HasText("Pure Black OLED locks floating panels to solid to preserve true black surfaces and crisp borders.") {
		t.Fatal("missing OLED material lock notice")
	}
	if translucentRadio, ok := tt.AccessByRole(ui.RoleRadio, "Translucent"); !ok || !translucentRadio.Disabled {
		t.Fatalf("Translucent radio should be disabled in OLED: ok=%v node=%+v", ok, translucentRadio)
	}
	if presetRadio, ok := tt.AccessByRole(ui.RoleRadio, foundationPresetLabel("en", altDark)); ok {
		t.Fatalf("OLED mode must not render dark preset radio cards: %+v", presetRadio)
	}

	// Return to Dark for accent, tint, radius, and contrast checks.
	clickNodeCenter(t, tt, ui.RoleRadio, "Moon dark")

	// Primary accent swatch selection and reset to Preset (via button.ToggleButton).
	clickNodeCenter(t, tt, ui.RoleToggleButton, "Primary accent · "+foundationCopy("en", "AccentCobalt"))
	if s.Appearance.Options.Accent.A == 0 {
		t.Fatal("clicking curated accent swatch did not set custom accent")
	}
	clickNodeCenter(t, tt, ui.RoleToggleButton, foundationCopy("en", "AccentDefault"))
	if s.Appearance.Options.Accent.A != 0 {
		t.Fatalf("clicking Preset toggle did not clear accent: %+v", s.Appearance.Options.Accent)
	}

	// Global TintRow: default "Default 40%", drag previews live without early commit, release commits, reset clears.
	if !tt.HasText("Default 40%") {
		t.Fatalf("expected global TintRow Default 40%% readout: %v", tt.Texts())
	}
	tintSlider, ok := tt.AccessByRole(ui.RoleSlider, "Interface color tint")
	if !ok {
		t.Fatal("missing Interface color tint slider")
	}
	ty := tintSlider.Bounds.Y + tintSlider.Bounds.H/2
	startX := tintSlider.Bounds.X + tintSlider.Bounds.W*0.40
	dragX := tintSlider.Bounds.X + tintSlider.Bounds.W*0.80
	tt.Press(ui.Point{X: startX, Y: ty}, 0)
	tt.MoveTo(ui.Point{X: dragX, Y: ty})
	tt.Frame()
	if s.appearanceTint.IsSet() {
		t.Fatalf("dragging global TintRow committed early: %+v", s.appearanceTint)
	}
	if s.Appearance.Tokens().DefaultTint.Percent(theme.DefaultTintAmount) < 70 {
		t.Fatalf("global TintRow drag did not live-preview appearance tokens: %v", s.Appearance.Tokens().DefaultTint)
	}
	tt.Release(ui.Point{X: dragX, Y: ty})
	tt.Frame()
	if !s.appearanceTint.IsSet() || s.appearanceTint.Percent(theme.DefaultTintAmount) < 75 {
		t.Fatalf("releasing global TintRow did not commit tint: %+v", s.appearanceTint)
	}
	// Downstream component using unset theme.Tint follows the new global DefaultTint.
	if got := s.Appearance.Tokens().DefaultTint.Percent(theme.DefaultTintAmount); math.Abs(float64(got-80)) > 6 {
		t.Fatalf("adopted global DefaultTint = %.1f%%, want ~80%%", got)
	}

	// Corner Radius.
	clickNodeCenter(t, tt, ui.RoleRadio, "Soft")
	if s.Appearance.Options.Radius != theme.RadiusSoft {
		t.Fatalf("radius = %v, want Soft", s.Appearance.Options.Radius)
	}

	// Expand Contrast & Code Syntax disclosure.
	clickTextCenter(t, tt, "Contrast & code syntax")
	clickNodeCenter(t, tt, ui.RoleSwitch, "High contrast interface")
	clickNodeCenter(t, tt, ui.RoleSwitch, "High contrast diff")
	if !s.Appearance.Options.HighContrast || !s.Appearance.Options.HighContrastDiff {
		t.Fatalf("contrast switches did not apply: hc=%v hcdiff=%v",
			s.Appearance.Options.HighContrast, s.Appearance.Options.HighContrastDiff)
	}
	// Code syntax theme picker displays "Follow UI theme" by default (non-empty option ID),
	// switches to an explicit preset, and switches cleanly back to "Follow UI theme".
	codePickerGrp, ok := tt.AccessByRole(ui.RoleGroup, "Code syntax theme")
	if !ok {
		t.Fatal("missing Code syntax theme picker group")
	}
	if !tt.HasText("Follow UI theme") {
		t.Fatal("Code syntax theme picker should display Follow UI theme by default")
	}
	tt.ClickAt(ui.Point{X: codePickerGrp.Bounds.X + codePickerGrp.Bounds.W - 14, Y: codePickerGrp.Bounds.Y + codePickerGrp.Bounds.H/2})
	tt.Frame()
	clickNodeCenter(t, tt, ui.RoleListItem, "GitHub")
	if s.codeStyle != codeblock.CodeStyleGitHub || !tt.HasText("GitHub") {
		t.Fatalf("code style did not update to GitHub via picker: %v", s.codeStyle)
	}
	codePickerGrp, _ = tt.AccessByRole(ui.RoleGroup, "Code syntax theme")
	tt.ClickAt(ui.Point{X: codePickerGrp.Bounds.X + codePickerGrp.Bounds.W - 14, Y: codePickerGrp.Bounds.Y + codePickerGrp.Bounds.H/2})
	tt.Frame()
	clickNodeCenter(t, tt, ui.RoleListItem, "Follow UI theme")
	if s.codeStyle != codeblock.CodeStyleAuto {
		t.Fatalf("selecting Follow UI theme from picker did not restore CodeStyleAuto: got %q", s.codeStyle)
	}
	// Select GitHub again so Restore defaults tests resetting non-default code style too.
	codePickerGrp, _ = tt.AccessByRole(ui.RoleGroup, "Code syntax theme")
	tt.ClickAt(ui.Point{X: codePickerGrp.Bounds.X + codePickerGrp.Bounds.W - 14, Y: codePickerGrp.Bounds.Y + codePickerGrp.Bounds.H/2})
	tt.Frame()
	clickNodeCenter(t, tt, ui.RoleListItem, "GitHub")
	if s.codeStyle != codeblock.CodeStyleGitHub {
		t.Fatalf("re-selecting GitHub failed: %q", s.codeStyle)
	}

	// --- Section 2: Zoom, Layout & Typography ---
	clickNodeCenter(t, tt, ui.RoleRadio, "125%")
	tt.Frame()
	if math.Abs(float64(observedZoom-1.25)) > 0.001 {
		t.Fatalf("zoom after clicking 125%% = %.2f, want 1.25", observedZoom)
	}
	// Keyboard shortcuts step zoom and reset cleanly.
	tt.Key(ui.Cmd, ui.KeyEqual)
	tt.Frame()
	tt.Frame()
	if math.Abs(float64(observedZoom-1.50)) > 0.001 {
		t.Fatalf("zoom after Cmd+= = %.2f, want 1.50", observedZoom)
	}
	tt.Key(ui.Cmd, ui.KeyMinus)
	tt.Frame()
	tt.Frame()
	if math.Abs(float64(observedZoom-1.25)) > 0.001 {
		t.Fatalf("zoom after Cmd+- = %.2f, want 1.25", observedZoom)
	}
	tt.Key(ui.Cmd, ui.Key0)
	tt.Frame()
	tt.Frame()
	if math.Abs(float64(observedZoom-1.00)) > 0.001 {
		t.Fatalf("zoom after Cmd+0 = %.2f, want 1.00", observedZoom)
	}

	// Conversation reading width.
	clickNodeCenter(t, tt, ui.RoleRadio, "Wide (960)")
	if s.effectiveReadingWidth() != "wide" || s.Composers.ConversationForm.stageWidthKey != "expanded" {
		t.Fatalf("reading width did not sync: rw=%q stage=%q", s.readingWidth, s.Composers.ConversationForm.stageWidthKey)
	}
	clickNodeCenter(t, tt, ui.RoleRadio, "Full")
	if s.effectiveReadingWidth() != "full" || s.Composers.ConversationForm.stageWidthKey != "full" {
		t.Fatalf("Full reading width did not sync: rw=%q stage=%q", s.readingWidth, s.Composers.ConversationForm.stageWidthKey)
	}

	// Reading Font Size slider + explicit Follow UI (16) reset chip.
	followChip, ok := tt.AccessByRole(ui.RoleButton, "Follow UI (16)")
	if !ok || !followChip.Disabled {
		t.Fatalf("Follow UI (16) chip should start disabled while tracking BaseSize+2: ok=%v node=%+v", ok, followChip)
	}
	readSlider, ok := tt.AccessByRole(ui.RoleSlider, "Reading font size")
	if !ok {
		t.Fatal("missing Reading font size slider")
	}
	tt.ClickAt(ui.Point{X: readSlider.Bounds.X + readSlider.Bounds.W*0.75, Y: readSlider.Bounds.Y + readSlider.Bounds.H/2})
	tt.Frame()
	if s.Appearance.Options.Typography.ReadingSize <= 16 {
		t.Fatalf("clicking Reading font size slider did not set explicit reading size: %.1f", s.Appearance.Options.Typography.ReadingSize)
	}
	followChip, ok = tt.AccessByRole(ui.RoleButton, "Follow UI (16)")
	if !ok || followChip.Disabled {
		t.Fatalf("Follow UI (16) chip should enable after manual reading size edit: ok=%v node=%+v", ok, followChip)
	}
	tt.ClickAt(followChip.Bounds.Center())
	tt.Frame()
	if s.Appearance.Options.Typography.ReadingSize != 0 {
		t.Fatalf("Follow UI chip did not reset ReadingSize to 0: %.1f", s.Appearance.Options.Typography.ReadingSize)
	}

	// Expand Advanced Typography: change BaseSize to 16 -> ReadingSize automatically tracks to 18!
	clickTextCenter(t, tt, "Advanced typography")
	clickNodeCenter(t, tt, ui.RoleRadio, "16")
	if s.Appearance.Tokens().Typography.Body != 16 || s.Appearance.Tokens().Typography.ReadingSize != 18 {
		t.Fatalf("BaseSize=16 did not update ReadingSize=18 when tracking: body=%.1f reading=%.1f",
			s.Appearance.Tokens().Typography.Body, s.Appearance.Tokens().Typography.ReadingSize)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Follow UI (18)"); !ok {
		t.Fatal("Follow UI chip did not update dynamically to Follow UI (18)")
	}

	// Interface font & monospace font choices preserve CJK fallback.
	s.setTypographyOptions(func(ty *theme.TypographyOptions) {
		ty.UIFont = "Inter"
		ty.MonoFont = "JetBrains Mono"
		ty.ReadingFont = "Georgia, serif"
	})
	tt.Frame()
	tok := s.Appearance.Tokens()
	if !strings.HasPrefix(tok.Typography.UIFont, "Inter") || !strings.Contains(tok.Typography.UIFont, ",") {
		t.Fatalf("UIFont lost prefix or CJK fallback: %q", tok.Typography.UIFont)
	}
	if !strings.HasPrefix(tok.Typography.MonoFont, "JetBrains Mono") {
		t.Fatalf("MonoFont did not update: %q", tok.Typography.MonoFont)
	}
	if !strings.HasPrefix(tok.Typography.ReadingFont, "Georgia") {
		t.Fatalf("ReadingFont did not update: %q", tok.Typography.ReadingFont)
	}

	// --- Section 3: Motion & Interaction ---
	// Uncapped (Auto) MUST be the first segment before 120/60/30 FPS.
	fpsAuto, okA := tt.AccessByRole(ui.RoleRadio, "Uncapped (Auto)")
	fps120, ok120 := tt.AccessByRole(ui.RoleRadio, "120 FPS")
	fps60, ok60 := tt.AccessByRole(ui.RoleRadio, "60 FPS")
	fps30, ok30 := tt.AccessByRole(ui.RoleRadio, "30 FPS")
	if !okA || !ok120 || !ok60 || !ok30 {
		t.Fatalf("missing FPS cap segments: auto=%v 120=%v 60=%v 30=%v", okA, ok120, ok60, ok30)
	}
	if !fpsAuto.Checked || !(fpsAuto.Bounds.X < fps120.Bounds.X && fps120.Bounds.X < fps60.Bounds.X && fps60.Bounds.X < fps30.Bounds.X) {
		t.Fatalf("Uncapped (Auto) must lead FPS segments in order: auto=%+v 120=%+v 60=%+v 30=%+v",
			fpsAuto, fps120, fps60, fps30)
	}
	clickNodeCenter(t, tt, ui.RoleRadio, "60 FPS")
	if s.motionPolicy.MaxFPS != motion.FPS60 {
		t.Fatalf("MaxFPS = %v, want 60", s.motionPolicy.MaxFPS)
	}

	tintBeforeMotion := s.Appearance.Tokens().DefaultTint
	clickNodeCenter(t, tt, ui.RoleSwitch, "Reduce motion")
	if !s.motionPolicy.ReduceMotion {
		t.Fatal("Reduce motion switch did not enable motionPolicy.ReduceMotion")
	}
	if s.Appearance.Tokens().DefaultTint != tintBeforeMotion {
		t.Fatal("toggling Reduce motion must not alter color tint")
	}

	// Background saving & hover rhythm disclosure.
	clickTextCenter(t, tt, "Background saving & hover rhythm")
	bgThrottle, ok := tt.AccessByRole(ui.RoleSwitch, "Background auto-throttle")
	if !ok || !bgThrottle.Checked {
		t.Fatalf("Background auto-throttle should default ON: ok=%v node=%+v", ok, bgThrottle)
	}
	clickNodeCenter(t, tt, ui.RoleSwitch, "Background auto-throttle")
	if !s.motionPolicy.NoBackgroundThrottle {
		t.Fatal("turning off Background auto-throttle did not set NoBackgroundThrottle")
	}
	oldTheme := s.Appearance.Theme
	clickNodeCenter(t, tt, ui.RoleRadio, "Brisk (300 ms)")
	if s.Appearance.Theme == oldTheme || oldTheme.TooltipDelay != 0 {
		t.Fatalf("changing tooltip delay overwrote the previous theme: %v", oldTheme.TooltipDelay)
	}
	if s.Appearance.Theme.TooltipDelay != 300*time.Millisecond {
		t.Fatalf("TooltipDelay = %v, want 300ms", s.Appearance.Theme.TooltipDelay)
	}
	clickNodeCenter(t, tt, ui.RoleRadio, "Calm (1000 ms)")
	if s.Appearance.Theme.TooltipDelay != 1000*time.Millisecond {
		t.Fatalf("TooltipDelay = %v, want 1000ms", s.Appearance.Theme.TooltipDelay)
	}

	// Restore defaults button is active and restores every control cleanly.
	restoreBtn, ok = tt.AccessByRole(ui.RoleButton, "Restore defaults")
	if !ok || restoreBtn.Disabled {
		t.Fatalf("Restore defaults should be enabled after edits: ok=%v node=%+v", ok, restoreBtn)
	}
	tt.ClickAt(restoreBtn.Bounds.Center())
	tt.Frame()

	opts := s.currentAppearanceOptions()
	if opts.Mode != theme.AppearanceDark || opts.LightPreset != theme.PresetMoon || opts.DarkPreset != theme.PresetMoon ||
		opts.Accent.A != 0 || s.appearanceTint.IsSet() || opts.Radius != theme.RadiusCompact ||
		opts.PanelMaterial != theme.PanelSolid || opts.HighContrast || opts.HighContrastDiff ||
		s.codeStyle != codeblock.CodeStyleAuto || s.effectiveZoom() != 1 || s.effectiveReadingWidth() != "regular" ||
		opts.Typography.BaseSize != 0 || opts.Typography.ReadingSize != 0 || opts.Typography.UIFont != "" ||
		opts.Typography.MonoFont != "" || opts.Typography.ReadingFont != "" ||
		s.motionPolicy != (motion.Policy{}) || s.tooltipDelay != 0 {
		t.Fatalf("Restore defaults left modified state: opts=%+v tint=%+v code=%v zoom=%.2f rw=%q motion=%+v delay=%v",
			opts, s.appearanceTint, s.codeStyle, s.effectiveZoom(), s.effectiveReadingWidth(), s.motionPolicy, s.tooltipDelay)
	}
	if restoreBtn, ok := tt.AccessByRole(ui.RoleButton, "Restore defaults"); !ok || !restoreBtn.Disabled {
		t.Fatalf("Restore defaults should return to disabled after reset: ok=%v node=%+v", ok, restoreBtn)
	}
}

func TestAppearanceSettings03ReduceTransparencyLockTopBarJumpAndNarrowLayout(t *testing.T) {
	// 1. OS ReduceTransparency auto-locks Floating Panel Material to Solid with notice.
	t.Run("os-reduce-transparency-lock", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.Browser.ModuleStageOnly = true
		s.RestoreBrowserLocation("#components/Appearance-02")
		tt := newGalleryTester(t, s.View, 1100, 1800, ui.TesterOptions{
			Preferences: ui.Preferences{ReduceMotion: true, ReduceTransparency: true},
		})
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("System Reduce Transparency is active; floating panels stay solid.") {
			t.Fatal("missing OS Reduce Transparency notice")
		}
		if tr, ok := tt.AccessByRole(ui.RoleRadio, "Translucent"); !ok || !tr.Disabled {
			t.Fatalf("Translucent segment should be disabled under OS ReduceTransparency: ok=%v node=%+v", ok, tr)
		}
	})

	// 2. Top-bar Appearance & Display button opens a full-height right-side Drawer hosting SettingsPanel (single scroll, live theme mutation, Escape & scrim close), while Appearance-02 stays in the catalog with its PinnedStage.
	t.Run("top-bar-appearance-drawer-and-settings03-stage", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Settings-01")
		tt := newGalleryTester(t, s.View, 1360, 900, ui.TesterOptions{
			Preferences: ui.Preferences{ReduceMotion: true},
		})
		tt.SetLocale("en")
		tt.Frame()

		// Open Appearance Drawer without leaving Settings-01.
		clickNodeCenter(t, tt, ui.RoleButton, "Appearance & Display")
		if !s.Browser.AppearanceDrawerOpen {
			t.Fatal("top-bar Appearance button did not open Appearance Drawer")
		}
		if got := catalogEntry(s.Code).Code; got != "Settings-01" {
			t.Fatalf("opening Appearance Drawer unexpectedly navigated away to %q", got)
		}
		dlg, ok := tt.AccessByRole(ui.RoleDialog, "Appearance & Display")
		if !ok {
			t.Fatal("missing Appearance & Display right drawer dialog")
		}
		if dlg.Bounds.W < 664 || dlg.Bounds.W > 680 || dlg.Bounds.H < 898 || dlg.Bounds.X+dlg.Bounds.W < 1358 {
			t.Fatalf("unexpected right drawer geometry at 1360x900: %+v", dlg.Bounds)
		}
		// All 3 Mode cards sit on a single 3-up row and all 4 Dark Preset cards sit on a single 4-up row.
		modeNames := []string{"Moon bright", "Moon dark", "Pure Black OLED"}
		var modeRowY float32
		for i, name := range modeNames {
			node, ok := tt.AccessByRole(ui.RoleRadio, name)
			if !ok {
				t.Fatalf("missing mode radio %q in Appearance Drawer", name)
			}
			if i == 0 {
				modeRowY = node.Bounds.Y
			} else if math.Abs(float64(node.Bounds.Y-modeRowY)) > 2 {
				t.Fatalf("mode card %q wrapped to Y=%.1f (row 0 Y=%.1f)", name, node.Bounds.Y, modeRowY)
			}
		}
		darkPresets := theme.PresetsFor(theme.AppearanceDark)
		var presetRowY float32
		for i, info := range darkPresets {
			label := foundationPresetLabel("en", info)
			node, ok := tt.AccessByRole(ui.RoleRadio, label)
			if !ok {
				t.Fatalf("missing dark preset radio %q in Appearance Drawer", label)
			}
			if i == 0 {
				presetRowY = node.Bounds.Y
			} else if math.Abs(float64(node.Bounds.Y-presetRowY)) > 2 {
				t.Fatalf("preset card %q wrapped to Y=%.1f (row 0 Y=%.1f)", label, node.Bounds.Y, presetRowY)
			}
		}
		// Drawer hides the live workbench preview and owns the single scroll container.
		if _, ok := tt.AccessByRole(ui.RoleButton, "Show"); ok {
			t.Fatal("Appearance Drawer should pass HidePreview: true to SettingsPanel")
		}
		if s.drawerAppearanceSettings.PreviewScroll.MaxY() != 0 {
			t.Fatalf("SettingsPanel inside Drawer created a nested scroll container: MaxY=%g", s.drawerAppearanceSettings.PreviewScroll.MaxY())
		}
		if s.Browser.AppearanceDrawerScroll.MaxY() <= 0 {
			t.Fatalf("Appearance Drawer body did not own scrollable height: MaxY=%g", s.Browser.AppearanceDrawerScroll.MaxY())
		}

		// Live theme mutation inside the Drawer updates s.Appearance immediately.
		clickNodeCenter(t, tt, ui.RoleRadio, "Moon bright")
		if theme.ModeOf(s.Appearance.Theme) != theme.AppearanceLight {
			t.Fatalf("drawer mode switch did not update s.Appearance: got %v", theme.ModeOf(s.Appearance.Theme))
		}
		// Clicking Restore defaults in drawer footer resets theme back to Dark.
		clickNodeCenter(t, tt, ui.RoleButton, "Restore defaults")
		if theme.ModeOf(s.Appearance.Theme) != theme.AppearanceDark {
			t.Fatalf("drawer Restore defaults did not reset mode to Dark: got %v", theme.ModeOf(s.Appearance.Theme))
		}

		// Escape closes the drawer cleanly.
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if s.Browser.AppearanceDrawerOpen {
			t.Fatal("Escape did not close Appearance Drawer")
		}

		// Reopen and verify clicking the subtle scrim on the left closes the drawer cleanly.
		clickNodeCenter(t, tt, ui.RoleButton, "Appearance & Display")
		if !s.Browser.AppearanceDrawerOpen {
			t.Fatal("could not reopen Appearance Drawer")
		}
		reopenedDlg, ok := tt.AccessByRole(ui.RoleDialog, "Appearance & Display")
		if !ok || reopenedDlg.Bounds.X <= 0 {
			t.Fatalf("reopened Appearance Drawer missing expected left scrim: ok=%v bounds=%+v", ok, reopenedDlg.Bounds)
		}
		tt.ClickAt(ui.Point{X: reopenedDlg.Bounds.X / 2, Y: reopenedDlg.Bounds.Center().Y})
		tt.Frame()
		if s.Browser.AppearanceDrawerOpen {
			t.Fatal("clicking subtle scrim did not close Appearance Drawer")
		}

		// Appearance-02 remains directly accessible in the component catalog with PinnedStage Show/Hide.
		s.RestoreBrowserLocation("#components/Appearance-02")
		tt.Frame()
		if got := catalogEntry(s.Code).Code; got != "Appearance-02" {
			t.Fatalf("Appearance-02 route navigated to %q, want Appearance-02", got)
		}
		if !s.appearanceSettings.PreviewPinned.Peek() {
			t.Fatal("Appearance-02 PinnedStage should start pinned")
		}
		if s.appearanceSettings.PreviewExpanded.Peek() || tt.HasText("Scan") {
			t.Fatal("Appearance-02 live preview should start collapsed")
		}
		// Show expands live workbench preview in unbounded page flow (no nested inner pin/scroll); Hide collapses it back.
		clickNodeCenter(t, tt, ui.RoleButton, "Show")
		if !s.appearanceSettings.PreviewExpanded.Peek() || !tt.HasText("Scan") || !tt.HasExactText("Home") {
			t.Fatal("Show button did not expand live workbench preview")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Unpin preview"); ok {
			t.Fatal("Appearance-02 gallery document page must not lock an inner PinnedStage viewport")
		}
		clickNodeCenter(t, tt, ui.RoleButton, "Hide")
		if s.appearanceSettings.PreviewExpanded.Peek() || tt.HasText("Scan") {
			t.Fatal("Hide button did not collapse live workbench preview")
		}
	})

	// 3. Narrow phone viewport renders cleanly in both locales with no negative sizes or horizontal overflow.
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run("narrow-390-"+locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.Browser.ModuleStageOnly = true
			s.RestoreBrowserLocation("#components/Appearance-02")
			tt := newGalleryTester(t, s.View, 390, 2600, ui.TesterOptions{
				Preferences: ui.Preferences{ReduceMotion: true},
			})
			tt.SetLocale(locale)
			tt.Frame()

			for _, node := range tt.AccessAll() {
				if node.Bounds.W < 0 || node.Bounds.H < 0 {
					t.Fatalf("negative bounds at 390px (%s): %+v", locale, node)
				}
				if node.Bounds.W > 0 && node.Bounds.X+node.Bounds.W > 392 {
					t.Fatalf("control overflowed 390px viewport (%s): %+v", locale, node)
				}
			}
		})
	}
}

func TestConversationFlushReadingWidthRegularWideFull(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-07")
	tt := newGalleryTester(t, s.View, 1440, 960, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")
	tt.Frame()

	// Open the full original-size conversation view and inspect the bottom-most visible exchange.
	clickOriginalSize(t, tt, "Original-size preview")
	tt.Frame()

	assistantReply := galleryText("en", "composerConversationHistory8Response")
	userRequest := galleryText("en", "composerConversationHistory8Request")

	measure := func(mode string) (comp, asst, user ui.Rect) {
		t.Helper()
		var ok bool
		comp, ok = tt.Find("Message composer")
		if !ok {
			t.Fatalf("%s: missing Message composer", mode)
		}
		asst, ok = tt.Find(assistantReply)
		if !ok {
			t.Fatalf("%s: missing assistant reply text", mode)
		}
		user, ok = tt.Find(userRequest)
		if !ok {
			t.Fatalf("%s: missing user request text", mode)
		}
		return comp, asst, user
	}

	// 1. Regular (680): assistant prose aligns flush with composer; user bubble <= 640.
	compReg, asstReg, userReg := measure("Regular")
	if compReg.W < 620 || compReg.W > theme.ReadingWidthRegular+2 {
		t.Fatalf("Regular composer width = %.1f, want ~680", compReg.W)
	}
	if math.Abs(float64(asstReg.X-compReg.X)) > 20 {
		t.Fatalf("Regular unframed assistant text not flush with composer left edge: asst.X=%.1f comp.X=%.1f", asstReg.X, compReg.X)
	}
	if userReg.W > theme.UserBubbleRegularMaxWidth+2 {
		t.Fatalf("Regular user bubble width %.1f exceeded UserBubbleRegularMaxWidth (%.0f)", userReg.W, theme.UserBubbleRegularMaxWidth)
	}

	// 2. Expanded (Wide 960): both composer and assistant expand to ~960; user bubble <= 760.
	clickOriginalSize(t, tt, "Expanded")
	tt.Frame()
	compWide, asstWide, userWide := measure("Wide")
	if compWide.W < 900 || compWide.W > theme.ReadingWidthWide+2 {
		t.Fatalf("Wide composer width = %.1f, want ~960", compWide.W)
	}
	if math.Abs(float64(asstWide.X-compWide.X)) > 20 {
		t.Fatalf("Wide unframed assistant text not flush with composer left edge: asst.X=%.1f comp.X=%.1f", asstWide.X, compWide.X)
	}
	if asstWide.W <= asstReg.W+150 {
		t.Fatalf("Wide assistant text did not widen with 960 column: reg=%.1f wide=%.1f", asstReg.W, asstWide.W)
	}
	if userWide.W > theme.UserBubbleWideMaxWidth+2 {
		t.Fatalf("Wide user bubble width %.1f exceeded UserBubbleWideMaxWidth (%.0f)", userWide.W, theme.UserBubbleWideMaxWidth)
	}

	// 3. Full: assistant prose expands beyond 960 with 24 DIP horizontal safe padding while composer stays capped at 960 centered.
	clickOriginalSize(t, tt, "Full")
	tt.Frame()
	compFull, asstFull, _ := measure("Full")
	if compFull.W < theme.ReadingWidthWide-40 || compFull.W > theme.ReadingWidthWide+2 {
		t.Fatalf("Full mode composer width = %.1f, want near 960 cap", compFull.W)
	}
	leftMargin := compFull.X
	rightMargin := 1440 - (compFull.X + compFull.W)
	if math.Abs(float64(leftMargin-rightMargin)) > 24 {
		t.Fatalf("Full mode composer is not horizontally centered: left=%.1f right=%.1f bounds=%+v", leftMargin, rightMargin, compFull)
	}
	if asstFull.W <= compFull.W+120 {
		t.Fatalf("Full mode unframed assistant prose did not expand beyond 960 composer cap: asst=%.1f comp=%.1f", asstFull.W, compFull.W)
	}
	if asstFull.X < theme.ReadingSafePaddingX-1 {
		t.Fatalf("Full mode assistant prose violated 24 DIP safe padding: asst.X=%.1f", asstFull.X)
	}
}

func TestAppearanceSettings03GlobalCodeStyleAppliesOutsideSandbox(t *testing.T) {
	// Auto-styled CodeBlock-01 follows s.codeStyle outside Appearance-02.
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeBlock-01")
	tt := newGalleryTester(t, s.View, 1180, 900, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")
	assertStyle := func(index int, want codeblock.CodeStyle) {
		t.Helper()
		d := s.CodeBlocks.Forms[index]
		if d == nil || d.reader(index).ResolvedTheme() == nil {
			t.Fatalf("CodeBlock-%02d has no mounted reader", index+1)
		}
		got := d.reader(index).ResolvedTheme().Background
		if bg := codeblock.CodeThemeFor(s.Appearance.Theme, want).Background; got != bg {
			t.Fatalf("CodeBlock-%02d background = %v, want %v for %q", index+1, got, bg, want)
		}
	}
	assertStyle(0, codeblock.CodeStyleAuto)
	autoPixels := append([]byte(nil), tt.Image().Pix...)

	s.setCodeStyle(codeblock.CodeStyleDracula)
	tt.Frame()
	assertStyle(0, codeblock.CodeStyleDracula)
	draculaPixels := append([]byte(nil), tt.Image().Pix...)
	if bytes.Equal(autoPixels, draculaPixels) {
		t.Fatal("changing global s.codeStyle did not update auto-styled CodeBlock-01 outside Appearance-02")
	}

	// Open the explicit example with the override active. Compare the two
	// settings on this route so the sidebar reveal is outside the comparison.
	s.RestoreBrowserLocation("#components/CodeBlock-10")
	tt.Frame()
	assertStyle(9, codeblock.CodeStyleClassic)
	s.setCodeStyle(codeblock.CodeStyleAuto)
	tt.Frame()
	assertStyle(9, codeblock.CodeStyleClassic)
	explicitAuto := append([]byte(nil), tt.Image().Pix...)
	s.setCodeStyle(codeblock.CodeStyleDracula)
	tt.Frame()
	assertStyle(9, codeblock.CodeStyleClassic)
	explicitAfter := append([]byte(nil), tt.Image().Pix...)
	if !bytes.Equal(explicitAuto, explicitAfter) {
		t.Fatal("global s.codeStyle unexpectedly overrode explicit-style CodeBlock-10 demo")
	}
}

func TestReadingWidthCrossRouteSync(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.Browser.ModuleStageOnly = true
	s.RestoreBrowserLocation("#components/Appearance-02")
	tt := newGalleryTester(t, s.View, 1280, 2600, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")
	tt.Frame()

	// 1. Change reading width in Appearance-02 -> syncs standalone & module Composer-07.
	clickNodeCenter(t, tt, ui.RoleRadio, "Wide (960)")
	if s.effectiveReadingWidth() != "wide" ||
		s.Composers.ConversationForm.stageWidthKey != "expanded" ||
		s.Composers.ConversationModule.stageWidthKey != "expanded" {
		t.Fatalf("Appearance-02 Wide did not sync all conversation views: rw=%q form=%q mod=%q",
			s.readingWidth, s.Composers.ConversationForm.stageWidthKey, s.Composers.ConversationModule.stageWidthKey)
	}

	// 2. Switch to standalone Composer-07 and select Full -> syncs Appearance-02 & module view.
	s.Browser.ModuleStageOnly = false
	s.RestoreBrowserLocation("#components/Composer-07")
	tt.Frame()
	clickOriginalSize(t, tt, "Original-size preview")
	tt.Frame()
	if expRadio, ok := tt.AccessByRole(ui.RoleRadio, "Expanded"); !ok || !expRadio.Checked {
		t.Fatalf("standalone Composer-07 did not reflect Wide from Appearance-02: ok=%v node=%+v", ok, expRadio)
	}
	clickOriginalSize(t, tt, "Full")
	tt.Frame()
	if s.effectiveReadingWidth() != "full" || s.Composers.ConversationModule.stageWidthKey != "full" {
		t.Fatalf("Composer-07 Full did not sync back to global/module readingWidth: rw=%q mod=%q",
			s.readingWidth, s.Composers.ConversationModule.stageWidthKey)
	}

	// 3. Return to Appearance-02 -> Full is selected; open module Composer-07 and switch to Regular -> syncs back.
	s.Browser.OriginalSizeOpen = false
	s.Browser.ModuleStageOnly = true
	s.RestoreBrowserLocation("#components/Appearance-02")
	tt.Frame()
	if fullRadio, ok := tt.AccessByRole(ui.RoleRadio, "Full"); !ok || !fullRadio.Checked {
		t.Fatalf("Appearance-02 did not reflect Full set from Composer-07: ok=%v node=%+v", ok, fullRadio)
	}

	// Render module conversation view directly and click Regular.
	s.RestoreBrowserLocation("#components/Composer-07")
	tt.Frame()
	clickNodeCenter(t, tt, ui.RoleRadio, "Regular")
	if s.effectiveReadingWidth() != "regular" ||
		s.Composers.ConversationForm.stageWidthKey != "regular" ||
		s.Composers.ConversationModule.stageWidthKey != "regular" {
		t.Fatalf("module Composer-07 Regular did not sync global and standalone views: rw=%q form=%q mod=%q",
			s.readingWidth, s.Composers.ConversationForm.stageWidthKey, s.Composers.ConversationModule.stageWidthKey)
	}
}

func TestCustomReadingFontCrossRouteSync(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Appearance-02")

	// Render standalone Appearance-02 (ModuleStageOnly=false) with unpinned stage and scrolled to Section 2.
	s.appearanceSettings = *appearance.NewSettingsState()
	s.appearanceSettings.PreviewPinned.Set(false)
	s.appearanceSettings.AdvancedTypographyOpen.Set(true)
	s.moduleAppearanceSettings = *appearance.NewSettingsState()
	s.moduleAppearanceSettings.PreviewPinned.Set(false)
	s.moduleAppearanceSettings.AdvancedTypographyOpen.Set(true)

	tt := newGalleryTester(t, s.View, 1180, 3200, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")
	tt.Frame()
	// Scroll the bounded standalone PinnedStage body down so Dedicated reading font is within its viewport.
	if pickerGrp, ok := tt.AccessByRole(ui.RoleGroup, "Dedicated reading font"); ok {
		if pickerGrp.Bounds.Y > 600 {
			s.appearanceSettings.PreviewScroll.ScrollTo(0, pickerGrp.Bounds.Y-400)
			tt.Frame()
		}
	}

	// 1. On standalone route, pick Custom font stack and type a custom family.
	pickerGrp, ok := tt.AccessByRole(ui.RoleGroup, "Dedicated reading font")
	if !ok {
		t.Fatal("missing Dedicated reading font picker on standalone route")
	}
	tt.ClickAt(ui.Point{X: pickerGrp.Bounds.X + pickerGrp.Bounds.W - 14, Y: pickerGrp.Bounds.Y + pickerGrp.Bounds.H/2})
	tt.Frame()
	clickNodeCenter(t, tt, ui.RoleListItem, "Custom font stack")
	customInput, ok := tt.AccessByRole(ui.RoleTextField, "Custom font stack")
	if !ok {
		t.Fatal("custom reading font input did not appear on standalone route")
	}
	tt.ClickAt(customInput.Bounds.Center())
	tt.Type("Newsreader, serif")
	tt.Frame()
	if s.currentAppearanceOptions().Typography.ReadingFont != "Newsreader, serif" {
		t.Fatalf("shared ReadingFont = %q, want Newsreader, serif", s.currentAppearanceOptions().Typography.ReadingFont)
	}

	// 2. Switch to module route: verify it automatically picks up Custom font stack, then change to Serif.
	s.browserNavigateModule(browserModuleKey("布局、浮层与设置", "外观设置"))
	tt.Frame()
	if s.Mode != "module" {
		t.Fatal("Appearance module did not open")
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Custom font stack"); !ok {
		t.Fatal("module route did not synchronize Custom reading font from standalone route")
	}
	pickerGrp, _ = tt.AccessByRole(ui.RoleGroup, "Dedicated reading font")
	tt.ClickAt(ui.Point{X: pickerGrp.Bounds.X + pickerGrp.Bounds.W - 14, Y: pickerGrp.Bounds.Y + pickerGrp.Bounds.H/2})
	tt.Frame()
	clickNodeCenter(t, tt, ui.RoleListItem, "Serif reading stack")
	if s.currentAppearanceOptions().Typography.ReadingFont != "Georgia, serif" {
		t.Fatalf("shared ReadingFont after Serif = %q, want Georgia, serif", s.currentAppearanceOptions().Typography.ReadingFont)
	}

	// 3. Return to standalone route: must reflect Serif instead of stale Custom.
	s.RestoreBrowserLocation("#components/Appearance-02")
	tt.Frame()
	if _, stale := tt.AccessByRole(ui.RoleTextField, "Custom font stack"); stale {
		t.Fatal("standalone route kept stale Custom reading font input after module route switched to Serif")
	}
	if !tt.HasText("Serif reading stack") {
		t.Fatal("standalone route did not reflect Serif reading stack after cross-route change")
	}
}

func TestAppearanceSettingsReadingSizeSliderGuardsSameIntegerStep(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Appearance-02")
	s.appearanceSettings = *appearance.NewSettingsState()
	s.appearanceSettings.PreviewPinned.Set(false)

	tt := newGalleryTester(t, s.View, 1180, 3200, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")
	tt.Frame()

	readSlider, ok := tt.AccessByRole(ui.RoleSlider, "Reading font size")
	if !ok {
		t.Fatal("missing Reading font size slider")
	}
	if readSlider.Bounds.Y > 600 {
		s.appearanceSettings.PreviewScroll.ScrollTo(0, readSlider.Bounds.Y-550)
		tt.Frame()
		readSlider, _ = tt.AccessByRole(ui.RoleSlider, "Reading font size")
	}
	y := readSlider.Bounds.Y + readSlider.Bounds.H/2
	// Press at default (~16 DIP) and drag to 18 DIP (center of 12..24 range).
	startX := readSlider.Bounds.X + readSlider.Bounds.W/3
	midX := readSlider.Bounds.X + readSlider.Bounds.W*0.5
	tt.Press(ui.Point{X: startX, Y: y}, 0)
	tt.MoveTo(ui.Point{X: midX, Y: y})
	tt.Frame()
	initialStep := s.currentAppearanceOptions().Typography.ReadingSize
	if initialStep <= 0 {
		t.Fatalf("dragging Reading font size slider did not set explicit step: %.1f (bounds=%+v)", initialStep, readSlider.Bounds)
	}
	appAtStep := s.Appearance

	// Drag by 1 pixel within the same integer step: Appearance must not rebuild.
	tt.MoveTo(ui.Point{X: midX + 1, Y: y})
	tt.Frame()
	if s.currentAppearanceOptions().Typography.ReadingSize != initialStep {
		t.Fatalf("1px micro-drag changed integer step: got %.1f want %.1f",
			s.currentAppearanceOptions().Typography.ReadingSize, initialStep)
	}
	if s.Appearance != appAtStep {
		t.Fatal("same-step ReadingSize drag redundantly rebuilt s.Appearance")
	}

	// Drag to a different integer step: Appearance must update.
	farX := readSlider.Bounds.X + readSlider.Bounds.W*0.85
	tt.MoveTo(ui.Point{X: farX, Y: y})
	tt.Frame()
	if s.currentAppearanceOptions().Typography.ReadingSize == initialStep || s.Appearance == appAtStep {
		t.Fatalf("dragging to a new integer step did not update Appearance: step=%.1f",
			s.currentAppearanceOptions().Typography.ReadingSize)
	}
	tt.Release(ui.Point{X: farX, Y: y})
	tt.Frame()
}

func TestAppearanceSettingsUIFontGeistPreservesCJKFallback(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.ConfigureTypeface(galleryfont.Family)
	s.RestoreBrowserLocation("#components/Appearance-02")
	s.appearanceSettings = *appearance.NewSettingsState()
	s.appearanceSettings.PreviewPinned.Set(false)

	tt := newGalleryTester(t, s.View, 1180, 3200, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")
	tt.Frame()

	pickerGrp, ok := tt.AccessByRole(ui.RoleGroup, "Interface font")
	if !ok {
		t.Fatal("missing Interface font picker")
	}
	if pickerGrp.Bounds.Y > 600 {
		s.appearanceSettings.PreviewScroll.ScrollTo(0, pickerGrp.Bounds.Y-550)
		tt.Frame()
		pickerGrp, _ = tt.AccessByRole(ui.RoleGroup, "Interface font")
	}
	tt.ClickAt(ui.Point{X: pickerGrp.Bounds.X + pickerGrp.Bounds.W - 14, Y: pickerGrp.Bounds.Y + pickerGrp.Bounds.H/2})
	tt.Frame()
	clickNodeCenter(t, tt, ui.RoleListItem, "Geist")

	gotFont := s.Appearance.Tokens().Typography.UIFont
	if !strings.HasPrefix(gotFont, "Geist,") ||
		!strings.Contains(gotFont, "Mila UI Geist") ||
		!strings.Contains(gotFont, "Mila UI Noto Sans SC") {
		t.Fatalf("Geist UI font choice dropped bundled Geist or CJK fallback: %q", gotFont)
	}
	if !tt.HasText("Geist") {
		t.Fatalf("Interface font picker did not retain Geist label for %q", s.currentAppearanceOptions().Typography.UIFont)
	}
	if s.Appearance.Theme.Font != gotFont {
		t.Fatalf("Theme.Font = %q, want %q", s.Appearance.Theme.Font, gotFont)
	}

	// Switching back to System default clears UIFont override and restores host typeface.
	pickerGrp, _ = tt.AccessByRole(ui.RoleGroup, "Interface font")
	tt.ClickAt(ui.Point{X: pickerGrp.Bounds.X + pickerGrp.Bounds.W - 14, Y: pickerGrp.Bounds.Y + pickerGrp.Bounds.H/2})
	tt.Frame()
	clickNodeCenter(t, tt, ui.RoleListItem, "System default")
	if s.currentAppearanceOptions().Typography.UIFont != "" || s.Appearance.Theme.Font != galleryfont.Family {
		t.Fatalf("System default did not restore host typeface: uiFont=%q themeFont=%q",
			s.currentAppearanceOptions().Typography.UIFont, s.Appearance.Theme.Font)
	}
}

func TestAppearanceSettingsTypefaceUpdateRewritesRealFontChoicesAndLiveHostFont(t *testing.T) {
	const lazyHost = "Mila UI Geist, Mila UI Noto Sans SC, system-ui"
	const fullHost = "Mila UI Geist, Mila UI Noto Sans SC, system-ui, sans-serif"

	openPicker := func(t *testing.T, tt *ui.Tester, s *State) {
		t.Helper()
		pickerGrp, ok := tt.AccessByRole(ui.RoleGroup, "Interface font")
		if !ok {
			t.Fatal("missing Interface font picker")
		}
		if pickerGrp.Bounds.Y > 600 {
			s.appearanceSettings.PreviewScroll.ScrollTo(0, pickerGrp.Bounds.Y-550)
			tt.Frame()
			pickerGrp, _ = tt.AccessByRole(ui.RoleGroup, "Interface font")
		}
		tt.ClickAt(ui.Point{X: pickerGrp.Bounds.X + pickerGrp.Bounds.W - 14, Y: pickerGrp.Bounds.Y + pickerGrp.Bounds.H/2})
		tt.Frame()
	}

	t.Run("InterAndGeistRewriteOnLateTypeface", func(t *testing.T) {
		for _, tc := range []struct {
			label string
			want  string
		}{
			{"Inter", "Inter, Mila UI Noto Sans SC, system-ui, sans-serif"},
			{"Geist", "Geist, " + fullHost},
		} {
			t.Run(tc.label, func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly = true
				s.ConfigureTypeface(lazyHost)
				s.RestoreBrowserLocation("#components/Appearance-02")
				s.appearanceSettings = *appearance.NewSettingsState()
				s.appearanceSettings.PreviewPinned.Set(false)

				tt := newGalleryTester(t, s.View, 1180, 3200, ui.TesterOptions{
					Preferences: ui.Preferences{ReduceMotion: true},
				})
				tt.SetLocale("en")
				tt.Frame()

				openPicker(t, tt, s)
				clickNodeCenter(t, tt, ui.RoleListItem, tc.label)

				if !s.UpdateTypeface(fullHost) {
					t.Fatalf("UpdateTypeface skipped real %s stack %q", tc.label, s.currentAppearanceOptions().Typography.UIFont)
				}
				tt.Frame()
				if got := s.currentAppearanceOptions().Typography.UIFont; got != tc.want {
					t.Fatalf("UIFont after update = %q, want %q", got, tc.want)
				}
				if got := s.Appearance.Theme.Font; got != tc.want {
					t.Fatalf("Theme.Font after update = %q, want %q", got, tc.want)
				}
				if !tt.HasText(tc.label) {
					t.Fatalf("picker lost %s selection after UpdateTypeface", tc.label)
				}
			})
		}
	})

	t.Run("AlreadyOpenPanelReadsLiveHostUIFont", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.ConfigureTypeface(lazyHost)
		s.RestoreBrowserLocation("#components/Appearance-02")
		s.appearanceSettings = *appearance.NewSettingsState()
		s.appearanceSettings.PreviewPinned.Set(false)

		tt := newGalleryTester(t, s.View, 1180, 3200, ui.TesterOptions{
			Preferences: ui.Preferences{ReduceMotion: true},
		})
		tt.SetLocale("en")
		tt.Frame()

		// Host font upgrades while Settings panel is already mounted.
		if !s.UpdateTypeface(fullHost) {
			t.Fatal("expected UpdateTypeface to update default stack")
		}
		tt.Frame()

		openPicker(t, tt, s)
		clickNodeCenter(t, tt, ui.RoleListItem, "Inter")

		const want = "Inter, Mila UI Noto Sans SC, system-ui, sans-serif"
		if got := s.currentAppearanceOptions().Typography.UIFont; got != want {
			t.Fatalf("already-open panel wrote stale UIFont %q, want %q", got, want)
		}
	})
}

func TestAppearanceSettingsTypefaceUpdateDuringTintDragPreservesCancel(t *testing.T) {
	const lazyHost = "Mila UI Geist, Mila UI Noto Sans SC, system-ui"
	const fullHost = "Mila UI Geist, Mila UI Noto Sans SC, system-ui, sans-serif"

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.ConfigureTypeface(lazyHost)
	s.RestoreBrowserLocation("#components/Appearance-02")
	s.appearanceSettings = *appearance.NewSettingsState()
	s.appearanceSettings.PreviewPinned.Set(false)

	tt := newGalleryTester(t, s.View, 1180, 3200, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")
	tt.Frame()

	tintSlider, ok := tt.AccessByRole(ui.RoleSlider, "Interface color tint")
	if !ok {
		t.Fatal("missing Interface color tint slider")
	}
	ty := tintSlider.Bounds.Y + tintSlider.Bounds.H/2
	startX := tintSlider.Bounds.X + tintSlider.Bounds.W*0.40
	dragX := tintSlider.Bounds.X + tintSlider.Bounds.W*0.80

	tt.Press(ui.Point{X: startX, Y: ty}, 0)
	tt.MoveTo(ui.Point{X: dragX, Y: ty})
	tt.Frame()
	if s.appearanceTint.IsSet() {
		t.Fatalf("drag committed early before typeface arrival: %+v", s.appearanceTint)
	}
	if s.Appearance.Tokens().DefaultTint.Percent(theme.DefaultTintAmount) < 70 {
		t.Fatalf("drag did not preview tint: %v", s.Appearance.Tokens().DefaultTint)
	}

	beforeTheme := s.Appearance.Theme
	if !s.UpdateTypeface(fullHost) {
		t.Fatal("expected UpdateTypeface to succeed during tint drag")
	}
	tt.Frame()

	if beforeTheme.Font != lazyHost {
		t.Fatalf("UpdateTypeface mutated prior theme in place: %q", beforeTheme.Font)
	}
	if s.Appearance.Theme.Font != fullHost {
		t.Fatalf("Theme.Font = %q, want %q", s.Appearance.Theme.Font, fullHost)
	}
	if s.appearanceTint.IsSet() {
		t.Fatalf("typeface arrival committed preview tint: %+v", s.appearanceTint)
	}
	if s.Appearance.Tokens().DefaultTint.Percent(theme.DefaultTintAmount) < 70 {
		t.Fatalf("typeface arrival dropped active tint preview: %v", s.Appearance.Tokens().DefaultTint)
	}

	// Cancelling the drag must restore the original committed tint (~40%).
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: dragX, Y: ty})
	tt.Frame()

	if s.appearanceTint.IsSet() {
		t.Fatalf("cancel left committed tint set: %+v", s.appearanceTint)
	}
	if got := s.Appearance.Tokens().DefaultTint.Percent(theme.DefaultTintAmount); math.Abs(float64(got-40)) > 6 {
		t.Fatalf("cancel did not restore original tint: DefaultTint = %.1f%%, want ~40%%", got)
	}
}

func TestAppearanceDrawerRetainsScrollAfterWorkbench(t *testing.T) {
	s := New()
	s.ComponentsOnly = true
	t.Cleanup(s.Close)
	s.RestoreBrowserLocation("#components/Settings-01")
	tt := newGalleryTester(t, s.View, 1360, 800, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")
	tt.Frame()
	open := func() ui.Rect {
		t.Helper()
		clickNodeCenter(t, tt, ui.RoleButton, "Appearance & Display")
		drawer, ok := tt.AccessByRole(ui.RoleDialog, "Appearance & Display")
		if !ok || !s.Browser.AppearanceDrawerOpen {
			t.Fatal("appearance drawer did not open")
		}
		return drawer.Bounds
	}
	body := open()
	tt.Wheel(body.Center(), 0, 240, false, 0)
	tt.Advance(time.Second)
	before := s.Browser.AppearanceDrawerScroll.Y()
	if before <= 0 {
		t.Fatal("wheel did not scroll the appearance drawer")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if s.Browser.AppearanceDrawerOpen {
		t.Fatal("Escape did not close the appearance drawer")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	s.RestoreBrowserLocation("#components/Settings-01")
	tt.Frame()
	open()
	tt.Advance(time.Second)
	if after := s.Browser.AppearanceDrawerScroll.Y(); after != before {
		t.Fatalf("drawer offset changed from %g to %g after leaving and returning", before, after)
	}
}

func TestAppearanceSettings03UsesCompiledCanonicalExample(t *testing.T) {
	s := New()
	defer s.Close()
	entry, ok := LookupCatalogCode("Appearance-02")
	if !ok {
		t.Fatal("missing Appearance-02 catalog entry")
	}
	detail := entry.sections(s)
	if detail.BuildCode != nil || detail.resolveCode() != compiledExample("Appearance-02") {
		t.Fatalf("Appearance-02 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
}

func (s *State) setTypographyOptions(mutate func(*theme.TypographyOptions)) {
	s.updateAppearanceOptions(func(o *theme.AppearanceOptions) {
		mutate(&o.Typography)
	})
}
