package tablecore

import (
	"fmt"
	"slices"
	"testing"
)

type testCol struct {
	id    string
	fixed bool
}

func reconcileCols(o *ColumnOrder, current []string, cols []testCol) ([]string, bool) {
	return o.Reconcile(current, len(cols), func(i int) (string, bool) {
		return cols[i].id, cols[i].fixed
	})
}

func TestColumnOrderNilAndEmpty(t *testing.T) {
	var nilOrder *ColumnOrder
	if got, changed := nilOrder.Reconcile([]string{"a"}, 1, func(int) (string, bool) { return "a", false }); got != nil || changed {
		t.Fatalf("nil receiver = (%v, %v), want (nil, false)", got, changed)
	}

	var o ColumnOrder
	if got, changed := o.Reconcile(nil, 0, nil); got != nil || changed {
		t.Fatalf("initial empty = (%v, %v), want (nil, false)", got, changed)
	}
	if got, changed := o.Reconcile([]string{"stale"}, 0, nil); got != nil || !changed {
		t.Fatalf("empty with stale order = (%v, %v), want (nil, true)", got, changed)
	}

	cols := []testCol{{id: "a"}, {id: "b"}}
	ord, changed := reconcileCols(&o, nil, cols)
	if !changed || !slices.Equal(ord, []string{"a", "b"}) {
		t.Fatalf("initial populate = (%v, %v)", ord, changed)
	}
	// Transition back to empty releases all stored strings and scratch.
	ord, changed = o.Reconcile(ord, 0, nil)
	if !changed || ord != nil {
		t.Fatalf("clear to empty = (%v, %v), want (nil, true)", ord, changed)
	}
	if o.order != nil || o.catalogIDs != nil || o.slotsScratch != nil || o.movableScratch != nil || o.workOrder != nil {
		t.Fatalf("empty transition retained state: %+v", o)
	}
}

func TestColumnOrderCompletePartialFixedAndCatalogChanges(t *testing.T) {
	var o ColumnOrder
	catalog := []testCol{
		{id: "fixed", fixed: true},
		{id: "name"},
		{id: "owner"},
		{id: "due"},
		{id: "score"},
	}
	// Complete host order replaces all slots, including fixed position in Order.
	hostOrder := []string{"name", "owner", "fixed", "due", "score"}
	got, changed := reconcileCols(&o, hostOrder, catalog)
	if !changed || !slices.Equal(got, hostOrder) {
		t.Fatalf("complete order = (%v, %v), want %v", got, changed, hostOrder)
	}

	// Unchanged catalog and order hits the fast path.
	if next, changed := reconcileCols(&o, got, catalog); changed || next != nil {
		t.Fatalf("stable fast path = (%v, %v), want (nil, false)", next, changed)
	}

	// Mutating the returned slice must not corrupt retained order.
	got[0] = "mutated"
	if o.order[0] != "name" {
		t.Fatalf("returned slice aliased internal order: %v", o.order)
	}

	// Partial visible-only drag (owner hidden, due/score swapped, fixed reported at slot 0).
	partial := []string{"fixed", "name", "score", "due"}
	got, changed = reconcileCols(&o, partial, catalog)
	want := []string{"name", "owner", "fixed", "score", "due"}
	if !changed || !slices.Equal(got, want) {
		t.Fatalf("partial drag across fixed = (%v, %v), want %v", got, changed, want)
	}

	// Deduplication and unknown IDs in current order.
	got, changed = reconcileCols(&o, []string{"score", "score", "ghost", "due"}, catalog)
	want = []string{"name", "owner", "fixed", "score", "due"}
	if !changed || !slices.Equal(got, want) {
		t.Fatalf("dedup partial = (%v, %v), want %v", got, changed, want)
	}

	// Replace catalog: remove "owner", add "team", keep existing order for survivors.
	catalog2 := []testCol{
		{id: "fixed", fixed: true},
		{id: "name"},
		{id: "due"},
		{id: "score"},
		{id: "team"},
	}
	got, changed = reconcileCols(&o, got, catalog2)
	want = []string{"name", "fixed", "score", "due", "team"}
	if !changed || !slices.Equal(got, want) {
		t.Fatalf("catalog add/remove = (%v, %v), want %v", got, changed, want)
	}

	// Same-length in-place ID replacement must not be missed.
	catalog2[4].id = "stage"
	got, changed = reconcileCols(&o, got, catalog2)
	want = []string{"name", "fixed", "score", "due", "stage"}
	if !changed || !slices.Equal(got, want) {
		t.Fatalf("same-length ID swap = (%v, %v), want %v", got, changed, want)
	}

	// Duplicate catalog IDs never panic and produce deduplicated output.
	dupCat := []testCol{{id: "a"}, {id: "a", fixed: true}, {id: "b"}}
	got, changed = reconcileCols(&o, []string{"b"}, dupCat)
	if !changed || len(got) != 2 || !slices.Contains(got, "a") || !slices.Contains(got, "b") {
		t.Fatalf("duplicate catalog = (%v, %v)", got, changed)
	}
}

func TestColumnOrderScratchBoundsAndZeroStaleStrings(t *testing.T) {
	var o ColumnOrder

	// Oversized catalog (> maxRetainedColumnScratch = 256) with oversized partial order
	// must clear and drop all oversized scratch buffers upon return.
	big := make([]testCol, 512)
	for i := range big {
		big[i] = testCol{id: fmt.Sprintf("col-%04d", i), fixed: i == 0}
	}
	bigPartial := make([]string, 300)
	for i := range bigPartial {
		bigPartial[i] = big[299-i].id
	}
	got, changed := reconcileCols(&o, bigPartial, big)
	if !changed || len(got) != 512 {
		t.Fatalf("big partial reconcile len=%d changed=%v", len(got), changed)
	}
	if o.slotsScratch != nil || o.slotsCap != 0 || o.movableScratch != nil || o.workOrder != nil {
		t.Fatalf("oversized scratch retained after reconcile: slots=%v cap=%d movableCap=%d workCap=%d",
			o.slotsScratch != nil, o.slotsCap, cap(o.movableScratch), cap(o.workOrder))
	}

	// Sharp shrink from 512 down to 4 must shrink s.order and s.catalogIDs and
	// leave no stale backing strings.
	small := []testCol{{id: "s0"}, {id: "s1"}, {id: "s2"}, {id: "s3"}}
	got, changed = reconcileCols(&o, got, small)
	if !changed || !slices.Equal(got, []string{"s0", "s1", "s2", "s3"}) {
		t.Fatalf("sharp shrink = (%v, %v)", got, changed)
	}
	if cap(o.order) > 16 || cap(o.catalogIDs) > 16 {
		t.Fatalf("sharp shrink failed to release oversized slices: cap(order)=%d cap(catalogIDs)=%d",
			cap(o.order), cap(o.catalogIDs))
	}
	if len(o.slotsScratch) != 0 {
		t.Fatalf("slotsScratch retained %d string keys after return", len(o.slotsScratch))
	}

	// Moderate shrink within scratch cap (80 -> 3) trims retained scratch too.
	med := make([]testCol, 80)
	for i := range med {
		med[i] = testCol{id: fmt.Sprintf("m-%02d", i)}
	}
	medPartial := make([]string, 70)
	for i := range medPartial {
		medPartial[i] = med[69-i].id
	}
	medOrd, _ := reconcileCols(&o, medPartial, med)
	if o.slotsScratch == nil || len(o.slotsScratch) != 0 || cap(o.movableScratch) < 70 {
		t.Fatalf("expected clean reusable scratch for medium catalog: nil=%v len=%d movCap=%d",
			o.slotsScratch == nil, len(o.slotsScratch), cap(o.movableScratch))
	}
	// Complete order after partial order trims movableScratch when shrinking sharply.
	tiny := []testCol{{id: "t0"}, {id: "t1"}, {id: "t2"}}
	_, _ = reconcileCols(&o, []string{"t2", "t1", "t0"}, tiny)
	if cap(o.order) > 16 || cap(o.catalogIDs) > 16 || o.slotsScratch != nil || o.movableScratch != nil || o.workOrder != nil {
		t.Fatalf("medium->tiny shrink retained oversized storage: ordCap=%d catCap=%d slots=%v movCap=%d workCap=%d (prev=%d)",
			cap(o.order), cap(o.catalogIDs), o.slotsScratch != nil, cap(o.movableScratch), cap(o.workOrder), len(medOrd))
	}
}

func TestColumnOrderPartialCatalogReads(t *testing.T) {
	ids := []string{"a", "b", "c"}
	var s ColumnOrder
	reads := 0
	at := func(i int) (string, bool) { reads++; return ids[i], false }
	s.Reconcile(nil, len(ids), at)
	for range 2 {
		reads = 0
		got, changed := s.Reconcile([]string{"c", "a"}, len(ids), at)
		if !changed || len(got) != 3 || got[0] != "c" || got[1] != "b" || got[2] != "a" {
			t.Fatalf("partial order = %v, changed=%t", got, changed)
		}
		if reads > 2*len(ids) {
			t.Fatalf("read %d columns for %d IDs", reads, len(ids))
		}
	}
}
