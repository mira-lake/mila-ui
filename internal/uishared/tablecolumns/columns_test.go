package tablecolumns

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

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
	var state ui.ListState
	state.Columns.Widths = saved
	columns := []ui.TableColumn{{ID: "size", Title: "Size"}, {Title: "Name"}, {Title: "Count"}, {Title: "Fixed", Fixed: true}}
	got := Sanitize(&state, columns)
	if &got[0] != &columns[0] {
		t.Error("valid column descriptors were copied")
	}
	if _, hasSize := state.Columns.Widths["size"]; hasSize {
		t.Error("invalid saved width by ID survived")
	}
	if _, hasName := state.Columns.Widths["Name"]; hasName {
		t.Error("invalid saved width by title survived")
	}
	if len(state.Columns.Widths) != 3 || state.Columns.Widths["Count"] != 80 ||
		!math.IsNaN(float64(state.Columns.Widths["Fixed"])) || !math.IsNaN(float64(state.Columns.Widths["Missing"])) {
		t.Fatalf("unaffected saved widths changed: %v", state.Columns.Widths)
	}
	if len(saved) != 5 {
		t.Fatalf("Sanitize mutated the original saved-width map: %v", saved)
	}
}

func TestSanitizePreservesCleanInputs(t *testing.T) {
	saved := map[string]float32{"Name": 90}
	var state ui.ListState
	state.Columns.Widths = saved
	columns := []ui.TableColumn{{Title: "Name", Width: 80}}
	got := Sanitize(&state, columns)
	if &got[0] != &columns[0] || !maps.Equal(state.Columns.Widths, saved) {
		t.Fatalf("clean inputs changed: columns=%v, widths=%v", got, state.Columns.Widths)
	}
	saved["Name"] = 100
	if state.Columns.Widths["Name"] != 100 {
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

	// Default order without state.
	if got := LastDisplayedColumn(nil, cols); got != 3 {
		t.Fatalf("nil state = %d, want 3", got)
	}

	// Order puts the fixed first column at the end, plus duplicates and unknown IDs.
	// Fixed slot 0 stays first; movable slots become [Status(3), Role(2), Name(1)].
	var st ui.ListState
	st.Columns.Order = []string{"Status", "missing", "role", "Status", "name", "sel"}
	if got := LastDisplayedColumn(&st, cols); got != 1 {
		t.Fatalf("fixed first + order with fixed at end = %d, want 1 (name)", got)
	}

	// Unnamed non-fixed columns append after named non-fixed columns.
	st.Columns.Order = []string{"Status", "sel"}
	if got := LastDisplayedColumn(&st, cols); got != 2 {
		t.Fatalf("partial order with fixed = %d, want 2 (role)", got)
	}

	// Fixed last column stays last regardless of Order.
	fixedEnd := []ui.TableColumn{
		{ID: "name", Title: "Name"},
		{ID: "role", Title: "Role"},
		{ID: "actions", Title: "Actions", Fixed: true},
	}
	st.Columns.Order = []string{"actions", "role", "name"}
	if got := LastDisplayedColumn(&st, fixedEnd); got != 2 {
		t.Fatalf("fixed last column = %d, want 2 (actions)", got)
	}
}

func referenceLastDisplayedColumn(state *ui.ListState, columns []ui.TableColumn) int {
	if len(columns) == 0 {
		return -1
	}
	lastSlot := len(columns) - 1
	if columns[lastSlot].Fixed {
		return lastSlot
	}
	if state == nil || len(state.Columns.Order) == 0 {
		return lastSlot
	}
	var named []int
	for _, id := range state.Columns.Order {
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
		// Duplicate column IDs (first declaration matches Order; later duplicate stays unnamed).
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
			t.Fatalf("set %d nil state: got %d, want %d", ci, got, want)
		}
		for oi, order := range orders {
			var st ui.ListState
			st.Columns.Order = order
			if got, want := LastDisplayedColumn(&st, cols), referenceLastDisplayedColumn(&st, cols); got != want {
				t.Fatalf("set %d order %d (%v): got %d, want %d", ci, oi, order, got, want)
			}
		}
	}

	// Verify 0 heap allocations on reordered table columns.
	cols := []ui.TableColumn{
		{ID: "sel", Title: "Select", Fixed: true},
		{ID: "name", Title: "Name"},
		{ID: "role", Title: "Role"},
		{ID: "status", Title: "Status"},
		{ID: "owner", Title: "Owner"},
	}
	var st ui.ListState
	st.Columns.Order = []string{"status", "missing", "role", "status", "owner", "name", "sel"}
	allocs := testing.AllocsPerRun(100, func() {
		if got := LastDisplayedColumn(&st, cols); got != 1 {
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

	// Construct an Order slice with thousands of stale IDs plus repeated valid IDs.
	// First-occurrence order of movable columns is: status, role, owner, name -> name (index 1) wins.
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

	var st ui.ListState
	st.Columns.Order = order
	want := referenceLastDisplayedColumn(&st, cols)
	if want != 1 {
		t.Fatalf("referenceLastDisplayedColumn = %d, want 1", want)
	}
	if got := LastDisplayedColumn(&st, cols); got != want {
		t.Fatalf("LastDisplayedColumn = %d, want %d", got, want)
	}

	allocs := testing.AllocsPerRun(50, func() {
		if got := LastDisplayedColumn(&st, cols); got != want {
			t.Fatalf("got %d, want %d", got, want)
		}
	})
	if allocs != 0 {
		t.Fatalf("LastDisplayedColumn with many stale IDs allocated %.1f times/op, want 0", allocs)
	}

	// Duplicate declared ID after first match stays unnamed and wins immediately.
	dupCols := []ui.TableColumn{
		{ID: "dup", Title: "First"},
		{ID: "name", Title: "Name"},
		{ID: "dup", Title: "Second"},
	}
	st.Columns.Order = append([]string{"dup"}, order...)
	if got, wantDup := LastDisplayedColumn(&st, dupCols), referenceLastDisplayedColumn(&st, dupCols); got != wantDup || got != 2 {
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
	var st ui.ListState
	last := LastDisplayedColumn(&st, cols)
	if HasResizeGrip(&st, cols, -1, last) || HasResizeGrip(&st, cols, 4, last) {
		t.Fatal("out-of-range column reported resize grip")
	}
	if HasResizeGrip(&st, cols, 0, last) {
		t.Fatal("fixed column reported resize grip")
	}
	if !HasResizeGrip(&st, cols, 1, last) || !HasResizeGrip(&st, cols, 2, last) {
		t.Fatal("interior flex and fixed-width columns should report resize grip")
	}
	if HasResizeGrip(&st, cols, 3, last) {
		t.Fatal("last displayed flex column without saved width should not report resize grip")
	}
	st.Columns.Widths = map[string]float32{"flexLast": 150}
	if !HasResizeGrip(&st, cols, 3, last) {
		t.Fatal("last displayed flex column with saved width should report resize grip")
	}
}
