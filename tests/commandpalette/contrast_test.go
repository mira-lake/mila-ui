package commandpalette_test

import (
	"fmt"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPaletteSelectedRowSupportingTextContrast(t *testing.T) {
	for _, opts := range allPresetAppearances() {
		t.Run(fmt.Sprintf("%s/%s", opts.Mode, opts.LightPreset), func(t *testing.T) {
			s := commandpalette.State{Open: ui.NewSignal(true)}
			items := []commandpalette.Item{{ID: "a", Label: "Alpha", Detail: "Balanced default", Meta: "128k", Shortcut: []string{"Ctrl", "K"}}}
			h := testkit.New(t, func() {
				ui.Box().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Background(theme.Color(func(tok *theme.Tokens) st.Color { return tok.Surface.Canvas })))
				commandpalette.Palette(&s, items, commandpalette.Options{Title: prop.Str("Commands")})
			}, testkit.WithSize(480, 270), testkit.WithAppearanceOptions(opts))
			h.SetScale(3)
			row, ok := h.AccessByRole(ui.RoleListItem, "Alpha")
			if !ok || !row.Selected {
				t.Fatal("missing active result")
			}
			r := row.Bounds
			for _, pressed := range []bool{false, true} {
				if pressed {
					h.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
				}
				img := h.Image()
				p := img.RGBAAt(int(3*(r.X+r.W/2)), int(3*(r.Y+r.H/2)))
				bg := testkit.ColorFromStyle(st.RGB(p.R, p.G, p.B))
				h.AssertTextContrastWith("Balanced default", bg, testkit.TextContrastOptions{InsetPx: 1})
				h.AssertTextContrastWith("128k", bg, testkit.TextContrastOptions{InsetPx: 1})
				cap, ok := h.Find("Ctrl")
				if !ok {
					t.Fatal("missing shortcut keycap")
				}
				p = img.RGBAAt(int(3*(cap.X+cap.W/2)), int(3*cap.Y)+1)
				h.AssertTextContrastWith("Ctrl", testkit.ColorFromStyle(st.RGB(p.R, p.G, p.B)), testkit.TextContrastOptions{InsetPx: 1})
			}
			h.CancelPress()
		})
	}
}

func allPresetAppearances() []theme.AppearanceOptions {
	options := []theme.AppearanceOptions{{Mode: theme.AppearanceBlack}}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, preset := range theme.PresetsFor(mode) {
			options = append(options, theme.AppearanceOptions{Mode: mode, LightPreset: preset.ID, DarkPreset: preset.ID})
		}
	}
	return options
}
