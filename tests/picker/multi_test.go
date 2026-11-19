package picker_test

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMultiSelectHighlightedCheckboxContrast(t *testing.T) {
	for _, mode := range []string{"dark", "light"} {
		t.Run(mode, func(t *testing.T) {
			palette := theme.Theme(mode == "dark")
			accent := color.RGBA{R: palette.Accent.R, G: palette.Accent.G, B: palette.Accent.B, A: 255}
			accentText := color.RGBA{R: palette.AccentText.R, G: palette.AccentText.G, B: palette.AccentText.B, A: 255}
			ids, changes := []string{"beta"}, 0
			choices := []picker.SelectOption{{ID: "alpha", Label: "Alpha"}, {ID: "beta", Label: "Beta"}}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(palette)
				ui.Column(c).Fill().Padding(20).Children(func() {
					picker.MultiSelect(c, &ids, choices, picker.MultiSelectOptions{
						SelectOptions: picker.SelectOptions{Label: "Choices", OnChange: func() { changes++ }},
					})
				})
			}, 320, 180)
			tt.SetLocale("en")
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyDown)

			assertMark := func(state string, checked bool, wantFill color.RGBA) {
				t.Helper()
				row, ok := tt.AccessByRole(ui.RoleOption, "Alpha")
				if !ok || !row.Focused || row.Selected != checked {
					t.Fatalf("%s option semantics = %+v", state, row)
				}
				if _, ok := tt.AccessByRole(ui.RoleCheckBox, ""); ok {
					t.Fatal("decorative marks added a checkbox to the accessibility tree")
				}
				img := tt.Image()
				writeMultiSelectEvidence(t, img, mode+"-"+state+".png")
				// Sample the highlight, the middle of the leading stroke and the
				// fill away from the glyph and rounded corners.
				x := int(row.Bounds.X + 12)
				y := int(row.Bounds.Y + row.Bounds.H/2)
				for _, pixel := range []struct {
					name string
					x    int
					want color.RGBA
				}{
					{"row", x - 4, accent},
					{"outline", x, accentText},
					{"fill", x + 2, wantFill},
				} {
					if got := img.RGBAAt(pixel.x, y); got != pixel.want {
						t.Errorf("%s %s = %v, want %v", state, pixel.name, got, pixel.want)
					}
				}
				if checked {
					// Sample the opaque part of the check's bend.
					if got := img.RGBAAt(x+6, y+3); got != accent {
						t.Errorf("check glyph = %v, want %v", got, accent)
					}
				}
			}
			assertMark("unchecked", false, accent)
			if !slices.Equal(ids, []string{"beta"}) || changes != 0 {
				t.Fatalf("navigation changed ids=%v, callbacks=%d", ids, changes)
			}

			tt.Key(0, ui.KeyEnter)
			if !slices.Equal(ids, []string{"beta", "alpha"}) || changes != 1 {
				t.Fatalf("keyboard confirmation returned ids=%v, callbacks=%d", ids, changes)
			}
			tt.Key(0, ui.KeyDown) // Confirmation resets the highlight and keeps the popup open.
			assertMark("checked", true, accentText)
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
