package table_test

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTableNativeSelectionAndSortSurfaces(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		for _, cells := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%v/cells=%v", options.Mode, options.HighContrast, cells), func(t *testing.T) {
				app := theme.NewAppearance(options)
				palette := app.Theme
				tok := theme.TokensForAppearance(app)
				var selection ui.Selection[int]
				sort := ui.SortOrder{Column: "name"}
				state := ui.ListState{Selection: &selection, Sort: &sort, CellSelect: cells}
				enhanced := motion.SetRowMotion(&state, true)
				subtle := true
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(palette)
					table.Table(c, &state, []ui.TableColumn{
						{ID: "name", Title: "Name", Width: 180, Sortable: true},
						{ID: "score", Title: "Score", Width: 160, Sortable: true},
					}, 2, func(row, col int) {
						ui.Text(c, fmt.Sprintf("row%d/col%d", row, col)).Height(30)
					}, table.TableOptions{Label: "Records", ReduceMotion: true, SubtleSelection: subtle}).Height(220)
				}, 400, 300)
				// The sorted surface follows stable column ID; official builds
				// keep upstream appearance rather than depending on enhancements.
				for _, active := range []string{"name", "score"} {
					sort.Column = active
					tt.Frame()
					for col, title := range []string{"Name", "Score"} {
						header, ok := tt.AccessByRole(ui.RoleColumnHeader, title)
						row, rowOK := tt.Find(fmt.Sprintf("row0/col%d", col))
						if !ok || !rowOK {
							t.Fatal("missing native header or cell")
						}
						want := palette.Background
						if enhanced && (col == 0 && active == "name" || col == 1 && active == "score") {
							want = palette.Surface
						}
						for _, y := range []float32{header.Bounds.Y + header.Bounds.H/2, row.Y + row.H/2} {
							got := tt.Image().RGBAAt(int(header.Bounds.X+4), int(y))
							if got != tableRGBA(want) {
								t.Fatalf("sorted surface at %s/%v=%v, want %v", title, y, got, want)
							}
						}
					}
				}
				if err := tt.Click("row0/col1"); err != nil {
					t.Fatal(err)
				}
				tt.Move(390, 290)
				for _, quiet := range []bool{true, false} {
					subtle = quiet
					tt.Frame()
					if selection.Len() != 1 || !selection.Has(0) {
						t.Fatal("presentation option changed selected IDs")
					}
					header, _ := tt.AccessByRole(ui.RoleColumnHeader, "Score")
					row, _ := tt.Find("row0/col1")
					want := palette.Accent
					if enhanced && quiet && !cells {
						want = theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
						if options.Mode == theme.AppearanceBlack {
							want = tok.Selection.SurfaceHover
						}
					}
					got := tt.Image().RGBAAt(int(header.Bounds.X+4), int(row.Y+row.H/2))
					if !tablePixelWithinRounding(got, tableRGBA(want)) {
						t.Fatalf("chosen row/cell fill=%v, want %v (quiet=%v)", got, want, quiet)
					}
				}
			})
		}
	}
}

func tableRGBA(c ui.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

// Allow one level of channel rounding when the selection wash is composited.
func tablePixelWithinRounding(got, want color.RGBA) bool {
	return got.A == want.A &&
		int(max(got.R, want.R))-int(min(got.R, want.R)) <= 1 &&
		int(max(got.G, want.G))-int(min(got.G, want.G)) <= 1 &&
		int(max(got.B, want.B))-int(min(got.B, want.B)) <= 1
}
