package appearance_test

import (
	"math"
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

func clickRole(t *testing.T, tt *testkit.Harness, role ui.AccessRole, name string) {
	t.Helper()
	node, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing control role=%v name=%q (texts=%v)", role, name, tt.Texts())
	}
	tt.ClickAt(ui.Point{X: node.Bounds.X + node.Bounds.W/2, Y: node.Bounds.Y + node.Bounds.H/2})
	tt.Frame()
}

func clickText(t *testing.T, tt *testkit.Harness, text string) {
	t.Helper()
	rect, ok := tt.Find(text)
	if !ok {
		t.Fatalf("missing text %q (texts=%v)", text, tt.Texts())
	}
	tt.ClickAt(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	tt.Frame()
}

func TestThemePickerModesPresetsOLEDAndPreview(t *testing.T) {
	var state appearance.ThemePickerState
	opts := theme.AppearanceOptions{Mode: theme.AppearanceDark}
	model := ui.NewSignal(opts)
	changes := 0

	tt := testkit.New(t, func() {
		theme.AdoptOptions(model)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Background(s.Palette.Background)).Children(func() {
			appearance.ThemePicker(&state, model, appearance.ThemePickerOptions{
				OnChange: func(next theme.AppearanceOptions) {
					changes++
					opts = next
					model.Set(opts)
				},
			})
		})
	}, testkit.WithSize(840, 760), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// All three mode cards render with active preset subtitles.
	for _, label := range []string{"Moon bright", "Moon dark", "Pure Black OLED"} {
		if _, ok := tt.AccessByRole(ui.RoleRadio, label); !ok {
			t.Fatalf("missing mode card %q", label)
		}
	}
	if !tt.HasText("True black") {
		t.Fatalf("missing OLED mode subtitle: %v", tt.Texts())
	}
	// Layer 3 preview starts collapsed.
	if state.PreviewExpanded.Peek() || tt.HasText("Scan") {
		t.Fatal("Layer 3 live preview must start collapsed")
	}

	// Dark has 4 selectable presets.
	for _, name := range []string{"Warm Charcoal", "Quiet Noir", "Graphite Ember", "Midnight Slate"} {
		if _, ok := tt.AccessByRole(ui.RoleRadio, name); !ok {
			t.Fatalf("missing dark preset card %q", name)
		}
	}
	clickRole(t, tt, ui.RoleRadio, "Quiet Noir")
	if opts.DarkPreset != theme.PresetQuietNoir {
		t.Fatalf("DarkPreset = %v, want PresetQuietNoir", opts.DarkPreset)
	}

	// Switch to Light: shows 4 light presets and picks Paper Slate independently.
	clickRole(t, tt, ui.RoleRadio, "Moon bright")
	if opts.Mode != theme.AppearanceLight || opts.DarkPreset != theme.PresetQuietNoir {
		t.Fatalf("switching to Light altered DarkPreset: %+v", opts)
	}
	for _, name := range []string{"Warm Stone", "Paper Slate", "Mist Slate", "Paper Ink"} {
		if _, ok := tt.AccessByRole(ui.RoleRadio, name); !ok {
			t.Fatalf("missing light preset card %q", name)
		}
	}
	clickRole(t, tt, ui.RoleRadio, "Paper Slate")
	if opts.LightPreset != theme.PresetPaperSlate || opts.DarkPreset != theme.PresetQuietNoir {
		t.Fatalf("presets not independent: %+v", opts)
	}
	// Clicking already-selected preset and already-selected mode must not emit OnChange.
	snapLight := opts
	clickRole(t, tt, ui.RoleRadio, "Paper Slate")
	clickRole(t, tt, ui.RoleRadio, "Moon bright")
	if changes != 3 || opts != snapLight {
		t.Fatalf("redundant clicks emitted OnChange: changes=%d opts=%+v want 3 / %+v", changes, opts, snapLight)
	}
	// Mode card subtitles update to reflect each polarity's remembered preset.
	if !tt.HasText("Paper Slate") || !tt.HasText("Quiet Noir") {
		t.Fatalf("expected active preset subtitles on mode cards: %v", tt.Texts())
	}

	// Switch to Pure Black OLED: collapses Layer 2 into a single notice with zero preset radios.
	clickRole(t, tt, ui.RoleRadio, "Pure Black OLED")
	if opts.Mode != theme.AppearanceBlack {
		t.Fatalf("Mode = %v, want AppearanceBlack", opts.Mode)
	}
	if !tt.HasText("Pure Black OLED uses its own bespoke palette instead of light or dark presets.") {
		t.Fatal("missing OLED preset notice strip")
	}
	for _, name := range []string{"Warm Charcoal", "Quiet Noir", "Graphite Ember", "Midnight Slate", "Warm Stone", "Paper Slate", "Mist Slate", "Paper Ink"} {
		if _, ok := tt.AccessByRole(ui.RoleRadio, name); ok {
			t.Fatalf("OLED mode must not render preset radio card %q", name)
		}
	}
	if changes != 4 {
		t.Fatalf("expected exactly 4 OnChange callbacks, got %d", changes)
	}
	// Clicking already-selected OLED mode keeps changes at 4 and snapshot unchanged.
	snapOLED := opts
	clickRole(t, tt, ui.RoleRadio, "Pure Black OLED")
	if changes != 4 || opts != snapOLED {
		t.Fatalf("re-clicking selected OLED mode altered callbacks/state: changes=%d opts=%+v", changes, opts)
	}

	// Expanding Layer 3 live preview reveals real workbench controls.
	clickText(t, tt, "Live preview")
	if !state.PreviewExpanded.Peek() || !tt.HasExactText("Home") || !tt.HasText("Scan") {
		t.Fatalf("expanding Layer 3 preview did not render workbench: expanded=%v texts=%v", state.PreviewExpanded.Peek(), tt.Texts())
	}

	// Idle state must settle with zero pending frames.
	tt.Advance(time.Second)
	tt.Frame()
	if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
		t.Fatal("idle ThemePicker left pending frames or timers")
	}
}

func TestThemePickerHidePreviewAndDisabled(t *testing.T) {
	var state appearance.ThemePickerState
	opts := theme.AppearanceOptions{Mode: theme.AppearanceLight}
	model := ui.NewSignal(opts)
	called := false

	tt := testkit.New(t, func() {
		theme.AdoptOptions(model)
		appearance.ThemePicker(&state, model, appearance.ThemePickerOptions{
			HidePreview: true,
			OnChange: func(next theme.AppearanceOptions) {
				called = true
				opts = next
			},
		}).Disabled(true)
	}, testkit.WithSize(760, 420), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	if tt.HasText("Live preview") {
		t.Fatal("HidePreview=true must omit the Layer 3 expandable preview card")
	}
	lightCard, ok := tt.AccessByRole(ui.RoleRadio, "Moon bright")
	if !ok || !lightCard.Disabled || !lightCard.Checked {
		t.Fatalf("selected Moon bright mode card must retain checked state when disabled: ok=%v node=%+v", ok, lightCard)
	}
	presetCard, ok := tt.AccessByRole(ui.RoleRadio, "Warm Stone")
	if !ok || !presetCard.Disabled || !presetCard.Checked {
		t.Fatalf("selected Warm Stone preset card must retain checked state when disabled: ok=%v node=%+v", ok, presetCard)
	}
	darkCard, ok := tt.AccessByRole(ui.RoleRadio, "Moon dark")
	if !ok || !darkCard.Disabled {
		t.Fatalf("Moon dark mode card must be disabled: ok=%v node=%+v", ok, darkCard)
	}
	tt.ClickAt(ui.Point{X: darkCard.Bounds.X + darkCard.Bounds.W/2, Y: darkCard.Bounds.Y + darkCard.Bounds.H/2})
	tt.Frame()
	if called || opts.Mode != theme.AppearanceLight {
		t.Fatalf("disabled ThemePicker accepted input: called=%v mode=%v", called, opts.Mode)
	}
}

func TestSettingsPanelCallbacksPreviewPinOLEDAndHelpers(t *testing.T) {
	state := appearance.NewSettingsState()
	val := appearance.SettingsValue{
		Theme:        theme.AppearanceOptions{Mode: theme.AppearanceDark},
		Zoom:         1,
		ReadingWidth: appearance.ReadingWidthRegular,
	}
	model := ui.NewSignal(val)
	app := ui.NewSignal(val.Theme)

	var (
		tintPreviews   int
		tintCommits    int
		resetCalls     int
		defaultAccents []appearance.AccentChoice
	)

	build := func(bounded bool) *testkit.Harness {
		var vh float32
		if bounded {
			vh = 700
		}
		return testkit.New(t, func() {
			theme.AdoptOptions(app)
			motion.Adopt(func() motion.Policy { return model.Get().Motion })
			ui.Effect(func() { defaultAccents = appearance.DefaultAccents() })
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Background(s.Palette.Background)).Children(func() {
				appearance.SettingsPanel(state, model, appearance.SettingsOptions{
					ViewportHeight: vh,
					OnThemeChange: func(next theme.AppearanceOptions) {
						val.Theme = next
						model.Set(val)
						app.Set(val.Theme)
					},
					OnTintPreview: func(ti theme.Tint) {
						tintPreviews++
						previewOpts := val.Theme
						previewOpts.Tint = ti
						app.Set(previewOpts)
					},
					OnTintCommit: func(ti theme.Tint) {
						tintCommits++
						val.Theme.Tint = ti
						model.Set(val)
						app.Set(val.Theme)
					},
					OnCodeStyleChange: func(s codeblock.CodeStyle) {
						val.CodeStyle = s
						model.Set(val)
					},
					OnZoomChange: func(z float32) {
						val.Zoom = z
						model.Set(val)
					},
					OnReadingWidthChange: func(rw appearance.ReadingWidth) {
						val.ReadingWidth = rw
						model.Set(val)
					},
					OnMotionChange: func(p motion.Policy) {
						val.Motion = p
						model.Set(val)
					},
					OnTooltipDelayChange: func(d time.Duration) {
						val.TooltipDelay = d
						model.Set(val)
					},
					OnResetAll: func() {
						resetCalls++
						val = appearance.SettingsValue{
							Theme:        theme.AppearanceOptions{Mode: theme.AppearanceDark},
							Zoom:         1,
							ReadingWidth: appearance.ReadingWidthRegular,
						}
						model.Set(val)
						app.Set(val.Theme)
					},
				})
			})
		}, testkit.WithSize(920, 3200), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	}

	// 1. Bounded mode: preview starts collapsed, expands with Show, supports Unpin/Pin & Hide.
	bounded := build(true)
	bounded.SetLocale("en")
	bounded.Frame()
	if state.PreviewExpanded.Peek() || bounded.HasText("Scan") {
		t.Fatal("SettingsPanel preview must start collapsed")
	}
	if !state.PreviewPinned.Peek() {
		t.Fatal("SettingsPanel preview should default pinned")
	}
	clickRole(t, bounded, ui.RoleButton, "Show")
	if !state.PreviewExpanded.Peek() || !bounded.HasText("Scan") || !bounded.HasExactText("Home") {
		t.Fatal("Show did not expand live workbench preview")
	}
	clickRole(t, bounded, ui.RoleButton, "Unpin preview")
	if state.PreviewPinned.Peek() {
		t.Fatal("Unpin preview did not clear PreviewPinned")
	}
	clickRole(t, bounded, ui.RoleButton, "Hide")
	if state.PreviewExpanded.Peek() || bounded.HasText("Scan") {
		t.Fatal("Hide did not collapse live workbench preview")
	}

	// 2. Unbounded full interaction matrix across all three sections.
	tt := build(false)
	tt.SetLocale("en")
	tt.Frame()

	// All 3 disclosures start collapsed.
	if state.ContrastOpen.Peek() || state.AdvancedTypographyOpen.Peek() || state.MotionAdvancedOpen.Peek() {
		t.Fatal("all three SettingsPanel disclosures must start collapsed")
	}

	// Pure modified counts at defaults must be zero.
	if got := appearance.TotalModifiedCount(val); got != 0 {
		t.Fatalf("default TotalModifiedCount = %d, want 0", got)
	}

	// Mode -> OLED locks floating panel material and hides dark preset cards.
	clickRole(t, tt, ui.RoleRadio, "Pure Black OLED")
	if tr, ok := tt.AccessByRole(ui.RoleRadio, "Translucent"); !ok || !tr.Disabled {
		t.Fatalf("Translucent should be disabled in OLED: ok=%v node=%+v", ok, tr)
	}
	if _, ok := tt.AccessByRole(ui.RoleRadio, "Quiet Noir"); ok {
		t.Fatal("OLED must not display dark preset cards")
	}

	// Back to Dark -> select Midnight Slate, Cobalt accent (ToggleButton), Tint drag+commit, Soft radius.
	clickRole(t, tt, ui.RoleRadio, "Moon dark")
	clickRole(t, tt, ui.RoleRadio, "Midnight Slate")
	clickRole(t, tt, ui.RoleToggleButton, "Primary accent · Cobalt")
	if val.Theme.Accent != defaultAccents[0].Color {
		t.Fatalf("Accent = %+v, want Cobalt (%+v)", val.Theme.Accent, defaultAccents[0].Color)
	}
	tintSlider, ok := tt.AccessByRole(ui.RoleSlider, "Interface color tint")
	if !ok {
		t.Fatal("missing tint slider")
	}
	ty := tintSlider.Bounds.Y + tintSlider.Bounds.H/2
	sx := tintSlider.Bounds.X + tintSlider.Bounds.W*0.4
	dx := tintSlider.Bounds.X + tintSlider.Bounds.W*0.8
	tt.Press(ui.Point{X: sx, Y: ty}, 0)
	tt.MoveTo(ui.Point{X: dx, Y: ty})
	tt.Frame()
	if tintPreviews == 0 || tintCommits != 0 || val.Theme.Tint.IsSet() {
		t.Fatalf("expected live tint preview without commit: previews=%d commits=%d tint=%+v",
			tintPreviews, tintCommits, val.Theme.Tint)
	}
	tt.Release(ui.Point{X: dx, Y: ty})
	tt.Frame()
	if tintCommits == 0 || !val.Theme.Tint.IsSet() {
		t.Fatalf("releasing tint slider did not commit: commits=%d tint=%+v", tintCommits, val.Theme.Tint)
	}
	clickRole(t, tt, ui.RoleRadio, "Soft")

	// Contrast & code syntax disclosure.
	clickText(t, tt, "Contrast & code syntax")
	clickRole(t, tt, ui.RoleSwitch, "High contrast interface")
	codeGrp, ok := tt.AccessByRole(ui.RoleGroup, "Code syntax theme")
	if !ok {
		t.Fatal("missing Code syntax theme picker")
	}
	tt.ClickAt(ui.Point{X: codeGrp.Bounds.X + codeGrp.Bounds.W - 14, Y: codeGrp.Bounds.Y + codeGrp.Bounds.H/2})
	tt.Frame()
	clickRole(t, tt, ui.RoleListItem, "Dracula")
	if val.CodeStyle != codeblock.CodeStyleDracula {
		t.Fatalf("CodeStyle = %v, want Dracula", val.CodeStyle)
	}

	// Section 2: Zoom, Reading Width, Advanced Typography + custom input.Input font stack.
	clickRole(t, tt, ui.RoleRadio, "125%")
	if math.Abs(float64(val.Zoom-1.25)) > 0.001 {
		t.Fatalf("Zoom = %.2f, want 1.25", val.Zoom)
	}
	clickRole(t, tt, ui.RoleRadio, "Wide (960)")
	if val.ReadingWidth != appearance.ReadingWidthWide {
		t.Fatalf("ReadingWidth = %q, want wide", val.ReadingWidth)
	}
	clickText(t, tt, "Advanced typography")
	clickRole(t, tt, ui.RoleRadio, "15")
	rfGrp, ok := tt.AccessByRole(ui.RoleGroup, "Dedicated reading font")
	if !ok {
		t.Fatal("missing Dedicated reading font picker")
	}
	tt.ClickAt(ui.Point{X: rfGrp.Bounds.X + rfGrp.Bounds.W - 14, Y: rfGrp.Bounds.Y + rfGrp.Bounds.H/2})
	tt.Frame()
	clickRole(t, tt, ui.RoleListItem, "Custom font stack")
	field, ok := tt.AccessByRole(ui.RoleTextField, "Custom font stack")
	if !ok {
		t.Fatal("missing custom reading font input.Input")
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
	tt.Type("Literata, serif")
	tt.Frame()
	if val.Theme.Typography.ReadingFont != "Literata, serif" {
		t.Fatalf("ReadingFont = %q, want Literata, serif", val.Theme.Typography.ReadingFont)
	}

	// Section 3: Motion & Tooltip delay.
	clickRole(t, tt, ui.RoleRadio, "60 FPS")
	clickRole(t, tt, ui.RoleSwitch, "Reduce motion")
	clickText(t, tt, "Background saving & hover rhythm")
	clickRole(t, tt, ui.RoleRadio, "Brisk (300 ms)")
	if val.Motion.MaxFPS != motion.FPS60 || !val.Motion.ReduceMotion || val.TooltipDelay != 300*time.Millisecond {
		t.Fatalf("motion/delay mismatch: motion=%+v delay=%v", val.Motion, val.TooltipDelay)
	}

	// Pure count helpers match exact edited counts.
	if got := appearance.ThemeModifiedCount(val); got != 6 {
		t.Fatalf("ThemeModifiedCount = %d, want 6", got)
	}
	if got := appearance.LayoutModifiedCount(val); got != 4 {
		t.Fatalf("LayoutModifiedCount = %d, want 4", got)
	}
	if got := appearance.MotionModifiedCount(val); got != 3 {
		t.Fatalf("MotionModifiedCount = %d, want 3", got)
	}
	if got := appearance.TotalModifiedCount(val); got != 13 {
		t.Fatalf("TotalModifiedCount = %d, want 13", got)
	}

	// Restore defaults invokes OnResetAll and clears drafts.
	clickRole(t, tt, ui.RoleButton, "Restore defaults")
	if resetCalls != 1 || appearance.TotalModifiedCount(val) != 0 {
		t.Fatalf("Restore defaults failed: calls=%d totalMod=%d", resetCalls, appearance.TotalModifiedCount(val))
	}
	if _, visible := tt.AccessByRole(ui.RoleTextField, "Custom font stack"); visible {
		t.Fatal("Restore defaults did not clear custom reading font draft")
	}

	tt.Advance(time.Second)
	tt.Frame()
	if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
		t.Fatal("idle SettingsPanel left pending frames or timers")
	}
}

func TestSettingsPanelTintDragCancelDisableHideUnmountRestoresPreview(t *testing.T) {
	initialTints := []struct {
		name string
		tint theme.Tint
	}{
		{"unset", theme.Tint{}},
		{"explicit-25", theme.TintPercent(25)},
	}
	causes := []string{"cancel", "disable", "window-hide", "unmount"}
	for _, initCase := range initialTints {
		for _, cause := range causes {
			t.Run(initCase.name+"/"+cause, func(t *testing.T) {
				state := appearance.NewSettingsState()
				val := appearance.SettingsValue{
					Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark, Tint: initCase.tint},
					Zoom:  1,
				}
				liveTint := initCase.tint
				model := ui.NewSignal(val)
				app := ui.NewSignal(val.Theme)
				mounted, disabled := ui.NewSignal(true), ui.NewSignal(false)
				commits := 0

				tt := testkit.New(t, func() {
					theme.AdoptOptions(app)
					ui.Show(mounted, func() {
						appearance.SettingsPanel(state, model, appearance.SettingsOptions{
							HidePreview: true,
							OnTintPreview: func(ti theme.Tint) {
								liveTint = ti
								p := val.Theme
								p.Tint = ti
								app.Set(p)
							},
							OnTintCommit: func(ti theme.Tint) {
								commits++
								val.Theme.Tint = ti
								liveTint = ti
								model.Set(val)
								app.Set(val.Theme)
							},
						}).Disabled(disabled)
					})
				}, testkit.WithSize(900, 2600), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				tt.Frame()

				tintSlider, ok := tt.AccessByRole(ui.RoleSlider, "Interface color tint")
				if !ok {
					t.Fatal("missing Interface color tint slider")
				}
				ty := tintSlider.Bounds.Y + tintSlider.Bounds.H/2
				startFrac := float32(0.40)
				if initCase.tint.IsSet() {
					startFrac = 0.25
				}
				tt.Press(ui.Point{X: tintSlider.Bounds.X + tintSlider.Bounds.W*startFrac, Y: ty}, 0)
				tt.MoveTo(ui.Point{X: tintSlider.Bounds.X + tintSlider.Bounds.W*0.85, Y: ty})
				tt.Frame()
				if liveTint == initCase.tint || commits != 0 {
					t.Fatalf("drag did not update live preview: live=%+v init=%+v commits=%d", liveTint, initCase.tint, commits)
				}

				switch cause {
				case "cancel":
					tt.CancelPress()
				case "disable":
					disabled.Set(true)
				case "window-hide":
					tt.SetWindowHidden(true)
				case "unmount":
					mounted.Set(false)
				}
				tt.Frame()
				tt.Frame()

				if liveTint != initCase.tint {
					t.Fatalf("%s did not restore live tint preview: got %+v want %+v", cause, liveTint, initCase.tint)
				}
				if val.Theme.Tint != initCase.tint || commits != 0 {
					t.Fatalf("%s unexpectedly committed tint: committed=%+v commits=%d", cause, val.Theme.Tint, commits)
				}
			})
		}
	}
}

func TestSettingsPanelReadingSizeCancelHideUnmountRestoresAndResyncs(t *testing.T) {
	causes := []string{"cancel", "hide", "window-hide", "unmount"}
	starts := []struct {
		name string
		opt  float32
	}{
		{"follow-ui", 0},
		{"explicit-18", 18},
	}
	for _, start := range starts {
		for _, cause := range causes {
			t.Run(start.name+"/"+cause, func(t *testing.T) {
				state := appearance.NewSettingsState()
				val := appearance.SettingsValue{
					Theme: theme.AppearanceOptions{
						Mode:       theme.AppearanceDark,
						Typography: theme.TypographyOptions{ReadingSize: start.opt},
					},
					Zoom: 1,
				}
				model := ui.NewSignal(val)
				app := ui.NewSignal(val.Theme)
				mounted, hidden := ui.NewSignal(true), ui.NewSignal(false)

				tt := testkit.New(t, func() {
					theme.AdoptOptions(app)
					ui.Show(mounted, func() {
						ui.Column().Hidden(hidden).Children(func() {
							appearance.SettingsPanel(state, model, appearance.SettingsOptions{
								HidePreview: true,
								OnThemeChange: func(next theme.AppearanceOptions) {
									val.Theme = next
									model.Set(val)
									app.Set(val.Theme)
								},
							})
						})
					})
				}, testkit.WithSize(900, 2600), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				tt.Frame()

				rs, ok := tt.AccessByRole(ui.RoleSlider, "Reading font size")
				if !ok {
					t.Fatal("missing Reading font size slider")
				}
				y := rs.Bounds.Y + rs.Bounds.H/2
				tt.Press(ui.Point{X: rs.Bounds.X + rs.Bounds.W*0.33, Y: y}, 0)
				tt.MoveTo(ui.Point{X: rs.Bounds.X + rs.Bounds.W*0.85, Y: y})
				if val.Theme.Typography.ReadingSize == start.opt {
					t.Fatalf("drag did not preview new ReadingSize: got %.1f", val.Theme.Typography.ReadingSize)
				}

				switch cause {
				case "cancel":
					tt.CancelPress()
				case "hide":
					hidden.Set(true)
				case "window-hide":
					tt.SetWindowHidden(true)
				case "unmount":
					mounted.Set(false)
				}
				tt.Frame()
				tt.Frame()

				if val.Theme.Typography.ReadingSize != start.opt {
					t.Fatalf("%s did not restore ReadingSize: got %.1f want %.1f",
						cause, val.Theme.Typography.ReadingSize, start.opt)
				}

				// Remount/show and verify subsequent external BaseSize & ReadingSize updates sync cleanly.
				mounted.Set(true)
				hidden.Set(false)
				tt.SetWindowHidden(false)
				tt.Frame()
				tt.Release(ui.Point{X: rs.Bounds.X + rs.Bounds.W*0.85, Y: y})
				tt.Frame()
				if val.Theme.Typography.ReadingSize != start.opt {
					t.Fatalf("stale release overwrote restored ReadingSize: got %.1f want %.1f",
						val.Theme.Typography.ReadingSize, start.opt)
				}

				if start.opt == 0 {
					val.Theme.Typography.BaseSize = 16
					model.Set(val)
					app.Set(val.Theme)
					tt.Frame()
					if !tt.HasText("Follow UI (18 DIP)") {
						t.Fatalf("external BaseSize update did not resync after %s: %v", cause, tt.Texts())
					}
				}
				val.Theme.Typography.ReadingSize = 21
				model.Set(val)
				app.Set(val.Theme)
				tt.Frame()
				if !tt.HasText("21 DIP") {
					t.Fatalf("external ReadingSize update did not resync after %s: %v", cause, tt.Texts())
				}
			})
		}
	}
}

func TestSettingsPanelReadingSizeExternalThemeReplacementAbortsDrag(t *testing.T) {
	cases := []struct {
		name    string
		replace func() theme.AppearanceOptions
		wantTxt string
	}{
		{
			name: "other-fields",
			replace: func() theme.AppearanceOptions {
				return theme.AppearanceOptions{
					Mode:        theme.AppearanceLight,
					LightPreset: theme.PresetPaperSlate,
					Radius:      theme.RadiusSoft,
					Typography:  theme.TypographyOptions{BaseSize: 16},
				}
			},
			wantTxt: "Follow UI (18 DIP)",
		},
		{
			name: "reading-size-direct",
			replace: func() theme.AppearanceOptions {
				return theme.AppearanceOptions{
					Mode:       theme.AppearanceDark,
					Typography: theme.TypographyOptions{ReadingSize: 13},
				}
			},
			wantTxt: "13 DIP",
		},
		{
			name: "reading-size-reset-to-start",
			replace: func() theme.AppearanceOptions {
				return theme.AppearanceOptions{
					Mode:       theme.AppearanceDark,
					Typography: theme.TypographyOptions{ReadingSize: 0},
				}
			},
			wantTxt: "Follow UI (16 DIP)",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := appearance.NewSettingsState()
			val := appearance.SettingsValue{
				Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
				Zoom:  1,
			}
			model := ui.NewSignal(val)
			app := ui.NewSignal(val.Theme)
			staleCallbacks := 0
			watching := false

			tt := testkit.New(t, func() {
				theme.AdoptOptions(app)
				appearance.SettingsPanel(state, model, appearance.SettingsOptions{
					HidePreview: true,
					OnThemeChange: func(next theme.AppearanceOptions) {
						if watching {
							staleCallbacks++
						}
						val.Theme = next
						model.Set(val)
						app.Set(val.Theme)
					},
				})
			}, testkit.WithSize(900, 2600), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			rs, ok := tt.AccessByRole(ui.RoleSlider, "Reading font size")
			if !ok {
				t.Fatal("missing Reading font size slider")
			}
			y := rs.Bounds.Y + rs.Bounds.H/2
			tt.Press(ui.Point{X: rs.Bounds.X + rs.Bounds.W*0.33, Y: y}, 0)
			tt.MoveTo(ui.Point{X: rs.Bounds.X + rs.Bounds.W*0.75, Y: y})
			tt.Frame()
			if val.Theme.Typography.ReadingSize <= 16 {
				t.Fatalf("expected active drag preview > 16, got %.1f", val.Theme.Typography.ReadingSize)
			}

			// Externally replace value.Theme mid-drag and watch for any stale callback.
			want := tc.replace()
			watching = true
			val.Theme = want
			model.Set(val)
			app.Set(want)
			tt.Frame()
			tt.MoveTo(ui.Point{X: rs.Bounds.X + rs.Bounds.W*0.90, Y: y})
			tt.Release(ui.Point{X: rs.Bounds.X + rs.Bounds.W*0.90, Y: y})
			tt.Frame()

			if staleCallbacks != 0 {
				t.Fatalf("received %d stale OnThemeChange callback(s) after external theme replacement", staleCallbacks)
			}
			if val.Theme != want {
				t.Fatalf("replacement theme overwritten: got %+v want %+v", val.Theme, want)
			}
			if !tt.HasText(tc.wantTxt) {
				t.Fatalf("slider readout did not resync to %q: %v", tc.wantTxt, tt.Texts())
			}
		})
	}

	t.Run("drag-away-and-back-same-size-swap", func(t *testing.T) {
		state := appearance.NewSettingsState()
		val := appearance.SettingsValue{
			Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
			Zoom:  1,
		}
		model := ui.NewSignal(val)
		app := ui.NewSignal(val.Theme)
		staleCallbacks := 0
		watching := false

		tt := testkit.New(t, func() {
			theme.AdoptOptions(app)
			appearance.SettingsPanel(state, model, appearance.SettingsOptions{
				HidePreview: true,
				OnThemeChange: func(next theme.AppearanceOptions) {
					if watching {
						staleCallbacks++
					}
					val.Theme = next
					model.Set(val)
					app.Set(val.Theme)
				},
			})
		}, testkit.WithSize(900, 2600), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		rs, ok := tt.AccessByRole(ui.RoleSlider, "Reading font size")
		if !ok {
			t.Fatal("missing Reading font size slider")
		}
		y := rs.Bounds.Y + rs.Bounds.H/2
		startX := rs.Bounds.X + rs.Bounds.W*(4.0/12.0) // 16 DIP on [12, 24]
		tt.Press(ui.Point{X: startX, Y: y}, 0)
		tt.MoveTo(ui.Point{X: rs.Bounds.X + rs.Bounds.W*0.75, Y: y})
		tt.Frame()
		if val.Theme.Typography.ReadingSize <= 16 {
			t.Fatalf("expected active drag preview > 16, got %.1f", val.Theme.Typography.ReadingSize)
		}
		// Drag back to original 16 DIP without releasing.
		tt.MoveTo(ui.Point{X: startX, Y: y})
		tt.Frame()
		if val.Theme.Typography.ReadingSize != 0 {
			t.Fatalf("expected drag back to 16 to restore Follow UI (0), got %.1f", val.Theme.Typography.ReadingSize)
		}

		// Externally swap another theme field (Radius) while keeping effective font size at 16.
		want := theme.AppearanceOptions{
			Mode:   theme.AppearanceDark,
			Radius: theme.RadiusSoft,
		}
		watching = true
		val.Theme = want
		model.Set(val)
		app.Set(want)
		tt.Frame()

		// Continuing to drag and releasing must NOT mutate the replacement theme.
		tt.MoveTo(ui.Point{X: rs.Bounds.X + rs.Bounds.W*0.90, Y: y})
		tt.Release(ui.Point{X: rs.Bounds.X + rs.Bounds.W*0.90, Y: y})
		tt.Frame()

		if staleCallbacks != 0 {
			t.Fatalf("received %d stale OnThemeChange callback(s) after same-size theme swap", staleCallbacks)
		}
		if val.Theme != want {
			t.Fatalf("replacement theme overwritten: got %+v want %+v", val.Theme, want)
		}
		if !tt.HasText("Follow UI (16 DIP)") {
			t.Fatalf("slider readout did not stay at Follow UI (16 DIP): %v", tt.Texts())
		}
	})
}

func TestThemeModifiedCountCountsInactivePolarityPreset(t *testing.T) {
	state := appearance.NewSettingsState()
	val := appearance.SettingsValue{
		Theme: theme.AppearanceOptions{
			Mode:        theme.AppearanceDark,
			LightPreset: theme.PresetPaperSlate, // inactive polarity only!
		},
		Zoom: 1,
	}
	if got := appearance.ThemeModifiedCount(val); got != 1 {
		t.Fatalf("ThemeModifiedCount with inactive LightPreset = %d, want 1", got)
	}
	oledBoth := appearance.SettingsValue{
		Theme: theme.AppearanceOptions{
			Mode:        theme.AppearanceBlack,
			LightPreset: theme.PresetPaperInk,
			DarkPreset:  theme.PresetQuietNoir,
		},
	}
	if got := appearance.ThemeModifiedCount(oledBoth); got != 3 {
		t.Fatalf("ThemeModifiedCount for OLED + both non-default presets = %d, want 3", got)
	}

	model := ui.NewSignal(val)
	app := ui.NewSignal(val.Theme)
	tt := testkit.New(t, func() {
		theme.AdoptOptions(app)
		appearance.SettingsPanel(state, model, appearance.SettingsOptions{
			HidePreview: true,
			OnThemeChange: func(next theme.AppearanceOptions) {
				val.Theme = next
				model.Set(val)
				app.Set(val.Theme)
			},
		})
	}, testkit.WithSize(900, 1800), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	restoreBtn, ok := tt.AccessByRole(ui.RoleButton, "Restore defaults")
	if !ok || restoreBtn.Disabled {
		t.Fatalf("Restore defaults should be enabled when inactive LightPreset is non-default: ok=%v node=%+v", ok, restoreBtn)
	}
	clickRole(t, tt, ui.RoleButton, "Restore defaults")
	if val.Theme.LightPreset != theme.PresetMoon || val.Theme.DarkPreset != theme.PresetMoon || appearance.ThemeModifiedCount(val) != 0 {
		t.Fatalf("Restore defaults did not clear both presets: %+v", val.Theme)
	}
}

func TestSettingsPanelAccentChoicesDeduplication(t *testing.T) {
	c1 := s.Hex("#2867a8")
	c2 := s.Hex("#2f7a52")
	state := appearance.NewSettingsState()
	val := appearance.SettingsValue{
		Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
		Zoom:  1,
	}
	model := ui.NewSignal(val)
	app := ui.NewSignal(val.Theme)
	custom := []appearance.AccentChoice{
		{ID: "", Label: "Empty", Color: s.Hex("#999999")},
		{ID: "   ", Label: "Blank", Color: s.Hex("#888888")},
		{ID: "follow", Label: "Ocean", Color: c1},
		{ID: "follow", Label: "DupID", Color: s.Hex("#b83358")},
		{ID: "ocean-copy", Label: "DupColor", Color: c1},
		{ID: "forest", Label: "Forest", Color: c2},
	}

	tt := testkit.New(t, func() {
		theme.AdoptOptions(app)
		appearance.SettingsPanel(state, model, appearance.SettingsOptions{
			HidePreview: true,
			Accents:     func() []appearance.AccentChoice { return custom },
			OnThemeChange: func(next theme.AppearanceOptions) {
				val.Theme = next
				model.Set(val)
				app.Set(val.Theme)
			},
		})
	}, testkit.WithSize(900, 1800), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	for _, dropped := range []string{"Empty", "Blank", "DupID", "DupColor"} {
		if _, found := tt.AccessByRole(ui.RoleToggleButton, "Primary accent · "+dropped); found {
			t.Fatalf("duplicate/empty AccentChoice %q should have been skipped", dropped)
		}
	}
	clickRole(t, tt, ui.RoleToggleButton, "Primary accent · Ocean")
	if val.Theme.Accent != c1 {
		t.Fatalf("Accent = %+v, want %+v", val.Theme.Accent, c1)
	}
	clickRole(t, tt, ui.RoleToggleButton, "Primary accent · Forest")
	if val.Theme.Accent != c2 {
		t.Fatalf("Accent = %+v, want %+v", val.Theme.Accent, c2)
	}
	ocean, _ := tt.AccessByRole(ui.RoleToggleButton, "Primary accent · Ocean")
	forest, _ := tt.AccessByRole(ui.RoleToggleButton, "Primary accent · Forest")
	if ocean.Checked || !forest.Checked {
		t.Fatalf("selection not single-choice: ocean=%v forest=%v", ocean.Checked, forest.Checked)
	}
	// Preset toggle ("accent-follow") still works independently of swatch ID "follow".
	clickRole(t, tt, ui.RoleToggleButton, "Preset")
	if val.Theme.Accent.A != 0 {
		t.Fatalf("Preset toggle failed to clear accent: %+v", val.Theme.Accent)
	}
}

func TestExportedLabelAndAccentHelpers(t *testing.T) {
	var (
		lightMoon, lightDesc string
		accents              []appearance.AccentChoice
		summary              string
	)
	tt := testkit.New(t, func() {
		ui.Effect(func() {
			info := theme.PresetsFor(theme.AppearanceLight)[0]
			lightMoon = appearance.PresetLabel(info)
			lightDesc = appearance.PresetDescription(info)
			accents = appearance.DefaultAccents()
			summary = appearance.ContextSummary(appearance.SettingsValue{
				Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
			})
		})
	}, testkit.WithSize(200, 100))
	tt.SetLocale("en")
	tt.Frame()
	if lightMoon != "Warm Stone" || lightDesc == "" {
		t.Fatalf("PresetLabel/Description = %q / %q", lightMoon, lightDesc)
	}
	if len(accents) != 6 || accents[0].ID != "cobalt" || accents[0].Label != "Cobalt" {
		t.Fatalf("unexpected DefaultAccents: %+v", accents)
	}
	if summary != "Moon dark · Warm Charcoal · Compact · 100% · Regular · Auto FPS" {
		t.Fatalf("ContextSummary = %q", summary)
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if lightMoon != "暖石" {
		t.Fatalf("zh-Hans light default preset = %q, want 暖石", lightMoon)
	}
	if summary != "月之暗面 · 暖炭 · 紧凑 · 100% · 常规宽 · 自动帧率" {
		t.Fatalf("zh-Hans ContextSummary = %q", summary)
	}
}

func TestSettingsPanelBoundedShortWindowScrollsCollapsedAndExpanded(t *testing.T) {
	for _, tc := range []struct {
		name       string
		viewportH  float32
		fillHeight bool
	}{
		{"viewport-height", 360, false},
		{"fill-height", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := appearance.NewSettingsState()
			val := appearance.SettingsValue{
				Theme:        theme.AppearanceOptions{Mode: theme.AppearanceDark},
				Zoom:         1,
				ReadingWidth: appearance.ReadingWidthRegular,
			}
			model := ui.NewSignal(val)
			app := ui.NewSignal(val.Theme)
			tt := testkit.New(t, func() {
				theme.AdoptOptions(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Background(s.Palette.Background)).Children(func() {
					appearance.SettingsPanel(state, model, appearance.SettingsOptions{
						ViewportHeight: tc.viewportH,
						FillHeight:     tc.fillHeight,
					})
				})
			}, testkit.WithSize(900, 520), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			// 1. Collapsed by default: Show visible, Unpin hidden, wheel scrolls to the last settings row.
			if _, ok := tt.AccessByRole(ui.RoleButton, "Show"); !ok {
				t.Fatal("collapsed bounded SettingsPanel missing Show button")
			}
			const autoPin = "Preview scrolls in this window. Turn off automatic pinning"
			assertNoPin := func() {
				t.Helper()
				for _, name := range []string{"Unpin preview", "Pin preview", autoPin} {
					if _, ok := tt.AccessByRole(ui.RoleButton, name); ok {
						t.Fatalf("collapsed bounded SettingsPanel shows %q", name)
					}
				}
			}
			assertNoPin()
			scrollToBottom := func(phase string) {
				t.Helper()
				for range 20 {
					tt.Wheel(ui.Point{X: 450, Y: 340}, 0, 260, false, 0)
				}
				tt.Frame()
				last, ok := tt.Find("Background saving & hover rhythm")
				if !ok {
					t.Fatalf("%s: missing bottom disclosure row (texts=%v)", phase, tt.Texts())
				}
				if last.Y+last.H > 520 || last.Y < 0 {
					t.Fatalf("%s: bottom setting unreachable inside 520 DIP window: bounds=%+v scrollY=%.1f",
						phase, last, state.PreviewScroll.Y())
				}
				if state.PreviewScroll.Y() <= 0 {
					t.Fatalf("%s: expected non-zero scroll offset, got %.1f", phase, state.PreviewScroll.Y())
				}
			}
			scrollToBottom("initial-collapsed")

			// Scroll back to top, expand preview -> Pin appears and scrolling still reaches the last row.
			state.PreviewScroll.ScrollTo(0, 0)
			tt.Frame()
			clickRole(t, tt, ui.RoleButton, "Show")
			if !state.PreviewExpanded.Peek() || !tt.HasText("Scan") {
				t.Fatal("Show did not expand live preview in short window")
			}
			if pin := tt.MustAccessByRole(ui.RoleButton, autoPin); pin.Checked || !state.PreviewPinned.Peek() {
				t.Fatalf("short panel must flow without changing the pin preference: %+v", pin)
			}
			scrollToBottom("expanded")

			// Collapse preview again -> Pin disappears, Show returns, and bottom row remains scrollable.
			state.PreviewScroll.ScrollTo(0, 0)
			tt.Frame()
			clickRole(t, tt, ui.RoleButton, "Hide")
			if state.PreviewExpanded.Peek() {
				t.Fatal("Hide did not collapse preview")
			}
			assertNoPin()
			if _, ok := tt.AccessByRole(ui.RoleButton, "Show"); !ok {
				t.Fatal("re-collapsed SettingsPanel missing Show button")
			}
			scrollToBottom("re-collapsed")
		})
	}
}

func TestSettingsPanelReadingSizeRejectedCancelResyncsAndRemainsEditable(t *testing.T) {
	state := appearance.NewSettingsState()
	val := appearance.SettingsValue{
		Theme: theme.AppearanceOptions{
			Mode: theme.AppearanceDark,
		},
		Zoom: 1,
	}
	model := ui.NewSignal(val)
	app := ui.NewSignal(val.Theme)

	tt := testkit.New(t, func() {
		theme.AdoptOptions(app)
		appearance.SettingsPanel(state, model, appearance.SettingsOptions{
			HidePreview: true,
			OnThemeChange: func(next theme.AppearanceOptions) {
				if next.Typography.ReadingSize <= 0 {
					// Host rejects restoring Follow UI (0).
					return
				}
				val.Theme = next
				model.Set(val)
				app.Set(val.Theme)
			},
		})
	}, testkit.WithSize(900, 2600), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	rs := tt.MustAccessByRole(ui.RoleSlider, "Reading font size")
	y := rs.Bounds.Y + rs.Bounds.H/2
	tt.Press(ui.Point{X: rs.Bounds.X + rs.Bounds.W*0.5, Y: y}, 0)
	tt.Frame()
	accepted := val.Theme.Typography.ReadingSize
	if accepted <= 0 {
		t.Fatalf("expected positive ReadingSize during drag, got %.1f", accepted)
	}

	tt.CancelPress()
	tt.Frame()
	if val.Theme.Typography.ReadingSize != accepted {
		t.Fatalf("host ReadingSize changed despite rejection: got %.1f want %.1f", val.Theme.Typography.ReadingSize, accepted)
	}
	if !tt.MustAccessByRole(ui.RoleSlider, "Reading font size").Focused {
		t.Fatal("Reading font size slider lost focus after cancel")
	}

	// Arrow key must continue updating host from the retained value.
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if val.Theme.Typography.ReadingSize != accepted+1 {
		t.Fatalf("arrow key after rejected cancel did not update host: got %.1f want %.1f (texts=%v)",
			val.Theme.Typography.ReadingSize, accepted+1, tt.Texts())
	}

	// Subsequent drag must also update host.
	tt.Press(ui.Point{X: rs.Bounds.X + rs.Bounds.W*0.9, Y: y}, 0)
	tt.Release(ui.Point{X: rs.Bounds.X + rs.Bounds.W*0.9, Y: y})
	tt.Frame()
	if val.Theme.Typography.ReadingSize <= accepted+1 {
		t.Fatalf("drag after rejected cancel did not update host: got %.1f want > %.1f",
			val.Theme.Typography.ReadingSize, accepted+1)
	}
}

func TestReadingScaleMidpoint(t *testing.T) {
	val := ui.NewSignal(appearance.SettingsValue{Zoom: 1, Theme: theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 15}}})
	h := testkit.New(t, func() {
		appearance.SettingsPanel(appearance.NewSettingsState(), val, appearance.SettingsOptions{HidePreview: true, OnThemeChange: func(next theme.AppearanceOptions) { v := val.Peek(); v.Theme = next; val.Set(v) }})
	}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	slider := h.MustAccessByRole(ui.RoleSlider, "Reading font size").Bounds
	mark := h.MustFind("18 DIP")
	if mark.Y < slider.Y+slider.H || mark.X > slider.X+slider.W/2 || mark.X+mark.W < slider.X+slider.W/2 {
		t.Fatalf("misplaced midpoint %v for slider %v", mark, slider)
	}
	p := ui.Point{X: slider.X + slider.W/2, Y: slider.Y + slider.H/2}
	h.Press(p, 0)
	h.Release(p)
	if got := val.Peek().Theme.Typography.ReadingSize; got != 18 {
		t.Fatalf("midpoint set %v", got)
	}
}
