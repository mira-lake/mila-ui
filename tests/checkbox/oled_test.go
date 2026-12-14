package checkbox_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCheckboxAndIconCheckboxOLEDUsePureWhiteMinimalism(t *testing.T) {
	checked := ui.NewSignal(true)
	iconChecked := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
			checkbox.Checkbox(checked, checkbox.Options{Label: prop.Str("Accept")})
			checkbox.IconCheckbox(iconChecked, checkbox.IconCheckboxOptions{Label: prop.Str("Favorite"), Icon: icons.Star, CheckedIcon: icons.Star})
		})
	}, testkit.WithSize(260, 140), testkit.WithMode(theme.AppearanceBlack))
	h.Frame()
	tok := h.Tokens().Peek()
	img := h.Image()

	cb := h.MustAccessByRole(ui.RoleCheckBox, "Accept")
	wantFill := color.RGBA{R: tok.Text.Primary.R, G: tok.Text.Primary.G, B: tok.Text.Primary.B, A: 255}
	wantInk := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
	// Sample inside the 18x18 square near its corner away from the check glyph.
	if got := img.RGBAAt(int(cb.Bounds.X+3), int(cb.Bounds.Y+12)); got != wantFill {
		t.Fatalf("OLED checked checkbox fill = %v, want %v", got, wantFill)
	}
	foundBlackGlyph := false
	for y := int(cb.Bounds.Y + 11); y < int(cb.Bounds.Y+25); y++ {
		for x := int(cb.Bounds.X + 3); x < int(cb.Bounds.X+15); x++ {
			if img.RGBAAt(x, y) == wantInk {
				foundBlackGlyph = true
				break
			}
		}
		if foundBlackGlyph {
			break
		}
	}
	if !foundBlackGlyph {
		t.Fatalf("OLED checked checkbox missing %v check glyph", wantInk)
	}

	icb := h.MustAccessByRole(ui.RoleCheckBox, "Favorite")
	wantBorder := color.RGBA{R: tok.Selection.Border.R, G: tok.Selection.Border.G, B: tok.Selection.Border.B, A: 255}
	if got := img.RGBAAt(int(icb.Bounds.X+icb.Bounds.W/2), int(icb.Bounds.Y)); got != wantBorder {
		t.Fatalf("OLED checked icon checkbox top border = %v, want %v", got, wantBorder)
	}
	if got := img.RGBAAt(int(icb.Bounds.X+4), int(icb.Bounds.Y+4)); got != wantInk {
		t.Fatalf("OLED checked icon checkbox interior = %v, want pure black %v", got, wantInk)
	}
}
