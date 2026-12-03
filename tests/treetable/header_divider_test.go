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

func TestTreeTableFixedFirstColumnWithOrderTrailingFixedMasksActualLastColumn(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := app.Tokens()
	s := treeState(t)
	cols := []ui.TableColumn{
		{ID: "name", Title: "Name", Width: 140, Fixed: true},
		{ID: "owner", Title: "Owner", Width: 110},
		{ID: "state", Title: "State", Width: 110},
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

	// Reorder movable columns via native header drag while slot 0 ("Name") stays Fixed:
	// move "Owner" past "State" so "Owner" becomes the actual rightmost displayed column.
	ownerInit, ok := tt.AccessByRole(ui.RoleColumnHeader, "Owner")
	if !ok {
		t.Fatal("missing initial Owner header")
	}
	stateInit, ok := tt.AccessByRole(ui.RoleColumnHeader, "State")
	if !ok {
		t.Fatal("missing initial State header")
	}
	dragY := ownerInit.Bounds.Y + ownerInit.Bounds.H/2
	tt.Press(ownerInit.Bounds.X+24, dragY)
	tt.Move(stateInit.Bounds.X+stateInit.Bounds.W-20, dragY)
	tt.Release(stateInit.Bounds.X+stateInit.Bounds.W-20, dragY)
	// Move pointer away from header so no hover grip is active.
	tt.Move(540, 240)
	tt.Frame()
	img := tt.Image()

	nameCol, ok := tt.AccessByRole(ui.RoleColumnHeader, "Name")
	if !ok {
		t.Fatal("missing Name header")
	}
	stateCol, ok := tt.AccessByRole(ui.RoleColumnHeader, "State")
	if !ok {
		t.Fatal("missing State header")
	}
	actualLast, ok := tt.AccessByRole(ui.RoleColumnHeader, "Owner")
	if !ok {
		t.Fatal("missing Owner header")
	}
	if !(nameCol.Bounds.X < stateCol.Bounds.X && stateCol.Bounds.X < actualLast.Bounds.X) {
		t.Fatalf("unexpected tree column display order: name=%+v state=%+v owner=%+v", nameCol.Bounds, stateCol.Bounds, actualLast.Bounds)
	}

	divider := color.RGBA{R: tok.Border.Base.R, G: tok.Border.Base.G, B: tok.Border.Base.B, A: 255}
	midY := int(actualLast.Bounds.Y + actualLast.Bounds.H/2)

	// Interior divider between State and Owner remains painted.
	foundInterior := false
	for dx := -2; dx <= 1; dx++ {
		if img.RGBAAt(int(stateCol.Bounds.X+stateCol.Bounds.W)+dx, midY) == divider {
			foundInterior = true
			break
		}
	}
	if !foundInterior {
		t.Fatalf("missing interior tree header divider after State near x=%d", int(stateCol.Bounds.X+stateCol.Bounds.W))
	}

	// Actual last column ("Owner") must not paint a resting trailing divider.
	for dx := -2; dx <= 1; dx++ {
		if got := img.RGBAAt(int(actualLast.Bounds.X+actualLast.Bounds.W)+dx, midY); got == divider {
			t.Fatalf("actual last tree column painted resting trailing divider at x=%d: got=%v", int(actualLast.Bounds.X+actualLast.Bounds.W)+dx, got)
		}
	}

	// Hovering the actual last column's resize grip reveals the active accent bar,
	// and dragging resizes the column.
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
		t.Fatalf("hovering actual last tree column resize grip did not reveal active accent bar %v", accent)
	}

	beforeW := actualLast.Bounds.W
	tt.Press(gripX, gripY)
	tt.Move(gripX+36, gripY)
	tt.Release(gripX+36, gripY)
	afterLast, _ := tt.AccessByRole(ui.RoleColumnHeader, "Owner")
	if afterLast.Bounds.W <= beforeW+10 {
		t.Fatalf("actual last tree column resize drag regressed: before=%.1f after=%.1f", beforeW, afterLast.Bounds.W)
	}
}
