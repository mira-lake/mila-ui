package table_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTableLastHeaderColumnOmitsTrailingDividerAndKeepsResize(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			list := ui.ListState{}
			cols := []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 120},
				{ID: "role", Title: "Role", Width: 120},
				{ID: "status", Title: "Status", Width: 120},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(16).Children(func() {
					table.Table(c, &list, cols, 2, func(row, col int) {
						ui.Text(c, "Cell")
					}, table.Options{
						Label:        "Team",
						ReduceMotion: true,
					}).Fill()
				})
			}, 560, 260)
			tt.Frame()
			img := tt.Image()

			first, ok := tt.AccessByRole(ui.RoleColumnHeader, "Name")
			if !ok {
				t.Fatal("missing Name header")
			}
			last, ok := tt.AccessByRole(ui.RoleColumnHeader, "Status")
			if !ok {
				t.Fatal("missing Status header")
			}

			divider := color.RGBA{R: tok.Border.Base.R, G: tok.Border.Base.G, B: tok.Border.Base.B, A: 255}
			midY := int(first.Bounds.Y + first.Bounds.H/2)

			foundInterior := false
			for dx := -2; dx <= 1; dx++ {
				if img.RGBAAt(int(first.Bounds.X+first.Bounds.W)+dx, midY) == divider {
					foundInterior = true
					break
				}
			}
			if !foundInterior {
				t.Fatalf("missing interior header divider near x=%d", int(first.Bounds.X+first.Bounds.W))
			}

			for dx := -2; dx <= 1; dx++ {
				if got := img.RGBAAt(int(last.Bounds.X+last.Bounds.W)+dx, midY); got == divider {
					t.Fatalf("last column header painted resting trailing divider at x=%d (dx=%d): got=%v", int(last.Bounds.X+last.Bounds.W)+dx, dx, got)
				}
			}

			// Verify interior column resize drag still works.
			beforeW := first.Bounds.W
			gripX := first.Bounds.X + first.Bounds.W - 1
			gripY := first.Bounds.Y + first.Bounds.H/2
			tt.Press(gripX, gripY)
			tt.Move(gripX+40, gripY)
			tt.Release(gripX+40, gripY)
			after, _ := tt.AccessByRole(ui.RoleColumnHeader, "Name")
			if after.Bounds.W <= beforeW+10 {
				t.Fatalf("column resize drag regressed: before=%.1f after=%.1f", beforeW, after.Bounds.W)
			}
		})
	}
}
