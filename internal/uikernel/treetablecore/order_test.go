package treetablecore

import (
	"slices"
	"strings"
	"testing"
)

func TestSortOrderGenerationAndReentrantCompare(t *testing.T) {
	tr, err := newTree([]row{
		{
			ID: "b", Label: "Beta",
			Children: []row{
				{ID: "b2", Label: "Zeta"},
				{ID: "b1", Label: "Alpha"},
			},
		},
		{ID: "a", Label: "Alpha", HasChildren: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !tr.OrderDirty(SortOrder{}) {
		t.Fatal("fresh tree should require initial order")
	}
	if changed := tr.PrepareOrder(SortOrder{}, nil, nil); changed {
		t.Fatal("initial order should not report change from prior order")
	}
	if tr.Generation() != 1 {
		t.Fatalf("initial generation = %d, want 1", tr.Generation())
	}
	if tr.OrderDirty(SortOrder{}) {
		t.Fatal("steady order should not be dirty")
	}

	cmp := func(_, a, b string) int {
		return strings.Compare(tr.Label(a), tr.Label(b))
	}
	asc := SortOrder{Column: "name"}
	if !tr.OrderDirty(asc) {
		t.Fatal("sort change should mark order dirty")
	}
	if !tr.PrepareOrder(asc, nil, cmp) || tr.Generation() != 2 {
		t.Fatalf("ascending sort should bump generation to 2, got %d", tr.Generation())
	}
	roots := tr.RootOrder()
	if len(roots) != 2 || KeyRowID(roots[0]) != "a" || KeyRowID(roots[1]) != "b" {
		t.Fatalf("ascending root order = %+v", roots)
	}
	bKids := tr.ChildrenOrder(roots[1])
	if len(bKids) != 2 || KeyRowID(bKids[0]) != "b1" || KeyRowID(bKids[1]) != "b2" {
		t.Fatalf("ascending child order = %+v", bKids)
	}
	// Unloaded branch gets trailing notice key; notice itself has no children.
	aKids := tr.ChildrenOrder(roots[0])
	if len(aKids) != 1 || !IsNoticeKey(aKids[0]) || KeyRowID(aKids[0]) != "a" || tr.ChildrenOrder(aKids[0]) != nil {
		t.Fatalf("unloaded branch children = %+v", aKids)
	}

	// Descending sort reverses order.
	desc := SortOrder{Column: "name", Descending: true}
	if !tr.PrepareOrder(desc, nil, cmp) || tr.Generation() != 3 {
		t.Fatalf("descending sort generation = %d, want 3", tr.Generation())
	}
	if KeyRowID(tr.RootOrder()[0]) != "b" || KeyRowID(tr.ChildrenOrder(tr.RootOrder()[0])[0]) != "b2" {
		t.Fatal("descending sort did not reverse siblings")
	}

	// Reentrant ReplaceRows once during compare settles cleanly on retry.
	replaced := false
	currentSort := asc
	tr.PrepareOrder(asc, func() SortOrder { return currentSort }, func(_, a, b string) int {
		if !replaced {
			replaced = true
			_ = tr.ReplaceRows(rowSlice{
				{ID: "y", Label: "Yankee"},
				{ID: "x", Label: "Xray"},
			})
		}
		return strings.Compare(tr.Label(a), tr.Label(b))
	})
	if len(tr.RootOrder()) != 2 || KeyRowID(tr.RootOrder()[0]) != "x" || KeyRowID(tr.RootOrder()[1]) != "y" {
		t.Fatalf("reentrant single replacement order = %+v", tr.RootOrder())
	}

	// Always-mutating comparator falls back after bounded retries.
	calls := 0
	tr.PrepareOrder(desc, func() SortOrder { return desc }, func(_, _, _ string) int {
		calls++
		_ = tr.ReplaceRows(rowSlice{
			{ID: "last-b", Label: "B"},
			{ID: "last-a", Label: "A"},
		})
		return 0
	})
	if calls == 0 || calls > 16 {
		t.Fatalf("expected bounded compare calls, got %d", calls)
	}
	if len(tr.RootOrder()) != 2 || KeyRowID(tr.RootOrder()[0]) != "last-b" {
		t.Fatalf("fallback order did not preserve latest unsorted snapshot: %+v", tr.RootOrder())
	}
}

func TestExpansionSetVisibilityAndPruning(t *testing.T) {
	tr, err := newTree(sampleRows())
	if err != nil {
		t.Fatal(err)
	}
	tr.PrepareOrder(SortOrder{}, nil, nil)

	var open KeySet
	platformKey := RowKey("platform")
	apiKey := RowKey("api")
	prodKey := RowKey("prod")
	legacyKey := RowKey("legacy")
	lockedKey := RowKey("locked")

	// Initially collapsed: only roots visible.
	if got := tr.visibleKeys(&open); len(got) != 2 || got[0] != platformKey || got[1] != legacyKey {
		t.Fatalf("collapsed visible keys = %+v", got)
	}
	if tr.VisibleIndex(prodKey, &open) != -1 || tr.VisibleIndex(legacyKey, &open) != 1 {
		t.Fatal("collapsed VisibleIndex mismatch")
	}

	// Expand platform & api.
	open.Add(platformKey)
	open.Add(apiKey)
	if open.Len() != 2 || !open.Has(platformKey) {
		t.Fatal("KeySet state mismatch")
	}
	if got := tr.VisibleIndex(prodKey, &open); got != 2 {
		t.Fatalf("VisibleIndex(prod) = %d, want 2", got)
	}

	// ForEachLoadedBranch visits only branches with known children.
	var loaded []string
	tr.ForEachLoadedBranch(func(id string) { loaded = append(loaded, id) })
	slices.Sort(loaded)
	if !slices.Equal(loaded, []string{"api", "platform"}) {
		t.Fatalf("ForEachLoadedBranch = %v", loaded)
	}

	// PruneOpen drops non-branches and records locked disabled branches.
	open.Add(lockedKey)
	var nextOpen, lockedOpen KeySet
	tr.PruneOpen(&open, &nextOpen, &lockedOpen, false)
	if !nextOpen.Has(platformKey) || !nextOpen.Has(apiKey) || nextOpen.Has(lockedKey) {
		t.Fatalf("PruneOpen kept non-branch or dropped branch: len=%d", nextOpen.Len())
	}
	if lockedOpen.Len() != 0 {
		t.Fatalf("unexpected lockedOpen without lockAll: %d", lockedOpen.Len())
	}
	var allNext, allLocked KeySet
	tr.PruneOpen(&open, &allNext, &allLocked, true)
	if allLocked.Len() != 2 {
		t.Fatalf("lockAll should lock all surviving branches, got %d", allLocked.Len())
	}

	// Nil KeySet safety and Clear.
	var nilSet *KeySet
	nilSet.Add(platformKey)
	nilSet.Remove(platformKey)
	nilSet.Clear()
	if nilSet.Has(platformKey) || nilSet.Len() != 0 {
		t.Fatal("nil KeySet returned non-zero")
	}
	for range nilSet.All() {
		t.Fatal("nil KeySet yielded an entry")
	}
	open.Clear()
	if open.Len() != 0 {
		t.Fatal("Clear did not empty KeySet")
	}
}
