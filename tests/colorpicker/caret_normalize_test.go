package colorpicker_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestColorPickerEnterFormatConversionNormalizesCaretToEnd(t *testing.T) {
	col := ui.NewSignal(s.RGB(25, 118, 210))
	var state colorpicker.State
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			colorpicker.ColorPicker(&state, col, colorpicker.Options{
				Label: prop.Str("Accent"),
			})
		})
	}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight))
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
	tt.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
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
