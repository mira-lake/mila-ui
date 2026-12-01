package gallery

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func clickNodeCenter(t *testing.T, tt *ui.Tester, role ui.Role, name string) {
	t.Helper()
	node, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing control role=%v name=%q (texts=%v)", role, name, tt.Texts())
	}
	tt.ClickAt(node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2)
	tt.Frame()
}

func clickTextCenter(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	rect, ok := tt.Find(text)
	if !ok {
		t.Fatalf("missing text %q (texts=%v)", text, tt.Texts())
	}
	tt.ClickAt(rect.X+rect.W/2, rect.Y+rect.H/2)
	tt.Frame()
}

func TestAppearanceSettings03FullControlMatrixAndLiveEffects(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.Browser.ModuleStageOnly = true
	s.RestoreBrowserLocation("#components/Settings-03")

	var observedZoom float32
	tt := ui.NewTesterWith(func(c *ui.Context) {
		s.View(c)
		observedZoom = c.Zoom()
	}, 1180, 3600, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")
	tt.Frame()

	// Default header summary, disabled Restore defaults, and collapsed disclosures.
	if !tt.HasText("Appearance & Display") || !tt.HasText("Dark · Moon · Compact · 100% · Regular · Auto FPS") {
		t.Fatalf("missing initial Settings-03 header summary: %v", tt.Texts())
	}
	restoreBtn, ok := tt.AccessByRole(ui.RoleButton, "Restore defaults")
	if !ok || !restoreBtn.Disabled {
		t.Fatalf("Restore defaults should start disabled: ok=%v node=%+v", ok, restoreBtn)
	}
	if tt.HasText("High contrast interface") || tt.HasText("Interface base font size") || tt.HasText("Background auto-throttle") {
		t.Fatal("all three Settings-03 disclosure rows must start collapsed")
	}

	// --- Section 1: Theme, Color & Shape ---
	// Polarity-independent Light & Dark presets.
	clickNodeCenter(t, tt, ui.RoleRadio, "Light")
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

	clickNodeCenter(t, tt, ui.RoleRadio, "Dark")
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
	clickNodeCenter(t, tt, ui.RoleRadio, "Light")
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
	if presetRadio, ok := tt.AccessByRole(ui.RoleRadio, foundationPresetLabel("en", altDark)); !ok || !presetRadio.Disabled {
		t.Fatalf("Preset card should be disabled in OLED: ok=%v node=%+v", ok, presetRadio)
	}

	// Return to Dark for accent, tint, radius, and contrast checks.
	clickNodeCenter(t, tt, ui.RoleRadio, "Dark")

	// Primary accent swatch selection and reset to Follow preset.
	clickNodeCenter(t, tt, ui.RoleRadio, "Primary accent · "+foundationCopy("en", "AccentCobalt"))
	if s.Appearance.Options.Accent.A == 0 {
		t.Fatal("clicking curated accent swatch did not set custom accent")
	}
	clickNodeCenter(t, tt, ui.RoleRadio, foundationCopy("en", "AccentDefault"))
	if s.Appearance.Options.Accent.A != 0 {
		t.Fatalf("clicking Follow preset did not clear accent: %+v", s.Appearance.Options.Accent)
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
	tt.Press(startX, ty)
	tt.Move(dragX, ty)
	tt.Frame()
	if s.appearanceTint.IsSet() {
		t.Fatalf("dragging global TintRow committed early: %+v", s.appearanceTint)
	}
	if s.Appearance.Tokens().DefaultTint.Percent(theme.DefaultTintAmount) < 70 {
		t.Fatalf("global TintRow drag did not live-preview appearance tokens: %v", s.Appearance.Tokens().DefaultTint)
	}
	tt.Release(dragX, ty)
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
	s.setCodeStyle(codeblock.CodeStyleGitHub)
	tt.Frame()
	if s.codeStyle != codeblock.CodeStyleGitHub || !tt.HasText("GitHub") {
		t.Fatalf("code style did not update to GitHub: %v", s.codeStyle)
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
	tt.ClickAt(readSlider.Bounds.X+readSlider.Bounds.W*0.75, readSlider.Bounds.Y+readSlider.Bounds.H/2)
	tt.Frame()
	if s.Appearance.Options.Typography.ReadingSize <= 16 {
		t.Fatalf("clicking Reading font size slider did not set explicit reading size: %.1f", s.Appearance.Options.Typography.ReadingSize)
	}
	followChip, ok = tt.AccessByRole(ui.RoleButton, "Follow UI (16)")
	if !ok || followChip.Disabled {
		t.Fatalf("Follow UI (16) chip should enable after manual reading size edit: ok=%v node=%+v", ok, followChip)
	}
	tt.ClickAt(followChip.Bounds.X+followChip.Bounds.W/2, followChip.Bounds.Y+followChip.Bounds.H/2)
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
	clickNodeCenter(t, tt, ui.RoleRadio, "Brisk (300 ms)")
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
	tt.ClickAt(restoreBtn.Bounds.X+restoreBtn.Bounds.W/2, restoreBtn.Bounds.Y+restoreBtn.Bounds.H/2)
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
		s.RestoreBrowserLocation("#components/Settings-03")
		tt := ui.NewTesterWith(s.View, 1100, 1800, ui.TesterOptions{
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

	// 2. Top-bar Appearance & Display button jumps directly to Settings-03, and PinnedStage collapses/unpins cleanly.
	t.Run("top-bar-jump-and-pinned-stage", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Settings-01")
		tt := ui.NewTesterWith(s.View, 1360, 900, ui.TesterOptions{
			Preferences: ui.Preferences{ReduceMotion: true},
		})
		tt.SetLocale("en")
		tt.Frame()

		clickNodeCenter(t, tt, ui.RoleButton, "Appearance & Display")
		if got := catalogEntry(s.Page).Code; got != "Settings-03" {
			t.Fatalf("top-bar Appearance button navigated to %q, want Settings-03", got)
		}
		if !s.appearanceSettings.pinnedPreview {
			t.Fatal("Settings-03 PinnedStage should start pinned")
		}
		// Hide collapses sandbox body while keeping Show button reachable.
		clickNodeCenter(t, tt, ui.RoleButton, "Hide")
		if !s.appearanceSettings.previewCollapsed || tt.HasText("Inspect design tokens") {
			t.Fatal("Hide button did not collapse live sandbox")
		}
		clickNodeCenter(t, tt, ui.RoleButton, "Show")
		if s.appearanceSettings.previewCollapsed || !tt.HasText("Inspect design tokens") {
			t.Fatal("Show button did not restore live sandbox")
		}
		clickNodeCenter(t, tt, ui.RoleButton, "Unpin preview")
		if s.appearanceSettings.pinnedPreview {
			t.Fatal("Unpin preview did not release stage into scroll flow")
		}
	})

	// 3. Narrow phone viewport renders cleanly in both locales with no negative sizes or horizontal overflow.
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run("narrow-390-"+locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.Browser.ModuleStageOnly = true
			s.RestoreBrowserLocation("#components/Settings-03")
			tt := ui.NewTesterWith(s.View, 390, 2600, ui.TesterOptions{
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
	tt := ui.NewTesterWith(s.View, 1440, 960, ui.TesterOptions{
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
	if compFull.W > theme.ReadingWidthWide+2 {
		t.Fatalf("Full mode composer exceeded 960 cap: %.1f", compFull.W)
	}
	if asstFull.W <= compFull.W+120 {
		t.Fatalf("Full mode unframed assistant prose did not expand beyond 960 composer cap: asst=%.1f comp=%.1f", asstFull.W, compFull.W)
	}
	if asstFull.X < theme.ReadingSafePaddingX-1 {
		t.Fatalf("Full mode assistant prose violated 24 DIP safe padding: asst.X=%.1f", asstFull.X)
	}
}
