package treetablecore

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func assertPlace(t *testing.T, tr *Tree, key Key, wantPos, wantSize int) {
	t.Helper()
	if pos, size := tr.SiblingPlace(key); pos != wantPos || size != wantSize {
		t.Fatalf("SiblingPlace(%q) = (%d, %d), want (%d, %d)", key, pos, size, wantPos, wantSize)
	}
}

func (t *Tree) appendVisibleKeys(dst []Key, open Set) []Key {
	if t == nil || len(t.rootOrder) == 0 {
		return dst[:0]
	}
	out := dst
	var walk func([]Key)
	walk = func(keys []Key) {
		for _, key := range keys {
			out = append(out, key)
			if open != nil && open.Has(key) {
				walk(t.order.children(key))
			}
		}
	}
	walk(t.rootOrder)
	return out
}

func assertPublishedPlaces(t *testing.T, tr *Tree) {
	t.Helper()
	for i, key := range tr.rootOrder {
		assertPlace(t, tr, key, i+1, len(tr.rootOrder))
	}
	for _, keys := range tr.order {
		for i, key := range keys {
			assertPlace(t, tr, key, i+1, len(keys))
		}
	}
}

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
	assertPlace(t, tr, RowKey("b"), 0, 0)
	if changed := tr.PrepareOrder(SortOrder{}, nil, nil); changed {
		t.Fatal("initial order should not report change from prior order")
	}
	if tr.Generation() != 1 {
		t.Fatalf("initial generation = %d, want 1", tr.Generation())
	}
	if tr.OrderDirty(SortOrder{}) {
		t.Fatal("steady order should not be dirty")
	}
	assertPublishedPlaces(t, tr)

	cmp := func(_, a, b string) int {
		return strings.Compare(tr.Label(a), tr.Label(b))
	}
	asc := SortOrder{Column: "name"}
	if !tr.OrderDirty(asc) {
		t.Fatal("sort change should mark order dirty")
	}
	checkedInFlight := false
	if !tr.PrepareOrder(asc, nil, func(col, a, b string) int {
		// Unpublished order must stay hidden from callbacks until publication.
		checkedInFlight = true
		assertPlace(t, tr, RowKey("b"), 1, 2)
		assertPlace(t, tr, RowKey("a"), 2, 2)
		return cmp(col, a, b)
	}) || tr.Generation() != 2 || !checkedInFlight {
		t.Fatalf("ascending sort should bump generation to 2, got %d", tr.Generation())
	}
	roots := tr.rootOrder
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
	assertPublishedPlaces(t, tr)

	// Descending sort reverses order.
	desc := SortOrder{Column: "name", Descending: true}
	if !tr.PrepareOrder(desc, nil, cmp) || tr.Generation() != 3 {
		t.Fatalf("descending sort generation = %d, want 3", tr.Generation())
	}
	if KeyRowID(tr.rootOrder[0]) != "b" || KeyRowID(tr.ChildrenOrder(tr.rootOrder[0])[0]) != "b2" {
		t.Fatal("descending sort did not reverse siblings")
	}
	assertPublishedPlaces(t, tr)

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
	if len(tr.rootOrder) != 2 || KeyRowID(tr.rootOrder[0]) != "x" || KeyRowID(tr.rootOrder[1]) != "y" {
		t.Fatalf("reentrant single replacement order = %+v", tr.rootOrder)
	}
	assertPublishedPlaces(t, tr)
	assertPlace(t, tr, RowKey("b"), 0, 0)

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
	if len(tr.rootOrder) != 2 || KeyRowID(tr.rootOrder[0]) != "last-b" {
		t.Fatalf("fallback order did not preserve latest unsorted snapshot: %+v", tr.rootOrder)
	}
	assertPublishedPlaces(t, tr)
	assertPlace(t, tr, RowKey("x"), 0, 0)
}

func TestSiblingPlaceWindows(t *testing.T) {
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	var zero Tree
	assertPlace(t, &zero, RowKey("a"), 0, 0)

	rows := []row{
		{ID: "notice:row", Label: "Beta", Children: []row{{ID: "c1"}}},
		{ID: "row:branch", Label: "Alpha", HasChildren: true},
	}
	tr, err := newTree(rows)
	must(err)
	tr.PrepareOrder(SortOrder{}, nil, nil)
	assertPublishedPlaces(t, tr)
	for _, bad := range []Key{"", "invalid", "row:", "notice:", "notice:row", RowKey("missing"), NoticeKey("missing"), NoticeKey("notice:row")} {
		assertPlace(t, tr, bad, 0, 0)
	}

	// Same-order metadata replacement and same-batch remove+readd before/after publish.
	rows[0].Disabled = true
	must(tr.ReplaceRows(rowSlice(rows)))
	assertPublishedPlaces(t, tr)
	if tr.PrepareOrder(SortOrder{}, nil, nil) {
		t.Fatal("same-order metadata replacement reported change")
	}
	assertPublishedPlaces(t, tr)

	must(tr.ReplaceRows(rowSlice(rows[1:])))
	assertPlace(t, tr, RowKey("notice:row"), 0, 0)
	must(tr.ReplaceRows(rowSlice(rows)))
	assertPublishedPlaces(t, tr)
	tr.PrepareOrder(SortOrder{}, nil, nil)
	assertPublishedPlaces(t, tr)

	// Lazy load, refresh notice (before/after publish), failure, and empty reply.
	req, _ := tr.RequestChildren("row:branch")
	must(receiveChildren(tr, req, []row{{ID: "k1"}, {ID: "k2"}}, nil))
	tr.PrepareOrder(SortOrder{}, nil, nil)
	assertPublishedPlaces(t, tr)
	assertPlace(t, tr, NoticeKey("row:branch"), 0, 0)

	refresh, _ := tr.RequestChildren("row:branch")
	assertPlace(t, tr, NoticeKey("row:branch"), 0, 0)
	tr.PrepareOrder(SortOrder{}, nil, nil)
	assertPublishedPlaces(t, tr)
	assertPlace(t, tr, NoticeKey("row:branch"), 3, 3)

	must(receiveChildren(tr, refresh, nil, errors.New("offline")))
	tr.PrepareOrder(SortOrder{}, nil, nil)
	assertPublishedPlaces(t, tr)

	emptyReq, _ := tr.RequestChildren("row:branch")
	must(receiveChildren(tr, emptyReq, nil, nil))
	tr.PrepareOrder(SortOrder{}, nil, nil)
	assertPlace(t, tr, RowKey("k1"), 0, 0)
	assertPlace(t, tr, NoticeKey("row:branch"), 0, 0)

	// Reparent before/after publish, empty reset, and Close inside compare fallback.
	must(tr.ReplaceRows(rowSlice{{ID: "row:branch", Children: []row{{ID: "c1"}}}}))
	assertPlace(t, tr, RowKey("c1"), 0, 0)
	tr.PrepareOrder(SortOrder{}, nil, nil)
	assertPublishedPlaces(t, tr)

	must(tr.ReplaceRows(nil))
	assertPlace(t, tr, RowKey("row:branch"), 0, 0)
	tr.PrepareOrder(SortOrder{}, nil, nil)
	assertPlace(t, tr, RowKey("row:branch"), 0, 0)

	must(tr.ReplaceRows(rowSlice{{ID: "z"}, {ID: "a"}}))
	tr.PrepareOrder(SortOrder{}, nil, nil)
	tr.PrepareOrder(SortOrder{Column: "id"}, nil, func(_, x, y string) int {
		assertPlace(t, tr, RowKey("z"), 1, 2)
		tr.Close()
		return strings.Compare(x, y)
	})
	assertPublishedPlaces(t, tr)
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
	if got := tr.appendVisibleKeys(nil, &open); len(got) != 2 || got[0] != platformKey || got[1] != legacyKey {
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

func TestParentChildSameBatchRequestResortsSiblings(t *testing.T) {
	makeTree := func() *Tree {
		t.Helper()
		tr, err := newTree([]row{
			{
				ID: "P", Label: "P",
				Children: []row{
					{ID: "A", Label: "A", HasChildren: true},
					{ID: "B", Label: "B"},
				},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		return tr
	}
	cmp := func(tr *Tree) func(col, a, b string) int {
		return func(_, a, b string) int {
			la := tr.LoadState(a) == LoadLoading
			lb := tr.LoadState(b) == LoadLoading
			if la != lb {
				if la {
					return 1
				}
				return -1
			}
			return strings.Compare(a, b)
		}
	}
	sortOrder := SortOrder{Column: "status"}

	for _, order := range []string{"parent-then-child", "child-then-parent"} {
		t.Run(order, func(t *testing.T) {
			tr := makeTree()
			tr.PrepareOrder(sortOrder, nil, cmp(tr))
			assertPublishedPlaces(t, tr)

			if order == "parent-then-child" {
				if _, ok := tr.RequestChildren("P"); !ok {
					t.Fatal("RequestChildren(P) failed")
				}
				if _, ok := tr.RequestChildren("A"); !ok {
					t.Fatal("RequestChildren(A) failed")
				}
			} else {
				if _, ok := tr.RequestChildren("A"); !ok {
					t.Fatal("RequestChildren(A) failed")
				}
				if _, ok := tr.RequestChildren("P"); !ok {
					t.Fatal("RequestChildren(P) failed")
				}
			}

			tr.PrepareOrder(sortOrder, nil, cmp(tr))
			got := slices.Clone(tr.ChildrenOrder(RowKey("P")))
			want := []Key{RowKey("B"), RowKey("A"), NoticeKey("P")}
			if !slices.Equal(got, want) {
				t.Fatalf("%s incremental order = %v, want %v", order, got, want)
			}
			assertPublishedPlaces(t, tr)

			// Verify parity with full recomputation.
			tr.InvalidateOrder()
			if changed := tr.PrepareOrder(sortOrder, nil, cmp(tr)); changed {
				t.Fatalf("%s full recomputation differed from incremental: %v", order, tr.ChildrenOrder(RowKey("P")))
			}
			assertPublishedPlaces(t, tr)

			// Child failure in the same batch as a fresh parent request must
			// re-sort P's children (A back before B) rather than taking the
			// notice-only shortcut on P.
			trFail := makeTree()
			trFail.PrepareOrder(sortOrder, nil, cmp(trFail))
			reqAFail, ok := trFail.RequestChildren("A")
			if !ok {
				t.Fatal("RequestChildren(A) failed")
			}
			trFail.PrepareOrder(sortOrder, nil, cmp(trFail))
			if gotPre := trFail.ChildrenOrder(RowKey("P")); !slices.Equal(gotPre, []Key{RowKey("B"), RowKey("A")}) {
				t.Fatalf("%s pre-fail order = %v, want [row:B row:A]", order, gotPre)
			}
			if order == "parent-then-child" {
				if _, ok := trFail.RequestChildren("P"); !ok {
					t.Fatal("RequestChildren(P) failed")
				}
				if err := receiveChildren(trFail, reqAFail, nil, errors.New("offline")); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := receiveChildren(trFail, reqAFail, nil, errors.New("offline")); err != nil {
					t.Fatal(err)
				}
				if _, ok := trFail.RequestChildren("P"); !ok {
					t.Fatal("RequestChildren(P) failed")
				}
			}
			trFail.PrepareOrder(sortOrder, nil, cmp(trFail))
			gotAfterFail := slices.Clone(trFail.ChildrenOrder(RowKey("P")))
			wantAfterFail := []Key{RowKey("A"), RowKey("B"), NoticeKey("P")}
			if !slices.Equal(gotAfterFail, wantAfterFail) {
				t.Fatalf("%s same-batch fail+parent order = %v, want %v", order, gotAfterFail, wantAfterFail)
			}
			assertPublishedPlaces(t, trFail)
			trFail.InvalidateOrder()
			if changed := trFail.PrepareOrder(sortOrder, nil, cmp(trFail)); changed {
				t.Fatalf("%s same-batch fail+parent full recomputation differed: %v", order, trFail.ChildrenOrder(RowKey("P")))
			}
			assertPublishedPlaces(t, trFail)
		})
	}
}

func buildDeepChain(depth int) []row {
	cur := []row{{ID: "leaf", Label: "leaf"}}
	for i := depth - 1; i >= 0; i-- {
		id := strings.Repeat("d", 1) + string(rune('0'+(i/1000)%10)) + string(rune('0'+(i/100)%10)) + string(rune('0'+(i/10)%10)) + string(rune('0'+i%10))
		cur = []row{{ID: id, Label: id, Children: cur}}
	}
	return cur
}

func BenchmarkPrepareOrderDeepChainBatch(b *testing.B) {
	for _, depth := range []int{1000, 4000} {
		rows := buildDeepChain(depth)
		sortOrder := SortOrder{Column: "id"}
		cmp := func(_, a, b string) int { return strings.Compare(a, b) }
		ids := make([]string, depth)
		for i := range depth {
			ids[i] = "d" + string(rune('0'+(i/1000)%10)) + string(rune('0'+(i/100)%10)) + string(rune('0'+(i/10)%10)) + string(rune('0'+i%10))
		}
		label := "depth=" + string(rune('0'+depth/1000)) + "000"
		b.Run(label+"/incremental", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				tr, err := newTree(rows)
				if err != nil {
					b.Fatal(err)
				}
				tr.PrepareOrder(sortOrder, nil, cmp)
				for _, id := range ids {
					if _, ok := tr.RequestChildren(id); !ok {
						b.Fatalf("RequestChildren(%s) failed", id)
					}
				}
				b.StartTimer()
				tr.PrepareOrder(sortOrder, nil, cmp)
			}
		})
		b.Run(label+"/full", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				tr, err := newTree(rows)
				if err != nil {
					b.Fatal(err)
				}
				tr.PrepareOrder(sortOrder, nil, cmp)
				for _, id := range ids {
					if _, ok := tr.RequestChildren(id); !ok {
						b.Fatalf("RequestChildren(%s) failed", id)
					}
				}
				tr.InvalidateOrder()
				b.StartTimer()
				tr.PrepareOrder(sortOrder, nil, cmp)
			}
		})
	}
}

func TestPrepareOrderReentrantInvalidateOrder(t *testing.T) {
	anchorChildren := make([]row, 20)
	for i := range anchorChildren {
		id := "z" + string(rune('a'+i))
		anchorChildren[i] = row{ID: id, Label: id}
	}
	baseRows := []row{
		{ID: "P1", Label: "P1", Children: []row{{ID: "a1", Label: "a1"}, {ID: "a2", Label: "a2"}}},
		{ID: "P2", Label: "P2", Children: []row{{ID: "b1", Label: "b1"}, {ID: "b2", Label: "b2"}}},
		{ID: "Z", Label: "Z", Children: anchorChildren},
	}
	sortOrder := SortOrder{Column: "name"}

	t.Run("single-dirty-parent", func(t *testing.T) {
		tr, err := newTree(baseRows)
		if err != nil {
			t.Fatal(err)
		}
		tr.PrepareOrder(sortOrder, nil, func(_, a, b string) int { return strings.Compare(a, b) })

		req, ok := tr.RequestChildren("P1")
		if !ok {
			t.Fatal("RequestChildren(P1) failed")
		}
		if err := receiveChildren(tr, req, []row{{ID: "a3", Label: "a3"}, {ID: "a1", Label: "a1"}}, nil); err != nil {
			t.Fatal(err)
		}

		invalidated := false
		tr.PrepareOrder(sortOrder, nil, func(_, a, b string) int {
			if !invalidated {
				invalidated = true
				tr.InvalidateOrder()
			}
			return strings.Compare(a, b)
		})

		if tr.OrderDirty(sortOrder) {
			t.Fatal("tree remained OrderDirty after PrepareOrder")
		}
		got := tr.ChildrenOrder(RowKey("P1"))
		want := []Key{RowKey("a1"), RowKey("a3")}
		if !slices.Equal(got, want) {
			t.Fatalf("P1 children = %v, want %v", got, want)
		}
		assertPublishedPlaces(t, tr)
	})

	t.Run("multi-dirty-parents", func(t *testing.T) {
		tr, err := newTree(baseRows)
		if err != nil {
			t.Fatal(err)
		}
		tr.PrepareOrder(sortOrder, nil, func(_, a, b string) int { return strings.Compare(a, b) })

		req1, ok := tr.RequestChildren("P1")
		if !ok {
			t.Fatal("RequestChildren(P1) failed")
		}
		req2, ok := tr.RequestChildren("P2")
		if !ok {
			t.Fatal("RequestChildren(P2) failed")
		}
		if err := receiveChildren(tr, req1, []row{{ID: "a3", Label: "a3"}, {ID: "a1", Label: "a1"}}, nil); err != nil {
			t.Fatal(err)
		}
		if err := receiveChildren(tr, req2, []row{{ID: "b3", Label: "b3"}, {ID: "b1", Label: "b1"}}, nil); err != nil {
			t.Fatal(err)
		}

		invalidated := false
		tr.PrepareOrder(sortOrder, nil, func(_, a, b string) int {
			if !invalidated {
				invalidated = true
				tr.InvalidateOrder()
			}
			return strings.Compare(a, b)
		})

		if got := tr.ChildrenOrder(RowKey("P1")); !slices.Equal(got, []Key{RowKey("a1"), RowKey("a3")}) {
			t.Fatalf("P1 children = %v, want [row:a1 row:a3]", got)
		}
		if got := tr.ChildrenOrder(RowKey("P2")); !slices.Equal(got, []Key{RowKey("b1"), RowKey("b3")}) {
			t.Fatalf("P2 children = %v, want [row:b1 row:b3]", got)
		}
		assertPublishedPlaces(t, tr)
	})

	t.Run("full-order-and-persistent-invalidation", func(t *testing.T) {
		tr, err := newTree(baseRows)
		if err != nil {
			t.Fatal(err)
		}
		flipped := false
		tr.PrepareOrder(sortOrder, nil, func(_, a, b string) int {
			if !flipped && ((a == "a1" && b == "a2") || (a == "a2" && b == "a1")) {
				flipped = true
				tr.InvalidateOrder()
				return strings.Compare(a, b)
			}
			if !flipped {
				return strings.Compare(a, b)
			}
			return strings.Compare(b, a)
		})
		if !flipped {
			t.Fatal("comparator never observed reentrant a1/a2 comparison")
		}
		if got := tr.ChildrenOrder(RowKey("P1")); !slices.Equal(got, []Key{RowKey("a2"), RowKey("a1")}) {
			t.Fatalf("full order after reentrant InvalidateOrder = %v, want [row:a2 row:a1]", got)
		}
		assertPublishedPlaces(t, tr)

		// Unconditional reentrant InvalidateOrder falls back cleanly to unsorted live snapshot.
		req, _ := tr.RequestChildren("P1")
		if err := receiveChildren(tr, req, []row{{ID: "a3", Label: "a3"}, {ID: "a1", Label: "a1"}}, nil); err != nil {
			t.Fatal(err)
		}
		tr.PrepareOrder(sortOrder, nil, func(_, a, b string) int {
			tr.InvalidateOrder()
			return strings.Compare(a, b)
		})
		if got := tr.ChildrenOrder(RowKey("P1")); !slices.Equal(got, []Key{RowKey("a3"), RowKey("a1")}) {
			t.Fatalf("fallback order = %v, want [row:a3 row:a1]", got)
		}
		assertPublishedPlaces(t, tr)
	})
}
