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
				face := tok.MenuRowSurface(false, true, false)
				edge := tok.Border.Strong
				if checked {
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
					got := img.RGBAAt(pixel.x, y)
					if pixel.name == "outline" && !checked && tc.mode == theme.AppearanceDark {
						if ratio := theme.ContrastRatio(s.RGB(got.R, got.G, got.B), face); ratio < theme.ContrastNonText {
							t.Errorf("outline contrast %.3f", ratio)
						}
						continue
					}
					if got != pixel.want {
						t.Errorf("%s %s = %v, want %v", state, pixel.name, got, pixel.want)
					}
				}
				if checked {
					if got := img.RGBAAt(x+6, y+3); got != pickerPixel(checkInk) {
						t.Errorf("check glyph = %v, want %v", got, checkInk)
					}
				}
				// Resting selected rows stay on the neutral popup surface with their
				// solid check mark so the active row keeps the only row highlight fill.
				beta, ok := h.AccessByRole(ui.RoleListItem, "Beta")
				if !ok || beta.Focused || !beta.Selected {
					t.Fatalf("%s resting selected option semantics = %+v", state, beta)
				}
				restFace := theme.Composite(tok.RestingSurface(s.Transparent), tok.Surface.Overlay)
				bx := int(beta.Bounds.X + 12)
				by := int(beta.Bounds.Y + beta.Bounds.H/2)
				restFill, restInk := tok.CheckFill()
				for _, pixel := range []struct {
					name string
					x    int
					want color.RGBA
				}{
					{"resting row", bx - 4, pickerPixel(restFace)},
					{"resting outline", bx, pickerPixel(tok.Selection.Border)},
					{"resting fill", bx + 2, pickerPixel(restFill)},
				} {
					if got := img.RGBAAt(pixel.x, by); got != pixel.want {
						t.Errorf("%s %s = %v, want %v", state, pixel.name, got, pixel.want)
					}
				}
				if got := img.RGBAAt(bx+6, by+3); got != pickerPixel(restInk) {
					t.Errorf("%s resting check glyph = %v, want %v", state, got, restInk)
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

func TestMultiSelectPointerCheckboxContrast(t *testing.T) {
	for _, tc := range testkit.DarkMenuAppearances() {
		t.Run(tc.Name, func(t *testing.T) {
			ids := ui.NewSignalFunc([]string(nil), slices.Equal)
			h := testkit.New(t, func() {
				picker.MultiSelect(ids, []picker.SelectOption{{ID: "alpha", Label: "Alpha"}}, picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{Label: prop.Str("Choices"), OnChange: func() {}}})
			}, testkit.WithSize(320, 220), testkit.WithAppearanceOptions(tc.Opts), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyDown)
			opt, ok := h.AccessByRole(ui.RoleListItem, "Alpha")
			if !ok {
				t.Fatal("missing option")
			}
			row := opt.Bounds
			h.MoveTo(row.Center())
			for _, pressed := range []bool{false, true} {
				if pressed {
					h.Press(row.Center(), 0)
				}
				img := h.Image()
				x, y := int(row.X+12), int(row.Center().Y)
				bg := img.RGBAAt(x-4, y)
				if want := h.Tokens().Peek().MenuRowSurface(false, true, pressed); !testkit.ColorNear(bg, want) {
					t.Errorf("pressed=%t: got %v, want %v", pressed, bg, want)
				}
				edge := img.RGBAAt(x, y)
				if ratio := theme.ContrastRatio(s.RGB(edge.R, edge.G, edge.B), s.RGB(bg.R, bg.G, bg.B)); ratio < theme.ContrastNonText {
					t.Errorf("press=%t outline %v on %v contrast %.3f", pressed, edge, bg, ratio)
				}
			}
			h.CancelPress()
		})
	}
}
