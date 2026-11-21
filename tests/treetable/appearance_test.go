package treetable_test

import (
	"fmt"
	"image/color"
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
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%v", options.Mode, options.HighContrast), func(t *testing.T) {
			app := theme.NewAppearance(options)
			tok := theme.TokensForAppearance(app)
			s := treeState(t)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}, nil,
					treetable.TreeTableOptions{Label: "Tree", ReduceMotion: true}).Fill()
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
			want := app.Theme.Accent
			if enhanced {
				want = theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
				if options.Mode == theme.AppearanceBlack {
					want = tok.Selection.SurfaceHover
				}
			}
			got := tt.Image().RGBAAt(220, int(row.Y+row.H/2))
			expected := color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}
			// Allow one level of rounding for the translucent selection wash.
			if got.A != expected.A ||
				int(max(got.R, expected.R))-int(min(got.R, expected.R)) > 1 ||
				int(max(got.G, expected.G))-int(min(got.G, expected.G)) > 1 ||
				int(max(got.B, expected.B))-int(min(got.B, expected.B)) > 1 {
				t.Errorf("current row = %v, want %v", got, expected)
			}
		})
	}
}
