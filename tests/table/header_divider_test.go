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

func TestTableFixedFirstColumnWithOrderTrailingFixedMasksActualLastColumn(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := app.Tokens()
	list := ui.ListState{}
	// Place the fixed leading column at the end of Order; native layout keeps it
	// at slot 0, so "Name" becomes the actual rightmost displayed column.
	list.Columns.Order = []string{"status", "role", "name", "sel"}
	cols := []ui.TableColumn{
		{ID: "sel", Title: "Sel", Width: 48, Fixed: true},
		{ID: "name", Title: "Name", Width: 110},
		{ID: "role", Title: "Role", Width: 110},
		{ID: "status", Title: "Status", Width: 110},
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
	}, 580, 260)
	tt.Frame()
	img := tt.Image()

	statusCol, ok := tt.AccessByRole(ui.RoleColumnHeader, "Status")
	if !ok {
		t.Fatal("missing Status header")
	}
	roleCol, ok := tt.AccessByRole(ui.RoleColumnHeader, "Role")
	if !ok {
		t.Fatal("missing Role header")
	}
	actualLast, ok := tt.AccessByRole(ui.RoleColumnHeader, "Name")
	if !ok {
		t.Fatal("missing Name header")
	}
	if !(statusCol.Bounds.X < roleCol.Bounds.X && roleCol.Bounds.X < actualLast.Bounds.X) {
		t.Fatalf("unexpected column display order: status=%+v role=%+v name=%+v", statusCol.Bounds, roleCol.Bounds, actualLast.Bounds)
	}

	divider := color.RGBA{R: tok.Border.Base.R, G: tok.Border.Base.G, B: tok.Border.Base.B, A: 255}
	midY := int(actualLast.Bounds.Y + actualLast.Bounds.H/2)

	// Interior dividers between displayed columns remain painted.
	for _, col := range []ui.AccessInfo{statusCol, roleCol} {
		found := false
		for dx := -2; dx <= 1; dx++ {
			if img.RGBAAt(int(col.Bounds.X+col.Bounds.W)+dx, midY) == divider {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing interior header divider after %q near x=%d", col.Name, int(col.Bounds.X+col.Bounds.W))
		}
	}

	// Actual rightmost column ("Name") must not paint a resting trailing divider.
	for dx := -2; dx <= 1; dx++ {
		if got := img.RGBAAt(int(actualLast.Bounds.X+actualLast.Bounds.W)+dx, midY); got == divider {
			t.Fatalf("actual last displayed column painted resting trailing divider at x=%d: got=%v", int(actualLast.Bounds.X+actualLast.Bounds.W)+dx, got)
		}
	}

	// Hovering the actual last column's resize grip activates the visible resize bar,
	// and dragging resizes the column cleanly.
	gripX := actualLast.Bounds.X + actualLast.Bounds.W - 2
	gripY := actualLast.Bounds.Y + actualLast.Bounds.H/2
	tt.Move(gripX, gripY)
	hoverImg := tt.Image()
	accent := color.RGBA{R: tok.Action.Primary.R, G: tok.Action.Primary.G, B: tok.Action.Primary.B, A: 255}
	foundHoverGrip := false
	for dx := -3; dx <= 2; dx++ {
		if hoverImg.RGBAAt(int(actualLast.Bounds.X+actualLast.Bounds.W)+dx, midY) == accent {
			foundHoverGrip = true
			break
		}
	}
	if !foundHoverGrip {
		t.Fatalf("hovering actual last column resize grip did not reveal active accent bar %v", accent)
	}

	beforeW := actualLast.Bounds.W
	tt.Press(gripX, gripY)
	tt.Move(gripX+36, gripY)
	tt.Release(gripX+36, gripY)
	afterLast, _ := tt.AccessByRole(ui.RoleColumnHeader, "Name")
	if afterLast.Bounds.W <= beforeW+10 {
		t.Fatalf("actual last column resize drag regressed: before=%.1f after=%.1f", beforeW, afterLast.Bounds.W)
	}
}
