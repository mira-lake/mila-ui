package toggle_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestToggleZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("SwitchRowAndAutoSaveSettle", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		on := ui.NewSignal(false)
		rowOn := ui.NewSignal(true)
		pref := status.PreferenceField[bool]{Known: true, Value: true}

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(360), s.Gap(12), s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
						toggle.Switch(on, toggle.SwitchOptions{
							Label: prop.Str("Compact mode"),
						}).Key("toggle-switch-idle")

						toggle.SwitchRow(rowOn, toggle.SwitchRowOptions{
							Title:       prop.Str("Desktop notifications"),
							Description: prop.Str("Deliver alerts for completed runs."),
							Card:        true,
						}).Key("toggle-row-idle")

						toggle.AutoSaveSwitch(&pref, toggle.AutoSaveSwitchOptions{
							Title:       prop.Str("Sync drafts"),
							Description: prop.Str("Persist local drafts automatically."),
							OnSave:      func(status.PreferenceChange) {},
						}).Key("toggle-autosave-idle")
					})
				})
			})
		}, testkit.WithSize(420, 320))
		h.SetLocale("en")

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Toggle Switch to animate thumb glide, settle, and re-verify zero idle repaints.
		h.MustClickRole(ui.RoleSwitch, "Compact mode")
		testkit.Settle(t, h, 120)
		if !on.Peek() {
			t.Fatal("Switch did not toggle on click")
		}
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Toggle again and unmount mid-animation to verify clean teardown.
		h.MustClickRole(ui.RoleSwitch, "Compact mode")
		h.SettleFrames(2)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("BusySwitchActiveUnmount", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		on := ui.NewSignal(true)

		h := testkit.New(t, func() {
			ui.Box().Style(s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					toggle.Switch(on, toggle.SwitchOptions{
						Label: prop.Str("Saving option"),
						Busy:  prop.True,
					}).Key("toggle-busy-active")
				})
			})
		}, testkit.WithSize(200, 120))

		h.SettleFrames(8)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}
