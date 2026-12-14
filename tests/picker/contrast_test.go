package picker_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPopupSearchFocusAndSupportingTextContrast(t *testing.T) {
	for _, opts := range contrastAppearances() {
		t.Run(fmt.Sprintf("%s/%s", opts.Mode, opts.LightPreset), func(t *testing.T) {
			selected := ui.NewSignal("a")
			query := ui.NewSignal("")
			choices := []picker.SelectOption{
				{ID: "a", Label: "Alpha", Description: "Balanced default", Meta: "128k"},
				{ID: "b", Label: "Beta"},
			}
			h := testkit.New(t, func() {
				ui.Column().
					Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Size(s.Fill, s.Fill), s.Background(theme.TokensOf().Get().Surface.Canvas), s.Padding(18))
					})).
					Children(func() {
						picker.Select(selected, choices, picker.SelectOptions{
							Label:             prop.Str("Model"),
							Query:             query,
							PopupSearch:       true,
							SearchPlaceholder: prop.Str("Filter models"),
							PopupWidth:        260,
						})
					})
			}, testkit.WithSize(360, 220), testkit.WithAppearanceOptions(opts))
			tok := h.Tokens().Peek()

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
			checkSearchRowFocus(t, h.Tester, "Filter models", tok.Focus.Ring)
			if opts.LightPreset == theme.PresetMoon {
				writeMultiSelectEvidence(t, h.Image(), fmt.Sprintf("popup-search-%s.png", opts.Mode))
			}
			h.SetScale(3)
			row, ok := h.AccessByRole(ui.RoleListItem, "Alpha")
			if !ok || !row.Selected {
				t.Fatal("missing selected row")
			}
			for _, pressed := range []bool{false, true} {
				if pressed {
					h.Press(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2}, 0)
				}
				r := row.Bounds
				p := h.Image().RGBAAt(int(3*(r.X+r.W*.65)), int(3*(r.Y+r.H/2)))
				bg := s.RGB(p.R, p.G, p.B)
				checkTextContrast(t, h.Tester, "Balanced default", bg)
				checkTextContrast(t, h.Tester, "128k", bg)
			}
			h.CancelPress()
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

func checkTextContrast(t *testing.T, tt *ui.Tester, label string, bg s.Color) {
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
			peak = max(peak, theme.ContrastRatio(s.RGB(p.R, p.G, p.B), bg))
		}
	}
	if peak < theme.ContrastNormalText {
		t.Errorf("%q strongest text pixel contrast = %.4f, want at least %.1f (background %v)", label, peak, theme.ContrastNormalText, bg)
	}
}

func checkSearchRowFocus(t *testing.T, tt *ui.Tester, label string, ink s.Color) {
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
