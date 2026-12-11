package tablecolumns

import (
	"fmt"
	"image/color"
	"maps"
	"math"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func assertClean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) > 0 {
		t.Errorf("untracked signal reads: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) > 0 {
		t.Errorf("owned signal writes: %v", got)
	}
	if got := tt.StaticEffects(); len(got) > 0 {
		t.Errorf("static effects: %v", got)
	}
	if got := tt.StoreWrites(); len(got) > 0 {
		t.Errorf("store writes: %v", got)
	}
}

func TestSanitizeReplacesNonFiniteColumnSizes(t *testing.T) {
	nan, posInf, negInf := float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))
	columns := []ui.TableColumn{
		{ID: "size", Title: "Size", Width: nan, MinWidth: posInf, MaxWidth: negInf, Sortable: true},
		{Title: "Name", Width: 120, MinWidth: 80, MaxWidth: 300},
	}
	want := []ui.TableColumn{
		{ID: "size", Title: "Size", Sortable: true},
		columns[1],
	}
	if got := Sanitize(nil, columns); !slices.Equal(got, want) {
		t.Fatalf("Sanitize() = %v, want %v", got, want)
	}
	if !math.IsNaN(float64(columns[0].Width)) || columns[0].MinWidth != posInf || columns[0].MaxWidth != negInf {
		t.Fatalf("Sanitize mutated the input columns: %v", columns)
	}
}

func TestSanitizeRemovesInvalidSavedWidths(t *testing.T) {
	nan := float32(math.NaN())
	saved := map[string]float32{"size": nan, "Name": float32(math.Inf(1)), "Count": 80, "Fixed": nan, "Missing": nan}
	layout := ui.TableLayout{Widths: saved}
	columns := []ui.TableColumn{{ID: "size", Title: "Size"}, {Title: "Name"}, {Title: "Count"}, {Title: "Fixed", Fixed: true}}
	got := Sanitize(&layout, columns)
	if &got[0] != &columns[0] {
		t.Error("valid column descriptors were copied")
	}
	if _, hasSize := layout.Widths["size"]; hasSize {
		t.Error("invalid saved width by ID survived")
	}
	if _, hasName := layout.Widths["Name"]; hasName {
		t.Error("invalid saved width by title survived")
	}
	if len(layout.Widths) != 3 || layout.Widths["Count"] != 80 ||
		!math.IsNaN(float64(layout.Widths["Fixed"])) || !math.IsNaN(float64(layout.Widths["Missing"])) {
		t.Fatalf("unaffected saved widths changed: %v", layout.Widths)
	}
	if len(saved) != 5 {
		t.Fatalf("Sanitize mutated the original saved-width map: %v", saved)
	}
}

func TestSanitizePreservesCleanInputs(t *testing.T) {
	saved := map[string]float32{"Name": 90}
	layout := ui.TableLayout{Widths: saved}
	columns := []ui.TableColumn{{Title: "Name", Width: 80}}
	got := Sanitize(&layout, columns)
	if &got[0] != &columns[0] || !maps.Equal(layout.Widths, saved) {
		t.Fatalf("clean inputs changed: columns=%v, widths=%v", got, layout.Widths)
	}
	saved["Name"] = 100
	if layout.Widths["Name"] != 100 {
		t.Error("valid saved-width map was copied")
	}
	if got := Sanitize(nil, nil); got != nil {
		t.Fatalf("Sanitize(nil, nil) = %v, want nil", got)
	}
}

func TestLastDisplayedColumnMatchesNativeFixedSlotOrdering(t *testing.T) {
	if got := LastDisplayedColumn(nil, nil); got != -1 {
		t.Fatalf("empty columns = %d, want -1", got)
	}

	cols := []ui.TableColumn{
		{ID: "sel", Title: "Select", Fixed: true},
		{ID: "name", Title: "Name"},
		{ID: "role", Title: "Role"},
		{Title: "Status"},
	}

	if got := LastDisplayedColumn(nil, cols); got != 3 {
		t.Fatalf("nil layout = %d, want 3", got)
	}

	// Order puts the fixed first column at the end, plus duplicates and unknown IDs.
	// Fixed slot 0 stays first; movable slots become [Status(3), Role(2), Name(1)].
	layout := ui.TableLayout{Order: []string{"Status", "missing", "role", "Status", "name", "sel"}}
	if got := LastDisplayedColumn(&layout, cols); got != 1 {
		t.Fatalf("fixed first + order with fixed at end = %d, want 1 (name)", got)
	}

	// Unnamed non-fixed columns append after named non-fixed columns.
	layout.Order = []string{"Status", "sel"}
	if got := LastDisplayedColumn(&layout, cols); got != 2 {
		t.Fatalf("partial order with fixed = %d, want 2 (role)", got)
	}

	// Fixed last column stays last regardless of Order.
	fixedEnd := []ui.TableColumn{
		{ID: "name", Title: "Name"},
		{ID: "role", Title: "Role"},
		{ID: "actions", Title: "Actions", Fixed: true},
	}
	layout.Order = []string{"actions", "role", "name"}
	if got := LastDisplayedColumn(&layout, fixedEnd); got != 2 {
		t.Fatalf("fixed last column = %d, want 2 (actions)", got)
	}
}

func referenceLastDisplayedColumn(layout *ui.TableLayout, columns []ui.TableColumn) int {
	if len(columns) == 0 {
		return -1
	}
	lastSlot := len(columns) - 1
	if columns[lastSlot].Fixed {
		return lastSlot
	}
	if layout == nil || len(layout.Order) == 0 {
		return lastSlot
	}
	var named []int
	for _, id := range layout.Order {
		j := slices.IndexFunc(columns, func(col ui.TableColumn) bool { return columnID(&col) == id })
		if j >= 0 && !columns[j].Fixed && !slices.Contains(named, j) {
			named = append(named, j)
		}
	}
	movable := append([]int(nil), named...)
	for j := range columns {
		if !columns[j].Fixed && !slices.Contains(named, j) {
			movable = append(movable, j)
		}
	}
	if len(movable) == 0 {
		return lastSlot
	}
	return movable[len(movable)-1]
}

func TestLastDisplayedColumnDifferentialAndZeroAllocs(t *testing.T) {
	columnSets := [][]ui.TableColumn{
		nil,
		{{ID: "a", Fixed: true}},
		{{ID: "a"}, {ID: "b"}, {ID: "c"}},
		{{ID: "a", Fixed: true}, {ID: "b"}, {ID: "c"}},
		{{ID: "a"}, {ID: "b", Fixed: true}, {ID: "c"}},
		{{ID: "a"}, {ID: "b"}, {ID: "c", Fixed: true}},
		{{ID: "dup"}, {ID: "b"}, {ID: "dup"}},
		{{ID: "dup", Fixed: true}, {ID: "b"}, {ID: "dup"}},
		{{Title: "Same"}, {ID: "Same"}, {Title: "Other"}},
		{{ID: "a"}, {ID: "b"}, {Title: "c"}, {ID: "d", Fixed: true}},
	}
	orders := [][]string{
		nil,
		{},
		{"missing"},
		{"a"},
		{"c", "a"},
		{"c", "b", "a"},
		{"c", "b", "a", "c"},
		{"b", "c", "a", "b"},
		{"dup", "b"},
		{"b", "dup", "missing", "dup"},
		{"Same", "Other", "Same"},
		{"d", "c", "b", "a", "d"},
		{"a", "a", "missing", "b"},
	}

	for ci, cols := range columnSets {
		if got, want := LastDisplayedColumn(nil, cols), referenceLastDisplayedColumn(nil, cols); got != want {
			t.Fatalf("set %d nil layout: got %d, want %d", ci, got, want)
		}
		for oi, order := range orders {
			layout := ui.TableLayout{Order: order}
			if got, want := LastDisplayedColumn(&layout, cols), referenceLastDisplayedColumn(&layout, cols); got != want {
				t.Fatalf("set %d order %d (%v): got %d, want %d", ci, oi, order, got, want)
			}
		}
	}

	cols := []ui.TableColumn{
		{ID: "sel", Title: "Select", Fixed: true},
		{ID: "name", Title: "Name"},
		{ID: "role", Title: "Role"},
		{ID: "status", Title: "Status"},
		{ID: "owner", Title: "Owner"},
	}
	layout := ui.TableLayout{Order: []string{"status", "missing", "role", "status", "owner", "name", "sel"}}
	allocs := testing.AllocsPerRun(100, func() {
		if got := LastDisplayedColumn(&layout, cols); got != 1 {
			t.Fatalf("got %d, want 1", got)
		}
	})
	if allocs != 0 {
		t.Fatalf("LastDisplayedColumn allocated %.1f times/op, want 0", allocs)
	}
}

func TestLastDisplayedColumnManyStaleOrderIDsZeroAllocs(t *testing.T) {
	cols := []ui.TableColumn{
		{ID: "sel", Title: "Select", Fixed: true},
		{ID: "name", Title: "Name"},
		{ID: "role", Title: "Role"},
		{ID: "status", Title: "Status"},
		{ID: "owner", Title: "Owner"},
	}

	order := make([]string, 0, 2048)
	for i := range 500 {
		order = append(order, fmt.Sprintf("stale-a-%d", i))
	}
	order = append(order, "status", "sel")
	for i := range 500 {
		order = append(order, fmt.Sprintf("stale-b-%d", i))
	}
	order = append(order, "role", "status")
	for i := range 500 {
		order = append(order, fmt.Sprintf("stale-c-%d", i))
	}
	order = append(order, "owner", "role")
	for i := range 500 {
		order = append(order, fmt.Sprintf("stale-d-%d", i))
	}
	order = append(order, "name", "status", "owner", "sel")

	layout := ui.TableLayout{Order: order}
	want := referenceLastDisplayedColumn(&layout, cols)
	if want != 1 {
		t.Fatalf("referenceLastDisplayedColumn = %d, want 1", want)
	}
	if got := LastDisplayedColumn(&layout, cols); got != want {
		t.Fatalf("LastDisplayedColumn = %d, want %d", got, want)
	}

	allocs := testing.AllocsPerRun(50, func() {
		if got := LastDisplayedColumn(&layout, cols); got != want {
			t.Fatalf("got %d, want %d", got, want)
		}
	})
	if allocs != 0 {
		t.Fatalf("LastDisplayedColumn with many stale IDs allocated %.1f times/op, want 0", allocs)
	}

	dupCols := []ui.TableColumn{
		{ID: "dup", Title: "First"},
		{ID: "name", Title: "Name"},
		{ID: "dup", Title: "Second"},
	}
	layout.Order = append([]string{"dup"}, order...)
	if got, wantDup := LastDisplayedColumn(&layout, dupCols), referenceLastDisplayedColumn(&layout, dupCols); got != wantDup || got != 2 {
		t.Fatalf("duplicate declared ID with stale Order: got %d, want %d (2)", got, wantDup)
	}
}

func TestHasResizeGripMatchesNativeRules(t *testing.T) {
	cols := []ui.TableColumn{
		{ID: "fixed", Fixed: true, Width: 60},
		{ID: "flex1"},
		{ID: "sized", Width: 120},
		{ID: "flexLast"},
	}
	var layout ui.TableLayout
	last := LastDisplayedColumn(&layout, cols)
	if HasResizeGrip(&layout, cols, -1, last) || HasResizeGrip(&layout, cols, 4, last) {
		t.Fatal("out-of-range column reported resize grip")
	}
	if HasResizeGrip(&layout, cols, 0, last) {
		t.Fatal("fixed column reported resize grip")
	}
	if !HasResizeGrip(&layout, cols, 1, last) || !HasResizeGrip(&layout, cols, 2, last) {
		t.Fatal("interior flex and fixed-width columns should report resize grip")
	}
	if HasResizeGrip(&layout, cols, 3, last) {
		t.Fatal("last displayed flex column without saved width should not report resize grip")
	}
	layout.Widths = map[string]float32{"flexLast": 150}
	if !HasResizeGrip(&layout, cols, 3, last) {
		t.Fatal("last displayed flex column with saved width should report resize grip")
	}

	// Saved non-positive width overrides a positive declared width, matching SDK
	// tableCore.width precedence: the column behaves as flex and hides the grip
	// when it is last displayed.
	sizedCols := []ui.TableColumn{
		{ID: "first", Width: 100},
		{ID: "sizedLast", Width: 120},
	}
	sizedLast := LastDisplayedColumn(nil, sizedCols)
	if !HasResizeGrip(nil, sizedCols, 1, sizedLast) {
		t.Fatal("last column with positive declared width should report resize grip")
	}
	for _, savedW := range []float32{0, -24} {
		savedLayout := ui.TableLayout{Widths: map[string]float32{"first": savedW, "sizedLast": savedW}}
		if HasResizeGrip(&savedLayout, sizedCols, 1, sizedLast) {
			t.Fatalf("last column with saved width %v should behave as flex with no grip", savedW)
		}
		if !HasResizeGrip(&savedLayout, sizedCols, 0, sizedLast) {
			t.Fatalf("interior column with saved width %v should keep its resize grip", savedW)
		}
	}
}

func TestStyleHeaderResizeGripMasksAndHighlights(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		name := "ltr"
		if rtl {
			name = "rtl"
		}
		t.Run(name, func(t *testing.T) {
			ui.TakeTurn(t)
			restFill := s.RGB(20, 30, 40)
			hoverFill := s.RGB(60, 70, 80)
			accent := s.RGB(255, 40, 40)
			dir := ui.LeftToRight
			if rtl {
				dir = ui.RightToLeft
			}

			var hdr ui.Element
			tt := ui.NewTester(func() {
				ui.Box().Direction(dir).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					hdr = ui.Box().
						Style(s.Width(100), s.Height(32), s.Background(restFill)).
						OnPointer(func(ui.PointerEvent) {})
					StyleHeaderResizeGrip(hdr, func() HeaderResizeGripStyle {
						return HeaderResizeGripStyle{
							GripWidth:      8,
							Accent:         accent,
							RestFill:       restFill,
							HoverFill:      hoverFill,
							MaskTrailing:   true,
							PreserveAccent: true,
							Hoverable:      true,
						}
					})
				})
			}, 120, 40)
			t.Cleanup(func() {
				assertClean(t, tt)
				tt.Close()
			})

			r := hdr.Bounds()
			edgeX := int(r.X + r.W - 1)
			midX := r.X + r.W/2
			gripX := r.X + r.W - 2
			if rtl {
				edgeX = int(r.X)
				gripX = r.X + 2
			}
			midY := int(r.Y + r.H/2)

			// Resting state paints RestFill mask over the trailing edge.
			if got := tt.Image().RGBAAt(edgeX, midY); got != (color.RGBA{R: 20, G: 30, B: 40, A: 255}) {
				t.Fatalf("resting edge = %v, want restFill", got)
			}

			// Hovering header interior (outside grip) paints HoverFill mask.
			tt.MoveTo(ui.Point{X: midX, Y: r.Y + r.H/2})
			if got := tt.Image().RGBAAt(edgeX, midY); got != (color.RGBA{R: 60, G: 70, B: 80, A: 255}) {
				t.Fatalf("hovered header edge = %v, want hoverFill", got)
			}

			// Hovering grip activates PreserveAccent.
			tt.MoveTo(ui.Point{X: gripX, Y: r.Y + r.H/2})
			if got := tt.Image().RGBAAt(edgeX, midY); got != (color.RGBA{R: 255, G: 40, B: 40, A: 255}) {
				t.Fatalf("hovered grip edge = %v, want accent", got)
			}

			// Pressing grip and dragging outside keeps Accent active until release.
			tt.Press(ui.Point{X: gripX, Y: r.Y + r.H/2}, 0)
			tt.MoveTo(ui.Point{X: midX, Y: r.Y + r.H/2})
			if got := tt.Image().RGBAAt(edgeX, midY); got != (color.RGBA{R: 255, G: 40, B: 40, A: 255}) {
				t.Fatalf("pressed grip edge = %v, want accent", got)
			}
			tt.Release(ui.Point{X: midX, Y: r.Y + r.H/2})
			if got := tt.Image().RGBAAt(edgeX, midY); got != (color.RGBA{R: 60, G: 70, B: 80, A: 255}) {
				t.Fatalf("after release over header = %v, want hoverFill", got)
			}
		})
	}
}

func TestStyleHeaderResizeGripDirectionFixedSubtreeVsInheritedWindowToggle(t *testing.T) {
	for _, fixedLTR := range []bool{true, false} {
		name := "inherited-subtree"
		if fixedLTR {
			name = "fixed-ltr-subtree"
		}
		t.Run(name, func(t *testing.T) {
			ui.TakeTurn(t)
			restFill := s.RGB(20, 30, 40)
			hoverFill := s.RGB(60, 70, 80)
			accent := s.RGB(255, 40, 40)
			wantAccent := color.RGBA{R: 255, G: 40, B: 40, A: 255}
			wantHover := color.RGBA{R: 60, G: 70, B: 80, A: 255}

			var hdr ui.Element
			tt := ui.NewTester(func() {
				host := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
				if fixedLTR {
					host.Direction(ui.LeftToRight)
				}
				host.Children(func() {
					hdr = ui.Box().
						Style(s.Width(100), s.Height(32), s.Background(restFill)).
						OnPointer(func(ui.PointerEvent) {})
					StyleHeaderResizeGrip(hdr, func() HeaderResizeGripStyle {
						return HeaderResizeGripStyle{
							GripWidth:      8,
							Accent:         accent,
							RestFill:       restFill,
							HoverFill:      hoverFill,
							MaskTrailing:   true,
							PreserveAccent: true,
							Hoverable:      true,
						}
					})
				})
			}, 120, 40)
			t.Cleanup(func() {
				assertClean(t, tt)
				tt.Close()
			})

			// Switch window to RTL at runtime.
			tt.SetDirection(ui.RightToLeft)
			tt.Frame()

			r := hdr.Bounds()
			midY := int(r.Y + r.H/2)
			leftEdgeX := int(r.X)
			rightEdgeX := int(r.X + r.W - 1)

			if fixedLTR {
				// Fixed LTR subtree keeps grip on the right edge.
				tt.MoveTo(ui.Point{X: r.X + r.W - 2, Y: r.Y + r.H/2})
				if got := tt.Image().RGBAAt(rightEdgeX, midY); got != wantAccent {
					t.Fatalf("fixed LTR right edge under window RTL = %v, want accent", got)
				}
				tt.MoveTo(ui.Point{X: r.X + 2, Y: r.Y + r.H/2})
				if got := tt.Image().RGBAAt(leftEdgeX, midY); got == wantAccent {
					t.Fatalf("fixed LTR left edge unexpectedly painted accent under window RTL: %v", got)
				}
				if got := tt.Image().RGBAAt(rightEdgeX, midY); got != wantHover {
					t.Fatalf("fixed LTR right edge while hovering left = %v, want hoverFill", got)
				}
			} else {
				// Inherited subtree flips grip to the left edge under window RTL.
				tt.MoveTo(ui.Point{X: r.X + 2, Y: r.Y + r.H/2})
				if got := tt.Image().RGBAAt(leftEdgeX, midY); got != wantAccent {
					t.Fatalf("inherited subtree left edge under window RTL = %v, want accent", got)
				}
				tt.MoveTo(ui.Point{X: r.X + r.W - 2, Y: r.Y + r.H/2})
				if got := tt.Image().RGBAAt(leftEdgeX, midY); got != wantHover {
					t.Fatalf("inherited subtree left edge while hovering right = %v, want hoverFill", got)
				}

				// Switching window back to LTR moves grip back to the right edge.
				tt.SetDirection(ui.LeftToRight)
				tt.Frame()
				r = hdr.Bounds()
				rightEdgeX = int(r.X + r.W - 1)
				tt.MoveTo(ui.Point{X: r.X + r.W - 2, Y: r.Y + r.H/2})
				if got := tt.Image().RGBAAt(rightEdgeX, midY); got != wantAccent {
					t.Fatalf("inherited subtree right edge after returning to LTR = %v, want accent", got)
				}
			}
		})
	}
}
