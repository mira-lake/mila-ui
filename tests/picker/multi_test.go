package picker_test

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMultiSelectHighlightedCheckboxContrast(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode theme.AppearanceMode
		hc   bool
	}{
		{"light", theme.AppearanceLight, false},
		{"dark", theme.AppearanceDark, false},
		{"black", theme.AppearanceBlack, false},
		{"high-contrast", theme.AppearanceBlack, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ids := ui.NewSignalFunc([]string{"beta"}, slices.Equal)
			changes := 0
			choices := []picker.SelectOption{{ID: "alpha", Label: "Alpha"}, {ID: "beta", Label: "Beta"}}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
					picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
						SelectOptions: picker.SelectOptions{Label: prop.Str("Choices"), OnChange: func() { changes++ }},
					})
				})
			}, testkit.WithSize(320, 180), testkit.WithMode(tc.mode), testkit.WithHighContrast(tc.hc))
			tok := h.Tokens().Peek()
			h.SetLocale("en")
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyDown)

			assertMark := func(state string, checked bool) {
				t.Helper()
				row, ok := h.AccessByRole(ui.RoleListItem, "Alpha")
				if !ok || !row.Focused || row.Selected != checked {
					t.Fatalf("%s option semantics = %+v", state, row)
				}
				if _, ok := h.AccessByRole(ui.RoleCheckBox, ""); ok {
					t.Fatal("decorative marks added a checkbox to the accessibility tree")
				}
				img := h.Image()
				writeMultiSelectEvidence(t, img, tc.name+"-"+state+".png")
				x := int(row.Bounds.X + 12)
				y := int(row.Bounds.Y + row.Bounds.H/2)
				face := tok.Surface.Hover
				edge := tok.Border.Strong
				if checked {
					face = theme.Composite(tok.Selection.SurfaceHover, tok.Surface.Overlay)
					edge = tok.Selection.Border
				}
				fill := face
				checkInk := tok.Action.OnPrimary
				if checked {
					fill, checkInk = tok.CheckFill()
				}
				for _, pixel := range []struct {
					name string
					x    int
					want color.RGBA
				}{
					{"row", x - 4, pickerPixel(face)},
					{"outline", x, pickerPixel(edge)},
					{"fill", x + 2, pickerPixel(fill)},
				} {
					if got := img.RGBAAt(pixel.x, y); got != pixel.want {
						t.Errorf("%s %s = %v, want %v", state, pixel.name, got, pixel.want)
					}
				}
				if checked {
					if got := img.RGBAAt(x+6, y+3); got != pickerPixel(checkInk) {
						t.Errorf("check glyph = %v, want %v", got, checkInk)
					}
				}
			}
			assertMark("unchecked", false)
			if !slices.Equal(ids.Peek(), []string{"beta"}) || changes != 0 {
				t.Fatalf("navigation changed ids=%v, callbacks=%d", ids.Peek(), changes)
			}

			h.Key(0, ui.KeyEnter)
			if !slices.Equal(ids.Peek(), []string{"beta", "alpha"}) || changes != 1 {
				t.Fatalf("keyboard confirmation returned ids=%v, callbacks=%d", ids.Peek(), changes)
			}
			assertMark("checked", true)
		})
	}
}

func writeMultiSelectEvidence(t *testing.T, img image.Image, name string) {
	t.Helper()
	dir := os.Getenv("MILA_PICKER_EVIDENCE")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(f, img)
	closeErr := f.Close()
	if encodeErr != nil {
		t.Fatal(encodeErr)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}
