package colorpicker_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestColorPickerZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	st := colorpicker.NewState(false, colorpicker.FormatHex)
	t.Cleanup(st.Dismiss)
	col := ui.NewSignal(s.Hex("#2f6bff"))
	swatches := []s.Color{s.Hex("#2f6bff"), s.Hex("#16a34a"), s.Hex("#d97706")}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				colorpicker.ColorPicker(st, col, colorpicker.Options{
					Label:    prop.Str("Accent color"),
					Swatches: func() []s.Color { return swatches },
				}).Key("colorpicker-idle")
			})
		})
	}, testkit.WithSize(440, 520))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open the popup, update color/format, settle, verify zero idle repaints, then unmount while open.
	h.MustClick("Accent color")
	testkit.Settle(t, h, 120)
	if !st.Open() {
		t.Fatal("ColorPicker popup did not open")
	}
	if _, ok := h.AccessByRole(ui.RolePopup, "Accent color"); !ok {
		t.Fatal("ColorPicker popup role missing after open")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	col.Set(s.Hex("#16a34a"))
	st.SetFormat(colorpicker.FormatRGB)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
	st.Dismiss()
}
