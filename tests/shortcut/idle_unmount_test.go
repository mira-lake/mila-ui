package shortcut_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func TestShortcutZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	chord := ui.NewSignal(shortcut.NewChord(ui.Cmd, ui.KeyK))
	pressed := ui.NewSignal(false)
	var recState shortcut.RecorderState
	t.Cleanup(recState.Reset)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					shortcut.Kbd("K", shortcut.KbdOptions{
						Pressed: pressed.Get,
					}).Key("shortcut-kbd-idle")

					shortcut.Keys(chord, shortcut.KeysOptions{
						Platform: shortcut.PlatformStandard,
					}).Key("shortcut-keys-idle")

					shortcut.Recorder(chord, &recState, shortcut.RecorderOptions{
						BindingID: prop.Str("cmd.palette"),
						Scope:     prop.Str("Always"),
						Label:     prop.Str("Command Palette"),
						Clearable: true,
						HasReset:  prop.True,
						ResetValue: func() shortcut.Chord {
							return shortcut.NewChord(ui.Cmd, ui.KeyK)
						},
					}).Key("shortcut-recorder-idle")

					shortcut.ConflictBanner(chord, &recState, shortcut.RecorderOptions{
						BindingID: prop.Str("cmd.palette"),
						Scope:     prop.Str("Always"),
					}).Key("shortcut-conflict-idle")
				})
			})
		})
	}, testkit.WithSize(480, 260))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Toggle keycap press and update chord, then settle and re-verify zero idle repaints.
	pressed.Set(true)
	chord.Set(shortcut.NewChord(ui.Cmd|ui.Shift, ui.KeyP))
	h.Frame()
	pressed.Set(false)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Enter active shortcut recording mode and verify clean unmount tears down capture listeners and timers.
	recState.Start()
	h.SettleFrames(4)
	testkit.AssertCleanUnmount(t, h, mounted)
	recState.Reset()
}
