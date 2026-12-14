package appearance_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisabledContracts(t *testing.T) {
	t.Run("ThemePicker", func(t *testing.T) {
		var st appearance.ThemePickerState
		model := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return appearance.ThemePicker(&st, model, appearance.ThemePickerOptions{
					HidePreview: true,
					OnChange: func(next theme.AppearanceOptions) {
						fires++
						model.Set(next)
					},
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				next := model.Peek()
				next.HighContrast = !next.HighContrast
				model.Set(next)
				h.Frame()
				next.HighContrast = !next.HighContrast
				model.Set(next)
			},
			Trigger: func(h *testkit.Harness) {
				target := "月之亮面"
				if model.Peek().Mode == theme.AppearanceLight {
					target = "月之暗面"
				}
				node, ok := h.AccessByRole(ui.RoleRadio, target)
				if !ok {
					t.Fatalf("missing mode radio %q", target)
				}
				h.ClickAt(testkit.AccessCenter(node))
				h.Frame()
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("SettingsPanel/HeaderAction", func(t *testing.T) {
		st := appearance.NewSettingsState()
		model := ui.NewSignal(appearance.SettingsValue{
			Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark, Radius: theme.RadiusSoft},
			Zoom:  1,
		})
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return appearance.SettingsPanel(&st, model, appearance.SettingsOptions{
					HidePreview: true,
					OnResetAll: func() {
						fires++
					},
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				st.ResetDrafts()
				h.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
				h.Frame()
				h.SetPreferences(ui.Preferences{ReduceMotion: true})
			},
			Trigger: func(h *testkit.Harness) {
				node, ok := h.AccessByRole(ui.RoleButton, "恢复默认")
				if !ok {
					t.Fatal("missing Restore defaults button")
				}
				h.ClickAt(testkit.AccessCenter(node))
				h.Frame()
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("SettingsPanel/ThemeMode", func(t *testing.T) {
		st := appearance.NewSettingsState()
		model := ui.NewSignal(appearance.SettingsValue{
			Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
			Zoom:  1,
		})
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return appearance.SettingsPanel(&st, model, appearance.SettingsOptions{
					HideHeader:  true,
					HidePreview: true,
					OnThemeChange: func(next theme.AppearanceOptions) {
						fires++
						cur := model.Peek()
						cur.Theme = next
						model.Set(cur)
					},
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				st.ResetDrafts()
				cur := model.Peek()
				cur.Theme.HighContrast = !cur.Theme.HighContrast
				model.Set(cur)
				h.Frame()
				cur.Theme.HighContrast = !cur.Theme.HighContrast
				model.Set(cur)
			},
			Trigger: func(h *testkit.Harness) {
				target := "月之亮面"
				if model.Peek().Theme.Mode == theme.AppearanceLight {
					target = "月之暗面"
				}
				node, ok := h.AccessByRole(ui.RoleRadio, target)
				if !ok {
					t.Fatalf("missing mode radio %q", target)
				}
				h.ClickAt(testkit.AccessCenter(node))
				h.Frame()
			},
			Fires: func() int { return fires },
		})
	})
}

func TestMotionOSNoticeIgnoresScopedReduceMotion(t *testing.T) {
	st := appearance.NewSettingsState()
	val := appearance.SettingsValue{
		Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
		Zoom:  1,
	}
	model := ui.NewSignal(val)
	localReduced := ui.NewSignal(true)

	tt := testkit.New(t, func() {
		motion.Adopt(func() motion.Policy { return model.Get().Motion })
		theme.WithReducedMotion(localReduced, func() {
			appearance.SettingsPanel(&st, model, appearance.SettingsOptions{
				HidePreview: true,
				OnMotionChange: func(p motion.Policy) {
					val.Motion = p
					model.Set(val)
				},
			})
		})
	}, testkit.WithSize(900, 2600))
	tt.SetLocale("en")
	tt.SetPreferences(ui.Preferences{ReduceMotion: false})
	tt.Frame()

	const osNotice = "System Reduce Motion is enabled and active."
	if tt.HasText(osNotice) {
		t.Fatal("scoped WithReducedMotion must not report OS Reduce Motion notice")
	}

	// Clearing local scope and enabling OS Reduce Motion shows the OS notice.
	localReduced.Set(false)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if !tt.HasText(osNotice) {
		t.Fatal("expected OS Reduce Motion notice when OS preference is enabled")
	}

	// Turning on the user's Reduce motion switch clears the OS-only notice.
	clickRole(t, tt, ui.RoleSwitch, "Reduce motion")
	if !val.Motion.ReduceMotion {
		t.Fatal("Reduce motion switch did not update Motion.ReduceMotion")
	}
	if tt.HasText(osNotice) {
		t.Fatal("OS Reduce Motion notice should hide once user enables Reduce motion")
	}
}

func TestPresetLabelAndDescriptionAllModes(t *testing.T) {
	var seenLabels, seenDescs map[theme.PresetInfo]string
	tt := testkit.New(t, func() {
		ui.Effect(func() {
			seenLabels = map[theme.PresetInfo]string{}
			seenDescs = map[theme.PresetInfo]string{}
			for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
				for _, info := range theme.PresetsFor(mode) {
					seenLabels[info] = appearance.PresetLabel(info)
					seenDescs[info] = appearance.PresetDescription(info)
				}
			}
			oled := theme.PresetInfo{Mode: theme.AppearanceBlack}
			seenLabels[oled] = appearance.PresetLabel(oled)
			seenDescs[oled] = appearance.PresetDescription(oled)
		})
	}, testkit.WithSize(200, 100))

	for _, locale := range []string{"en", "zh-Hans"} {
		tt.SetLocale(locale)
		tt.Frame()
		if len(seenLabels) != 9 || len(seenDescs) != 9 {
			t.Fatalf("locale %s: expected 9 presets (4 light + 4 dark + OLED), got labels=%d descs=%d",
				locale, len(seenLabels), len(seenDescs))
		}
		usedLabels := map[string]bool{}
		for info, label := range seenLabels {
			if label == "" {
				t.Fatalf("locale %s: empty label for %+v", locale, info)
			}
			if usedLabels[label] {
				t.Fatalf("locale %s: duplicate label %q for %+v", locale, label, info)
			}
			usedLabels[label] = true
			if seenDescs[info] == "" {
				t.Fatalf("locale %s: empty description for %+v", locale, info)
			}
		}
	}
}
