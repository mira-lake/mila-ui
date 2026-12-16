package filetree_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func allPresetAppearances() []testkit.AppearanceCase {
	cases := []testkit.AppearanceCase{
		{Name: "black", Opts: theme.AppearanceOptions{Mode: theme.AppearanceBlack}},
		{Name: "high-contrast", Opts: theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true}},
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, preset := range theme.PresetsFor(mode) {
			cases = append(cases, testkit.AppearanceCase{
				Name: fmt.Sprintf("%s/%s", mode, preset.ID),
				Opts: theme.AppearanceOptions{Mode: mode, LightPreset: preset.ID, DarkPreset: preset.ID},
			})
		}
	}
	return cases
}

func TestSelectedFileTreePathContrast(t *testing.T) {
	for _, ac := range allPresetAppearances() {
		app := theme.NewAppearance(ac.Opts)
		tok := app.Tokens()
		t.Run(ac.Name, func(t *testing.T) {
			const path = "/deep/workspace"
			state := filetree.State{Query: "report", Nodes: []*filetree.FileNode{
				{ID: "report", Name: "report.md", Path: path + "/report.md"},
			}}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
					filetree.FileTree(&state, filetree.Options{HideHeader: true, Height: 120})
				})
			}, testkit.WithSize(380, 180), testkit.WithAppearanceOptions(ac.Opts))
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
				h.AssertTextContrastWith(path, p, testkit.TextContrastOptions{InsetPx: 1})
			}
		})
	}
}

func TestUnselectedFileTreeMatchHighlightContrast(t *testing.T) {
	for _, ac := range allPresetAppearances() {
		tok := theme.ResolveOptions(ac.Opts, false)
		t.Run(ac.Name, func(t *testing.T) {
			state := filetree.State{Query: "report", Nodes: []*filetree.FileNode{
				{ID: "report", Name: "report.md", Path: "/workspace/report.md"},
			}}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
					filetree.FileTree(&state, filetree.Options{HideHeader: true, Height: 120})
				})
			}, testkit.WithSize(360, 160), testkit.WithAppearanceOptions(ac.Opts))
			matchBg := theme.Composite(tok.Selection.MatchSurface, tok.Surface.Canvas)
			matchRGBA := color.RGBA{R: matchBg.R, G: matchBg.G, B: matchBg.B, A: 255}
			if ratio := theme.ContrastRatio(tok.Text.Primary, matchBg); ratio < theme.ContrastNormalText {
				t.Fatalf("match highlight text contrast = %.2f, want >= %.1f", ratio, theme.ContrastNormalText)
			}
			h.AssertTextContrastWith("report.md", matchRGBA, testkit.TextContrastOptions{InsetPx: 1})
		})
	}
}
