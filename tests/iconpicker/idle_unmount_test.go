package iconpicker_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestIconPickerZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	st := iconpicker.NewState()
	t.Cleanup(st.Dismiss)
	value := ui.NewSignal("folder")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				iconpicker.Picker(value, st, iconpicker.Options{
					Label: prop.Str("Project icon"),
				}).Key("iconpicker-idle")
			})
			ui.Button("Outside")
		})
	}, testkit.WithSize(440, 520))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open the popover, search, close via Escape, and verify return to zero idle repaints.
	h.MustClickRole(ui.RolePopUpButton, "Project icon")
	if !st.Open.Peek() {
		t.Fatal("IconPicker popover did not open on click")
	}
	st.Query.Set("star")
	h.SettleFrames(4)
	h.Key(0, ui.KeyEscape)
	h.MustClick("Outside")
	testkit.Settle(t, h, 120)
	if st.Open.Peek() {
		t.Fatal("IconPicker popover did not close on Escape")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Reopen popover (focusing its search input) and verify clean unmount tears down overlay and timers.
	h.MustClickRole(ui.RolePopUpButton, "Project icon")
	if !st.Open.Peek() {
		t.Fatal("IconPicker popover did not reopen before unmount check")
	}
	h.SettleFrames(4)
	testkit.AssertCleanUnmount(t, h, mounted)
	st.Dismiss()
}
