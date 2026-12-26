package treetablecore

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func assertProjectionMatchesBruteForce(t *testing.T, tr *Tree, open *KeySet, vp *VisibleProjection, step string) {
	t.Helper()
	want := tr.appendVisibleKeys(nil, open)
	got := vp.Keys()
	if !slices.Equal(got, want) {
		t.Fatalf("%s: VisibleProjection.Keys() = %v, want %v", step, got, want)
	}
	for i, k := range want {
		if idx := vp.IndexOf(tr, k); idx != i {
			t.Fatalf("%s: IndexOf(%q) = %d, want %d (keys=%v)", step, k, idx, i, want)
		}
	}
	for id := range tr.nodes {
		rk := RowKey(id)
		wantIdx := tr.VisibleIndex(rk, open)
		if gotIdx := vp.IndexOf(tr, rk); gotIdx != wantIdx {
			t.Fatalf("%s: IndexOf(%q) = %d, want %d", step, rk, gotIdx, wantIdx)
		}
		nk := NoticeKey(id)
		wantNIdx := tr.VisibleIndex(nk, open)
		if gotNIdx := vp.IndexOf(tr, nk); gotNIdx != wantNIdx {
			t.Fatalf("%s: IndexOf(%q) = %d, want %d", step, nk, gotNIdx, wantNIdx)
		}
	}
}

func TestVisibleProjectionIncrementalMatchesReference(t *testing.T) {
	rows := []row{
		{
			ID: "r0", Label: "Root 0",
			Children: []row{
				{ID: "r0-a", Label: "Alpha", Children: []row{{ID: "r0-a1"}, {ID: "r0-a2"}}},
				{ID: "r0-b", Label: "Beta", HasChildren: true},
				{ID: "r0-c", Label: "Gamma"},
			},
		},
		{
			ID: "r1", Label: "Root 1",
			Children: []row{
				{ID: "r1-x", Label: "X", Children: []row{{ID: "r1-x1"}}},
				{ID: "r1-y", Label: "Y"},
			},
		},
		{ID: "r2", Label: "Root 2", HasChildren: true},
	}
	tr, err := newTree(rows)
	if err != nil {
		t.Fatal(err)
	}
	cmp := func(_, a, b string) int { return strings.Compare(tr.Label(a), tr.Label(b)) }
	tr.PrepareOrder(SortOrder{}, nil, cmp)

	var open KeySet
	var vp VisibleProjection
	vp.Rebuild(tr, &open)
	assertProjectionMatchesBruteForce(t, tr, &open, &vp, "initial")

	// Toggle hidden nested branch while parent is closed.
	open.Add(RowKey("r0-a"))
	if _, changed := vp.ApplyBranch(tr, &open, "r0-a"); changed {
		t.Fatal("toggling hidden branch should not change visible list")
	}
	assertProjectionMatchesBruteForce(t, tr, &open, &vp, "toggle-hidden")

	// Expanding parent reveals both r0-a and its already-open children.
	open.Add(RowKey("r0"))
	if _, changed := vp.ApplyBranch(tr, &open, "r0"); !changed {
		t.Fatal("expanding r0 should change visible list")
	}
	assertProjectionMatchesBruteForce(t, tr, &open, &vp, "expand-r0")

	// RequestChildren on loaded open branch appends notice incrementally.
	req, ok := tr.RequestChildren("r0-a")
	if !ok {
		t.Fatal("RequestChildren(r0-a) failed")
	}
	tr.PrepareOrder(SortOrder{}, nil, cmp)
	if !tr.LastOrderIncremental() {
		t.Fatal("RequestChildren should use incremental order update")
	}
	if _, changed := vp.ApplyBranch(tr, &open, "r0-a"); !changed {
		t.Fatal("RequestChildren on open loaded branch should append notice")
	}
	assertProjectionMatchesBruteForce(t, tr, &open, &vp, "request-r0-a")

	// Failed reply keeps notice in place with zero visible list change.
	if err := receiveChildren(tr, req, nil, errors.New("offline")); err != nil {
		t.Fatal(err)
	}
	tr.PrepareOrder(SortOrder{}, nil, cmp)
	if !tr.LastOrderIncremental() {
		t.Fatal("failed ReceiveChildren should use incremental order update")
	}
	if _, changed := vp.ApplyBranch(tr, &open, "r0-a"); changed {
		t.Fatal("LoadLoading -> LoadFailed should keep notice key unchanged")
	}
	assertProjectionMatchesBruteForce(t, tr, &open, &vp, "fail-r0-a")

	// Retry + succeed with new children updates incrementally and updates checks.
	tr.SetChecked("r0-a1", true)
	req2, ok := tr.RequestChildren("r0-a")
	if !ok {
		t.Fatal("retry RequestChildren(r0-a) failed")
	}
	tr.PrepareOrder(SortOrder{}, nil, cmp)
	vp.ApplyBranch(tr, &open, "r0-a")
	if err := receiveChildren(tr, req2, []row{{ID: "r0-a1"}, {ID: "r0-a3"}, {ID: "r0-a4"}}, nil); err != nil {
		t.Fatal(err)
	}
	tr.PrepareOrder(SortOrder{}, nil, cmp)
	vp.ApplyBranch(tr, &open, "r0-a")
	assertProjectionMatchesBruteForce(t, tr, &open, &vp, "receive-r0-a")
	if tr.CheckState("r0-a") != CheckMixed || tr.CheckedLeafCount() != 1 || !slices.Equal(tr.CheckedLeafIDs(), []string{"r0-a1"}) {
		t.Fatalf("incremental branch check mismatch: state=%v count=%d ids=%v",
			tr.CheckState("r0-a"), tr.CheckedLeafCount(), tr.CheckedLeafIDs())
	}

	// Empty reply on open unloaded branch removes notice and prunes open state.
	open.Add(RowKey("r2"))
	vp.ApplyBranch(tr, &open, "r2")
	assertProjectionMatchesBruteForce(t, tr, &open, &vp, "expand-r2")
	req3, ok := tr.RequestChildren("r2")
	if !ok {
		t.Fatal("RequestChildren(r2) failed")
	}
	if err := receiveChildren(tr, req3, nil, nil); err != nil {
		t.Fatal(err)
	}
	var pruned KeySet
	tr.PruneOpen(&open, &pruned, nil, false)
	open = pruned
	tr.PrepareOrder(SortOrder{}, nil, cmp)
	vp.ApplyBranch(tr, &open, "r2")
	assertProjectionMatchesBruteForce(t, tr, &open, &vp, "empty-reply-r2")

	// Randomized differential check across toggles, checks, and branch refreshes.
	rng := rand.New(rand.NewPCG(42, 99))
	branchIDs := []string{"r0", "r0-a", "r0-b", "r1", "r1-x"}
	for step := range 80 {
		id := branchIDs[rng.IntN(len(branchIDs))]
		switch rng.IntN(3) {
		case 0:
			if tr.Branch(id) {
				k := RowKey(id)
				if open.Has(k) {
					open.Remove(k)
				} else {
					open.Add(k)
				}
				vp.ApplyBranch(tr, &open, id)
			}
		case 1:
			tr.SetChecked(id, rng.IntN(2) == 0)
			// Verify counts match materialized slices.
			leaves := tr.CheckedLeafIDs()
			pending := tr.PendingBranchIDs()
			if len(leaves) != tr.CheckedLeafCount() || len(pending) != tr.PendingBranchCount() {
				t.Fatalf("step %d: check count mismatch leaves=%d/%d pending=%d/%d",
					step, len(leaves), tr.CheckedLeafCount(), len(pending), tr.PendingBranchCount())
			}
		case 2:
			if tr.Branch(id) && tr.LoadState(id) != LoadLoading {
				req, ok := tr.RequestChildren(id)
				if ok {
					tr.PrepareOrder(SortOrder{}, nil, cmp)
					vp.ApplyBranch(tr, &open, id)
					assertProjectionMatchesBruteForce(t, tr, &open, &vp, fmt.Sprintf("rand-%d-req-%s", step, id))
					_ = receiveChildren(tr, req, nil, errors.New("transient"))
					tr.PrepareOrder(SortOrder{}, nil, cmp)
					vp.ApplyBranch(tr, &open, id)
				}
			}
		}
		assertProjectionMatchesBruteForce(t, tr, &open, &vp, fmt.Sprintf("rand-%d", step))
	}
}

func TestVisibleProjectionFallbackIndexOver64OpenSiblings(t *testing.T) {
	roots := make([]row, 80)
	for i := range roots {
		roots[i] = row{
			ID:       fmt.Sprintf("b-%02d", i),
			Children: []row{{ID: fmt.Sprintf("c-%02d", i)}},
		}
	}
	tr, err := newTree(roots)
	if err != nil {
		t.Fatal(err)
	}
	tr.PrepareOrder(SortOrder{}, nil, nil)
	var open KeySet
	for i := range 70 {
		open.Add(RowKey(fmt.Sprintf("b-%02d", i)))
	}
	var vp VisibleProjection
	vp.Rebuild(tr, &open)
	assertProjectionMatchesBruteForce(t, tr, &open, &vp, "fallback-70-open")
}

func TestVisibleProjectionStampAndPreservePrefixesOnNoticeRefresh(t *testing.T) {
	rows := []row{
		{
			ID: "small", Label: "Small",
			Children: []row{{ID: "s0", Label: "S0"}, {ID: "s1", Label: "S1"}},
		},
		{ID: "other", Label: "Other"},
	}
	tr, err := newTree(rows)
	if err != nil {
		t.Fatal(err)
	}
	tr.PrepareOrder(SortOrder{}, nil, nil)

	var open KeySet
	open.Add(RowKey("small"))
	var vp VisibleProjection
	vp.Rebuild(tr, &open)

	// Stamp only mounted subset ("row:small", "row:s0", "row:s1"), leaving "row:other" unstamped.
	mounted := []Key{RowKey("small"), RowKey("s0"), RowKey("s1")}
	keys, stamped := vp.StampKeys(tr, "v1\x00", func(yield func(Key) bool) {
		for _, k := range mounted {
			if !yield(k) {
				return
			}
		}
	}, true)
	if !stamped {
		t.Fatal("expected StampKeys to report stamped=true")
	}
	wantStamped := []Key{"v1\x00row:small", "v1\x00row:s0", "v1\x00row:s1", "row:other"}
	if !slices.Equal(keys, wantStamped) {
		t.Fatalf("after StampKeys = %v, want %v", keys, wantStamped)
	}

	// RequestChildren appends notice:small; existing stamped siblings must keep
	// their v1 prefix so mounted rows are not spuriously remounted.
	req, ok := tr.RequestChildren("small")
	if !ok {
		t.Fatal("RequestChildren(small) failed")
	}
	tr.PrepareOrder(SortOrder{}, nil, nil)
	keys, changed := vp.ApplyBranch(tr, &open, "small")
	if !changed {
		t.Fatal("RequestChildren should change visible projection by adding notice")
	}
	wantWithNotice := []Key{"v1\x00row:small", "v1\x00row:s0", "v1\x00row:s1", "notice:small", "row:other"}
	if !slices.Equal(keys, wantWithNotice) {
		t.Fatalf("after RequestChildren ApplyBranch = %v, want %v", keys, wantWithNotice)
	}

	// Receiving updated children and stamping v2 updates mounted keys cleanly.
	if err := receiveChildren(tr, req, []row{{ID: "s0", Label: "S0 new"}, {ID: "s1", Label: "S1 new"}}, nil); err != nil {
		t.Fatal(err)
	}
	tr.PrepareOrder(SortOrder{}, nil, nil)
	keys, changed = vp.ApplyBranch(tr, &open, "small")
	if !changed {
		t.Fatal("ReceiveChildren should remove notice")
	}
	keys, stamped = vp.StampKeys(tr, "v2\x00", func(yield func(Key) bool) {
		for _, k := range mounted {
			if !yield(k) {
				return
			}
		}
	}, false)
	if !stamped {
		t.Fatal("expected v2 StampKeys to report stamped=true")
	}
	wantV2 := []Key{"v2\x00row:small", "v2\x00row:s0", "v2\x00row:s1", "row:other"}
	if !slices.Equal(keys, wantV2) {
		t.Fatalf("after v2 StampKeys = %v, want %v", keys, wantV2)
	}
}

func TestLoadingToFailedSkipsOrderWorkWhenUnsorted(t *testing.T) {
	kids := make([]row, 2000)
	for i := range kids {
		kids[i] = row{ID: fmt.Sprintf("k-%04d", i), Label: fmt.Sprintf("K %04d", i)}
	}
	tr, err := newTree([]row{{ID: "root", Label: "Root", Children: kids}})
	if err != nil {
		t.Fatal(err)
	}
	tr.PrepareOrder(SortOrder{}, nil, nil)
	var open KeySet
	open.Add(RowKey("root"))
	var vp VisibleProjection
	vp.Rebuild(tr, &open)

	req, ok := tr.RequestChildren("root")
	if !ok {
		t.Fatal("RequestChildren(root) failed")
	}
	tr.PrepareOrder(SortOrder{}, nil, nil)
	vp.ApplyBranch(tr, &open, "root")
	genBefore := tr.Generation()

	if err := receiveChildren(tr, req, nil, errors.New("offline")); err != nil {
		t.Fatal(err)
	}
	if changed := tr.PrepareOrder(SortOrder{}, nil, nil); changed {
		t.Fatal("Loading->Failed unsorted PrepareOrder should report changed=false")
	}
	if !tr.LastOrderIncremental() {
		t.Fatal("Loading->Failed unsorted PrepareOrder should stay incremental")
	}
	if tr.Generation() != genBefore {
		t.Fatalf("Loading->Failed incremented Generation: %d -> %d", genBefore, tr.Generation())
	}

	// Retry (Failed->Loading) and repeated Loading->Failed must also take the O(1)
	// notice-content path with zero allocations in PrepareOrder.
	offlineErr := errors.New("offline")
	allocs := testing.AllocsPerRun(50, func() {
		r, ok := tr.RequestChildren("root")
		if !ok {
			t.Fatal("retry RequestChildren failed")
		}
		if tr.PrepareOrder(SortOrder{}, nil, nil) {
			t.Fatal("Failed->Loading should not change order")
		}
		if err := receiveChildren(tr, r, nil, offlineErr); err != nil {
			t.Fatal(err)
		}
		if tr.PrepareOrder(SortOrder{}, nil, nil) {
			t.Fatal("Loading->Failed should not change order")
		}
	})
	if allocs > 0 {
		t.Fatalf("notice-content cycle allocated %.1f times/op, want 0", allocs)
	}
	assertProjectionMatchesBruteForce(t, tr, &open, &vp, "after-notice-content-cycle")
}

func referenceTriState(hasChecked, hasUnchecked bool) CheckState {
	switch {
	case !hasChecked:
		return CheckOff
	case !hasUnchecked:
		return CheckOn
	default:
		return CheckMixed
	}
}

// referenceCheckOracle computes check states, counts, and ordered ID slices
// independently by traversing the raw tree structure from scratch.
func referenceCheckOracle(tr *Tree) (states map[string]CheckState, all CheckState, leaves []string, pending []string) {
	states = make(map[string]CheckState, len(tr.nodes))
	var rootChecked, rootUnchecked bool
	var walk func(id string) (hasChecked, hasUnchecked bool)
	walk = func(id string) (bool, bool) {
		n := tr.nodes[id]
		if n == nil {
			return false, false
		}
		if len(n.Children) == 0 {
			if n.Disabled {
				states[id] = n.Check
				return false, false
			}
			states[id] = n.Check
			if n.Check == CheckOn {
				if n.UnknownChildren {
					pending = append(pending, id)
				} else {
					leaves = append(leaves, id)
				}
				return true, false
			}
			return false, true
		}
		var hc, hu bool
		for _, kid := range n.Children {
			khc, khu := walk(kid)
			hc = hc || khc
			hu = hu || khu
		}
		if n.Disabled {
			states[id] = CheckOff
			return false, false
		}
		states[id] = referenceTriState(hc, hu)
		return hc, hu
	}
	for _, r := range tr.roots {
		rhc, rhu := walk(r)
		rootChecked = rootChecked || rhc
		rootUnchecked = rootUnchecked || rhu
	}
	all = referenceTriState(rootChecked, rootUnchecked)
	return states, all, leaves, pending
}

// independentVisibleKeys computes the expected visible preorder keys directly
// from tr.roots, tr.nodes, open, sortOrder, and cmp without reading tr.order or
// tr.rootOrder.
func independentVisibleKeys(tr *Tree, open Set, sortOrder SortOrder, cmp func(col, a, b string) int) []Key {
	sortIDs := func(ids []string) []string {
		cp := append([]string(nil), ids...)
		if sortOrder.Column != "" && cmp != nil && len(cp) > 1 {
			slices.SortStableFunc(cp, func(a, b string) int {
				n := cmp(sortOrder.Column, a, b)
				if sortOrder.Descending {
					return -n
				}
				return n
			})
		}
		return cp
	}
	var out []Key
	var walk func(ids []string)
	walk = func(ids []string) {
		for _, id := range sortIDs(ids) {
			rk := RowKey(id)
			out = append(out, rk)
			if open != nil && open.Has(rk) {
				if n := tr.nodes[id]; n != nil {
					walk(n.Children)
					if n.Status != LoadReady {
						out = append(out, NoticeKey(id))
					}
				}
			}
		}
	}
	walk(tr.roots)
	return out
}

func TestVisibleProjectionIncrementalReceiveOnExpandedSmallBranch(t *testing.T) {
	anchorKids := make([]row, 20)
	for i := range anchorKids {
		anchorKids[i] = row{ID: fmt.Sprintf("z-%02d", i), Label: fmt.Sprintf("Z%02d", i)}
	}
	for _, tc := range []struct {
		name string
		sort SortOrder
		cmp  func(string, string, string) int
	}{
		{name: "unsorted"},
		{name: "fixed-custom-sort", sort: SortOrder{Column: "id"}, cmp: func(_, a, b string) int { return strings.Compare(a, b) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tr, err := newTree([]row{
				{ID: "small", Label: "Small", Children: []row{{ID: "s1", Label: "S1"}, {ID: "s2", Label: "S2"}}},
				{ID: "z-big", Label: "Big", Children: anchorKids},
			})
			if err != nil {
				t.Fatal(err)
			}
			tr.PrepareOrder(tc.sort, nil, tc.cmp)
			var open KeySet
			open.Add(RowKey("small"))
			open.Add(RowKey("z-big"))
			var vp VisibleProjection
			vp.Rebuild(tr, &open)

			req, ok := tr.RequestChildren("small")
			if !ok {
				t.Fatal("RequestChildren(small) failed")
			}
			tr.PrepareOrder(tc.sort, nil, tc.cmp)
			if !tr.LastOrderIncremental() {
				t.Fatalf("%s: RequestChildren fell back to full sort", tc.name)
			}
			vp.ApplyBranch(tr, &open, "small")

			if err := receiveChildren(tr, req, []row{{ID: "s3", Label: "S3"}, {ID: "s1", Label: "S1"}}, nil); err != nil {
				t.Fatal(err)
			}
			if tr.OrderAllDirty() {
				t.Fatalf("%s: small ReceiveChildren marked entire tree dirty", tc.name)
			}
			tr.PrepareOrder(tc.sort, nil, tc.cmp)
			if !tr.LastOrderIncremental() {
				t.Fatalf("%s: small ReceiveChildren fell back to full sort", tc.name)
			}
			vp.ApplyBranch(tr, &open, "small")

			want := independentVisibleKeys(tr, &open, tc.sort, tc.cmp)
			if got := vp.Keys(); !slices.Equal(got, want) {
				t.Fatalf("%s: incremental splice mismatch\ngot:  %v\nwant: %v", tc.name, got, want)
			}
			assertProjectionMatchesBruteForce(t, tr, &open, &vp, tc.name)
		})
	}
}

func TestVisibleProjectionApplyBranchOutOfBoundsRebuildsSafely(t *testing.T) {
	tr, err := newTree([]row{
		{ID: "p", Label: "P", Children: []row{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}},
		{ID: "q", Label: "Q"},
	})
	if err != nil {
		t.Fatal(err)
	}
	tr.PrepareOrder(SortOrder{}, nil, nil)
	var open KeySet
	open.Add(RowKey("p"))
	var vp VisibleProjection
	vp.Rebuild(tr, &open)

	// Corrupt visDesc[p] beyond len(old)-(idx+1) to directly exercise the
	// defensive deletion-span rebuild guard in ApplyBranch.
	vp.visDesc["p"] = 99
	keys, changed := vp.ApplyBranch(tr, &open, "p")
	if !changed {
		t.Fatal("out-of-bounds ApplyBranch should trigger defensive rebuild")
	}
	want := independentVisibleKeys(tr, &open, SortOrder{}, nil)
	if !slices.Equal(keys, want) {
		t.Fatalf("after defensive rebuild = %v, want %v", keys, want)
	}
	assertProjectionMatchesBruteForce(t, tr, &open, &vp, "defensive-rebuild")
}

func TestVisibleProjectionMultiBranchApplyPreservesPreviousSlice(t *testing.T) {
	tr, err := newTree([]row{
		{ID: "A", Label: "A", Children: []row{{ID: "a", Label: "a"}}},
		{ID: "B", Label: "B", Children: []row{{ID: "b", Label: "b"}}},
		{ID: "C", Label: "C", Children: []row{{ID: "c", Label: "c"}}},
		{ID: "D", Label: "D", Children: []row{{ID: "d", Label: "d"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	tr.PrepareOrder(SortOrder{}, nil, nil)
	var open KeySet
	for _, id := range []string{"A", "B", "C", "D"} {
		open.Add(RowKey(id))
	}

	var vp VisibleProjection
	prev := vp.Rebuild(tr, &open)
	wantPrev := []Key{"row:A", "row:a", "row:B", "row:b", "row:C", "row:c", "row:D", "row:d"}
	if !slices.Equal(prev, wantPrev) {
		t.Fatalf("initial Rebuild = %v, want %v", prev, wantPrev)
	}

	// Collapse four branches via consecutive ApplyBranch calls in one batch:
	// the previously published slice must remain untouched throughout.
	open.Clear()
	var next []Key
	for _, id := range []string{"A", "B", "C", "D"} {
		next, _ = vp.ApplyBranch(tr, &open, id)
	}
	if !slices.Equal(prev, wantPrev) {
		t.Fatalf("batch ApplyBranch clobbered previously published slice after Rebuild: got %v, want %v", prev, wantPrev)
	}
	wantNext := []Key{"row:A", "row:B", "row:C", "row:D"}
	if !slices.Equal(next, wantNext) {
		t.Fatalf("batch ApplyBranch result = %v, want %v", next, wantNext)
	}
	assertProjectionMatchesBruteForce(t, tr, &open, &vp, "multi-branch-collapse")

	// Next publish cycle: pin via Keys() (as callers do before batch loops) and
	// expand multiple branches back-to-back; the previous snapshot stays intact.
	prev2 := vp.Keys()
	for _, id := range []string{"A", "B", "C"} {
		open.Add(RowKey(id))
	}
	for _, id := range []string{"A", "B", "C"} {
		next, _ = vp.ApplyBranch(tr, &open, id)
	}
	if !slices.Equal(prev2, wantNext) {
		t.Fatalf("batch ApplyBranch clobbered previously published slice after Keys: got %v, want %v", prev2, wantNext)
	}
	wantNext2 := []Key{"row:A", "row:a", "row:B", "row:b", "row:C", "row:c", "row:D"}
	if !slices.Equal(next, wantNext2) {
		t.Fatalf("batch ApplyBranch expand result = %v, want %v", next, wantNext2)
	}
	assertProjectionMatchesBruteForce(t, tr, &open, &vp, "multi-branch-expand")

	// Changed -> unchanged -> changed in one batch: collapsing A hides nested
	// open child a, so ApplyBranch(a) is a no-op and must not advance the pin
	// before ApplyBranch(B) writes its next buffer.
	nested, err := newTree([]row{
		{ID: "A", Label: "A", Children: []row{
			{ID: "a", Label: "a", Children: []row{{ID: "a1", Label: "a1"}}},
		}},
		{ID: "B", Label: "B", Children: []row{{ID: "b1", Label: "b1"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	nested.PrepareOrder(SortOrder{}, nil, nil)
	var nestedOpen KeySet
	nestedOpen.Add(RowKey("A"))
	nestedOpen.Add(RowKey("a"))
	nestedOpen.Add(RowKey("B"))

	var nvp VisibleProjection
	prevNested := nvp.Rebuild(nested, &nestedOpen)
	wantPrevNested := []Key{"row:A", "row:a", "row:a1", "row:B", "row:b1"}
	if !slices.Equal(prevNested, wantPrevNested) {
		t.Fatalf("nested Rebuild = %v, want %v", prevNested, wantPrevNested)
	}
	nestedOpen.Clear()
	if _, ch := nvp.ApplyBranch(nested, &nestedOpen, "A"); !ch {
		t.Fatal("ApplyBranch(A) should report changed=true")
	}
	if _, ch := nvp.ApplyBranch(nested, &nestedOpen, "a"); ch {
		t.Fatal("ApplyBranch(a) hidden under collapsed A should report changed=false")
	}
	gotNested, ch := nvp.ApplyBranch(nested, &nestedOpen, "B")
	if !ch {
		t.Fatal("ApplyBranch(B) should report changed=true")
	}
	if !slices.Equal(prevNested, wantPrevNested) {
		t.Fatalf("changed->unchanged->changed batch clobbered previous slice: got %v, want %v", prevNested, wantPrevNested)
	}
	wantNested := []Key{"row:A", "row:B"}
	if !slices.Equal(gotNested, wantNested) {
		t.Fatalf("changed->unchanged->changed result = %v, want %v", gotNested, wantNested)
	}
	assertProjectionMatchesBruteForce(t, nested, &nestedOpen, &nvp, "changed-unchanged-changed")

	// Also verify internal fallback rebuild inside ApplyBranch and copying
	// StampKeys preserve the previously pinned slice.
	prevFallback := nvp.Keys()
	wantPrevFallback := slices.Clone(prevFallback)
	nestedOpen.Add(RowKey("A"))
	if _, ch := nvp.ApplyBranch(nested, &nestedOpen, "A"); !ch {
		t.Fatal("ApplyBranch(A) expand should change")
	}
	// Trigger defensive internal rebuild via empty branch ID; prevFallback must stay intact.
	if _, ch := nvp.ApplyBranch(nested, &nestedOpen, ""); !ch {
		t.Fatal("ApplyBranch(\"\") should trigger fallback rebuild")
	}
	if !slices.Equal(prevFallback, wantPrevFallback) {
		t.Fatalf("internal fallback rebuild clobbered pinned slice: got %v, want %v", prevFallback, wantPrevFallback)
	}
	// StampKeys with needsCopy=true after ApplyBranch must preserve prevFallback too.
	if _, stamped := nvp.StampKeys(nested, "v1\x00", func(yield func(Key) bool) { yield(RowKey("A")) }, true); !stamped {
		t.Fatal("StampKeys should stamp row:A")
	}
	if !slices.Equal(prevFallback, wantPrevFallback) {
		t.Fatalf("StampKeys copy clobbered pinned slice: got %v, want %v", prevFallback, wantPrevFallback)
	}

	// Also verify zero-eligible tri-state oracle parity (all rows disabled).
	disabledTree, err := newTree([]row{
		{ID: "d", Disabled: true, Children: []row{{ID: "d1", Disabled: true}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	wantStates, wantAll, wantLeaves, wantPending := referenceCheckOracle(disabledTree)
	if disabledTree.AllCheckState() != wantAll || wantAll != CheckOff ||
		disabledTree.CheckState("d") != wantStates["d"] || len(wantLeaves) != 0 || len(wantPending) != 0 {
		t.Fatalf("zero-eligible check mismatch: all=%v state=%v", disabledTree.AllCheckState(), disabledTree.CheckState("d"))
	}
}

func TestIncrementalDifferentialRandomized(t *testing.T) {
	rng := rand.New(rand.NewPCG(2026, 1225))
	idPool := []string{"a", "b", "c", "d", "e", "f", "g", "h"}

	makeAnchor := func() row {
		kids := make([]row, 16)
		for i := range kids {
			id := fmt.Sprintf("z-%02d", i)
			kids[i] = row{ID: id, Label: "Z-" + id}
		}
		return row{ID: "z-anchor", Label: "Anchor", Children: kids}
	}

	buildRandomForest := func(ids []string, allowUnloaded, withAnchor bool) []row {
		perm := append([]string(nil), ids...)
		rng.Shuffle(len(perm), func(i, j int) { perm[i], perm[j] = perm[j], perm[i] })
		count := 2 + rng.IntN(max(1, len(perm)-1))
		if count > len(perm) {
			count = len(perm)
		}
		chosen := perm[:count]
		var makeLevel func(rem []string, depth int) []row
		makeLevel = func(rem []string, depth int) []row {
			var out []row
			for len(rem) > 0 {
				id := rem[0]
				rem = rem[1:]
				r := row{
					ID:       id,
					Label:    "L-" + id,
					Disabled: rng.IntN(6) == 0,
				}
				if depth < 3 && len(rem) > 0 && rng.IntN(2) == 0 {
					take := 1 + rng.IntN(min(3, len(rem)))
					r.Children = makeLevel(rem[:take], depth+1)
					rem = rem[take:]
				} else if allowUnloaded && rng.IntN(3) == 0 {
					r.HasChildren = true
				}
				out = append(out, r)
			}
			return out
		}
		out := makeLevel(chosen, 0)
		if withAnchor {
			out = append(out, makeAnchor())
		}
		return out
	}

	tr, err := newTree(buildRandomForest(idPool, true, true))
	if err != nil {
		t.Fatal(err)
	}
	var open KeySet
	var vp VisibleProjection
	var activeSort SortOrder

	cmpFn := func(col, a, b string) int {
		if col == "branch" {
			ab, bb := tr.Branch(a), tr.Branch(b)
			if ab != bb {
				if ab {
					return -1
				}
				return 1
			}
		}
		return strings.Compare(a, b)
	}

	tr.PrepareOrder(activeSort, nil, cmpFn)
	vp.Rebuild(tr, &open)

	var inFlight []Request
	var (
		incrementalReceiveHits int
		noticeFailHits         int
		mixedBatchHits         int
		customSortHits         int
		replaceHits            int
	)

	syncProjection := func(full bool, dirtyBranches []string) {
		orderWasDirty := tr.OrderDirty(activeSort)
		orderChanged := tr.PrepareOrder(activeSort, nil, cmpFn)
		if full || !vp.Valid() || (orderWasDirty && orderChanged && !tr.LastOrderIncremental()) {
			vp.Rebuild(tr, &open)
			return
		}
		for _, bid := range dirtyBranches {
			vp.ApplyBranch(tr, &open, bid)
		}
	}

	assertAllMatch := func(step int, op string) {
		t.Helper()
		wantKeys := independentVisibleKeys(tr, &open, activeSort, cmpFn)
		if got := vp.Keys(); !slices.Equal(got, wantKeys) {
			t.Fatalf("step %d (%s): VisibleProjection.Keys() != independent oracle\ngot:  %v\nwant: %v", step, op, got, wantKeys)
		}
		assertProjectionMatchesBruteForce(t, tr, &open, &vp, fmt.Sprintf("step=%d(%s)", step, op))
		wantStates, wantAll, wantLeaves, wantPending := referenceCheckOracle(tr)
		if tr.AllCheckState() != wantAll {
			t.Fatalf("step %d (%s): AllCheckState=%v, want %v", step, op, tr.AllCheckState(), wantAll)
		}
		if tr.CheckedLeafCount() != len(wantLeaves) {
			t.Fatalf("step %d (%s): CheckedLeafCount=%d, want %d", step, op, tr.CheckedLeafCount(), len(wantLeaves))
		}
		if tr.PendingBranchCount() != len(wantPending) {
			t.Fatalf("step %d (%s): PendingBranchCount=%d, want %d", step, op, tr.PendingBranchCount(), len(wantPending))
		}
		if !slices.Equal(tr.CheckedLeafIDs(), wantLeaves) {
			t.Fatalf("step %d (%s): CheckedLeafIDs=%v, want %v", step, op, tr.CheckedLeafIDs(), wantLeaves)
		}
		if !slices.Equal(tr.PendingBranchIDs(), wantPending) {
			t.Fatalf("step %d (%s): PendingBranchIDs=%v, want %v", step, op, tr.PendingBranchIDs(), wantPending)
		}
		for id, want := range wantStates {
			if got := tr.CheckState(id); got != want {
				t.Fatalf("step %d (%s): CheckState(%q)=%v, want %v", step, op, id, got, want)
			}
		}
	}

	for step := range 800 {
		var present []string
		for id := range tr.nodes {
			if !strings.HasPrefix(id, "z-") {
				present = append(present, id)
			}
		}
		slices.Sort(present)
		if len(present) == 0 {
			continue
		}

		switch rng.IntN(12) {
		case 0: // Toggle open/close (possibly 2 branches in one batch)
			var dirty []string
			for range 1 + rng.IntN(2) {
				id := present[rng.IntN(len(present))]
				if !tr.Branch(id) {
					continue
				}
				k := RowKey(id)
				if open.Has(k) {
					open.Remove(k)
				} else {
					open.Add(k)
				}
				dirty = append(dirty, id)
			}
			syncProjection(false, dirty)
			assertAllMatch(step, "toggle")

		case 1: // Check toggle
			id := present[rng.IntN(len(present))]
			tr.SetChecked(id, rng.IntN(2) == 0)
			assertAllMatch(step, "check")

		case 2: // SetAllChecked
			tr.SetAllChecked(rng.IntN(2) == 0)
			assertAllMatch(step, "check-all")

		case 3: // Sort change (none / id asc / id desc / branch-first)
			sorts := []SortOrder{
				{},
				{},
				{Column: "id"},
				{Column: "id", Descending: true},
				{Column: "branch"},
				{Column: "branch", Descending: true},
			}
			activeSort = sorts[rng.IntN(len(sorts))]
			if activeSort.Column != "" {
				customSortHits++
			}
			syncProjection(false, nil)
			assertAllMatch(step, "sort")

		case 4, 5, 6: // RequestChildren on an eligible non-loading branch
			var branches []string
			for _, id := range present {
				if tr.Branch(id) && tr.LoadState(id) != LoadLoading {
					branches = append(branches, id)
				}
			}
			if len(branches) == 0 {
				continue
			}
			id := branches[rng.IntN(len(branches))]
			open.Add(RowKey(id))
			syncProjection(false, []string{id})
			hadNotice := tr.LoadState(id) != LoadReady
			if req, ok := tr.RequestChildren(id); ok {
				inFlight = append(inFlight, req)
				if hadNotice {
					syncProjection(false, nil)
				} else {
					syncProjection(false, []string{id})
				}
			}
			assertAllMatch(step, "request")

		case 7, 8, 9: // ReceiveChildren (incremental small-branch success, empty, or error)
			if len(inFlight) == 0 {
				continue
			}
			idx := rng.IntN(len(inFlight))
			req := inFlight[idx]
			inFlight = append(inFlight[:idx], inFlight[idx+1:]...)
			if rng.IntN(4) == 0 {
				_ = receiveChildren(tr, req, nil, errors.New("net"))
				syncProjection(false, nil)
				noticeFailHits++
				assertAllMatch(step, "receive-err")
				continue
			}
			var freeIDs []string
			if n := tr.Node(req.ID); n != nil {
				inSubtree := map[string]bool{}
				var collect func(ids []string)
				collect = func(ids []string) {
					for _, cid := range ids {
						inSubtree[cid] = true
						if cn := tr.Node(cid); cn != nil {
							collect(cn.Children)
						}
					}
				}
				collect(n.Children)
				for _, id := range idPool {
					if tr.Node(id) == nil || inSubtree[id] {
						freeIDs = append(freeIDs, id)
					}
				}
			}
			var kids []row
			if len(freeIDs) > 0 && rng.IntN(4) != 0 {
				kids = buildRandomForest(freeIDs, true, false)
			}
			adopted, _ := tr.ReceiveChildren(req, rowSlice(kids), nil)
			if adopted {
				var nextOpen KeySet
				tr.PruneOpen(&open, &nextOpen, nil, false)
				open = nextOpen
				wasIncremental := !tr.OrderAllDirty()
				syncProjection(tr.OrderAllDirty(), []string{req.ID})
				if wasIncremental && tr.LastOrderIncremental() {
					incrementalReceiveHits++
				}
			} else {
				syncProjection(false, nil)
			}
			assertAllMatch(step, "receive-ok")

		case 10: // ReplaceRows
			nextRows := buildRandomForest(idPool, true, true)
			if err := tr.ReplaceRows(rowSlice(nextRows)); err != nil {
				t.Fatal(err)
			}
			inFlight = nil
			var nextOpen KeySet
			tr.PruneOpen(&open, &nextOpen, nil, false)
			open = nextOpen
			syncProjection(true, nil)
			replaceHits++
			assertAllMatch(step, "replace-rows")

		case 11: // Mixed toggle + ReceiveChildren in the same batch (both orders)
			if len(inFlight) == 0 {
				var branches []string
				for _, id := range present {
					if tr.Branch(id) && tr.LoadState(id) != LoadLoading {
						branches = append(branches, id)
					}
				}
				if len(branches) > 0 {
					id := branches[rng.IntN(len(branches))]
					if req, ok := tr.RequestChildren(id); ok {
						inFlight = append(inFlight, req)
						syncProjection(false, []string{id})
					}
				}
			}
			if len(inFlight) == 0 {
				continue
			}
			req := inFlight[len(inFlight)-1]
			inFlight = inFlight[:len(inFlight)-1]
			toggleID := present[rng.IntN(len(present))]
			toggle := func() {
				if tr.Branch(toggleID) {
					k := RowKey(toggleID)
					if open.Has(k) {
						open.Remove(k)
					} else {
						open.Add(k)
					}
				}
			}
			if rng.IntN(2) == 0 {
				toggle()
				_ = receiveChildren(tr, req, nil, nil)
			} else {
				_ = receiveChildren(tr, req, nil, nil)
				toggle()
			}
			var nextOpen KeySet
			tr.PruneOpen(&open, &nextOpen, nil, false)
			open = nextOpen
			// Different branch toggle + structural update falls back to full rebuild.
			syncProjection(toggleID != req.ID || tr.OrderAllDirty(), []string{req.ID})
			mixedBatchHits++
			assertAllMatch(step, "mixed-batch")
		}
	}

	if incrementalReceiveHits < 20 || noticeFailHits < 10 || mixedBatchHits < 10 || customSortHits < 10 || replaceHits < 10 {
		t.Fatalf("core differential coverage too shallow: incReceive=%d noticeFail=%d mixed=%d customSort=%d replace=%d",
			incrementalReceiveHits, noticeFailHits, mixedBatchHits, customSortHits, replaceHits)
	}
}
