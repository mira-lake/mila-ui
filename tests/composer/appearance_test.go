package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBlackAppearancePopupRows(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	state := composer.NewState()
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(appearance.Theme)
		ui.Column(c).Fill().Justify(ui.End).Padding(16).Children(func() {
			composer.Composer(c, state, composer.Options{
				Appearance: appearance,
				Completion: composer.CompletionOptions{Items: []composer.CompletionItem{
					{ID: "first", Trigger: composer.TriggerMention, Label: "first.go", RecentRank: 2},
					{ID: "next", Trigger: composer.TriggerMention, Label: "next.go", RecentRank: 1},
				}},
				Toolbar: composer.ToolbarOptions{Actions: []composer.ToolbarAction{
					{ID: "attach", Label: "Attach file", Description: "Choose a file"},
					{ID: "folder", Label: "Attach folder", Description: "Choose a directory"},
				}},
			})
		})
	}, 640, 560)
	tt.SetLocale("en")
	tt.Frame()
	assertFace := func(name string, want ui.Color) {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("missing button %q", name)
		}
		r := info.Bounds
		// The trailing part of these text-only buttons has no glyphs or icons.
		pixel := tt.Image().RGBAAt(int(r.X+r.W-12), int(r.Y+r.H/2))
		if pixel.R != want.R || pixel.G != want.G || pixel.B != want.B {
			t.Errorf("%q row face = #%02x%02x%02x, want #%02x%02x%02x", name, pixel.R, pixel.G, pixel.B, want.R, want.G, want.B)
		}
	}
	highlight := theme.PopupHighlightColor(appearance.Theme)
	panel := theme.OverlaySurfaceColor(appearance.Theme)

	click(t, tt, "Message composer")
	tt.Type("@")
	assertFace("first.go", highlight)
	tt.Key(0, ui.KeyDown)
	assertFace("first.go", panel)
	assertFace("next.go", highlight)
	tt.Key(0, ui.KeyEscape)

	click(t, tt, "More actions")
	row, ok := tt.AccessByRole(ui.RoleButton, "Attach folder")
	if !ok {
		t.Fatal("attachment actions did not open")
	}
	tt.Move(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
	assertFace("Attach folder", highlight)
	description, ok := tt.Find("Choose a directory")
	if !ok {
		t.Fatal("missing description on the highlighted action")
	}
	// Native text is antialiased. Use the brightest ink in the label itself.
	img := tt.Image()
	var brightest float64
	for y := int(description.Y); y < int(description.Y+description.H); y++ {
		for x := int(description.X); x < int(description.X+description.W); x++ {
			pixel := img.RGBAAt(x, y)
			brightest = max(brightest, theme.RelativeLuminance(ui.RGB(pixel.R, pixel.G, pixel.B)))
		}
	}
	if contrast := (brightest + .05) / (theme.RelativeLuminance(highlight) + .05); contrast < 4.5 {
		t.Errorf("highlighted description contrast = %.2f, want at least 4.5", contrast)
	}
}
