package appearance_test

import (
	"fmt"
	"testing"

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
