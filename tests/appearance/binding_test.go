package appearance_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func center(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

func acceptTheme(v *ui.Signal[appearance.SettingsValue]) func(theme.AppearanceOptions) {
	return func(next theme.AppearanceOptions) {
		cur := v.Peek()
		cur.Theme = next
		v.Set(cur)
	}
}

func choose(t *testing.T, tt *testkit.Harness, label, item string) {
	t.Helper()
	r := tt.MustAccessByRole(ui.RoleGroup, label).Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W - 14, Y: r.Y + r.H/2})
	tt.Frame()
	clickRole(t, tt, ui.RoleListItem, item)
}

func TestPanelsKeepIndependentControlsAndDrafts(t *testing.T) {
	var states [2]appearance.SettingsState
	models := [2]*ui.Signal[appearance.SettingsValue]{
		ui.NewSignal(appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceLight}}),
		ui.NewSignal(appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark}}),
	}
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			for i, v := range models {
				ui.Column().Style(s.Width(800)).Children(func() {
					appearance.SettingsPanel(&states[i], v, appearance.SettingsOptions{OnThemeChange: acceptTheme(v)})
				})
			}
		})
	}, testkit.WithSize(1600, 2900), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	clickRole(t, tt, ui.RoleRadio, "Paper Slate")
	clickRole(t, tt, ui.RoleRadio, "Quiet Noir")
	if models[0].Peek().Theme.LightPreset != theme.PresetPaperSlate || models[1].Peek().Theme.DarkPreset != theme.PresetQuietNoir || models[1].Peek().Theme.LightPreset != "" || models[0].Peek().Theme.DarkPreset != "" {
		t.Fatalf("independent presets: %v / %v", models[0].Peek(), models[1].Peek())
	}
	clickText(t, tt, "Advanced typography")
	choose(t, tt, "Dedicated reading font", "Custom font stack")
	clickRole(t, tt, ui.RoleTextField, "Custom font stack")
	tt.Type("Literata")
	if !states[0].AdvancedTypographyOpen.Peek() || states[1].AdvancedTypographyOpen.Peek() || models[0].Peek().Theme.Typography.ReadingFont != "Literata" || models[1].Peek().Theme.Typography.ReadingFont != "" {
		t.Fatal("one panel's custom font escaped into its sibling")
	}
	tt.SetLocale("zh-Hans")
	editor := tt.MustAccessByRole(ui.RoleTextField, "自定义字体栈")
	if editor.Value != "Literata" || !editor.Focused || !tt.HasText("月之暗面") {
		t.Fatalf("locale change lost the editor: %+v", editor)
	}
	tt.SetLocale("en")
	tt.Type(", serif")
	if models[0].Peek().Theme.Typography.ReadingFont != "Literata, serif" {
		t.Fatal("lost caret after locale change")
	}
	states[1].ResetDrafts()
	tt.Frame()
	if !tt.Focused("Custom font stack") {
		t.Fatal("sibling reset stole focus")
	}
}

func TestSourceSwitchRetiresDragAndReentrantReset(t *testing.T) {
	for _, kind := range []string{"Reading font size", "Interface color tint", "Restore defaults"} {
		t.Run(kind, func(t *testing.T) {
			initial := appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark, Radius: theme.RadiusSoft}}
			a, b := ui.NewSignal(initial), ui.NewSignal(initial)
			owner := ui.NewSignal(a)
			calls := 0
			tt := testkit.New(t, func() {
				ui.DynamicOn(owner.Get, func(src *ui.Signal[appearance.SettingsValue]) {
					appearance.SettingsPanel(nil, src, appearance.SettingsOptions{
						OnThemeChange: func(next theme.AppearanceOptions) {
							calls++
							acceptTheme(src)(next)
						},
						OnTintPreview:  func(theme.Tint) { calls++ },
						OnTintCommit:   func(theme.Tint) { calls++; owner.Set(b) },
						OnZoomChange:   func(float32) { calls++ },
						OnMotionChange: func(motion.Policy) { calls++ },
					})
				})
			}, testkit.WithSize(850, 2300), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			if kind == "Restore defaults" {
				clickRole(t, tt, ui.RoleButton, kind)
				if calls != 1 || owner.Peek() != b {
					t.Fatalf("reset called the successor: %d", calls)
				}
			} else {
				r := tt.MustAccessByRole(ui.RoleSlider, kind).Bounds
				held := center(r)
				held.X = r.X + r.W*.8
				tt.Press(held, 0)
				if calls == 0 {
					t.Fatal("missing preview")
				}
				owner.Set(b)
				tt.Frame()
				// Unmounting the previous panel cancels its uncommitted preview
				// cleanly without touching the successor; subsequent pointer
				// motion and release from the retired drag must be ignored.
				afterSwitch := calls
				tt.MoveTo(center(r))
				tt.Release(center(r))
				if calls != afterSwitch || a.Peek() != initial || b.Peek() != initial {
					t.Fatalf("stale drag callback: %d -> %d, a=%+v b=%+v", afterSwitch, calls, a.Peek(), b.Peek())
				}
			}
			a.Set(appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceBlack}})
			tt.Frame()
			if !tt.MustAccessByRole(ui.RoleRadio, "Moon dark").Checked {
				t.Fatal("old source still drives selection")
			}
			clickRole(t, tt, ui.RoleRadio, "Moon bright")
			if b.Peek().Theme.Mode != theme.AppearanceLight || a.Peek().Theme.Mode != theme.AppearanceBlack {
				t.Fatal("new owner could not edit")
			}
		})
	}
}

func TestSourceChangeRetiresReadingEditorAndCustomColor(t *testing.T) {
	initial := appearance.SettingsValue{Theme: theme.AppearanceOptions{Typography: theme.TypographyOptions{ReadingFont: "Literata"}}}
	a, b := ui.NewSignal(initial), ui.NewSignal(initial)
	stA, stB := appearance.NewSettingsState(), appearance.NewSettingsState()
	stA.AdvancedTypographyOpen.Set(true)
	stB.AdvancedTypographyOpen.Set(true)
	activeID := ui.NewSignal("a")
	tt := testkit.New(t, func() {
		ui.For(func() []string { return []string{activeID.Get()} }, func(k string) string { return k }, func(id string) {
			src, st := a, stA
			if id == "b" {
				src, st = b, stB
			}
			appearance.SettingsPanel(st, src, appearance.SettingsOptions{
				OnThemeChange: func(v theme.AppearanceOptions) { acceptTheme(src)(v) },
			})
		})
	}, testkit.WithSize(900, 2700), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	clickRole(t, tt, ui.RoleColorWell, "Custom accent color")
	clickRole(t, tt, ui.RoleTextField, "Color value")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("#123456")
	if a.Peek().Theme.Accent != s.Hex("#123456") {
		t.Fatalf("custom color was not accepted: %v", a.Peek().Theme.Accent)
	}
	tt.Key(0, ui.KeyEscape)
	clickRole(t, tt, ui.RoleTextField, "Custom font stack")
	tt.Compose("ni", 2)
	activeID.Set("b")
	tt.Frame()
	tt.Type("你")
	if b.Peek() != initial || tt.Focused("Custom font stack") || stB.CustomAccent.Peek() == s.Hex("#123456") {
		t.Fatalf("old editor or color retained by successor: value=%+v focused=%v custom=%v", b.Peek(), tt.Focused("Custom font stack"), stB.CustomAccent.Peek())
	}
	clickRole(t, tt, ui.RoleTextField, "Custom font stack")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Lora")
	if b.Peek().Theme.Typography.ReadingFont != "Lora" || a.Peek().Theme.Typography.ReadingFont != "Literata" {
		t.Fatal("fresh edit not isolated")
	}
}

func TestPanelFontsMaterialAndReadingKeyboard(t *testing.T) {
	v := ui.NewSignal(appearance.SettingsValue{Theme: theme.AppearanceOptions{
		Mode: theme.AppearanceDark, PanelMaterial: theme.PanelTranslucent,
	}})
	tt := testkit.New(t, func() {
		appearance.SettingsPanel(nil, v, appearance.SettingsOptions{
			HostUIFont:    prop.Str("Geist, Noto Sans SC, sans-serif"),
			HidePreview:   true,
			OnThemeChange: acceptTheme(v),
		})
	}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	choose(t, tt, "Interface font", "Inter")
	choose(t, tt, "Code monospace font", "Menlo")
	if ty := v.Peek().Theme.Typography; ty.UIFont != "Inter, Noto Sans SC, sans-serif" || ty.MonoFont != "Menlo" {
		t.Fatalf("font selection lost the host fallback or changed another field: %+v", ty)
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
	tt.Frame()
	solid := tt.MustAccessByRole(ui.RoleRadio, "Solid")
	if !solid.Disabled || !solid.Checked || !tt.MustAccessByRole(ui.RoleRadio, "Translucent").Disabled || v.Peek().Theme.PanelMaterial != theme.PanelTranslucent {
		t.Fatalf("material override lost the preference: %+v", solid)
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if radio := tt.MustAccessByRole(ui.RoleRadio, "Translucent"); !radio.Checked || radio.Disabled {
		t.Fatalf("material preference was not restored: %+v", radio)
	}
	clickRole(t, tt, ui.RoleSlider, "Reading font size")
	before := v.Peek().Theme.Typography.ReadingSize
	if before != 18 {
		t.Fatalf("reading size at midpoint = %v", before)
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	slider := tt.MustAccessByRole(ui.RoleSlider, "Reading font size")
	if n := v.Peek().Theme.Typography.ReadingSize; n != before+1 || !slider.Focused {
		t.Fatalf("RTL reading size = %v, focused = %v", n, slider.Focused)
	}
	clickRole(t, tt, ui.RoleButton, "Follow UI (16)")
	if v.Peek().Theme.Typography.ReadingSize != 0 {
		t.Fatal("Follow UI left an explicit size")
	}
}

func assertReadingFont(t *testing.T, tt *testkit.Harness, size, label, draft string) {
	t.Helper()
	selector := tt.MustAccessByRole(ui.RolePopUpButton, "Dedicated reading font")
	summary := size + " DIP · " + label
	editor, open := tt.AccessByRole(ui.RoleTextField, "Custom font stack")
	if selector.Value != label || !tt.HasExactText(summary) || open != (label == "Custom font stack") || open && editor.Value != draft {
		t.Fatalf("font selector = %q, summary %q present = %v, editor open = %v, draft = %q, want %q",
			selector.Value, summary, tt.HasExactText(summary), open, editor.Value, draft)
	}
}

func TestAdvancedTypographyResetFollowsHost(t *testing.T) {
	for _, tc := range []struct {
		name, font, label string
		acceptSize        bool
	}{
		{"reject custom", "Literata, serif", "Custom font stack", false},
		{"reject serif", "Georgia, serif", "Serif reading stack", false},
		{"size only with custom", "Literata, serif", "Custom font stack", true},
		{"size only with serif", "Georgia, serif", "Serif reading stack", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := appearance.SettingsValue{Theme: theme.AppearanceOptions{
				Mode:       theme.AppearanceDark,
				Typography: theme.TypographyOptions{BaseSize: 16, ReadingFont: tc.font, MonoFont: "Menlo"},
			}}
			v := ui.NewSignal(initial)
			st := appearance.NewSettingsState()
			st.AdvancedTypographyOpen.Set(true)
			calls := 0
			tt := testkit.New(t, func() {
				appearance.SettingsPanel(st, v, appearance.SettingsOptions{
					HidePreview: true,
					OnThemeChange: func(next theme.AppearanceOptions) {
						calls++
						want := initial.Theme
						want.Typography.BaseSize, want.Typography.ReadingFont = 0, ""
						if next != want {
							t.Fatalf("unexpected group reset proposal: %+v", next)
						}
						if tc.acceptSize {
							next.Typography.ReadingFont = tc.font
							acceptTheme(v)(next)
						}
					},
				})
			}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			assertReadingFont(t, tt, "16", tc.label, tc.font)
			clickRole(t, tt, ui.RoleButton, "Advanced typography · Reset to default")
			want, size := initial, "16"
			if tc.acceptSize {
				want.Theme.Typography.BaseSize, size = 0, "14"
			}
			if calls != 1 || v.Peek() != want {
				t.Fatalf("group reset: calls = %d, value = %+v", calls, v.Peek())
			}
			assertReadingFont(t, tt, size, tc.label, tc.font)
		})
	}
}

func TestAdvancedTypographyResetDuringSourceChange(t *testing.T) {
	first := appearance.SettingsValue{Theme: theme.AppearanceOptions{
		Typography: theme.TypographyOptions{BaseSize: 16, ReadingFont: "Literata"},
	}}
	second := appearance.SettingsValue{Theme: theme.AppearanceOptions{
		Typography: theme.TypographyOptions{BaseSize: 15, ReadingFont: "Lora"},
	}}
	a, b := ui.NewSignal(first), ui.NewSignal(second)
	owner := ui.NewSignal(a)
	st := appearance.NewSettingsState()
	st.AdvancedTypographyOpen.Set(true)
	calls := 0
	tt := testkit.New(t, func() {
		ui.DynamicOn(owner.Get, func(src *ui.Signal[appearance.SettingsValue]) {
			appearance.SettingsPanel(st, src, appearance.SettingsOptions{
				HidePreview: true,
				OnThemeChange: func(next theme.AppearanceOptions) {
					calls++
					if src == a {
						owner.Set(b)
						return
					}
					acceptTheme(b)(next)
				},
			})
		})
	}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	const reset = "Advanced typography · Reset to default"
	clickRole(t, tt, ui.RoleButton, reset)
	if calls != 1 || a.Peek() != first || b.Peek() != second {
		t.Fatalf("reset crossed sources: calls = %d, a = %+v, b = %+v", calls, a.Peek(), b.Peek())
	}
	assertReadingFont(t, tt, "15", "Custom font stack", "Lora")
	clickRole(t, tt, ui.RoleTextField, "Custom font stack")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	assertReadingFont(t, tt, "15", "Custom font stack", "")
	if b.Peek().Theme.Typography.ReadingFont != "" || !tt.Focused("Custom font stack") {
		t.Fatal("empty custom edit lost focus or failed to reach the host")
	}
	tt.Type("Charter")
	if b.Peek().Theme.Typography.ReadingFont != "Charter" || a.Peek() != first {
		t.Fatal("typing after clearing the draft targeted the wrong source")
	}
	clickRole(t, tt, ui.RoleButton, reset)
	assertReadingFont(t, tt, "14", "Follow UI font", "")
	choose(t, tt, "Dedicated reading font", "Custom font stack")
	assertReadingFont(t, tt, "14", "Custom font stack", "")
	if b.Peek().Theme.Typography != (theme.TypographyOptions{}) {
		t.Fatal("reopening Custom after reset restored a discarded font")
	}
}

func TestDrawerUsesOnlyHostScroll(t *testing.T) {
	open := ui.NewSignal(true)
	scroll := ui.NewScrollState()
	state := appearance.NewSettingsState()
	v := ui.NewSignal(appearance.SettingsValue{})
	tt := testkit.New(t, func() {
		surface.Drawer(open, surface.DrawerOptions{Title: prop.Str("Preferences"), Width: 660}, func() {
			appearance.SettingsPanel(state, v, appearance.SettingsOptions{HideHeader: true, HidePreview: true, OnThemeChange: acceptTheme(v)})
		}, nil, scroll)
	}, testkit.WithSize(440, 720), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleMotion(time.Second)
	if tt.HasText("Live preview") || tt.HasText("Restore defaults") {
		t.Fatal("unexpected preview or header")
	}
	clickRole(t, tt, ui.RoleRadio, "Moon dark")
	if v.Peek().Theme.Mode != theme.AppearanceDark {
		t.Fatal("narrow drawer input missed")
	}
	for range 20 {
		tt.Wheel(ui.Point{X: 260, Y: 410}, 0, 260, false, 0)
	}
	r := tt.MustFind("Background saving & hover rhythm")
	if scroll.Y() <= 0 || state.PreviewScroll.MaxY() != 0 || r.Y < 0 || r.Y+r.H > 720 {
		t.Fatalf("drawer=%v panel=%v row=%v", scroll.Y(), state.PreviewScroll.MaxY(), r)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || tt.Timers() != 0 {
		t.Fatalf("drawer still active=%v timers=%d", open.Peek(), tt.Timers())
	}
}

func TestCatalogAndOwnerChangesRetireOnlyAffectedEdits(t *testing.T) {
	first, second := appearance.NewSettingsState(), appearance.NewSettingsState()
	owner := ui.NewSignal(first)
	red := appearance.AccentChoice{ID: "red", Label: "Brick", Color: s.Hex("#be4949")}
	choice := ui.NewSignal(red)
	value := ui.NewSignal(appearance.SettingsValue{})
	calls := 0
	tt := testkit.New(t, func() {
		ui.DynamicOn(owner.Get, func(st *appearance.SettingsState) {
			appearance.SettingsPanel(st, value, appearance.SettingsOptions{
				HidePreview:   true,
				Accents:       func() []appearance.AccentChoice { return []appearance.AccentChoice{choice.Get()} },
				OnThemeChange: func(theme.AppearanceOptions) { calls++ },
			})
		})
	}, testkit.WithSize(860, 2400), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	clickRole(t, tt, ui.RoleRadio, "Moon dark")
	if calls != 1 || !tt.MustAccessByRole(ui.RoleRadio, "Moon bright").Checked {
		t.Fatal("rejected theme persisted without a host echo")
	}
	tt.MustFocus("Primary accent · Brick")
	red.Label = "Clay"
	choice.Set(red)
	tt.Frame()
	if !tt.Focused("Primary accent · Clay") {
		t.Fatal("renaming a swatch lost focus")
	}
	pt := center(tt.MustAccessByRole(ui.RoleToggleButton, "Primary accent · Clay").Bounds)
	tt.Press(pt, 0)
	red.Color = s.Hex("#903828")
	choice.Set(red)
	tt.Release(pt)
	if calls != 1 {
		t.Fatal("pending swatch press followed a replacement color")
	}
	clickRole(t, tt, ui.RoleColorWell, "Custom accent color")
	clickRole(t, tt, ui.RoleTextField, "Color value")
	tt.Key(ui.Ctrl, ui.KeyA)
	owner.Set(second)
	tt.Frame()
	tt.Type("#334455")
	if _, open := tt.AccessByRole(ui.RoleTextField, "Color value"); open || calls != 1 || second.CustomAccent.Peek() != first.CustomAccent.Peek() {
		t.Fatal("retired popup still accepted input after state change")
	}
	clickRole(t, tt, ui.RoleToggleButton, "Primary accent · Clay")
	if calls != 2 || tt.MustAccessByRole(ui.RoleToggleButton, "Primary accent · Clay").Checked {
		t.Fatal("rejected swatch persisted without a host echo")
	}
}

func TestThemePickerAcceptsReadersWithNonComparableFields(t *testing.T) {
	type wrapped struct {
		ui.Reader[theme.AppearanceOptions]
		history []string
	}
	dark := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	light := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	owner := ui.NewSignal(dark)
	state := &appearance.ThemePickerState{}
	tt := testkit.New(t, func() {
		ui.DynamicOn(owner.Get, func(src *ui.Signal[theme.AppearanceOptions]) {
			appearance.ThemePicker(state, wrapped{Reader: src}, appearance.ThemePickerOptions{
				OnChange:    src.Set,
				HidePreview: true,
			})
		})
	}, testkit.WithSize(840, 800), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	clickRole(t, tt, ui.RoleRadio, "Quiet Noir")
	tt.MustFocus("Quiet Noir")
	owner.Set(light)
	tt.Frame()
	clickRole(t, tt, ui.RoleRadio, "Paper Slate")
	if dark.Peek().DarkPreset != theme.PresetQuietNoir || light.Peek().LightPreset != theme.PresetPaperSlate {
		t.Fatal("preset did not reach its current owner")
	}
}

func TestTintCommitSourceSwitchAndSyncFlushThemeSwapDoNotLeakPreview(t *testing.T) {
	t.Run("source-switch-in-commit-without-echo", func(t *testing.T) {
		initA := appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark, Tint: theme.TintPercent(25)}, Zoom: 1}
		initB := appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceLight, Tint: theme.TintPercent(60)}, Zoom: 1}
		a, b := ui.NewSignal(initA), ui.NewSignal(initB)
		owner := ui.NewSignal(a)
		switched := false
		leakedPreviews := 0

		tt := testkit.New(t, func() {
			ui.DynamicOn(owner.Get, func(src *ui.Signal[appearance.SettingsValue]) {
				appearance.SettingsPanel(nil, src, appearance.SettingsOptions{
					HidePreview: true,
					OnTintPreview: func(ti theme.Tint) {
						if switched {
							leakedPreviews++
						}
					},
					OnTintCommit: func(theme.Tint) {
						if src == a {
							switched = true
							owner.Set(b)
						}
					},
				})
			})
		}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		sl := tt.MustAccessByRole(ui.RoleSlider, "Interface color tint")
		y := sl.Bounds.Y + sl.Bounds.H/2
		tt.Press(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.25, Y: y}, 0)
		tt.MoveTo(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.80, Y: y})
		tt.Release(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.80, Y: y})
		tt.Frame()

		if !switched {
			t.Fatal("OnTintCommit did not switch owner")
		}
		if leakedPreviews != 0 {
			t.Fatalf("stale OnTintPreview leaked after source switch in OnTintCommit: %d", leakedPreviews)
		}
	})

	t.Run("sync-flush-theme-swap-in-commit", func(t *testing.T) {
		val := appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark, Tint: theme.TintPercent(25)}, Zoom: 1}
		model := ui.NewSignal(val)
		swapped := false
		leakedPreviews := 0

		tt := testkit.New(t, func() {
			appearance.SettingsPanel(nil, model, appearance.SettingsOptions{
				HidePreview: true,
				OnTintPreview: func(theme.Tint) {
					if swapped {
						leakedPreviews++
					}
				},
				OnTintCommit: func(theme.Tint) {
					swapped = true
					val.Theme.Mode = theme.AppearanceLight
					model.Set(val)
					ui.Flush()
				},
			})
		}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		sl := tt.MustAccessByRole(ui.RoleSlider, "Interface color tint")
		y := sl.Bounds.Y + sl.Bounds.H/2
		tt.Press(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.25, Y: y}, 0)
		tt.MoveTo(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.80, Y: y})
		tt.Release(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.80, Y: y})
		tt.Frame()

		if !swapped {
			t.Fatal("OnTintCommit did not swap theme")
		}
		if leakedPreviews != 0 {
			t.Fatalf("stale OnTintPreview leaked after synchronous flush theme swap: %d", leakedPreviews)
		}
	})
}

func TestTintCommitSameBatchWatchRollbackAllowsSubsequentEdits(t *testing.T) {
	initialTint := theme.TintPercent(25)
	val := appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark, Tint: initialTint}, Zoom: 1}
	model := ui.NewSignal(val)
	enforceRollback := true
	commits := 0

	tt := testkit.New(t, func() {
		ui.Watch(func() theme.Tint { return model.Get().Theme.Tint }, func(next, _ theme.Tint) {
			if enforceRollback && next != initialTint {
				cur := model.Peek()
				cur.Theme.Tint = initialTint
				model.Set(cur)
			}
		})
		appearance.SettingsPanel(nil, model, appearance.SettingsOptions{
			HidePreview: true,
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
	tt.Press(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.25, Y: y}, 0)
	tt.MoveTo(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.65, Y: y})
	tt.Release(ui.Point{X: sl.Bounds.X + sl.Bounds.W*0.65, Y: y})
	tt.Frame()

	if commits != 1 || model.Peek().Theme.Tint != initialTint {
		t.Fatalf("same-batch rollback setup failed: commits=%d tint=%+v", commits, model.Peek().Theme.Tint)
	}

	// Stop rolling back and perform a new edit; the slider must still accept edits.
	enforceRollback = false
	sl = tt.MustAccessByRole(ui.RoleSlider, "Interface color tint")
	tt.ClickAt(center(sl.Bounds))
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()

	if commits < 2 || model.Peek().Theme.Tint == initialTint {
		t.Fatalf("subsequent tint edit dropped after same-batch rollback: commits=%d tint=%+v", commits, model.Peek().Theme.Tint)
	}
}

func TestFontReplacementDuringPress(t *testing.T) {
	for _, name := range []string{"Interface font", "Code monospace font"} {
		t.Run(name, func(t *testing.T) {
			v := ui.NewSignal(appearance.SettingsValue{})
			family := ui.NewSignal("Lora")
			fonts := func() []appearance.FontChoice {
				return []appearance.FontChoice{
					{ID: "system", Label: "Default"},
					{ID: "project", Label: family.Get(), Family: family.Get()},
				}
			}

			h := testkit.New(t, func() {
				appearance.SettingsPanel(nil, v, appearance.SettingsOptions{
					HidePreview:   true,
					UIFonts:       fonts,
					MonoFonts:     fonts,
					OnThemeChange: acceptTheme(v),
				})
			}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))

			h.SetLocale("en")
			h.Frame()
			r := h.MustAccessByRole(ui.RoleGroup, name).Bounds
			h.ClickAt(ui.Point{X: r.X + r.W - 14, Y: r.Center().Y})
			h.Frame()

			pt := h.MustAccessByRole(ui.RoleListItem, "Lora").Bounds.Center()
			h.Press(pt, 0)
			family.Set("Menlo")
			h.Frame()
			h.Release(pt)
			h.Frame()

			ty := v.Peek().Theme.Typography
			if ty.UIFont != "" || ty.MonoFont != "" {
				t.Fatalf("UI=%q mono=%q", ty.UIFont, ty.MonoFont)
			}
			if _, ok := h.AccessByRole(ui.RoleListItem, "Menlo"); !ok {
				h.ClickAt(ui.Point{X: r.X + r.W - 14, Y: r.Center().Y})
			}
			h.ClickAt(h.MustAccessByRole(ui.RoleListItem, "Menlo").Bounds.Center())
			ty = v.Peek().Theme.Typography
			if (name == "Interface font" && ty.UIFont != "Menlo") || (name == "Code monospace font" && ty.MonoFont != "Menlo") {
				t.Fatal("fresh selection failed")
			}
		})
	}
}
