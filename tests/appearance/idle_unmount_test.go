package appearance_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAppearanceZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("SettingsPanel", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		st := appearance.NewSettingsState()
		val := ui.NewSignal(appearance.SettingsValue{
			Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
			Zoom:  1.0,
		})

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Show(mounted, func() {
					appearance.SettingsPanel(&st, val, appearance.SettingsOptions{
						ViewportHeight: 680,
						AvailableWidth: 820,
					}).Key("appearance-settings-idle")
				})
			})
		}, testkit.WithSize(860, 740), testkit.WithMode(theme.AppearanceDark))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("ThemePicker", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		var st appearance.ThemePickerState
		opts := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					appearance.ThemePicker(&st, opts, appearance.ThemePickerOptions{
						OnChange: opts.Set,
					}).Key("theme-picker-idle")
				})
			})
		}, testkit.WithSize(840, 720))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}
