package treetable_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableRTLOuterStripRespectsLeadingEdgeAndColumnControls(t *testing.T) {
	st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
		{
			ID:       "branch",
			Label:    "Branch",
			Children: []treetable.TreeTableRow{{ID: "child", Label: "Child"}},
		},
		{ID: "leaf", Label: "Leaf"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var btnClicks int
	var activated []string

	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill, s.Fill)).Direction(ui.RightToLeft).Children(func() {
			treetable.TreeTable(st, []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 200},
				{ID: "action", Title: "Action", Width: 180},
			}, func(id string, col int) {
				if col == 0 {
					ui.Text(id)
					return
				}
				ui.Button("Inspect " + id).OnClick(func() { btnClicks++ })
			}, treetable.Options{
				Label:      prop.Str("Tree"),
				OnActivate: func(id string) { activated = append(activated, id) },
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(440, 240), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	h.MustClick("Inspect branch")
	if btnClicks != 1 || st.IsExpanded("branch") {
		t.Fatalf("column-1 button click toggled branch in RTL: btnClicks=%d expanded=%v", btnClicks, st.IsExpanded("branch"))
	}
	h.MustClick("Inspect leaf")
	if btnClicks != 2 || len(activated) != 0 {
		t.Fatalf("column-1 button click activated leaf in RTL: btnClicks=%d activated=%v", btnClicks, activated)
	}

	// Clicking the leading outer right margin strip of column 0 in RTL toggles the branch.
	row := h.MustAccessByRole(ui.RoleRow, "Branch")
	rightEdge := ui.Point{X: row.Bounds.X + row.Bounds.W - 3, Y: row.Bounds.Y + row.Bounds.H/2}
	h.ClickAt(rightEdge)
	h.Frame()
	if !st.IsExpanded("branch") {
		t.Fatal("RTL outer leading margin click did not expand branch")
	}
}

func TestTreeTableCheckboxPreservesPressVisualFeedback(t *testing.T) {
	st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
		{ID: "item", Label: "Item"},
	})
	if err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{
			{ID: "name", Title: "Name", Width: 240},
		}, nil, treetable.Options{
			Label:      prop.Str("Tree"),
			Selectable: prop.True,
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(320, 160))
	h.SettleFrames(2)

	cb := h.MustAccessByRole(ui.RoleCheckBox, "选择 Item")
	pt := ui.Point{X: cb.Bounds.X + cb.Bounds.W/2, Y: cb.Bounds.Y + cb.Bounds.H/2}
	h.MoveTo(pt)
	h.Frame()
	hoveredImg := bytes.Clone(h.Image().Pix)

	h.Press(pt, 0)
	h.Advance(80 * time.Millisecond)
	h.Frame()
	pressedImg := bytes.Clone(h.Image().Pix)
	h.Release(pt)

	if bytes.Equal(hoveredImg, pressedImg) {
		t.Fatal("row checkbox showed no visual press feedback while held down")
	}
}

func TestTreeTableFrozenActionColumnReorderAndScrollDoesNotActivateRow(t *testing.T) {
	for _, tc := range []struct {
		name string
		dir  ui.Direction
	}{
		{name: "ltr", dir: ui.LeftToRight},
		{name: "rtl", dir: ui.RightToLeft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
				{
					ID:       "branch",
					Label:    "Branch",
					Children: []treetable.TreeTableRow{{ID: "child", Label: "Child"}},
				},
				{ID: "leaf", Label: "Leaf"},
			})
			if err != nil {
				t.Fatal(err)
			}
			layoutSig := ui.NewSignalFunc(ui.TableLayout{
				Order: []string{"action", "name", "extra"},
			}, ui.TableLayout.Equal)
			var btnClicks int
			var activated []string

			h := testkit.New(t, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill)).Direction(tc.dir).Children(func() {
					treetable.TreeTable(st, []ui.TableColumn{
						{ID: "name", Title: "Name", Width: 220},
						{ID: "action", Title: "Action", Width: 140, Frozen: true},
						{ID: "extra", Title: "Extra", Width: 260},
					}, func(id string, col int) {
						switch col {
						case 0:
							ui.Text(id)
						case 1:
							ui.Button("Inspect " + id).Style(s.Width(s.Fill)).OnClick(func() { btnClicks++ })
						default:
							ui.Text("extra-" + id)
						}
					}, treetable.Options{
						Label:      prop.Str("Tree"),
						Layout:     layoutSig,
						OnActivate: func(id string) { activated = append(activated, id) },
					}).Style(s.Size(s.Fill, s.Fill))
				})
			}, testkit.WithSize(380, 240), testkit.WithReduceMotion(true))
			h.SettleFrames(2)

			// Frozen action column is ordered BEFORE logical col 0 ("name").
			// Scroll horizontally so col 0's leading outer strip slides directly under the frozen button center.
			row := h.MustAccessByRole(ui.RoleRow, "Branch")
			branchTextBefore := h.MustFind("branch")
			scrollPt := ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2}
			scrollDX := float32(75)
			if tc.dir == ui.RightToLeft {
				scrollDX = -75
			}
			h.Scroll(scrollPt, scrollDX, 0)
			h.Frame()
			branchTextAfter := h.MustFind("branch")
			if branchTextAfter.X == branchTextBefore.X {
				t.Fatalf("horizontal scroll did not move column 0: before=%+v after=%+v", branchTextBefore, branchTextAfter)
			}

			branchBtn := h.MustAccessByRole(ui.RoleButton, "Inspect branch")
			leafBtn := h.MustAccessByRole(ui.RoleButton, "Inspect leaf")

			// Sweep across the frozen button so any clipped col-0 outer strip underneath is hit.
			for x := branchBtn.Bounds.X + 8; x < branchBtn.Bounds.X+branchBtn.Bounds.W-4; x += 8 {
				pt := ui.Point{
					X: x,
					Y: branchBtn.Bounds.Y + branchBtn.Bounds.H/2,
				}
				before := btnClicks
				h.ClickAt(pt)
				h.Frame()
				if btnClicks != before+1 || st.IsExpanded("branch") {
					t.Fatalf("frozen action button click at x=%.1f leaked into clipped col 0: clicks=%d expanded=%v",
						x, btnClicks, st.IsExpanded("branch"))
				}
			}
			for x := leafBtn.Bounds.X + 8; x < leafBtn.Bounds.X+leafBtn.Bounds.W-4; x += 8 {
				pt := ui.Point{
					X: x,
					Y: leafBtn.Bounds.Y + leafBtn.Bounds.H/2,
				}
				before := btnClicks
				h.ClickAt(pt)
				h.Frame()
				if btnClicks != before+1 || len(activated) != 0 {
					t.Fatalf("frozen action button click at x=%.1f activated clipped leaf: clicks=%d activated=%v",
						x, btnClicks, activated)
				}
			}

			// Scroll back to 0: col 0's unclipped leading 10px margin (immediately past the 140px frozen col) still expands branch.
			h.Scroll(scrollPt, -scrollDX*2, 0)
			h.Frame()
			row = h.MustAccessByRole(ui.RoleRow, "Branch")
			var col0Leading ui.Point
			if tc.dir == ui.RightToLeft {
				col0Leading = ui.Point{X: row.Bounds.X + row.Bounds.W - 140 - 3, Y: row.Bounds.Y + row.Bounds.H/2}
			} else {
				col0Leading = ui.Point{X: row.Bounds.X + 140 + 3, Y: row.Bounds.Y + row.Bounds.H/2}
			}
			h.ClickAt(col0Leading)
			h.Frame()
			if !st.IsExpanded("branch") {
				t.Fatalf("unclipped col-0 leading margin at %v did not expand branch", col0Leading)
			}
			// Collapse again before reordering.
			h.ClickAt(col0Leading)
			h.Frame()
			if st.IsExpanded("branch") {
				t.Fatal("failed to collapse branch before reorder")
			}

			// Reorder Frozen action column AFTER logical col 0 ("name") and scroll horizontally.
			layoutSig.Set(ui.TableLayout{Order: []string{"name", "action", "extra"}})
			h.SettleFrames(2)
			h.Scroll(scrollPt, scrollDX, 0)
			h.Frame()

			h.MustClick("Inspect branch")
			if st.IsExpanded("branch") {
				t.Fatal("clicking reordered action button after col 0 toggled branch")
			}
			h.MustClick("Inspect leaf")
			if len(activated) != 0 {
				t.Fatalf("clicking reordered action button after col 0 activated leaf: %v", activated)
			}

			// Scroll back to 0 and verify col 0's leading margin at row start still toggles branch.
			h.Scroll(scrollPt, -scrollDX*2, 0)
			h.Frame()
			row = h.MustAccessByRole(ui.RoleRow, "Branch")
			var startMargin ui.Point
			if tc.dir == ui.RightToLeft {
				startMargin = ui.Point{X: row.Bounds.X + row.Bounds.W - 3, Y: row.Bounds.Y + row.Bounds.H/2}
			} else {
				startMargin = ui.Point{X: row.Bounds.X + 3, Y: row.Bounds.Y + row.Bounds.H/2}
			}
			h.ClickAt(startMargin)
			h.Frame()
			if !st.IsExpanded("branch") {
				t.Fatalf("leading margin after reordering col 0 back to start did not expand branch at %v", startMargin)
			}
		})
	}
}

func TestTreeTableOverflowKeepsHorizontalScrollbarVisible(t *testing.T) {
	st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
		{ID: "root", Label: "Platform"},
	})
	if err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			treetable.TreeTable(st, []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 240, MinWidth: 200},
				{ID: "owner", Title: "Owner", Width: 180, MinWidth: 140},
				{ID: "cost", Title: "Monthly cost", Width: 180, MinWidth: 140},
			}, func(id string, col int) {
				if col == 0 {
					ui.Text("Platform")
				} else if col == 1 {
					ui.Text("Nathan")
				} else {
					ui.Text("$4,450")
				}
			}, treetable.Options{
				Label: prop.Str("Resources"),
			}).Style(s.Height(180))
		})
	}, testkit.WithSize(360, 240), testkit.WithReduceMotion(true))
	h.MoveTo(ui.Point{X: 2, Y: 2})
	h.SettleFrames(2)

	grid := h.MustAccessByRole(ui.RoleTreeGrid, "Resources")
	img := h.Image()
	// Sample a clean canvas pixel inside the empty table body above the bottom
	// scrollbar strip, then verify a visible horizontal scrollbar thumb paints
	// along the bottom strip even when the pointer is outside the table.
	bodyBg := img.RGBAAt(int(grid.Bounds.X+grid.Bounds.W/2), int(grid.Bounds.Y+grid.Bounds.H-24))
	thumbPixels := 0
	for y := int(grid.Bounds.Y + grid.Bounds.H - 12); y < int(grid.Bounds.Y+grid.Bounds.H-2); y++ {
		for x := int(grid.Bounds.X + 8); x < int(grid.Bounds.X+grid.Bounds.W-8); x++ {
			if img.RGBAAt(x, y) != bodyBg {
				thumbPixels++
			}
		}
	}
	if thumbPixels < 20 {
		t.Fatalf("horizontally overflowing TreeTable hid horizontal scrollbar at rest: thumbPixels=%d grid=%+v", thumbPixels, grid.Bounds)
	}
}
