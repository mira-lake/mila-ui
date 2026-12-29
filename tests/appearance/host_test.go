package appearance_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestResetPreservesHostTint(t *testing.T) {
	for _, section := range []bool{true, false} {
		val := appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceLight, Tint: theme.TintPercent(25)}, Zoom: 1}
		label := "Restore defaults"
		if section {
			label = fmt.Sprintf("Reset (%d)", appearance.ThemeModifiedCount(val))
		}
		t.Run(label, func(t *testing.T) {
			model := ui.NewSignal(val)
			h := testkit.New(t, func() {
				appearance.SettingsPanel(appearance.NewSettingsState(), model, appearance.SettingsOptions{
					HidePreview:   true,
					OnTintCommit:  func(theme.Tint) { val.Theme.Tint = theme.TintPercent(60); model.Set(val) },
					OnThemeChange: func(next theme.AppearanceOptions) { val.Theme = next; model.Set(val) },
				})
			}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			clickRole(t, h, ui.RoleButton, label)
			if val.Theme.Mode != theme.AppearanceDark || val.Theme.Tint != theme.TintPercent(60) {
				t.Fatalf("mode %v, tint %+v", val.Theme.Mode, val.Theme.Tint)
			}
		})
	}
}

func TestResetDraftsBetweenMounts(t *testing.T) {
	st := appearance.NewSettingsState()
	initial := st.CustomAccent.Peek()
	show := ui.NewSignal(true)
	model := ui.NewSignal(appearance.SettingsValue{})
	h := testkit.New(t, func() {
		ui.Show(show, func() { appearance.SettingsPanel(st, model, appearance.SettingsOptions{HidePreview: true}) })
	})
	st.CustomAccent.Set(s.RGB(12, 34, 56))
	show.Set(false)
	h.Frame()
	st.ResetDrafts()
	show.Set(true)
	h.Frame()
	if got := st.CustomAccent.Peek(); got != initial {
		t.Fatalf("retained draft %v, want %v", got, initial)
	}
}

func TestPreviewToggleRespectsHostFocus(t *testing.T) {
	st := appearance.NewSettingsState()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			external := ui.Button("External")
			appearance.SettingsPanel(st, ui.NewSignal(appearance.SettingsValue{}), appearance.SettingsOptions{ViewportHeight: 460})
			ui.Watch(st.PreviewExpanded.Get, func(expanded, _ bool) {
				if expanded {
					external.Focus()
				}
			})
		})
	}, testkit.WithSize(720, 560), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.MustFocus("Show")
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(3)
	if !st.PreviewExpanded.Peek() || !h.Focused("External") {
		t.Fatal("preview reclaimed host focus")
	}
}
