package appearance_test

import (
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestLayoutModifiedCountTreatsNonFiniteBaseSizeAsDefault(t *testing.T) {
	for _, tc := range []struct {
		name string
		size float32
	}{
		{"NaN", float32(math.NaN())},
		{"PosInf", float32(math.Inf(1))},
		{"NegInf", float32(math.Inf(-1))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := appearance.SettingsValue{
				Theme: theme.AppearanceOptions{
					Typography: theme.TypographyOptions{BaseSize: tc.size},
				},
			}
			if got := appearance.LayoutModifiedCount(v); got != 0 {
				t.Fatalf("LayoutModifiedCount(%s) = %d, want 0", tc.name, got)
			}
			var summary string
			tt := testkit.New(t, func() {
				ui.Text(func() string {
					summary = appearance.ContextSummary(v)
					return summary
				})
			}, testkit.WithSize(320, 80), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			tt.Frame()
			if strings.Contains(summary, "12") {
				t.Fatalf("ContextSummary(%s) fell back to min 12 instead of default 14: %q", tc.name, summary)
			}
		})
	}
}

func TestBoundedSettingsPanelDisabledPreviewClickDoesNotLaterStealFocus(t *testing.T) {
	st := appearance.NewSettingsState()
	val := ui.NewSignal(appearance.SettingsValue{})
	disabled := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		ui.Watch(st.PreviewExpanded.Get, func(expanded, _ bool) {
			if expanded {
				disabled.Set(true)
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8), s.Padding(8)).Children(func() {
			ui.Button("External")
			ui.Box().Style(s.Width(s.Fill), s.Height(460)).Disabled(disabled).Children(func() {
				appearance.SettingsPanel(&st, val, appearance.SettingsOptions{ViewportHeight: 460})
			})
		})
	}, testkit.WithSize(720, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	tt.MustFocus("Show")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	disabled.Set(false)
	tt.Frame()
	tt.MustFocus("External")
	st.PreviewExpanded.Set(false)
	tt.Frame()

	if !tt.Focused("External") {
		t.Fatal("stale refocus flag stole focus away from External on programmatic PreviewExpanded change")
	}
}
