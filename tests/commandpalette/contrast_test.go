package commandpalette_test

import (
	"fmt"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPaletteSelectedRowSupportingTextContrast(t *testing.T) {
	for _, opts := range contrastAppearances() {
		app := theme.NewAppearance(opts)
		tok := app.Tokens()
		t.Run(fmt.Sprintf("%s/%s", opts.Mode, opts.LightPreset), func(t *testing.T) {
			s := commandpalette.State{Open: ui.NewSignal(true)}
			items := []commandpalette.Item{{ID: "a", Label: "Alpha", Detail: "Balanced default", Meta: "128k", Shortcut: []string{"Ctrl", "K"}}}
			tt := tester(t, func() {
				theme.AdoptAppearance(app)
				ui.Box().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Background(tok.Surface.Canvas))
				commandpalette.Palette(&s, items, commandpalette.Options{Title: prop.Str("Commands")})
			}, 480, 270)
			tt.SetScale(3)
			row, ok := tt.AccessByRole(ui.RoleListItem, "Alpha")
			if !ok || !row.Selected {
				t.Fatal("missing active result")
			}
			r := row.Bounds
			for _, pressed := range []bool{false, true} {
				if pressed {
					tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
				}
				img := tt.Image()
				p := img.RGBAAt(int(3*(r.X+r.W/2)), int(3*(r.Y+r.H/2)))
				bg := st.RGB(p.R, p.G, p.B)
				checkTextContrast(t, tt, "Balanced default", bg)
				checkTextContrast(t, tt, "128k", bg)
				cap, ok := tt.Find("Ctrl")
				if !ok {
					t.Fatal("missing shortcut keycap")
				}
				p = img.RGBAAt(int(3*(cap.X+cap.W/2)), int(3*cap.Y)+1)
				checkTextContrast(t, tt, "Ctrl", st.RGB(p.R, p.G, p.B))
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

func checkTextContrast(t *testing.T, tt *ui.Tester, label string, bg st.Color) {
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
			peak = max(peak, theme.ContrastRatio(st.RGB(p.R, p.G, p.B), bg))
		}
	}
	if peak < theme.ContrastNormalText {
		t.Errorf("%q strongest text pixel contrast = %.4f, want at least %.1f (background %v)", label, peak, theme.ContrastNormalText, bg)
	}
}
