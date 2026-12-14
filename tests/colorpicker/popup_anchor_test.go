package colorpicker_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestColorPickerPopupAnchorsBelowTriggerWithoutOverlap(t *testing.T) {
	col := ui.NewSignal(s.RGB(0x39, 0x87, 0xbe))
	var st colorpicker.State
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			colorpicker.ColorPicker(&st, col, colorpicker.Options{
				Label: prop.Str("Brand accent"),
			})
		})
	}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.Frame()

	trigger, ok := tt.AccessByRole(ui.RoleColorWell, "Brand accent")
	if !ok {
		t.Fatal("missing color picker trigger")
	}
	pt := ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2}
	tt.ClickAt(pt)
	if !st.Open() {
		t.Fatal("color picker did not open")
	}

	popup, ok := tt.AccessByRole(ui.RolePopup, "Brand accent")
	if !ok {
		t.Fatal("missing color picker popup dialog")
	}
	if gap := popup.Bounds.Y - (trigger.Bounds.Y + trigger.Bounds.H); gap < 4 {
		t.Fatalf("color picker popup overlapped or sat flush over trigger: gap=%.1f trigger=%+v popup=%+v", gap, trigger.Bounds, popup.Bounds)
	}

	// Clicking the visible trigger again cleanly toggles the popup closed without a duplicate header control.
	tt.ClickAt(pt)
	if st.Open() {
		t.Fatal("clicking trigger while open did not close color picker popup")
	}
}
