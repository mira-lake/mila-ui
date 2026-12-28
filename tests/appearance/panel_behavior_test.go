package appearance_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSettingsPanelFallbackRestoreDefaultsAndSectionResets(t *testing.T) {
	state := appearance.NewSettingsState()
	val := appearance.SettingsValue{
		Theme: theme.AppearanceOptions{
			Mode:             theme.AppearanceLight,
			LightPreset:      theme.PresetPaperSlate,
			DarkPreset:       theme.PresetQuietNoir,
			Accent:           s.Hex("#2867A8"),
			Tint:             theme.TintPercent(60),
			Radius:           theme.RadiusSoft,
			PanelMaterial:    theme.PanelTranslucent,
			HighContrast:     true,
			HighContrastDiff: true,
			Typography: theme.TypographyOptions{
				BaseSize:    15,
				ReadingSize: 19,
				UIFont:      "Inter",
				MonoFont:    "Menlo",
				ReadingFont: "Literata, serif",
			},
		},
		CodeStyle:    codeblock.CodeStyleDracula,
		Zoom:         1.25,
		ReadingWidth: appearance.ReadingWidthWide,
		Motion: motion.Policy{
			MaxFPS:               motion.FPS60,
			ReduceMotion:         true,
			NoBackgroundThrottle: true,
		},
		TooltipDelay: 300 * time.Millisecond,
	}
	model := ui.NewSignal(val)
	app := ui.NewSignal(val.Theme)

	var (
		themeCalls  int
		tintCommits int
		codeCalls   int
		zoomCalls   int
		widthCalls  int
		motionCalls int
		delayCalls  int
	)

	tt := testkit.New(t, func() {
		theme.AdoptOptions(app)
		motion.Adopt(func() motion.Policy { return model.Get().Motion })
		appearance.SettingsPanel(state, model, appearance.SettingsOptions{
			HidePreview: true,
			OnThemeChange: func(next theme.AppearanceOptions) {
				themeCalls++
				val.Theme = next
				model.Set(val)
				app.Set(val.Theme)
			},
			OnTintCommit: func(ti theme.Tint) {
				tintCommits++
				val.Theme.Tint = ti
				model.Set(val)
				app.Set(val.Theme)
			},
			OnCodeStyleChange: func(cs codeblock.CodeStyle) {
				codeCalls++
				val.CodeStyle = cs
				model.Set(val)
			},
			OnZoomChange: func(z float32) {
				zoomCalls++
				val.Zoom = z
				model.Set(val)
			},
			OnReadingWidthChange: func(rw appearance.ReadingWidth) {
				widthCalls++
				val.ReadingWidth = rw
				model.Set(val)
			},
			OnMotionChange: func(p motion.Policy) {
				motionCalls++
				val.Motion = p
				model.Set(val)
			},
			OnTooltipDelayChange: func(d time.Duration) {
				delayCalls++
				val.TooltipDelay = d
				model.Set(val)
			},
		})
	}, testkit.WithSize(920, 3200), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// 1. Theme section reset preserves Typography while clearing theme/code/tint fields.
	clickRole(t, tt, ui.RoleButton, fmt.Sprintf("Reset (%d)", appearance.ThemeModifiedCount(val)))
	if appearance.ThemeModifiedCount(val) != 0 {
		t.Fatalf("theme section reset left ThemeModifiedCount=%d: %+v", appearance.ThemeModifiedCount(val), val)
	}
	if val.Theme.Typography.ReadingFont != "Literata, serif" || val.Theme.Typography.BaseSize != 15 {
		t.Fatalf("theme section reset clobbered Typography: %+v", val.Theme.Typography)
	}
	if appearance.LayoutModifiedCount(val) == 0 || appearance.MotionModifiedCount(val) == 0 {
		t.Fatalf("theme section reset altered Layout or Motion counts: layout=%d motion=%d",
			appearance.LayoutModifiedCount(val), appearance.MotionModifiedCount(val))
	}

	// 2. Layout section reset clears Zoom, ReadingWidth, and Typography while keeping Motion.
	clickRole(t, tt, ui.RoleButton, fmt.Sprintf("Reset (%d)", appearance.LayoutModifiedCount(val)))
	if appearance.LayoutModifiedCount(val) != 0 {
		t.Fatalf("layout section reset left LayoutModifiedCount=%d: %+v", appearance.LayoutModifiedCount(val), val)
	}
	if appearance.MotionModifiedCount(val) == 0 {
		t.Fatalf("layout section reset altered MotionModifiedCount: %+v", val)
	}

	// 3. Motion section reset clears Motion policy and TooltipDelay.
	clickRole(t, tt, ui.RoleButton, fmt.Sprintf("Reset (%d)", appearance.MotionModifiedCount(val)))
	if appearance.MotionModifiedCount(val) != 0 || appearance.TotalModifiedCount(val) != 0 {
		t.Fatalf("motion section reset left modified fields: total=%d val=%+v", appearance.TotalModifiedCount(val), val)
	}

	// 4. Re-dirty all three sections and test page-level Restore defaults without OnResetAll.
	val.Theme.Mode = theme.AppearanceLight
	val.Theme.Tint = theme.TintPercent(50)
	val.Theme.Typography.ReadingSize = 20
	val.CodeStyle = codeblock.CodeStyleGitHub
	val.Zoom = 1.15
	val.ReadingWidth = appearance.ReadingWidthFull
	val.Motion = motion.Policy{MaxFPS: motion.FPS30, ReduceMotion: true, NoBackgroundThrottle: true}
	val.TooltipDelay = time.Second
	model.Set(val)
	app.Set(val.Theme)
	tt.Frame()

	themeCalls, tintCommits, codeCalls, zoomCalls, widthCalls, motionCalls, delayCalls = 0, 0, 0, 0, 0, 0, 0
	clickRole(t, tt, ui.RoleButton, "Restore defaults")
	if appearance.TotalModifiedCount(val) != 0 {
		t.Fatalf("fallback Restore defaults left modified count=%d: %+v", appearance.TotalModifiedCount(val), val)
	}
	if themeCalls == 0 || tintCommits == 0 || codeCalls == 0 || zoomCalls == 0 || widthCalls == 0 || motionCalls == 0 || delayCalls == 0 {
		t.Fatalf("fallback Restore defaults missed callbacks: theme=%d tint=%d code=%d zoom=%d width=%d motion=%d delay=%d",
			themeCalls, tintCommits, codeCalls, zoomCalls, widthCalls, motionCalls, delayCalls)
	}
}

func TestSettingsPanelAccessibilityLinkagesAndCustomCatalogs(t *testing.T) {
	state := appearance.NewSettingsState()
	state.ContrastOpen.Set(true)
	state.MotionAdvancedOpen.Set(true)
	val := appearance.SettingsValue{
		Theme: theme.AppearanceOptions{
			Mode:          theme.AppearanceDark,
			PanelMaterial: theme.PanelTranslucent,
		},
		Zoom: 1,
	}
	model := ui.NewSignal(val)
	app := ui.NewSignal(val.Theme)

	tt := testkit.New(t, func() {
		theme.AdoptOptions(app)
		motion.Adopt(func() motion.Policy { return model.Get().Motion })
		appearance.SettingsPanel(state, model, appearance.SettingsOptions{
			HidePreview: true,
			Accents: func() []appearance.AccentChoice {
				return []appearance.AccentChoice{
					{ID: "", Label: "SkippedEmpty", Color: s.Hex("#111111")},
					{ID: "brand", Label: "Brand", Color: s.Hex("#2867A8")},
					{ID: "brand", Label: "DupID", Color: s.Hex("#D97757")},
					{ID: "dupcol", Label: "DupColor", Color: s.Hex("#2867A8")},
					{ID: "teal", Label: "Teal", Color: s.Hex("#1B7873")},
				}
			},
			UIFonts: func() []appearance.FontChoice {
				return []appearance.FontChoice{
					{ID: "system", Label: "System UI"},
					{ID: "custom-ui", Label: "Studio Sans", Family: "Studio Sans"},
				}
			},
			MonoFonts: func() []appearance.FontChoice {
				return []appearance.FontChoice{
					{ID: "system", Label: "System Mono"},
					{ID: "custom-mono", Label: "Studio Mono", Family: "Studio Mono"},
				}
			},
			OnThemeChange: func(next theme.AppearanceOptions) {
				val.Theme = next
				model.Set(val)
				app.Set(val.Theme)
			},
			OnMotionChange: func(p motion.Policy) {
				val.Motion = p
				model.Set(val)
			},
			OnTooltipDelayChange: func(d time.Duration) {
				val.TooltipDelay = d
				model.Set(val)
			},
		})
	}, testkit.WithSize(920, 3200), testkit.WithoutTheme())
	tt.SetLocale("en")
	tt.Frame()

	// Duplicate/empty AccentChoice entries must be filtered out.
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Primary accent · Brand"); !ok {
		t.Fatal("missing valid Brand accent choice")
	}
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Primary accent · Teal"); !ok {
		t.Fatal("missing valid Teal accent choice")
	}
	for _, skipped := range []string{"Primary accent · SkippedEmpty", "Primary accent · DupID", "Primary accent · DupColor"} {
		if _, ok := tt.AccessByRole(ui.RoleToggleButton, skipped); ok {
			t.Fatalf("invalid/duplicate accent %q should have been filtered", skipped)
		}
	}

	// Selecting an accent and then returning to default via Follow theme button.
	clickRole(t, tt, ui.RoleToggleButton, "Primary accent · Teal")
	if val.Theme.Accent != s.Hex("#1B7873") {
		t.Fatalf("accent = %v, want #1B7873", val.Theme.Accent)
	}
	clickRole(t, tt, ui.RoleToggleButton, "Preset")
	if val.Theme.Accent.A != 0 {
		t.Fatalf("Preset did not clear accent: %v", val.Theme.Accent)
	}

	// Pure Black OLED and OS ReduceTransparency both lock PanelMaterial to Solid
	// while preserving stored PanelTranslucent.
	if tr := tt.MustAccessByRole(ui.RoleRadio, "Translucent"); tr.Disabled || !tr.Checked {
		t.Fatalf("Translucent should start enabled and checked: %+v", tr)
	}
	clickRole(t, tt, ui.RoleRadio, "Pure Black OLED")
	if val.Theme.Mode != theme.AppearanceBlack {
		t.Fatalf("mode = %v, want AppearanceBlack", val.Theme.Mode)
	}
	if tr := tt.MustAccessByRole(ui.RoleRadio, "Translucent"); !tr.Disabled {
		t.Fatalf("Pure Black OLED should disable Translucent material option: %+v", tr)
	}
	if solid := tt.MustAccessByRole(ui.RoleRadio, "Solid"); !solid.Checked || !solid.Disabled {
		t.Fatalf("Pure Black OLED should display locked Solid material: %+v", solid)
	}
	clickRole(t, tt, ui.RoleRadio, "Moon dark")
	if tr := tt.MustAccessByRole(ui.RoleRadio, "Translucent"); tr.Disabled || !tr.Checked {
		t.Fatalf("leaving Pure Black OLED did not restore Translucent option: %+v", tr)
	}

	tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
	tt.Frame()
	if tr := tt.MustAccessByRole(ui.RoleRadio, "Translucent"); !tr.Disabled {
		t.Fatalf("OS ReduceTransparency should disable Translucent material option: %+v", tr)
	}
	if solid := tt.MustAccessByRole(ui.RoleRadio, "Solid"); !solid.Checked || !solid.Disabled {
		t.Fatalf("OS ReduceTransparency should display locked Solid material: %+v", solid)
	}
	tt.SetPreferences(ui.Preferences{})
	tt.Frame()
	if tr := tt.MustAccessByRole(ui.RoleRadio, "Translucent"); tr.Disabled || !tr.Checked {
		t.Fatalf("clearing OS ReduceTransparency did not restore Translucent option: %+v", tr)
	}

	// HighContrast, HighContrastDiff & NoBackgroundThrottle switches update state.
	clickRole(t, tt, ui.RoleSwitch, "High contrast interface")
	if !val.Theme.HighContrast {
		t.Fatal("High contrast interface switch did not update Theme.HighContrast")
	}
	clickRole(t, tt, ui.RoleSwitch, "High contrast diff")
	if !val.Theme.HighContrastDiff {
		t.Fatal("High contrast diff switch did not update Theme.HighContrastDiff")
	}
	clickRole(t, tt, ui.RoleSwitch, "Background auto-throttle")
	if !val.Motion.NoBackgroundThrottle {
		t.Fatal("Background auto-throttle switch did not set NoBackgroundThrottle")
	}

	// OS ReduceMotion notice appears when OS ReduceMotion is active and app ReduceMotion is off.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if !tt.HasText("System Reduce Motion is enabled and active.") {
		t.Fatalf("expected OS ReduceMotion notice when OS preference is enabled: %v", tt.Texts())
	}
	clickRole(t, tt, ui.RoleSwitch, "Reduce motion")
	if !val.Motion.ReduceMotion {
		t.Fatal("Reduce motion switch did not enable Motion.ReduceMotion")
	}
	if tt.HasText("System Reduce Motion is enabled and active.") {
		t.Fatal("OS ReduceMotion notice should hide once explicit ReduceMotion is enabled")
	}

	// Custom UIFonts / MonoFonts catalogs populate and apply selections.
	choose(t, tt, "Interface font", "Studio Sans")
	choose(t, tt, "Code monospace font", "Studio Mono")
	if val.Theme.Typography.UIFont != "Studio Sans" || val.Theme.Typography.MonoFont != "Studio Mono" {
		t.Fatalf("custom font catalog selection mismatch: %+v", val.Theme.Typography)
	}
}

func TestAppearanceHelpersAndThreeThemeWorkbenchParity(t *testing.T) {
	// Pure helper coverage across locales, modes, presets, radii, zoom edge values, and motion.
	for _, locale := range []string{"en", "zh-Hans"} {
		var (
			accents   []appearance.AccentChoice
			summary   string
			oledLbl   string
			oledDsc   string
			emptyMeta bool
		)
		tt := testkit.New(t, func() {
			ui.Effect(func() {
				_ = ui.Current().Locale()
				accents = appearance.DefaultAccents()
				oledInfo := theme.PresetInfo{Mode: theme.AppearanceBlack}
				oledLbl = appearance.PresetLabel(oledInfo)
				oledDsc = appearance.PresetDescription(oledInfo)
				summary = appearance.ContextSummary(appearance.SettingsValue{
					Theme: theme.AppearanceOptions{
						Mode:   theme.AppearanceLight,
						Radius: theme.RadiusSharp,
					},
					Zoom:         float32(math.NaN()),
					ReadingWidth: appearance.ReadingWidthFull,
					Motion:       motion.Policy{MaxFPS: motion.FPS120},
				})
				emptyMeta = false
				for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
					for _, p := range theme.PresetsFor(mode) {
						if appearance.PresetLabel(p) == "" || appearance.PresetDescription(p) == "" {
							emptyMeta = true
						}
					}
				}
			})
			ui.Box().Style(s.Width(10), s.Height(10))
		}, testkit.WithSize(40, 40), testkit.WithReduceMotion(true))
		tt.SetLocale(locale)
		tt.Frame()
		if len(accents) != 6 || oledLbl == "" || oledDsc == "" || emptyMeta || !strings.Contains(summary, "100%") || !strings.Contains(summary, "120 FPS") {
			t.Fatalf("locale=%s helper outputs unexpected: accents=%d oled=(%q,%q) emptyMeta=%t summary=%q",
				locale, len(accents), oledLbl, oledDsc, emptyMeta, summary)
		}
		tt.Close()
	}

	// Three-theme x HighContrast workbench & mode miniature parity.
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		var nonHCMini, hcMini *image.RGBA
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				opts := theme.AppearanceOptions{Mode: mode, HighContrast: hc}
				model := ui.NewSignal(opts)
				st := appearance.ThemePickerState{PreviewExpanded: ui.NewSignal(true)}
				tt := testkit.New(t, func() {
					theme.AdoptOptions(model)
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Background(s.Palette.Background)).Children(func() {
						appearance.ThemePicker(&st, model, appearance.ThemePickerOptions{OnChange: model.Set})
					})
				}, testkit.WithSize(840, 960), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				tt.Frame()

				tok := theme.ResolveOptions(opts, false)
				btn := tt.MustAccessByRole(ui.RoleButton, "Primary")
				assertPixel(t, tt, ui.Point{X: btn.Bounds.X + 5, Y: center(btn.Bounds).Y}, tok.Action.Primary)
				if mode == theme.AppearanceBlack {
					assertPixel(t, tt, ui.Point{X: 4, Y: 4}, s.RGB(0, 0, 0))
				}
				cardLabel := map[theme.AppearanceMode]string{
					theme.AppearanceLight: "Moon bright",
					theme.AppearanceDark:  "Moon dark",
					theme.AppearanceBlack: "Pure Black OLED",
				}[mode]
				card := tt.MustAccessByRole(ui.RoleRadio, cardLabel)
				mini := testkit.CropRGBA(tt.SnapshotRGBA(), modeMiniatureRect(card))
				if hc {
					hcMini = mini
				} else {
					nonHCMini = mini
				}
				if tt.MotionPending() {
					t.Fatalf("settled ThemePicker (%s/hc=%t) left motion pending", mode, hc)
				}
			})
		}
		if nonHCMini != nil && hcMini != nil && testkit.ImagesEqual(nonHCMini, hcMini) {
			t.Fatalf("mode %s miniature pixels did not change between hc=false and hc=true", mode)
		}
	}
}

func modeMiniatureRect(card ui.AccessInfo) ui.Rect {
	return ui.Rect{
		X: card.Bounds.X + 12,
		Y: card.Bounds.Y + 12,
		W: max(0, card.Bounds.W-24),
		H: 84,
	}
}

func hasNearColorInImage(img *image.RGBA, want s.Color) bool {
	target := color.RGBA{R: want.R, G: want.G, B: want.B, A: want.A}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if testkit.RGBANear(img.RGBAAt(x, y), target, 8) {
				return true
			}
		}
	}
	return false
}

func TestSettingsPanelAdoptTokensOSReduceTransparencyLock(t *testing.T) {
	t.Run("fixed-false-tokens-still-locks-on-os-reduce-transparency", func(t *testing.T) {
		state := appearance.NewSettingsState()
		val := appearance.SettingsValue{
			Theme: theme.AppearanceOptions{
				Mode:          theme.AppearanceDark,
				PanelMaterial: theme.PanelTranslucent,
			},
			Zoom: 1,
		}
		model := ui.NewSignal(val)
		fixedTokens := ui.NewSignal(theme.ResolveOptions(val.Theme, false))

		tt := testkit.New(t, func() {
			theme.AdoptTokens(fixedTokens)
			appearance.SettingsPanel(state, model, appearance.SettingsOptions{
				HidePreview: true,
				OnThemeChange: func(next theme.AppearanceOptions) {
					val.Theme = next
					model.Set(val)
				},
			})
		}, testkit.WithSize(920, 2400), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		if tr := tt.MustAccessByRole(ui.RoleRadio, "Translucent"); tr.Disabled || !tr.Checked {
			t.Fatalf("Translucent should start enabled and checked under fixed ReduceTransparency=false tokens: %+v", tr)
		}

		tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
		tt.Frame()
		if tr := tt.MustAccessByRole(ui.RoleRadio, "Translucent"); !tr.Disabled {
			t.Fatalf("OS ReduceTransparency=true must disable Translucent even when AdoptTokens snapshot has ReduceTransparency=false: %+v", tr)
		}
		if solid := tt.MustAccessByRole(ui.RoleRadio, "Solid"); !solid.Checked || !solid.Disabled {
			t.Fatalf("OS ReduceTransparency=true must display locked Solid material: %+v", solid)
		}

		tt.SetPreferences(ui.Preferences{ReduceTransparency: false})
		tt.Frame()
		if tr := tt.MustAccessByRole(ui.RoleRadio, "Translucent"); tr.Disabled || !tr.Checked {
			t.Fatalf("clearing OS ReduceTransparency must restore Translucent: %+v", tr)
		}
	})

	t.Run("fixed-true-tokens-does-not-falsely-report-os-lock", func(t *testing.T) {
		state := appearance.NewSettingsState()
		val := appearance.SettingsValue{
			Theme: theme.AppearanceOptions{
				Mode:          theme.AppearanceDark,
				PanelMaterial: theme.PanelTranslucent,
			},
			Zoom: 1,
		}
		model := ui.NewSignal(val)
		fixedTokens := ui.NewSignal(theme.ResolveOptions(val.Theme, true))

		tt := testkit.New(t, func() {
			theme.AdoptTokens(fixedTokens)
			appearance.SettingsPanel(state, model, appearance.SettingsOptions{
				HidePreview: true,
				OnThemeChange: func(next theme.AppearanceOptions) {
					val.Theme = next
					model.Set(val)
				},
			})
		}, testkit.WithSize(920, 2400), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.SetPreferences(ui.Preferences{ReduceTransparency: false})
		tt.Frame()

		if tr := tt.MustAccessByRole(ui.RoleRadio, "Translucent"); tr.Disabled || !tr.Checked {
			t.Fatalf("OS ReduceTransparency=false must not lock Translucent solely because AdoptTokens snapshot has ReduceTransparency=true: %+v", tr)
		}
	})
}

func TestModeMiniaturesWithTokensNilNativeDynamicThemedAndOSHighContrast(t *testing.T) {
	t.Run("with-tokens-nil-native-symbolic-accent-does-not-panic", func(t *testing.T) {
		cloned := *theme.Resolve(theme.AppearanceLight, false)
		cloned.Native = nil
		tokSig := ui.NewSignal(&cloned)
		model := ui.NewSignal(theme.AppearanceOptions{
			Mode:   theme.AppearanceLight,
			Accent: s.Palette.Accent,
		})
		var st appearance.ThemePickerState

		tt := testkit.New(t, func() {
			theme.WithTokens(tokSig, func() {
				appearance.ThemePicker(&st, model, appearance.ThemePickerOptions{
					HidePreview: true,
					OnChange:    model.Set,
				})
			})
		}, testkit.WithSize(760, 420), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		lightCard := tt.MustAccessByRole(ui.RoleRadio, "Moon bright")
		mini := testkit.CropRGBA(tt.SnapshotRGBA(), modeMiniatureRect(lightCard))
		wantTok := theme.ResolveOptions(theme.AppearanceOptions{
			Mode:   theme.AppearanceLight,
			Accent: theme.Resolve(theme.AppearanceLight, false).Native.Resolve(s.Palette.Accent),
		}, false)
		if !hasNearColorInImage(mini, wantTok.Action.Primary) {
			t.Fatalf("mode miniature under WithTokens(Native==nil) missing expected resolved accent %v", wantTok.Action.Primary)
		}
	})

	t.Run("dynamic-ui-themed-updates-mode-miniature-accent", func(t *testing.T) {
		blueTheme := *theme.Theme(false)
		blueTheme.Accent = s.Hex("#2563EB")
		roseTheme := *theme.Theme(false)
		roseTheme.Accent = s.Hex("#E11D48")
		dynTheme := ui.NewSignal(&blueTheme)
		model := ui.NewSignal(theme.AppearanceOptions{
			Mode:   theme.AppearanceLight,
			Accent: s.Palette.Accent,
		})
		var st appearance.ThemePickerState

		tt := testkit.New(t, func() {
			ui.Themed(dynTheme).Children(func() {
				appearance.ThemePicker(&st, model, appearance.ThemePickerOptions{
					HidePreview: true,
					OnChange:    model.Set,
				})
			})
		}, testkit.WithSize(760, 420), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		lightCard := tt.MustAccessByRole(ui.RoleRadio, "Moon bright")
		rect := modeMiniatureRect(lightCard)
		before := testkit.CropRGBA(tt.SnapshotRGBA(), rect)
		wantBlue := theme.ResolveOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight, Accent: blueTheme.Accent}, false).Action.Primary
		if !hasNearColorInImage(before, wantBlue) {
			t.Fatalf("initial dynamic ui.Themed miniature missing blue accent %v", wantBlue)
		}

		dynTheme.Set(&roseTheme)
		tt.Frame()
		after := testkit.CropRGBA(tt.SnapshotRGBA(), rect)
		wantRose := theme.ResolveOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight, Accent: roseTheme.Accent}, false).Action.Primary
		if testkit.ImagesEqual(before, after) {
			t.Fatal("dynamic ui.Themed accent switch did not update mode card miniature pixels")
		}
		if !hasNearColorInImage(after, wantRose) {
			t.Fatalf("updated dynamic ui.Themed miniature missing rose accent %v", wantRose)
		}
	})

	t.Run("os-high-contrast-updates-mode-miniature-pixels", func(t *testing.T) {
		model := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var st appearance.ThemePickerState
		tt := testkit.New(t, func() {
			theme.AdoptOptions(model)
			appearance.ThemePicker(&st, model, appearance.ThemePickerOptions{
				HidePreview: true,
				OnChange:    model.Set,
			})
		}, testkit.WithSize(760, 420), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.SetPreferences(ui.Preferences{HighContrast: false})
		tt.Frame()

		labels := []string{"Moon bright", "Moon dark", "Pure Black OLED"}
		before := make(map[string]*image.RGBA, len(labels))
		for _, lbl := range labels {
			card := tt.MustAccessByRole(ui.RoleRadio, lbl)
			before[lbl] = testkit.CropRGBA(tt.SnapshotRGBA(), modeMiniatureRect(card))
		}

		tt.SetPreferences(ui.Preferences{HighContrast: true})
		tt.Frame()
		for _, lbl := range labels {
			card := tt.MustAccessByRole(ui.RoleRadio, lbl)
			after := testkit.CropRGBA(tt.SnapshotRGBA(), modeMiniatureRect(card))
			if testkit.ImagesEqual(before[lbl], after) {
				t.Fatalf("OS HighContrast=true did not change mode miniature pixels inside %q", lbl)
			}
		}

		tt.SetPreferences(ui.Preferences{HighContrast: false})
		tt.Frame()
		for _, lbl := range labels {
			card := tt.MustAccessByRole(ui.RoleRadio, lbl)
			reverted := testkit.CropRGBA(tt.SnapshotRGBA(), modeMiniatureRect(card))
			if !testkit.ImagesEqual(before[lbl], reverted) {
				t.Fatalf("clearing OS HighContrast did not restore original mode miniature pixels inside %q", lbl)
			}
		}
	})
}

func TestThemePickerPreviewNilNativeSymbolicAccent(t *testing.T) {
	for _, switchLater := range []bool{false, true} {
		name := "initial-symbolic"
		if switchLater {
			name = "switch-to-symbolic"
		}
		t.Run(name, func(t *testing.T) {
			cloned := *theme.Resolve(theme.AppearanceLight, false)
			cloned.Native = nil
			tokSig := ui.NewSignal(&cloned)
			initAccent := s.Palette.Accent
			if switchLater {
				initAccent = s.Hex("#2563EB")
			}
			model := ui.NewSignal(theme.AppearanceOptions{
				Mode:   theme.AppearanceLight,
				Accent: initAccent,
			})
			var st appearance.ThemePickerState

			tt := testkit.New(t, func() {
				theme.WithTokens(tokSig, func() {
					appearance.ThemePicker(&st, model, appearance.ThemePickerOptions{
						OnChange: model.Set,
					})
				})
			}, testkit.WithSize(760, 720), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			st.PreviewExpanded.Set(true)
			tt.Frame()
			if switchLater {
				next := model.Peek()
				next.Accent = s.Palette.Accent
				model.Set(next)
				tt.Frame()
			}
			if !tt.HasText("Scan") {
				t.Fatalf("expanded preview did not render under WithTokens(Native==nil): %v", tt.Texts())
			}
		})
	}
}
