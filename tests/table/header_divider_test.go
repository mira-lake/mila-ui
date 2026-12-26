package table_test

import (
	"fmt"
	"image/color"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTableLastHeaderColumnOmitsTrailingDividerAndKeepsResize(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			tok := theme.Resolve(mode, false)
			cols := []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 120},
				{ID: "role", Title: "Role", Width: 120},
				{ID: "status", Title: "Status", Width: 120},
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
					table.Table([]int{0, 1}, func(r int) string { return strconv.Itoa(r) }, cols, func(_, _ int) {
						ui.Text("Cell")
					}, table.Options{
						Label: prop.Str("Team"),
					}).Style(s.Size(s.Fill))
				})
			}, testkit.WithSize(560, 260), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.Frame()
			img := h.Image()

			first := h.MustAccessByRole(ui.RoleColumnHeader, "Name")
			last := h.MustAccessByRole(ui.RoleColumnHeader, "Status")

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

			beforeW := first.Bounds.W
			gripX := first.Bounds.X + first.Bounds.W - 1
			gripY := first.Bounds.Y + first.Bounds.H/2
			h.Press(pt(gripX, gripY), 0)
			h.MoveTo(pt(gripX+40, gripY))
			h.Release(pt(gripX+40, gripY))
			after := h.MustAccessByRole(ui.RoleColumnHeader, "Name")
			if after.Bounds.W <= beforeW+10 {
				t.Fatalf("column resize drag regressed: before=%.1f after=%.1f", beforeW, after.Bounds.W)
			}
		})
	}
}

func TestTableFixedFirstColumnWithOrderTrailingFixedMasksActualLastColumn(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceDark, false)
	layout := ui.NewSignalFunc(ui.TableLayout{
		Order: []string{"status", "role", "name", "sel"},
	}, ui.TableLayout.Equal)
	cols := []ui.TableColumn{
		{ID: "sel", Title: "Sel", Width: 48, Fixed: true},
		{ID: "name", Title: "Name", Width: 110},
		{ID: "role", Title: "Role", Width: 110},
		{ID: "status", Title: "Status", Width: 110},
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			table.Table([]int{0, 1}, func(r int) string { return strconv.Itoa(r) }, cols, func(_, _ int) {
				ui.Text("Cell")
			}, table.Options{
				Label:  prop.Str("Team"),
				Layout: layout,
			}).Style(s.Size(s.Fill))
		})
	}, testkit.WithSize(580, 260), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()
	img := h.Image()

	statusCol := h.MustAccessByRole(ui.RoleColumnHeader, "Status")
	roleCol := h.MustAccessByRole(ui.RoleColumnHeader, "Role")
	actualLast := h.MustAccessByRole(ui.RoleColumnHeader, "Name")
	if !(statusCol.Bounds.X < roleCol.Bounds.X && roleCol.Bounds.X < actualLast.Bounds.X) {
		t.Fatalf("unexpected column display order: status=%+v role=%+v name=%+v", statusCol.Bounds, roleCol.Bounds, actualLast.Bounds)
	}

	divider := color.RGBA{R: tok.Border.Base.R, G: tok.Border.Base.G, B: tok.Border.Base.B, A: 255}
	midY := int(actualLast.Bounds.Y + actualLast.Bounds.H/2)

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

	for dx := -2; dx <= 1; dx++ {
		if got := img.RGBAAt(int(actualLast.Bounds.X+actualLast.Bounds.W)+dx, midY); got == divider {
			t.Fatalf("actual last displayed column painted resting trailing divider at x=%d: got=%v", int(actualLast.Bounds.X+actualLast.Bounds.W)+dx, got)
		}
	}

	gripX := actualLast.Bounds.X + actualLast.Bounds.W - 2
	gripY := actualLast.Bounds.Y + actualLast.Bounds.H/2
	h.MoveTo(pt(gripX, gripY))
	h.Frame()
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
		t.Fatalf("hovering actual last column resize grip did not reveal active accent bar %v", accent)
	}

	beforeW := actualLast.Bounds.W
	h.Press(pt(gripX, gripY), 0)
	h.MoveTo(pt(gripX+36, gripY))
	h.Release(pt(gripX+36, gripY))
	afterLast := h.MustAccessByRole(ui.RoleColumnHeader, "Name")
	if afterLast.Bounds.W <= beforeW+10 {
		t.Fatalf("actual last column resize drag regressed: before=%.1f after=%.1f", beforeW, afterLast.Bounds.W)
	}
}

func TestTableHeaderCellHooksPreservedAlongsideResizeGripMask(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceDark, false)
	cols := []ui.TableColumn{
		{ID: "name", Title: "Name", Width: 120},
		{ID: "status", Title: "Status", Width: 120},
	}
	var observeHits, moveHits, hoverEnter, hoverLeave, drawOverHits int
	markerColor := s.RGB(240, 80, 160)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			table.Table([]int{0, 1}, func(r int) string { return strconv.Itoa(r) }, cols, func(_, _ int) {
				ui.Text("Cell")
			}, table.Options{
				Label: prop.Str("Hooks"),
				HeaderCell: func(el ui.Element, col int) {
					if col != 1 {
						return
					}
					el.ObserveInput(func(ev ui.InputEvent) {
						if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputPointerUp {
							observeHits++
						}
					})
					el.OnPointerMove(func(_, _ float32) {
						moveHits++
					})
					el.OnHover(func(in bool) {
						if in {
							hoverEnter++
						} else {
							hoverLeave++
						}
					})
					el.DrawOver(func(p *ui.Painter, r ui.Rect) {
						drawOverHits++
						p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: 4, H: 4}, markerColor, 0)
					})
				},
			}).Style(s.Size(s.Fill))
		})
	}, testkit.WithSize(420, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()

	last := h.MustAccessByRole(ui.RoleColumnHeader, "Status")
	img := h.Image()
	if drawOverHits == 0 {
		t.Fatal("HeaderCell DrawOver was overwritten by resize-grip installation")
	}
	gotMarker := img.RGBAAt(int(last.Bounds.X+6), int(last.Bounds.Y+6))
	wantMarker := color.RGBA{R: 240, G: 80, B: 160, A: 255}
	if gotMarker != wantMarker {
		t.Fatalf("HeaderCell DrawOver pixel = %v, want %v", gotMarker, wantMarker)
	}

	// Resting trailing divider on last column must still be masked.
	divider := color.RGBA{R: tok.Border.Base.R, G: tok.Border.Base.G, B: tok.Border.Base.B, A: 255}
	midY := int(last.Bounds.Y + last.Bounds.H/2)
	for dx := -2; dx <= 1; dx++ {
		if got := img.RGBAAt(int(last.Bounds.X+last.Bounds.W)+dx, midY); got == divider {
			t.Fatalf("last column resting trailing divider leaked at dx=%d: %v", dx, got)
		}
	}

	// Hover inside header body, then leave, then drag resize grip.
	h.MoveTo(pt(last.Bounds.X+24, last.Bounds.Y+last.Bounds.H/2))
	h.MoveTo(pt(last.Bounds.X+32, last.Bounds.Y+last.Bounds.H/2))
	h.MoveTo(pt(2, 2))
	if hoverEnter == 0 || hoverLeave == 0 || moveHits == 0 {
		t.Fatalf("HeaderCell hover/move hooks clobbered: enter=%d leave=%d move=%d", hoverEnter, hoverLeave, moveHits)
	}

	beforeW := last.Bounds.W
	gx, gy := last.Bounds.X+last.Bounds.W-2, last.Bounds.Y+last.Bounds.H/2
	h.MoveTo(pt(gx, gy))
	h.Frame()
	h.Press(pt(gx, gy), 0)
	h.MoveTo(pt(gx+30, gy))
	h.Release(pt(gx+30, gy))
	if observeHits == 0 {
		t.Fatal("HeaderCell ObserveInput was overwritten by resize-grip installation")
	}
	after := h.MustAccessByRole(ui.RoleColumnHeader, "Status")
	if after.Bounds.W <= beforeW+10 {
		t.Fatalf("resize drag regressed with HeaderCell hooks: before=%.1f after=%.1f", beforeW, after.Bounds.W)
	}
}

func TestTableWideColumnThemeAndWidthUpdatesKeepLastMask(t *testing.T) {
	const colCount = 128
	cols := make([]ui.TableColumn, colCount)
	order := make([]string, colCount)
	for i := range colCount {
		id := fmt.Sprintf("c%03d", i)
		cols[i] = ui.TableColumn{ID: id, Title: id, Width: 70}
		order[i] = fmt.Sprintf("c%03d", colCount-1-i)
	}
	layoutSig := ui.NewSignalFunc(ui.TableLayout{
		Order:  order,
		Widths: map[string]float32{"c000": 70},
	}, ui.TableLayout.Equal)

	h := testkit.New(t, func() {
		table.Table([]int{0}, func(r int) string { return strconv.Itoa(r) }, cols, func(_, col int) {
			ui.Text(cols[col].ID)
		}, table.Options{
			Label:  prop.Str("Wide"),
			Layout: layoutSig,
		}).Style(s.Size(s.Fill))
	}, testkit.WithSize(480, 180), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	// Theme toggle and single-column width change must complete cleanly without
	// per-header O(C^2) order recomputation.
	h.SetMode(theme.AppearanceDark)
	h.Frame()
	h.SetMode(theme.AppearanceLight)
	h.Frame()

	lay := layoutSig.Peek()
	lay.Widths["c000"] = 110
	layoutSig.Notify()
	h.Frame()

	// Swapping the last two displayed columns updates the last displayed header.
	lay = layoutSig.Peek()
	lay.Order[colCount-2], lay.Order[colCount-1] = lay.Order[colCount-1], lay.Order[colCount-2]
	layoutSig.Notify()
	h.Frame()
}

func TestTableDefaultLayoutReorderMovesLastColumnDividerMask(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceLight, false)
	cols := []ui.TableColumn{
		{ID: "A", Title: "A", Width: 100},
		{ID: "B", Title: "B", Width: 100},
		{ID: "C", Title: "C", Width: 100},
	}
	h := testkit.New(t, func() {
		table.Table([]int{0}, strconv.Itoa, cols, func(_, col int) {
			ui.Text(cols[col].ID)
		}, table.Options{
			Label: prop.Str("DefaultReorder"),
		}).Style(s.Size(s.Fill))
	}, testkit.WithSize(420, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	colBounds := func(title string) ui.Rect {
		t.Helper()
		return h.MustAccessByRole(ui.RoleColumnHeader, title).Bounds
	}

	// Drag C left over B so displayed order becomes A, C, B.
	c0, b0 := colBounds("C"), colBounds("B")
	h.Press(c0.Center(), 0)
	h.MoveTo(b0.Center())
	h.Release(b0.Center())
	h.MoveTo(pt(2, 120))
	h.Frame()

	ha, hc, hb := colBounds("A"), colBounds("C"), colBounds("B")
	if !(ha.X < hc.X && hc.X < hb.X) {
		t.Fatalf("expected reordered columns A < C < B, got A=%+v C=%+v B=%+v", ha, hc, hb)
	}

	img := h.Image()
	divider := color.RGBA{R: tok.Border.Base.R, G: tok.Border.Base.G, B: tok.Border.Base.B, A: 255}
	midY := int(hc.Y + hc.H/2)

	// Interior column C must now expose its divider.
	foundC := false
	for dx := -2; dx <= 1; dx++ {
		if img.RGBAAt(int(hc.X+hc.W)+dx, midY) == divider {
			foundC = true
			break
		}
	}
	if !foundC {
		t.Fatalf("reordered middle column C missing interior divider near x=%d", int(hc.X+hc.W))
	}

	// New last displayed column B must mask its resting trailing divider.
	for dx := -2; dx <= 1; dx++ {
		if got := img.RGBAAt(int(hb.X+hb.W)+dx, midY); got == divider {
			t.Fatalf("new last column B leaked resting trailing divider at x=%d (dx=%d): %v", int(hb.X+hb.W)+dx, dx, got)
		}
	}
}
