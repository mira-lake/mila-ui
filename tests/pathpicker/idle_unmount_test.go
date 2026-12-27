package pathpicker_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestPathPickerZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("Browser", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		state := pathpicker.NewState("~/workspaces")
		t.Cleanup(state.Close)
		fs := newFakeFS()

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				ui.Show(mounted, func() {
					pathpicker.Browser(state, pathpicker.Options{
						OnLoadDirectory: fs.load(state),
						Shortcuts: placesOf(
							pathpicker.Place{Label: "Home", Path: "~"},
							pathpicker.Place{Label: "Workspaces", Path: "~/workspaces"},
						),
					}).Key("pathpicker-browser-idle")
				})
			})
		}, testkit.WithSize(760, 520))
		h.SetLocale("en")

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Navigate into a child directory and verify return to zero idle repaints.
		state.Navigate("~/workspaces/mila-ui", fs.load(state))
		h.Frame()
		testkit.Settle(t, h, 120)
		if !h.HasText("docs") {
			t.Fatal("PathPicker Browser did not load navigated directory")
		}
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
		state.Close()
	})

	t.Run("PathInputAndDialog", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		open := ui.NewSignal(false)
		value := ui.NewSignal("~/workspaces")
		inputState := pathpicker.NewState("~/workspaces")
		dialogState := pathpicker.NewState("~/workspaces")
		t.Cleanup(inputState.Close)
		t.Cleanup(dialogState.Close)
		fs := newFakeFS()

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
						pathpicker.PathInput(value, inputState, pathpicker.InputOptions{
							Label: prop.Str("Project directory"),
							Options: pathpicker.Options{
								OnLoadDirectory: fs.load(inputState),
							},
						}).Key("pathpicker-input-idle")

						pathpicker.PathPickerDialog(open, dialogState, pathpicker.DialogOptions{
							Options: pathpicker.Options{
								Title:           prop.Str("Select workspace"),
								OnLoadDirectory: fs.load(dialogState),
							},
						}).Key("pathpicker-dialog-idle")
					})
				})
			})
		}, testkit.WithSize(780, 560))
		h.SetLocale("en")

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Open dialog, verify visible, close dialog, and verify return to zero idle repaints.
		open.Set(true)
		h.SettleFrames(4)
		if !h.HasText("Select workspace") {
			t.Fatal("PathPickerDialog did not open")
		}
		open.Set(false)
		h.Frame()
		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Reopen dialog (auto-focusing its omnibar text input) and verify clean unmount tears down overlay and timers.
		open.Set(true)
		h.SettleFrames(4)
		if !h.HasText("Select workspace") {
			t.Fatal("PathPickerDialog did not reopen before unmount check")
		}
		testkit.AssertCleanUnmount(t, h, mounted)
		inputState.Close()
		dialogState.Close()
	})
}

func TestDisabledBrowserSettlesAfterPaint(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	t.Cleanup(state.Close)
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Disabled(disabled.Get).Style(s.Size(s.Fill)).Children(func() {
			pathpicker.Browser(state, pathpicker.Options{OnLoadDirectory: newFakeFS().load(state)})
		})
	}, testkit.WithSize(760, 520))
	testkit.Settle(t, h, 120)
	disabled.Set(true)
	h.Frame()
	h.Frame()
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("disabled browser did not settle: frame=%v timers=%d", h.FrameRequested(), h.Timers())
	}
}
