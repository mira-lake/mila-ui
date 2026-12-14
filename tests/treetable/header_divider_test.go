package treetable_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableLastHeaderColumnOmitsTrailingDividerAndKeepsResize(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			st := treeState(t)
			cols := []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 140},
				{ID: "owner", Title: "Owner", Width: 120},
				{ID: "state", Title: "State", Width: 120},
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
					treetable.TreeTable(st, cols, func(id string, col int) {
						ui.Text(id)
					}, treetable.Options{Label: prop.Str("Tree")}).Style(s.Size(s.Fill, s.Fill))
				})
			}, testkit.WithSize(560, 260), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.Frame()
			img := h.Image()

			first, ok := h.AccessByRole(ui.RoleColumnHeader, "Name")
			if !ok {
				t.Fatal("missing Name header")
			}
			last, ok := h.AccessByRole(ui.RoleColumnHeader, "State")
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
			h.Press(ui.Point{X: gripX, Y: gripY}, 0)
			h.MoveTo(ui.Point{X: gripX + 36, Y: gripY})
			h.Release(ui.Point{X: gripX + 36, Y: gripY})
			after, _ := h.AccessByRole(ui.RoleColumnHeader, "Name")
			if after.Bounds.W <= beforeW+10 {
				t.Fatalf("tree column resize drag regressed: before=%.1f after=%.1f", beforeW, after.Bounds.W)
			}
		})
	}
}

func TestTreeTableFixedFirstColumnWithOrderTrailingFixedMasksActualLastColumn(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := app.Tokens()
	st := treeState(t)
	cols := []ui.TableColumn{
		{ID: "name", Title: "Name", Width: 140, Fixed: true},
		{ID: "owner", Title: "Owner", Width: 110},
		{ID: "state", Title: "State", Width: 110},
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
			treetable.TreeTable(st, cols, func(id string, col int) {
				ui.Text(id)
			}, treetable.Options{Label: prop.Str("Tree")}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(560, 260), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()

	// Reorder movable columns via native header drag while slot 0 ("Name") stays Fixed:
	// move "Owner" past "State" so "Owner" becomes the actual rightmost displayed column.
	ownerInit, ok := h.AccessByRole(ui.RoleColumnHeader, "Owner")
	if !ok {
		t.Fatal("missing initial Owner header")
	}
	stateInit, ok := h.AccessByRole(ui.RoleColumnHeader, "State")
	if !ok {
		t.Fatal("missing initial State header")
	}
	dragY := ownerInit.Bounds.Y + ownerInit.Bounds.H/2
	h.Press(ui.Point{X: ownerInit.Bounds.X + 24, Y: dragY}, 0)
	h.MoveTo(ui.Point{X: stateInit.Bounds.X + stateInit.Bounds.W - 20, Y: dragY})
	h.Release(ui.Point{X: stateInit.Bounds.X + stateInit.Bounds.W - 20, Y: dragY})
	// Move pointer away from header so no hover grip is active.
	h.MoveTo(ui.Point{X: 540, Y: 240})
	h.Frame()
	img := h.Image()

	nameCol, ok := h.AccessByRole(ui.RoleColumnHeader, "Name")
	if !ok {
		t.Fatal("missing Name header")
	}
	stateCol, ok := h.AccessByRole(ui.RoleColumnHeader, "State")
	if !ok {
		t.Fatal("missing State header")
	}
	actualLast, ok := h.AccessByRole(ui.RoleColumnHeader, "Owner")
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
	h.MoveTo(ui.Point{X: gripX, Y: gripY})
	hoverImg := h.Image()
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
	h.Press(ui.Point{X: gripX, Y: gripY}, 0)
	h.MoveTo(ui.Point{X: gripX + 36, Y: gripY})
	h.Release(ui.Point{X: gripX + 36, Y: gripY})
	afterLast, _ := h.AccessByRole(ui.RoleColumnHeader, "Owner")
	if afterLast.Bounds.W <= beforeW+10 {
		t.Fatalf("actual last tree column resize drag regressed: before=%.1f after=%.1f", beforeW, afterLast.Bounds.W)
	}
}
