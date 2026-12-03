package tablecolumns

import (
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
