package appearance_test

import (
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSettingsPanelTintExternalThemeReplacementAbortsDrag(t *testing.T) {
	cases := []struct {
		name    string
		initial theme.AppearanceOptions
		replace theme.AppearanceOptions
	}{
		{
			name:    "mode-change-same-unset-tint",
			initial: theme.AppearanceOptions{Mode: theme.AppearanceDark},
			replace: theme.AppearanceOptions{Mode: theme.AppearanceLight},
		},
		{
			name:    "mode-change-same-explicit-tint",
			initial: theme.AppearanceOptions{Mode: theme.AppearanceDark, Tint: theme.TintPercent(25)},
			replace: theme.AppearanceOptions{Mode: theme.AppearanceLight, Tint: theme.TintPercent(25)},
		},
		{
			name:    "radius-change-same-tint",
			initial: theme.AppearanceOptions{Mode: theme.AppearanceDark, Tint: theme.TintPercent(25)},
			replace: theme.AppearanceOptions{Mode: theme.AppearanceDark, Radius: theme.RadiusSoft, Tint: theme.TintPercent(25)},
		},
		{
			name:    "tint-direct-change",
			initial: theme.AppearanceOptions{Mode: theme.AppearanceDark, Tint: theme.TintPercent(25)},
			replace: theme.AppearanceOptions{Mode: theme.AppearanceDark, Tint: theme.TintPercent(15)},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := appearance.NewSettingsState()
			val := appearance.SettingsValue{Theme: tc.initial, Zoom: 1}
			model := ui.NewSignal(val)
			app := ui.NewSignal(val.Theme)
			watching := false
			stalePreviews := 0
			staleCommits := 0
			liveTint := tc.initial.Tint

			tt := testkit.New(t, func() {
				theme.AdoptOptions(app)
				appearance.SettingsPanel(&state, model, appearance.SettingsOptions{
					HidePreview: true,
					OnTintPreview: func(ti theme.Tint) {
						if watching {
							stalePreviews++
						}
						liveTint = ti
						p := val.Theme
						p.Tint = ti
						app.Set(p)
					},
					OnTintCommit: func(ti theme.Tint) {
						if watching {
							staleCommits++
						}
						val.Theme.Tint = ti
						liveTint = ti
						model.Set(val)
						app.Set(val.Theme)
					},
				})
			}, testkit.WithSize(900, 2600), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			sl := tt.MustAccessByRole(ui.RoleSlider, "Interface color tint")
			y := sl.Bounds.Y + sl.Bounds.H/2
			tt.Press(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.25, Y: y}, 0)
			tt.MoveTo(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.85, Y: y})
			tt.Frame()
			if liveTint == tc.initial.Tint {
				t.Fatalf("drag did not preview tint change: got %+v", liveTint)
			}

			watching = true
			val.Theme = tc.replace
			liveTint = tc.replace.Tint
			model.Set(val)
			app.Set(tc.replace)
			tt.Frame()

			tt.MoveTo(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.65, Y: y})
			tt.Release(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.65, Y: y})
			tt.Frame()

			if stalePreviews != 0 || staleCommits != 0 {
				t.Fatalf("stale tint callbacks after theme replacement: previews=%d commits=%d", stalePreviews, staleCommits)
			}
			if val.Theme != tc.replace {
				t.Fatalf("replacement theme overwritten: got %+v want %+v", val.Theme, tc.replace)
			}
		})
	}
}

func TestThemeSectionResetPreservesReduceMotion(t *testing.T) {
	state := appearance.NewSettingsState()
	val := appearance.SettingsValue{
		Theme: theme.AppearanceOptions{
			Mode:         theme.AppearanceDark,
			Radius:       theme.RadiusSoft,
			ReduceMotion: true,
		},
		Zoom: 1,
	}
	model := ui.NewSignal(val)
	app := ui.NewSignal(val.Theme)

	tt := testkit.New(t, func() {
		theme.AdoptOptions(app)
		appearance.SettingsPanel(&state, model, appearance.SettingsOptions{
			HidePreview: true,
			OnThemeChange: func(next theme.AppearanceOptions) {
				val.Theme = next
				model.Set(val)
				app.Set(val.Theme)
			},
		})
	}, testkit.WithSize(900, 2600), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	if got := appearance.ThemeModifiedCount(val); got != 1 {
		t.Fatalf("ThemeModifiedCount = %d, want 1", got)
	}
	clickRole(t, tt, ui.RoleButton, "Reset (1)")
	if val.Theme.Radius != theme.RadiusCompact {
		t.Fatalf("Radius = %v, want RadiusCompact", val.Theme.Radius)
	}
	if !val.Theme.ReduceMotion {
		t.Fatal("theme section reset cleared Theme.ReduceMotion")
	}
}

func TestReadingSizeSliderEditsWithNaNAndInvalidReadingSize(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme theme.AppearanceOptions
	}{
		{
			name:  "nan-base-size",
			theme: theme.AppearanceOptions{Mode: theme.AppearanceDark, Typography: theme.TypographyOptions{BaseSize: float32(math.NaN())}},
		},
		{
			name:  "nan-reading-size",
			theme: theme.AppearanceOptions{Mode: theme.AppearanceDark, Typography: theme.TypographyOptions{ReadingSize: float32(math.NaN())}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := appearance.NewSettingsState()
			val := appearance.SettingsValue{Theme: tc.theme, Zoom: 1}
			model := ui.NewSignal(val)
			calls := 0

			tt := testkit.New(t, func() {
				appearance.SettingsPanel(&state, model, appearance.SettingsOptions{
					HidePreview: true,
					OnThemeChange: func(next theme.AppearanceOptions) {
						calls++
						val.Theme = next
						model.Set(val)
					},
				})
			}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			clickRole(t, tt, ui.RoleSlider, "Reading font size")
			tt.Key(0, ui.KeyRight)
			tt.Frame()

			if calls < 2 || val.Theme.Typography.ReadingSize != 19 {
				t.Fatalf("editing reading size failed: calls=%d readingSize=%v", calls, val.Theme.Typography.ReadingSize)
			}
		})
	}

	for _, bad := range []float32{-1, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		v := appearance.SettingsValue{
			Theme: theme.AppearanceOptions{
				Mode:       theme.AppearanceDark,
				Typography: theme.TypographyOptions{ReadingSize: bad},
			},
		}
		if got := appearance.LayoutModifiedCount(v); got != 0 {
			t.Fatalf("LayoutModifiedCount(ReadingSize=%v) = %d, want 0", bad, got)
		}
	}
}

func TestTintResetDraftsAndRejectedCommitRestoreHostPreview(t *testing.T) {
	t.Run("reset-drafts-mid-drag-restores-preview", func(t *testing.T) {
		state := appearance.NewSettingsState()
		initial := theme.TintPercent(25)
		val := appearance.SettingsValue{
			Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark, Tint: initial},
			Zoom:  1,
		}
		liveTint := initial
		previews := 0
		model := ui.NewSignal(val)

		tt := testkit.New(t, func() {
			appearance.SettingsPanel(&state, model, appearance.SettingsOptions{
				HidePreview: true,
				OnTintPreview: func(ti theme.Tint) {
					previews++
					liveTint = ti
				},
				OnTintCommit: func(ti theme.Tint) {
					val.Theme.Tint = ti
					liveTint = ti
					model.Set(val)
				},
			})
		}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		// Idle ResetDrafts must not fire spurious OnTintPreview.
		state.ResetDrafts()
		tt.Frame()
		if previews != 0 {
			t.Fatalf("idle ResetDrafts emitted %d OnTintPreview calls", previews)
		}

		sl := tt.MustAccessByRole(ui.RoleSlider, "Interface color tint")
		y := sl.Bounds.Y + sl.Bounds.H/2
		tt.Press(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.25, Y: y}, 0)
		tt.MoveTo(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.99, Y: y})
		tt.Frame()
		if liveTint == initial {
			t.Fatalf("expected liveTint to change during drag, got %+v", liveTint)
		}

		state.ResetDrafts()
		tt.Frame()
		if liveTint != initial {
			t.Fatalf("ResetDrafts mid-drag left stale host preview: got %+v want %+v", liveTint, initial)
		}
	})

	t.Run("rejected-commit-restores-preview", func(t *testing.T) {
		state := appearance.NewSettingsState()
		initial := theme.TintPercent(25)
		val := appearance.SettingsValue{
			Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark, Tint: initial},
			Zoom:  1,
		}
		liveTint := initial
		commits := 0
		model := ui.NewSignal(val)

		tt := testkit.New(t, func() {
			appearance.SettingsPanel(&state, model, appearance.SettingsOptions{
				HidePreview: true,
				OnTintPreview: func(ti theme.Tint) {
					liveTint = ti
				},
				OnTintCommit: func(theme.Tint) {
					commits++
					// Host rejects commit without updating model.
				},
			})
		}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		sl := tt.MustAccessByRole(ui.RoleSlider, "Interface color tint")
		y := sl.Bounds.Y + sl.Bounds.H/2
		tt.Press(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.25, Y: y}, 0)
		tt.MoveTo(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.65, Y: y})
		tt.Release(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.65, Y: y})
		tt.Frame()

		if commits != 1 {
			t.Fatalf("commits = %d, want 1", commits)
		}
		if liveTint != initial {
			t.Fatalf("rejected commit left stale host preview: got %+v want %+v", liveTint, initial)
		}
	})
}

func TestLayoutSectionResetPreservesOtherSectionDrafts(t *testing.T) {
	state := appearance.NewSettingsState()
	customCol := s.Hex("#123456")
	state.CustomAccent.Set(customCol)
	val := appearance.SettingsValue{
		Theme: theme.AppearanceOptions{
			Mode:       theme.AppearanceDark,
			Typography: theme.TypographyOptions{BaseSize: 15},
		},
		Zoom: 1,
	}
	model := ui.NewSignal(val)

	tt := testkit.New(t, func() {
		appearance.SettingsPanel(&state, model, appearance.SettingsOptions{
			HidePreview:   true,
			OnThemeChange: acceptTheme(model),
		})
	}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	clickRole(t, tt, ui.RoleButton, "Reset (1)")
	if model.Peek().Theme.Typography.BaseSize != 0 {
		t.Fatalf("layout reset did not clear BaseSize: %+v", model.Peek().Theme.Typography)
	}
	if state.CustomAccent.Peek() != customCol {
		t.Fatalf("layout section reset clobbered CustomAccent: got %v want %v", state.CustomAccent.Peek(), customCol)
	}
}

func TestCustomFontCatalogSystemDefaultOrderAndUnmatchedStack(t *testing.T) {
	state := appearance.NewSettingsState()
	val := appearance.SettingsValue{
		Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
		Zoom:  1,
	}
	model := ui.NewSignal(val)
	catalog := []appearance.FontChoice{
		{ID: "studio", Label: "Studio Sans", Family: "Studio Sans"},
		{ID: "system", Label: "My System"},
		{ID: "next", Label: "Studio Next", Family: "Studio Next"},
	}

	tt := testkit.New(t, func() {
		appearance.SettingsPanel(&state, model, appearance.SettingsOptions{
			HidePreview:   true,
			UIFonts:       func() []appearance.FontChoice { return catalog },
			MonoFonts:     func() []appearance.FontChoice { return catalog },
			OnThemeChange: acceptTheme(model),
		})
	}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	uiSel := tt.MustAccessByRole(ui.RolePopUpButton, "Interface font")
	if uiSel.Value != "My System" {
		t.Fatalf("empty UIFont showed %q, want My System", uiSel.Value)
	}
	choose(t, tt, "Interface font", "Studio Sans")
	if model.Peek().Theme.Typography.UIFont != "Studio Sans" {
		t.Fatalf("selecting first choice produced %q", model.Peek().Theme.Typography.UIFont)
	}
	if got := tt.MustAccessByRole(ui.RolePopUpButton, "Interface font").Value; got != "Studio Sans" {
		t.Fatalf("selected first choice displayed %q, want Studio Sans", got)
	}
	choose(t, tt, "Interface font", "My System")
	if model.Peek().Theme.Typography.UIFont != "" {
		t.Fatalf("selecting My System produced %q, want empty", model.Peek().Theme.Typography.UIFont)
	}
	if got := tt.MustAccessByRole(ui.RolePopUpButton, "Interface font").Value; got != "My System" {
		t.Fatalf("after selecting My System displayed %q, want My System", got)
	}

	cur := model.Peek()
	cur.Theme.Typography.UIFont = "Charter, serif"
	model.Set(cur)
	tt.Frame()
	if got := tt.MustAccessByRole(ui.RolePopUpButton, "Interface font").Value; got != "Charter" {
		t.Fatalf("unmatched UIFont displayed %q, want Charter", got)
	}
}

func TestReadingFontCustomStackStartingWithGeorgia(t *testing.T) {
	state := appearance.NewSettingsState()
	state.AdvancedTypographyOpen.Set(true)
	val := appearance.SettingsValue{
		Theme: theme.AppearanceOptions{
			Mode:       theme.AppearanceDark,
			Typography: theme.TypographyOptions{ReadingFont: "Old Font"},
		},
		Zoom: 1,
	}
	model := ui.NewSignal(val)

	tt := testkit.New(t, func() {
		appearance.SettingsPanel(&state, model, appearance.SettingsOptions{
			HidePreview:   true,
			OnThemeChange: acceptTheme(model),
		})
	}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Host switches ReadingFont to a custom stack that starts with Georgia.
	cur := model.Peek()
	cur.Theme.Typography.ReadingFont = "Georgia, Noto Serif SC, serif"
	model.Set(cur)
	tt.Frame()

	assertReadingFont(t, tt, "14", "Custom font stack", "Georgia, Noto Serif SC, serif")
	if model.Peek().Theme.Typography.ReadingFont != "Georgia, Noto Serif SC, serif" {
		t.Fatalf("custom Georgia stack overwritten: %q", model.Peek().Theme.Typography.ReadingFont)
	}

	// Host clears ReadingFont externally; reopening Custom must not resurrect old draft.
	cur = model.Peek()
	cur.Theme.Typography.ReadingFont = ""
	model.Set(cur)
	tt.Frame()
	choose(t, tt, "Dedicated reading font", "Custom font stack")
	assertReadingFont(t, tt, "14", "Custom font stack", "")
	if model.Peek().Theme.Typography.ReadingFont != "" {
		t.Fatalf("reopening Custom after external clear resurrected %q", model.Peek().Theme.Typography.ReadingFont)
	}
}

func TestMotionFPSAndTooltipDelayConsistency(t *testing.T) {
	state := appearance.NewSettingsState()
	state.PreviewExpanded.Set(true)
	state.MotionAdvancedOpen.Set(true)
	val := appearance.SettingsValue{
		Theme:        theme.AppearanceOptions{Mode: theme.AppearanceDark},
		Zoom:         1,
		Motion:       motion.Policy{MaxFPS: 75},
		TooltipDelay: 750 * time.Millisecond,
	}
	model := ui.NewSignal(val)
	var summary string

	tt := testkit.New(t, func() {
		ui.Effect(func() { summary = appearance.ContextSummary(model.Get()) })
		appearance.SettingsPanel(&state, model, appearance.SettingsOptions{
			OnMotionChange: func(p motion.Policy) {
				cur := model.Peek()
				cur.Motion = p
				model.Set(cur)
			},
			OnTooltipDelayChange: func(d time.Duration) {
				cur := model.Peek()
				cur.TooltipDelay = d
				model.Set(cur)
			},
		})
	}, testkit.WithSize(900, 3200), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	if got := appearance.MotionModifiedCount(val); got != 2 {
		t.Fatalf("MotionModifiedCount(75 FPS, 750ms) = %d, want 2", got)
	}
	if !strings.Contains(summary, "75 FPS") {
		t.Fatalf("ContextSummary missing 75 FPS: %q", summary)
	}
	if tt.MustAccessByRole(ui.RoleRadio, "Uncapped (Auto)").Checked {
		t.Fatal("custom 75 FPS must not check Uncapped (Auto)")
	}
	if !tt.HasText("750 ms") {
		t.Fatalf("tooltip delay summary missing 750 ms: %v", tt.Texts())
	}
	if tt.MustAccessByRole(ui.RoleRadio, "Standard (600 ms)").Checked {
		t.Fatal("custom 750 ms tooltip delay must not check Standard (600 ms)")
	}

	// Non-positive and non-finite MaxFPS and negative TooltipDelay resolve to defaults.
	for _, badFPS := range []float32{-1, float32(math.NaN()), float32(math.Inf(1))} {
		cur := appearance.SettingsValue{
			Theme:        theme.AppearanceOptions{Mode: theme.AppearanceDark},
			Motion:       motion.Policy{MaxFPS: badFPS},
			TooltipDelay: -time.Second,
		}
		if got := appearance.MotionModifiedCount(cur); got != 0 {
			t.Fatalf("MotionModifiedCount(fps=%v, delay=-1s) = %d, want 0", badFPS, got)
		}
		model.Set(cur)
		tt.Frame()
		if !strings.Contains(summary, "Auto FPS") {
			t.Fatalf("ContextSummary(fps=%v) = %q, want Auto FPS", badFPS, summary)
		}
		for _, txt := range tt.Texts() {
			if strings.Contains(txt, "-9223372036854775808") {
				t.Fatalf("overflowed FPS text rendered for fps=%v: %q", badFPS, txt)
			}
		}
		if !tt.MustAccessByRole(ui.RoleRadio, "Uncapped (Auto)").Checked {
			t.Fatalf("invalid fps=%v should select Uncapped (Auto)", badFPS)
		}
		if !tt.MustAccessByRole(ui.RoleRadio, "Standard (600 ms)").Checked {
			t.Fatal("negative tooltip delay should select Standard (600 ms)")
		}
	}
}

func TestTransparentAndTranslucentAccentChoicesNormalized(t *testing.T) {
	state := appearance.NewSettingsState()
	val := appearance.SettingsValue{
		Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
		Zoom:  1,
	}
	model := ui.NewSignal(val)

	tt := testkit.New(t, func() {
		appearance.SettingsPanel(&state, model, appearance.SettingsOptions{
			HidePreview: true,
			Accents: func() []appearance.AccentChoice {
				return []appearance.AccentChoice{
					{ID: "transparent", Label: "Ghost", Color: s.Color{R: 255, A: 0}},
					{ID: "semi", Label: "SemiBlue", Color: s.RGBA(0x28, 0x67, 0xA8, 0.5)},
					{ID: "opaque-dup", Label: "DupBlue", Color: s.RGB(0x28, 0x67, 0xA8)},
					{ID: "sym", Label: "Dynamic", Color: s.Palette.Accent},
				}
			},
			OnThemeChange: acceptTheme(model),
		})
	}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Primary accent · Ghost"); ok {
		t.Fatal("transparent accent choice must be filtered out")
	}
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Primary accent · DupBlue"); ok {
		t.Fatal("opaque duplicate of normalized translucent accent must be deduplicated")
	}
	clickRole(t, tt, ui.RoleToggleButton, "Primary accent · SemiBlue")
	if model.Peek().Theme.Accent != s.RGB(0x28, 0x67, 0xA8) {
		t.Fatalf("committed accent = %+v, want opaque #2867A8", model.Peek().Theme.Accent)
	}
	if !tt.MustAccessByRole(ui.RoleToggleButton, "Primary accent · SemiBlue").Checked {
		t.Fatal("normalized accent swatch did not show checked state")
	}
	clickRole(t, tt, ui.RoleToggleButton, "Primary accent · Dynamic")
	if model.Peek().Theme.Accent != s.Palette.Accent {
		t.Fatalf("symbolic accent not preserved: %+v", model.Peek().Theme.Accent)
	}
}

func TestBoundedShortViewportExpandCollapseKeepsToggleFocus(t *testing.T) {
	t.Run("short-viewport-space-expand-enter-collapse", func(t *testing.T) {
		st := appearance.NewSettingsState()
		val := ui.NewSignal(appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark}})

		tt := testkit.New(t, func() {
			appearance.SettingsPanel(&st, val, appearance.SettingsOptions{ViewportHeight: 360})
		}, testkit.WithSize(870, 560), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		tt.MustFocus("Show")
		tt.Key(0, ui.KeySpace)
		tt.SettleMotion(time.Second)
		if !st.PreviewExpanded.Peek() {
			t.Fatal("Space did not expand preview")
		}
		if !tt.Focused("Hide") {
			t.Fatal("expanding bounded preview in 360 DIP viewport lost focus on Hide")
		}

		tt.Key(0, ui.KeyEnter)
		tt.SettleMotion(time.Second)
		if st.PreviewExpanded.Peek() {
			t.Fatal("Enter did not collapse preview")
		}
		if !tt.Focused("Show") {
			t.Fatal("collapsing bounded preview lost focus on Show")
		}
	})

	t.Run("fill-height-resize-preserves-hide-focus", func(t *testing.T) {
		st := appearance.NewSettingsState()
		st.PreviewExpanded.Set(true)
		val := ui.NewSignal(appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark}})

		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				appearance.SettingsPanel(&st, val, appearance.SettingsOptions{FillHeight: true})
			})
		}, testkit.WithSize(860, 480), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		tt.MustFocus("Hide")
		tt.Resize(860, 1200)
		tt.SettleMotion(time.Second)
		if !tt.Focused("Hide") {
			t.Fatal("resizing from flow to pinned lost focus on Hide")
		}
	})
}

func TestBoundedLongDescriptionKeepsStageReachable(t *testing.T) {
	st := appearance.NewSettingsState()
	val := ui.NewSignal(appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark}})
	longDesc := strings.Repeat("Configure visual contrast, layout density, typography scale, and motion pacing across workspaces. ", 18)
	desc := ui.NewSignal(longDesc)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8)).Children(func() {
			appearance.SettingsPanel(&st, val, appearance.SettingsOptions{
				FillHeight:  true,
				Description: desc.Get,
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	show := tt.MustAccessByRole(ui.RoleButton, "Show")
	if show.Bounds.Y+show.Bounds.H > 360 || show.Bounds.Y < 0 {
		t.Fatalf("long description pushed Show button out of 360 DIP window: bounds=%+v", show.Bounds)
	}
	for range 10 {
		tt.Wheel(ui.Point{X: 240, Y: min(350, show.Bounds.Y+show.Bounds.H+20)}, 0, 180, false, 0)
	}
	tt.Frame()
	if st.PreviewScroll.Y() <= 0 {
		t.Fatalf("stage scroll unreachable with long description: scrollY=%.1f show=%+v", st.PreviewScroll.Y(), show.Bounds)
	}

	desc.Set("Short description.")
	tt.Frame()
	shortShow := tt.MustAccessByRole(ui.RoleButton, "Show")
	if shortShow.Bounds.Y >= show.Bounds.Y {
		t.Fatalf("restoring short description did not reclaim header height: shortY=%.1f longY=%.1f", shortShow.Bounds.Y, show.Bounds.Y)
	}
}

func TestBaseSizeExtremeAndFractionalConsistency(t *testing.T) {
	t.Run("max-float32-clamps-to-max-not-min", func(t *testing.T) {
		st := appearance.NewSettingsState()
		st.AdvancedTypographyOpen.Set(true)
		val := appearance.SettingsValue{
			Theme: theme.AppearanceOptions{
				Mode:       theme.AppearanceDark,
				Typography: theme.TypographyOptions{BaseSize: math.MaxFloat32},
			},
			Zoom: 1,
		}
		model := ui.NewSignal(val)
		tt := testkit.New(t, func() {
			appearance.SettingsPanel(&st, model, appearance.SettingsOptions{HidePreview: true})
		}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		if got := appearance.LayoutModifiedCount(val); got != 1 {
			t.Fatalf("LayoutModifiedCount(MaxFloat32) = %d, want 1", got)
		}
		if !tt.MustAccessByRole(ui.RoleRadio, "16").Checked {
			t.Fatal("BaseSize=MaxFloat32 did not select 16 DIP")
		}
		if !tt.HasText("Follow UI (18 DIP)") {
			t.Fatalf("BaseSize=MaxFloat32 Follow UI label mismatch: %v", tt.Texts())
		}
	})

	t.Run("fractional-base-size-counts-as-modified", func(t *testing.T) {
		st := appearance.NewSettingsState()
		st.AdvancedTypographyOpen.Set(true)
		val := appearance.SettingsValue{
			Theme: theme.AppearanceOptions{
				Mode:       theme.AppearanceDark,
				Typography: theme.TypographyOptions{BaseSize: 14.25},
			},
			Zoom: 1,
		}
		model := ui.NewSignal(val)
		tt := testkit.New(t, func() {
			appearance.SettingsPanel(&st, model, appearance.SettingsOptions{HidePreview: true})
		}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		if got := appearance.LayoutModifiedCount(val); got != 1 {
			t.Fatalf("LayoutModifiedCount(14.25) = %d, want 1", got)
		}
		if restore := tt.MustAccessByRole(ui.RoleButton, "Restore defaults"); restore.Disabled {
			t.Fatal("Restore defaults disabled for fractional BaseSize 14.25")
		}
	})
}

func TestZoomExtremeAndCustomConsistency(t *testing.T) {
	st := appearance.NewSettingsState()
	val := appearance.SettingsValue{
		Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
		Zoom:  1.11,
	}
	model := ui.NewSignal(val)
	var summary string
	var picked float32

	tt := testkit.New(t, func() {
		ui.Effect(func() { summary = appearance.ContextSummary(model.Get()) })
		appearance.SettingsPanel(&st, model, appearance.SettingsOptions{
			HidePreview: true,
			OnZoomChange: func(z float32) {
				picked = z
				cur := model.Peek()
				cur.Zoom = z
				model.Set(cur)
			},
		})
	}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	if !strings.Contains(summary, "111%") {
		t.Fatalf("ContextSummary(1.11) = %q, want 111%%", summary)
	}
	if tt.MustAccessByRole(ui.RoleRadio, "110%").Checked {
		t.Fatal("custom zoom 1.11 must not check 110%")
	}
	clickRole(t, tt, ui.RoleRadio, "110%")
	if math.Abs(float64(picked-1.10)) > 0.001 {
		t.Fatalf("clicking 110%% from custom 1.11 emitted %v", picked)
	}

	cur := model.Peek()
	cur.Zoom = math.MaxFloat32
	model.Set(cur)
	tt.Frame()
	if strings.Contains(summary, "-") || !strings.Contains(summary, "500%") {
		t.Fatalf("ContextSummary(MaxFloat32) = %q, want clamped 500%%", summary)
	}
}

func TestUnknownAndLiteralMoonPresetConsistency(t *testing.T) {
	for _, id := range []theme.PresetID{"unknown", theme.PresetPaperSlate, "moon"} {
		t.Run(string(id), func(t *testing.T) {
			st := appearance.NewSettingsState()
			val := appearance.SettingsValue{
				Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: id},
				Zoom:  1,
			}
			model := ui.NewSignal(val)
			var summary string

			tt := testkit.New(t, func() {
				ui.Effect(func() { summary = appearance.ContextSummary(model.Get()) })
				appearance.SettingsPanel(&st, model, appearance.SettingsOptions{
					HidePreview:   true,
					OnThemeChange: acceptTheme(model),
				})
			}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			if !strings.Contains(summary, "Warm Charcoal") {
				t.Fatalf("summary(%q) = %q, want Warm Charcoal", id, summary)
			}
			if !tt.MustAccessByRole(ui.RoleRadio, "Warm Charcoal").Checked {
				t.Fatalf("DarkPreset=%q did not check Warm Charcoal", id)
			}
			if got := appearance.ThemeModifiedCount(val); got != 0 {
				t.Fatalf("ThemeModifiedCount(DarkPreset=%q) = %d, want 0", id, got)
			}
			clickRole(t, tt, ui.RoleRadio, "Quiet Noir")
			if model.Peek().Theme.DarkPreset != theme.PresetQuietNoir {
				t.Fatalf("selecting Quiet Noir from %q produced %q", id, model.Peek().Theme.DarkPreset)
			}
		})
	}
}

func TestTintArrowKeyCommitAvoidsSliderRemount(t *testing.T) {
	st := appearance.NewSettingsState()
	val := appearance.SettingsValue{
		Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark, Tint: theme.TintPercent(25)},
		Zoom:  1,
	}
	model := ui.NewSignal(val)

	tt := testkit.New(t, func() {
		appearance.SettingsPanel(&st, model, appearance.SettingsOptions{
			HidePreview: true,
			OnTintCommit: func(ti theme.Tint) {
				cur := model.Peek()
				cur.Theme.Tint = ti
				model.Set(cur)
			},
		})
	}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	sl := tt.MustAccessByRole(ui.RoleSlider, "Interface color tint")
	tt.ClickAt(center(sl.Bounds))
	tt.Frame()
	if !tt.MustAccessByRole(ui.RoleSlider, "Interface color tint").Focused {
		t.Fatal("tint slider did not take focus")
	}
	before := model.Peek().Theme.Tint
	tt.AssertBudget("tint arrow commit", testkit.Budget{Made: testkit.Zero}, func() {
		tt.Key(0, ui.KeyRight)
		tt.Frame()
	})
	if !model.Peek().Theme.Tint.IsSet() || model.Peek().Theme.Tint == before {
		t.Fatalf("arrow key did not commit tint: before=%+v after=%+v", before, model.Peek().Theme.Tint)
	}
}

func TestNarrowWorkbenchComposerFooterFits(t *testing.T) {
	st := appearance.ThemePickerState{PreviewExpanded: ui.NewSignal(true)}
	model := ui.NewSignal(theme.AppearanceOptions{
		Mode:       theme.AppearanceDark,
		Typography: theme.TypographyOptions{BaseSize: 16},
	})
	for _, width := range []float32{220, 260} {
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
				appearance.ThemePicker(&st, model, appearance.ThemePickerOptions{
					ReadingWidth: func() appearance.ReadingWidth { return appearance.ReadingWidthFull },
					Motion:       func() motion.Policy { return motion.Policy{ReduceMotion: true} },
					OnChange:     model.Set,
				})
			})
		}, testkit.WithSize(width, 1200), testkit.WithReduceMotion(true))
		for _, tc := range []struct {
			loc   string
			badge string
		}{
			{"en", "Reduced motion"},
			{"zh-Hans", "减少动效"},
		} {
			tt.SetLocale(tc.loc)
			tt.Frame()
			r := tt.MustFind(tc.badge)
			if r.X < 0 || r.X+r.W > width+0.5 {
				t.Fatalf("width=%.0f locale=%s footer badge %q overflowed viewport: %+v", width, tc.loc, tc.badge, r)
			}
		}
		tt.Close()
	}
}

func TestThemePickerCollapseAnimationKeepsWorkbenchVisibleMidFrame(t *testing.T) {
	st := appearance.ThemePickerState{PreviewExpanded: ui.NewSignal(true)}
	model := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceDark})

	tt := testkit.New(t, func() {
		appearance.ThemePicker(&st, model, appearance.ThemePickerOptions{
			OnChange: model.Set,
		})
	}, testkit.WithSize(840, 960))
	tt.SetLocale("en")
	tt.SettleMotion(time.Second)

	if !tt.HasText("Scan") {
		t.Fatal("expanded ThemePicker missing workbench content")
	}
	expandedScan := tt.MustFind("Scan")
	if expandedScan.H <= 0 {
		t.Fatalf("unexpected expanded Scan rect: %+v", expandedScan)
	}

	// Collapse with normal motion enabled and inspect mid-animation frame.
	clickText(t, tt, "Live preview")
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("Scan") {
		t.Fatal("workbench content vanished immediately during collapse animation")
	}

	tt.SettleMotion(time.Second)
	// Update theme while collapsed, then re-expand and verify workbench resyncs.
	model.Set(theme.AppearanceOptions{Mode: theme.AppearanceLight, Radius: theme.RadiusSoft})
	tt.Frame()
	clickText(t, tt, "Live preview")
	tt.SettleMotion(time.Second)
	if !tt.HasText("Soft") {
		t.Fatalf("re-expanded workbench did not pick up updated radius: %v", tt.Texts())
	}
}

func TestUnknownNonEmptyCodeStyleResolvesToMilaAndAllowsReset(t *testing.T) {
	st := appearance.NewSettingsState()
	st.ContrastOpen.Set(true)
	val := appearance.SettingsValue{
		Theme:     theme.AppearanceOptions{Mode: theme.AppearanceDark},
		CodeStyle: codeblock.CodeStyle("unknown-palette"),
		Zoom:      1,
	}
	model := ui.NewSignal(val)
	resetCalls := 0

	tt := testkit.New(t, func() {
		appearance.SettingsPanel(&st, model, appearance.SettingsOptions{
			HidePreview: true,
			OnCodeStyleChange: func(cs codeblock.CodeStyle) {
				resetCalls++
				cur := model.Peek()
				cur.CodeStyle = cs
				model.Set(cur)
			},
		})
	}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	if got := appearance.ThemeModifiedCount(val); got != 1 {
		t.Fatalf("ThemeModifiedCount(unknown CodeStyle) = %d, want 1", got)
	}
	sel := tt.MustAccessByRole(ui.RolePopUpButton, "Code syntax theme")
	if sel.Value != "Mila" {
		t.Fatalf("unknown CodeStyle selector value = %q, want Mila", sel.Value)
	}
	clickRole(t, tt, ui.RoleButton, "Code syntax theme · Reset to default")
	if resetCalls != 1 || model.Peek().CodeStyle != codeblock.CodeStyleAuto {
		t.Fatalf("single-row reset failed: calls=%d style=%q", resetCalls, model.Peek().CodeStyle)
	}
}

func TestTintDragBackToOriginDoesNotLeakPreviewOnIdleResetDrafts(t *testing.T) {
	st := appearance.NewSettingsState()
	initial := theme.TintPercent(25)
	val := appearance.SettingsValue{
		Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark, Tint: initial},
		Zoom:  1,
	}
	model := ui.NewSignal(val)
	var preview theme.Tint
	previews, commits := 0, 0

	tt := testkit.New(t, func() {
		appearance.SettingsPanel(&st, model, appearance.SettingsOptions{
			HidePreview: true,
			OnTintPreview: func(ti theme.Tint) {
				preview = ti
				previews++
			},
			OnTintCommit: func(ti theme.Tint) {
				commits++
				cur := model.Peek()
				cur.Theme.Tint = ti
				model.Set(cur)
			},
		})
	}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	sl := tt.MustAccessByRole(ui.RoleSlider, "Interface color tint")
	y := sl.Bounds.Y + sl.Bounds.H/2
	originX := sl.Bounds.X + sl.Bounds.W*0.25
	tt.Press(ui.Point{X: originX, Y: y}, 0)
	tt.MoveTo(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.80, Y: y})
	if previews == 0 || preview == initial {
		t.Fatalf("drag did not preview a new tint: calls=%d tint=%+v", previews, preview)
	}
	tt.MoveTo(ui.Point{X: originX, Y: y})
	tt.Release(ui.Point{X: originX, Y: y})
	tt.Frame()

	if preview != initial || commits != 0 {
		t.Fatalf("return to origin: preview=%+v commits=%d, want %+v and no commits", preview, commits, initial)
	}
	previews = 0
	st.ResetDrafts()
	tt.Frame()
	if previews != 0 {
		t.Fatalf("idle ResetDrafts after drag-back-to-origin emitted %d OnTintPreview calls", previews)
	}
}

func TestBoundedPreviewExpandsWithSameBatchTintUpdate(t *testing.T) {
	st := appearance.NewSettingsState()
	v := appearance.SettingsValue{Theme: theme.AppearanceOptions{Tint: theme.TintPercent(25)}}
	model := ui.NewSignal(v)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			button.Button("Open preview", button.Options{}).OnClick(func() {
				st.PreviewExpanded.Set(true)
				v.Theme.Tint = theme.TintPercent(80)
				model.Set(v)
			})
			appearance.SettingsPanel(&st, model, appearance.SettingsOptions{ViewportHeight: 760})
		})
	}, testkit.WithSize(900, 900), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	tt.MustFind("16 DIP · 25% tint")

	clickRole(t, tt, ui.RoleButton, "Open preview")
	tt.MustFind("Hide")
	tt.MustFind("16 DIP · 80% tint")
}

func TestTintCommitAcceptsFinalValueAfterIntermediateFlush(t *testing.T) {
	model := ui.NewSignal(appearance.SettingsValue{Theme: theme.AppearanceOptions{Tint: theme.TintPercent(25)}})
	var preview theme.Tint
	tt := testkit.New(t, func() {
		appearance.SettingsPanel(nil, model, appearance.SettingsOptions{
			HidePreview:   true,
			OnTintPreview: func(ti theme.Tint) { preview = ti },
			OnTintCommit: func(ti theme.Tint) {
				v := model.Peek()
				v.Theme.Tint = theme.TintPercent(50)
				model.Set(v)
				ui.Flush()
				v.Theme.Tint = ti
				model.Set(v)
			},
		})
	}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	sl := tt.MustAccessByRole(ui.RoleSlider, "Interface color tint")
	tt.ClickAt(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.8, Y: center(sl.Bounds).Y})
	tt.Frame()
	sl = tt.MustAccessByRole(ui.RoleSlider, "Interface color tint")
	if got := model.Peek().Theme.Tint; got != theme.TintPercent(80) || sl.Now != 80 {
		t.Errorf("after commit: host=%+v slider=%g, want both at 80%%", got, sl.Now)
	}
	preview = theme.Tint{}
	tt.Press(center(sl.Bounds), 0)
	tt.MoveTo(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.25, Y: center(sl.Bounds).Y})
	if preview != theme.TintPercent(25) {
		t.Errorf("next drag preview=%+v, want 25%%", preview)
	}
	tt.CancelPress()
}

func TestReadingSizeCancelPreservesNegativeBaseAfterNaN(t *testing.T) {
	v := appearance.SettingsValue{}
	v.Theme.Typography.BaseSize = float32(math.NaN())
	model := ui.NewSignal(v)
	tt := testkit.New(t, func() {
		appearance.SettingsPanel(nil, model, appearance.SettingsOptions{
			HidePreview:   true,
			OnThemeChange: acceptTheme(model),
		})
	}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	v.Theme.Typography.BaseSize = -1
	model.Set(v)
	tt.Frame()

	sl := tt.MustAccessByRole(ui.RoleSlider, "Reading font size")
	tt.Press(center(sl.Bounds), 0)
	if model.Peek().Theme.Typography.ReadingSize == 0 {
		t.Fatal("reading size did not change during drag")
	}
	tt.CancelPress()
	tt.Frame()
	if got := model.Peek().Theme.Typography; got.BaseSize != -1 || got.ReadingSize != 0 {
		t.Fatalf("cancel restored base=%g reading=%g, want -1 and 0", got.BaseSize, got.ReadingSize)
	}
}
