package appearance_test

import (
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestReadingFontNormalizedHostEchoPreservesDraftAndFocus(t *testing.T) {
	t.Run("first-char-and-punctuation-echo", func(t *testing.T) {
		st := appearance.NewSettingsState()
		st.AdvancedTypographyOpen.Set(true)
		model := ui.NewSignal(appearance.SettingsValue{
			Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
			Zoom:  1,
		})

		tt := testkit.New(t, func() {
			appearance.SettingsPanel(st, model, appearance.SettingsOptions{
				HidePreview: true,
				OnThemeChange: func(next theme.AppearanceOptions) {
					cur := model.Peek()
					cur.Theme = theme.NewAppearance(next).Options
					model.Set(cur)
				},
			})
		}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		choose(t, tt, "Dedicated reading font", "Custom font stack")
		clickRole(t, tt, ui.RoleTextField, "Custom font stack")

		// Typing first character: host normalizes "N" -> "N, system-ui", draft must stay "N".
		tt.Type("N")
		tt.Frame()
		if got := model.Peek().Theme.Typography.ReadingFont; got != "N, system-ui" {
			t.Fatalf("host ReadingFont = %q, want %q", got, "N, system-ui")
		}
		assertReadingFont(t, tt, "14", "Custom font stack", "N")
		if !tt.Focused("Custom font stack") {
			t.Fatal("input lost focus after typing first character")
		}

		// Trailing comma keeps draft "N," and stays focused even though normalized value is unchanged.
		tt.Type(",")
		tt.Frame()
		assertReadingFont(t, tt, "14", "Custom font stack", "N,")
		if !tt.Focused("Custom font stack") {
			t.Fatal("input lost focus after typing trailing comma")
		}

		// Continuing to a complete stack commits cleanly and preserves focus.
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Key(0, ui.KeyBackspace)
		tt.Type("Newsreader, Georgia, serif")
		tt.Frame()
		if got := model.Peek().Theme.Typography.ReadingFont; got != "Newsreader, Georgia, serif" {
			t.Fatalf("host ReadingFont = %q, want full stack", got)
		}
		assertReadingFont(t, tt, "14", "Custom font stack", "Newsreader, Georgia, serif")
		if !tt.Focused("Custom font stack") {
			t.Fatal("input lost focus after typing full font stack")
		}
	})

	t.Run("comma-and-space-keep-custom-input-mounted-and-focused", func(t *testing.T) {
		st := appearance.NewSettingsState()
		st.AdvancedTypographyOpen.Set(true)
		model := ui.NewSignal(appearance.SettingsValue{
			Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
			Zoom:  1,
		})

		tt := testkit.New(t, func() {
			appearance.SettingsPanel(st, model, appearance.SettingsOptions{
				HidePreview: true,
				OnThemeChange: func(next theme.AppearanceOptions) {
					cur := model.Peek()
					cur.Theme = theme.NewAppearance(next).Options
					model.Set(cur)
				},
			})
		}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		choose(t, tt, "Dedicated reading font", "Custom font stack")
		clickRole(t, tt, ui.RoleTextField, "Custom font stack")

		// Typing "," normalizes to "" on host; custom input must stay mounted and focused.
		tt.Type(",")
		tt.Frame()
		if got := model.Peek().Theme.Typography.ReadingFont; got != "" {
			t.Fatalf("host ReadingFont for comma = %q, want empty", got)
		}
		assertReadingFont(t, tt, "14", "Custom font stack", ",")
		if !tt.Focused("Custom font stack") {
			t.Fatal("typing comma unmounted or defocused custom reading font input")
		}

		// Replacing draft with " " normalizes to "" on host; custom input must stay mounted and focused.
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Key(0, ui.KeyBackspace)
		tt.Type(" ")
		tt.Frame()
		assertReadingFont(t, tt, "14", "Custom font stack", " ")
		if !tt.Focused("Custom font stack") {
			t.Fatal("typing space unmounted or defocused custom reading font input")
		}
	})

	t.Run("deferred-normalization-watcher-preserves-draft", func(t *testing.T) {
		st := appearance.NewSettingsState()
		st.AdvancedTypographyOpen.Set(true)
		model := ui.NewSignal(appearance.SettingsValue{
			Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
			Zoom:  1,
		})

		tt := testkit.New(t, func() {
			ui.Watch(func() string { return model.Get().Theme.Typography.ReadingFont }, func(font, _ string) {
				cur := model.Peek()
				norm := theme.NewAppearance(cur.Theme).Options.Typography.ReadingFont
				if norm != font {
					cur.Theme.Typography.ReadingFont = norm
					model.Set(cur)
				}
			})
			appearance.SettingsPanel(st, model, appearance.SettingsOptions{
				HidePreview:   true,
				OnThemeChange: acceptTheme(model),
			})
		}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		choose(t, tt, "Dedicated reading font", "Custom font stack")
		clickRole(t, tt, ui.RoleTextField, "Custom font stack")
		tt.Type("N")
		tt.Frame()
		if got := model.Peek().Theme.Typography.ReadingFont; got != "N, system-ui" {
			t.Fatalf("deferred host ReadingFont = %q, want %q", got, "N, system-ui")
		}
		assertReadingFont(t, tt, "14", "Custom font stack", "N")
		if !tt.Focused("Custom font stack") {
			t.Fatal("deferred normalization defocused custom input")
		}
	})

	t.Run("host-rejection-and-external-changes-resync", func(t *testing.T) {
		st := appearance.NewSettingsState()
		st.AdvancedTypographyOpen.Set(true)
		allowEdits := true
		model := ui.NewSignal(appearance.SettingsValue{
			Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
			Zoom:  1,
		})

		tt := testkit.New(t, func() {
			appearance.SettingsPanel(st, model, appearance.SettingsOptions{
				HidePreview: true,
				OnThemeChange: func(next theme.AppearanceOptions) {
					if !allowEdits {
						return
					}
					cur := model.Peek()
					cur.Theme = theme.NewAppearance(next).Options
					model.Set(cur)
				},
			})
		}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		// 1. Accept "N" (echoed as "N, system-ui"), then reject an edit -> resyncs to host value.
		choose(t, tt, "Dedicated reading font", "Custom font stack")
		clickRole(t, tt, ui.RoleTextField, "Custom font stack")
		tt.Type("N")
		tt.Frame()
		assertReadingFont(t, tt, "14", "Custom font stack", "N")

		allowEdits = false
		tt.Type("x")
		tt.Frame()
		assertReadingFont(t, tt, "14", "Custom font stack", "N, system-ui")

		// 2. External unrelated change updates draft to new host stack.
		cur := model.Peek()
		cur.Theme.Typography.ReadingFont = "Lora, serif"
		model.Set(cur)
		tt.Frame()
		assertReadingFont(t, tt, "14", "Custom font stack", "Lora, serif")

		// 3. External clear switches back to Follow UI font.
		cur = model.Peek()
		cur.Theme.Typography.ReadingFont = ""
		model.Set(cur)
		tt.Frame()
		assertReadingFont(t, tt, "14", "Follow UI font", "")

		// 4. Rejecting a non-empty edit from empty reverts to Follow UI font.
		choose(t, tt, "Dedicated reading font", "Custom font stack")
		clickRole(t, tt, ui.RoleTextField, "Custom font stack")
		tt.Type("N")
		tt.Frame()
		assertReadingFont(t, tt, "14", "Follow UI font", "")
	})
}

func TestResetAllAndThemeSectionStopAfterDraftResetDisablesPanel(t *testing.T) {
	cases := []struct {
		name      string
		useReset  bool
		buttonLbl string
	}{
		{"reset-all-custom-handler", true, "Restore defaults"},
		{"reset-all-fallback-tint-commit", false, "Restore defaults"},
		{"theme-section-reset-tint-commit", false, "Reset (1)"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := appearance.NewSettingsState()
			customDraft := s.RGB(12, 34, 56)
			st.CustomAccent.Set(customDraft)
			initial := theme.TintPercent(30)
			model := ui.NewSignal(appearance.SettingsValue{
				Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark, Tint: initial},
				Zoom:  1,
			})
			disabled := ui.NewSignal(false)
			armed := false
			resetAllCalls := 0
			tintCommitCalls := 0

			opts := appearance.SettingsOptions{
				HidePreview: true,
				OnTintCommit: func(ti theme.Tint) {
					tintCommitCalls++
					cur := model.Peek()
					cur.Theme.Tint = ti
					model.Set(cur)
				},
			}
			if tc.useReset {
				opts.OnResetAll = func() {
					resetAllCalls++
				}
			}

			tt := testkit.New(t, func() {
				ui.Watch(st.CustomAccent.Get, func(next, prev s.Color) {
					if armed && next != prev {
						disabled.Set(true)
					}
				})
				appearance.SettingsPanel(st, model, opts).Disabled(disabled)
			}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			armed = true
			if disabled.Peek() {
				t.Fatal("panel should start enabled before clicking reset")
			}

			clickRole(t, tt, ui.RoleButton, tc.buttonLbl)

			if !disabled.Peek() {
				t.Fatal("expected draft reset watcher to disable panel")
			}
			if resetAllCalls != 0 || tintCommitCalls != 0 {
				t.Fatalf("reset continued after draft reset disabled panel: OnResetAll=%d OnTintCommit=%d",
					resetAllCalls, tintCommitCalls)
			}
		})
	}
}

func TestAccentSwatchDrawOverRespectsHighContrastAndWithTokens(t *testing.T) {
	hasColorInRect := func(tt *testkit.Harness, rect ui.Rect, want s.Color) bool {
		img := tt.Image()
		target := color.RGBA{R: want.R, G: want.G, B: want.B, A: want.A}
		x0 := max(0, int(math.Floor(float64(rect.X))))
		y0 := max(0, int(math.Floor(float64(rect.Y))))
		x1 := min(img.Bounds().Dx(), int(math.Ceil(float64(rect.X+rect.W))))
		y1 := min(img.Bounds().Dy(), int(math.Ceil(float64(rect.Y+rect.H))))
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				got := img.RGBAAt(x, y)
				if absDiffU8(got.R, target.R) <= 4 && absDiffU8(got.G, target.G) <= 4 && absDiffU8(got.B, target.B) <= 4 {
					return true
				}
			}
		}
		return false
	}

	t.Run("local-with-tokens-override", func(t *testing.T) {
		swatchColor := s.RGB(40, 100, 180)
		overrideRing := s.RGB(0, 230, 60)
		tok := *theme.Resolve(theme.AppearanceDark, false)
		tok.Focus.Ring = overrideRing
		tokSig := ui.NewSignal(&tok)

		st := appearance.NewSettingsState()
		model := ui.NewSignal(appearance.SettingsValue{
			Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark, Accent: swatchColor},
			Zoom:  1,
		})

		tt := testkit.New(t, func() {
			theme.WithTokens(tokSig, func() {
				appearance.SettingsPanel(st, model, appearance.SettingsOptions{
					HidePreview: true,
					Accents: func() []appearance.AccentChoice {
						return []appearance.AccentChoice{{ID: "blue", Label: "Blue", Color: swatchColor}}
					},
				})
			})
		}, testkit.WithSize(900, 2600), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		btn := tt.MustAccessByRole(ui.RoleToggleButton, "Primary accent · Blue")
		if !hasColorInRect(tt, btn.Bounds, overrideRing) {
			t.Fatalf("selected swatch DrawOver ignored WithTokens Focus.Ring override %v", overrideRing)
		}
	})

	t.Run("os-high-contrast-preference", func(t *testing.T) {
		swatchColor := s.RGB(245, 245, 245)
		native := theme.Theme(false)
		st := appearance.NewSettingsState()
		// Keep swatch unselected so the quiet ToggleButton paints no chrome of its own;
		// all pixels inside btn.Bounds come exclusively from DrawOver (fill + Border.Hairline).
		model := ui.NewSignal(appearance.SettingsValue{
			Theme: theme.AppearanceOptions{Mode: theme.AppearanceLight},
			Zoom:  1,
		})

		tt := testkit.New(t, func() {
			ui.Themed(native).Style(s.Width(s.Fill), s.Background(native.Background)).Children(func() {
				appearance.SettingsPanel(st, model, appearance.SettingsOptions{
					HidePreview: true,
					Accents: func() []appearance.AccentChoice {
						return []appearance.AccentChoice{{ID: "pale", Label: "Pale", Color: swatchColor}}
					},
				})
			})
		}, testkit.WithSize(900, 2600), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()

		stdTok := theme.TokensPtrFor(native)
		hcTok := theme.TokensPtrForPreferences(native, ui.Preferences{HighContrast: true})
		if hcTok.Border.Hairline == stdTok.Border.Hairline {
			t.Fatalf("expected distinct HighContrast Border.Hairline vs standard: %v", stdTok.Border.Hairline)
		}

		btn := tt.MustAccessByRole(ui.RoleToggleButton, "Primary accent · Pale")
		before := sampleRectPixels(tt, btn.Bounds)

		tt.SetPreferences(ui.Preferences{HighContrast: true})
		tt.Frame()
		after := sampleRectPixels(tt, btn.Bounds)
		if string(before) == string(after) {
			t.Fatalf("unselected swatch DrawOver ignored OS HighContrast Border.Hairline (%v -> %v)",
				stdTok.Border.Hairline, hcTok.Border.Hairline)
		}
	})
}

func TestSettingsPanelNonFiniteViewportHeightDoesNotInjectInf(t *testing.T) {
	measureHeight := func(vh float32) (ui.Rect, ui.Rect) {
		st := appearance.NewSettingsState()
		model := ui.NewSignal(appearance.SettingsValue{
			Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
			Zoom:  1,
		})
		var panelEl ui.Element
		tt := testkit.New(t, func() {
			ui.ScrollView().Style(s.Size(s.Fill)).Children(func() {
				panelEl = appearance.SettingsPanel(st, model, appearance.SettingsOptions{
					ViewportHeight: vh,
					HidePreview:    true,
				})
			})
		}, testkit.WithSize(900, 800), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		for _, node := range tt.AccessAll() {
			for _, v := range []float32{node.Bounds.X, node.Bounds.Y, node.Bounds.W, node.Bounds.H} {
				if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
					t.Fatalf("ViewportHeight=%v injected non-finite layout bounds on %q: %+v", vh, node.Name, node.Bounds)
				}
			}
		}
		darkCard := tt.MustAccessByRole(ui.RoleRadio, "Moon dark")
		return panelEl.Bounds(), darkCard.Bounds
	}

	unboundedPanel, _ := measureHeight(0)
	if unboundedPanel.H <= 0 || math.IsInf(float64(unboundedPanel.H), 0) {
		t.Fatalf("unexpected unbounded panel bounds: %+v", unboundedPanel)
	}

	for _, tc := range []struct {
		name string
		vh   float32
	}{
		{"PosInf", float32(math.Inf(1))},
		{"NegInf", float32(math.Inf(-1))},
		{"NaN", float32(math.NaN())},
	} {
		t.Run(tc.name, func(t *testing.T) {
			panelBounds, cardBounds := measureHeight(tc.vh)
			if math.IsNaN(float64(panelBounds.H)) || math.IsInf(float64(panelBounds.H), 0) || panelBounds.H != unboundedPanel.H {
				t.Fatalf("ViewportHeight=%s produced panel bounds %+v, want unbounded %+v", tc.name, panelBounds, unboundedPanel)
			}
			if cardBounds.H <= 0 || cardBounds.H > 300 {
				t.Fatalf("unexpected mode card bounds with ViewportHeight=%s: %+v", tc.name, cardBounds)
			}
		})
	}
}

func absDiffU8(a, b uint8) uint8 {
	if a >= b {
		return a - b
	}
	return b - a
}

func sampleRectPixels(tt *testkit.Harness, rect ui.Rect) []byte {
	img := tt.Image()
	x0 := max(0, int(math.Floor(float64(rect.X))))
	y0 := max(0, int(math.Floor(float64(rect.Y))))
	x1 := min(img.Bounds().Dx(), int(math.Ceil(float64(rect.X+rect.W))))
	y1 := min(img.Bounds().Dy(), int(math.Ceil(float64(rect.Y+rect.H))))
	var out []byte
	for y := y0; y < y1; y++ {
		off := y*img.Stride + x0*4
		out = append(out, img.Pix[off:off+(x1-x0)*4]...)
	}
	return out
}
