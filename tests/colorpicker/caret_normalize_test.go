package colorpicker_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestColorPickerEnterFormatConversionNormalizesCaretToEnd(t *testing.T) {
	col := ui.RGB(25, 118, 210)
	var state colorpicker.State
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			c.Key("accent")
			colorpicker.ColorPicker(c, &state, &col, colorpicker.Options{
				Label: "Accent",
			})
		})
	}, 420, 560)
	tt.SetLocale("en")

	// Open the popover via keyboard.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)

	// Focus the text value field, enter a shorthand hex color, and press Enter to convert to canonical #RRGGBB.
	field, ok := tt.AccessByRole(ui.RoleTextField, "Color value")
	if !ok || field.Bounds.W <= 0 {
		t.Fatal("missing ColorPicker text field")
	}
	tt.ClickAt(field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("#f0a")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	field, _ = tt.AccessByRole(ui.RoleTextField, "Color value")
	if field.Value != "#FF00AA" {
		t.Fatalf("converted value = %q, want #FF00AA", field.Value)
	}
	tt.Type("X")
	tt.Frame()
	field, _ = tt.AccessByRole(ui.RoleTextField, "Color value")
	if field.Value != "#FF00AAX" {
		t.Fatalf("typing after Enter conversion gave %q, want #FF00AAX (caret was stuck mid-string)", field.Value)
	}
}
