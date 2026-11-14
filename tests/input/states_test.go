package input_test

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisabledInputDimsOnceAndRetainsItsValue(t *testing.T) {
	for _, dark := range []bool{false, true} {
		value, disabled := "MMMM", false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			ui.Column(c).Fill().Padding(20).Children(func() {
				input.Input(c, &value, input.InputOptions{Label: "Draft", Disabled: disabled})
			})
		}, 320, 100)
		info, _ := tt.Access("Draft")
		enabledInk := inputInk(tt.Image(), info.Bounds)
		disabled = true
		tt.Frame()
		info, _ = tt.Access("Draft")
		disabledInk := inputInk(tt.Image(), info.Bounds)
		if disabledInk < enabledInk*38/100 || disabledInk > enabledInk*65/100 {
			t.Fatalf("dark=%v: disabled ink faded more than once: %d -> %d", dark, enabledInk, disabledInk)
		}
		if !info.Disabled {
			t.Fatal("editor did not inherit its enclosing disabled frame")
		}
		if err := tt.Click("Draft"); err != nil {
			t.Fatal(err)
		}
		tt.Type("changed")
		if value != "MMMM" {
			t.Fatal("disabled editor accepted input")
		}
	}
}

// Measure text against the empty part of the same field, independent of theme.
func inputInk(img *image.RGBA, r ui.Rect) int {
	bg := img.RGBAAt(int(r.X+r.W)-16, int(r.Y+r.H/2))
	peak := 0
	for y := int(r.Y) + 5; y < int(r.Y+r.H)-5; y++ {
		for x := int(r.X) + 8; x < int(r.X)+80; x++ {
			p := img.RGBAAt(x, y)
			peak = max(peak, absInput(int(p.R)-int(bg.R))+absInput(int(p.G)-int(bg.G))+absInput(int(p.B)-int(bg.B)))
		}
	}
	return peak
}

func absInput(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestReadonlyInputKeepsSelectionAndInvalidInputShowsFocus(t *testing.T) {
	value, readOnly := "Retained draft", true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(20).Children(func() {
			input.Input(c, &value, input.InputOptions{Label: "Draft", ReadOnly: readOnly, Invalid: true})
		})
	}, 320, 100)
	if err := tt.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	tt.Type("replacement")
	if value != "Retained draft" || tt.Clipboard() != value {
		t.Fatal("readonly presentation blocked copying or allowed editing")
	}
	readOnly = false
	tt.Frame()
	info, _ := tt.Access("Draft")
	if !info.Invalid || !tt.Focused("Draft") {
		t.Fatal("invalid field lost native error or focus")
	}
	img, blue := tt.Image(), 0
	x := int(info.Bounds.X) - 2
	for y := int(info.Bounds.Y) + 5; y < int(info.Bounds.Y+info.Bounds.H)-5; y++ {
		p := img.RGBAAt(x, y)
		if int(p.B) > int(p.R)+10 {
			blue++
		}
	}
	if blue < 10 {
		t.Fatal("error edge concealed the field's focus halo")
	}
}
