package filetree_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSelectedFileTreePathContrast(t *testing.T) {
	for _, opts := range contrastAppearances() {
		app := theme.NewAppearance(opts)
		tok := app.Tokens()
		t.Run(fmt.Sprintf("%s/%s", opts.Mode, opts.LightPreset), func(t *testing.T) {
			const path = "/deep/workspace"
			state := filetree.State{Query: "report", Nodes: []*filetree.FileNode{
				{ID: "report", Name: "report.md", Path: path + "/report.md"},
			}}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
					filetree.FileTree(&state, filetree.Options{HideHeader: true, Height: 120})
				})
			}, testkit.WithSize(380, 180), testkit.WithAppearanceOptions(opts))
			h.SetScale(3)
			if err := h.Click("report.md"); err != nil {
				t.Fatal(err)
			}
			row, ok := h.AccessByRole(ui.RoleTreeItem, "report.md")
			if !ok || !row.Selected {
				t.Fatalf("missing selected file row: %+v", row)
			}
			for _, active := range []bool{true, false} {
				h.SetWindowActive(active)
				r := row.Bounds
				p := h.Image().RGBAAt(int(3*(r.X+r.W*.7)), int(3*(r.Y+r.H/2)))
				checkTextContrast(t, h, path, s.RGB(p.R, p.G, p.B))
			}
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

func checkTextContrast(t *testing.T, h *testkit.Harness, label string, bg s.Color) {
	t.Helper()
	r, ok := h.Find(label)
	if !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("missing text %q", label)
	}
	img := h.Image()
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
