package treetable_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableCurrentRowAppearance(t *testing.T) {
	enhanced := motion.SetRowMotion(&ui.ListState{}, true)
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceLight, HighContrast: true},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceDark, HighContrast: true},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%v", options.Mode, options.HighContrast), func(t *testing.T) {
			app := theme.NewAppearance(options)
			tok := app.Tokens()
			s := treeState(t)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}, nil,
					treetable.Options{Label: "Tree", ReduceMotion: true}).Fill()
			}, 400, 300)
			clickTreeRow(t, tt, "Platform")
			tt.Key(0, ui.KeyDown)
			tt.Move(390, 285)
			if s.CurrentID() != "api" || s.CheckState("api") != ui.CheckOff {
				t.Fatal("moving the current row should leave the checkbox state alone")
			}
			row, ok := tt.Find("API")
			if !ok {
				t.Fatal("missing current row")
			}
			want := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
			img := tt.Image()
			const x = 220
			got := img.RGBAAt(x, int(row.Y+row.H/2))
			assertTreeSelectionPixel(t, "current row fill", got, want)
			edge := want
			if enhanced && options.Mode == theme.AppearanceBlack {
				black := ui.RGB(0, 0, 0)
				if want == black || theme.ContrastRatio(tok.Selection.Border, want) < 3 || theme.ContrastRatio(tok.Selection.Text, want) < 4.5 {
					t.Fatalf("OLED selection fill=%v, border=%v, text=%v", got, tok.Selection.Border, tok.Selection.Text)
				}
				edge = tok.Selection.Border
			}
			current, ok := tt.AccessByRole(ui.RoleTreeItem, "API")
			if !ok {
				t.Fatal("missing native current tree row")
			}
			b := current.Bounds
			assertTreeSelectionPixel(t, "top edge", img.RGBAAt(x, int(b.Y)), edge)
			assertTreeSelectionPixel(t, "bottom edge", img.RGBAAt(x, int(b.Y+b.H)-1), edge)
		})
	}
}

func assertTreeSelectionPixel(t *testing.T, part string, got color.RGBA, want ui.Color) {
	t.Helper()
	expected := color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}
	// Allow one level of rounding for the translucent selection wash.
	if got.A != expected.A ||
		int(max(got.R, expected.R))-int(min(got.R, expected.R)) > 1 ||
		int(max(got.G, expected.G))-int(min(got.G, expected.G)) > 1 ||
		int(max(got.B, expected.B))-int(min(got.B, expected.B)) > 1 {
		t.Errorf("%s = %v, want %v", part, got, expected)
	}
}

func TestHeaderTracksNativeDisclosureSpacing(t *testing.T) {
	s := treeState(t)
	for _, spacing := range []float32{4, 7} {
		tt := ui.NewTester(func(c *ui.Context) {
			th := *theme.Theme(false)
			th.Spacing = spacing
			c.SetTheme(&th)
			treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name", Width: 300}}, func(id string, col int) { ui.Text(c, "Cell "+id) }, treetable.Options{ReduceMotion: true}).Fill()
		}, 430, 260)
		header, ok := tt.Find("Name")
		label, found := tt.Find("Cell platform")
		if !ok || !found || math.Abs(float64(header.X-label.X)) > 1 {
			t.Fatalf("spacing %v header=%+v label=%+v", spacing, header, label)
		}
	}
}

func TestTreeTableWithoutAdoptPreservesOverlayFallback(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			wantOverlay := theme.TokensFor(app.Theme).Surface.Overlay
			s := treeState(t)
			var cellOverlay ui.Color
			var seen bool
			tt := ui.NewTester(func(c *ui.Context) {
				// Intentionally set theme without theme.Adopt so TreeTable constructs fallbackApp.
				c.SetTheme(app.Theme)
				treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name", Width: 240}}, func(id string, col int) {
					cellOverlay = theme.TokensOf(c).Surface.Overlay
					seen = true
					ui.Text(c, "Cell "+id)
				}, treetable.Options{Label: "Tree", ReduceMotion: true}).Fill()
			}, 360, 240)
			tt.Frame()
			if !seen {
				t.Fatal("treetable cell builder did not run")
			}
			if cellOverlay.A == 0 || cellOverlay != wantOverlay {
				t.Fatalf("%s cell Surface.Overlay = %+v, want non-transparent %+v", mode, cellOverlay, wantOverlay)
			}
		})
	}
}
