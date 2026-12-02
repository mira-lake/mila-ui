package picker_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPopupSearchFocusAndSupportingTextContrast(t *testing.T) {
	for _, opts := range contrastAppearances() {
		app := theme.NewAppearance(opts)
		tok := app.Tokens()
		t.Run(fmt.Sprintf("%s/%s", opts.Mode, opts.LightPreset), func(t *testing.T) {
			selected, query := "a", ""
			choices := []picker.SelectOption{{ID: "a", Label: "Alpha", Description: "Balanced default", Meta: "128k"}, {ID: "b", Label: "Beta"}}
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(18).Children(func() {
					picker.Select(c, &selected, choices, picker.SelectOptions{
						Label: "Model", Query: &query, PopupSearch: true,
						SearchPlaceholder: "Filter models", PopupWidth: 260,
					})
				})
			}, 360, 220)
			pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
			checkSearchRowFocus(t, tt, "Filter models", tok.Focus.Ring)
			if opts.LightPreset == theme.PresetMoon {
				writeMultiSelectEvidence(t, tt.Image(), fmt.Sprintf("popup-search-%s.png", opts.Mode))
			}
			tt.SetScale(3)
			row, ok := tt.AccessByRole(ui.RoleOption, "Alpha")
			if !ok || !row.Selected {
				t.Fatal("missing selected row")
			}
			for _, pressed := range []bool{false, true} {
				if pressed {
					tt.Press(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
				}
				r := row.Bounds
				p := tt.Image().RGBAAt(int(3*(r.X+r.W*.65)), int(3*(r.Y+r.H/2)))
				bg := ui.RGB(p.R, p.G, p.B)
				checkTextContrast(t, tt, "Balanced default", bg)
				checkTextContrast(t, tt, "128k", bg)
			}
			tt.CancelPress()
		})
	}
}

func contrastAppearances() []theme.AppearanceOptions {
	options := []theme.AppearanceOptions{{Mode: theme.AppearanceBlack}}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, preset := range theme.PresetsFor(mode) {
			options = append(options, theme.AppearanceOptions{Mode: mode, LightPreset: preset.ID, DarkPreset: preset.ID})
		}
	}
	return options
}

func checkTextContrast(t *testing.T, tt *ui.Tester, label string, bg ui.Color) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("missing text %q", label)
	}
	img := tt.Image()
	peak := 1.0
	for y := int(3*r.Y) + 1; y < int(3*(r.Y+r.H))-1; y++ {
		for x := int(3*r.X) + 1; x < int(3*(r.X+r.W))-1; x++ {
			p := img.RGBAAt(x, y)
			peak = max(peak, theme.ContrastRatio(ui.RGB(p.R, p.G, p.B), bg))
		}
	}
	if peak < theme.ContrastNormalText {
		t.Errorf("%q strongest text pixel contrast = %.4f, want at least %.1f (background %v)", label, peak, theme.ContrastNormalText, bg)
	}
}

func checkSearchRowFocus(t *testing.T, tt *ui.Tester, label string, ink ui.Color) {
	t.Helper()
	field, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok || !tt.Focused(label) {
		t.Fatalf("missing focused search field %q", label)
	}
	r := field.Bounds
	img := tt.Image()
	lines := 0
	for y := int(r.Y) - 10; y < int(r.Y+r.H)+10; y++ {
		if float32(y) > r.Y && float32(y) < r.Y+r.H-1 {
			continue
		}
		pixels := 0
		for x := int(r.X + r.W/4); x < int(r.X+3*r.W/4); x++ {
			p := img.RGBAAt(x, y)
			if p.R == ink.R && p.G == ink.G && p.B == ink.B {
				pixels++
			}
		}
		if pixels >= int(r.W/4) {
			lines++
		}
	}
	if lines == 0 {
		t.Errorf("focus ink %v did not form a stroke outside the editor %v", ink, r)
	}
}
