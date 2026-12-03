package colorpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestColorPickerPopupAnchorsBelowTriggerWithoutOverlap(t *testing.T) {
	col := ui.RGB(0x39, 0x87, 0xbe)
	var st colorpicker.State
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(24).Children(func() {
			colorpicker.ColorPicker(c, &st, &col, colorpicker.Options{
				Label:        "Brand accent",
				ReduceMotion: true,
			})
		})
	}, 420, 560)
	tt.Frame()

	trigger, ok := tt.AccessByRole(ui.RoleColorWell, "Brand accent")
	if !ok {
		t.Fatal("missing color picker trigger")
	}
	tt.ClickAt(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
	if !st.Open {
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
	tt.ClickAt(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
	if st.Open {
		t.Fatal("clicking trigger while open did not close color picker popup")
	}
}
