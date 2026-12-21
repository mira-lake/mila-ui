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

func TestHasResizeGripMatchesNativeRules(t *testing.T) {
	cols := []ui.TableColumn{
		{ID: "fixed", Fixed: true, Width: 60},
		{ID: "flex1"},
		{ID: "sized", Width: 120},
		{ID: "flexLast"},
	}
	var layout ui.TableLayout
	const last = 3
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
	const sizedLast = 1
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
