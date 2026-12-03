package treetable_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableLastHeaderColumnOmitsTrailingDividerAndKeepsResize(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			s := treeState(t)
			cols := []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 140},
				{ID: "owner", Title: "Owner", Width: 120},
				{ID: "state", Title: "State", Width: 120},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(16).Children(func() {
					treetable.TreeTable(c, s, cols, func(id string, col int) {
						ui.Text(c, id)
					}, treetable.Options{Label: "Tree", ReduceMotion: true}).Fill()
				})
			}, 560, 260)
			tt.Frame()
			img := tt.Image()

			first, ok := tt.AccessByRole(ui.RoleColumnHeader, "Name")
			if !ok {
				t.Fatal("missing Name header")
			}
			last, ok := tt.AccessByRole(ui.RoleColumnHeader, "State")
			if !ok {
				t.Fatal("missing State header")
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
				t.Fatalf("missing interior tree header divider near x=%d", int(first.Bounds.X+first.Bounds.W))
			}

			for dx := -2; dx <= 1; dx++ {
				if got := img.RGBAAt(int(last.Bounds.X+last.Bounds.W)+dx, midY); got == divider {
					t.Fatalf("last tree column header painted resting trailing divider at x=%d (dx=%d): got=%v", int(last.Bounds.X+last.Bounds.W)+dx, dx, got)
				}
			}

			beforeW := first.Bounds.W
			gripX := first.Bounds.X + first.Bounds.W - 1
			gripY := first.Bounds.Y + first.Bounds.H/2
			tt.Press(gripX, gripY)
			tt.Move(gripX+36, gripY)
			tt.Release(gripX+36, gripY)
			after, _ := tt.AccessByRole(ui.RoleColumnHeader, "Name")
			if after.Bounds.W <= beforeW+10 {
				t.Fatalf("tree column resize drag regressed: before=%.1f after=%.1f", beforeW, after.Bounds.W)
			}
		})
	}
}
