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

// referenceCheckOracle computes check states, counts, and ordered ID slices
// independently by traversing the raw tree structure from scratch.
func referenceCheckOracle(tr *Tree) (states map[string]CheckState, all CheckState, leaves []string, pending []string) {
	states = make(map[string]CheckState, len(tr.nodes))
	totalEligible := 0
	var walk func(id string) (eligible, checked int)
	walk = func(id string) (int, int) {
		n := tr.nodes[id]
		if n == nil {
			return 0, 0
		}
		if len(n.Children) == 0 {
			if n.Disabled {
				states[id] = n.Check
				return 0, 0
			}
			totalEligible++
			states[id] = n.Check
			if n.Check == CheckOn {
				if n.UnknownChildren {
					pending = append(pending, id)
				} else {
					leaves = append(leaves, id)
				}
				return 1, 1
			}
			return 1, 0
		}
		var e, c int
		for _, kid := range n.Children {
			ke, kc := walk(kid)
			e += ke
			c += kc
		}
		if n.Disabled {
			states[id] = CheckOff
			return 0, 0
		}
		states[id] = AggregateCheck(c, e)
		return e, c
	}
	for _, r := range tr.roots {
		walk(r)
	}
	all = AggregateCheck(len(leaves)+len(pending), totalEligible)
	return states, all, leaves, pending
}

func TestIncrementalDifferentialRandomized(t *testing.T) {
	rng := rand.New(rand.NewPCG(2026, 1225))
	idPool := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"}

	buildRandomForest := func(ids []string, allowUnloaded bool) []row {
		perm := append([]string(nil), ids...)
		rng.Shuffle(len(perm), func(i, j int) { perm[i], perm[j] = perm[j], perm[i] })
		count := 1 + rng.IntN(len(perm))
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
				if depth < 3 && len(rem) > 0 && rng.IntN(3) == 0 {
					take := 1 + rng.IntN(min(3, len(rem)))
					r.Children = makeLevel(rem[:take], depth+1)
					rem = rem[take:]
				} else if allowUnloaded && rng.IntN(4) == 0 {
					r.HasChildren = true
				}
				out = append(out, r)
			}
			return out
		}
		return makeLevel(chosen, 0)
	}

	tr, err := newTree(buildRandomForest(idPool, true))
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

	syncProjection := func(full bool, dirtyBranches []string) {
		orderWasDirty := tr.OrderDirty(activeSort)
		tr.PrepareOrder(activeSort, nil, cmpFn)
		if full || !vp.Valid() || (orderWasDirty && !tr.LastOrderIncremental()) {
			vp.Rebuild(tr, &open)
			return
		}
		for _, bid := range dirtyBranches {
			vp.ApplyBranch(tr, &open, bid)
		}
	}

	assertAllMatch := func(step int, op string) {
		t.Helper()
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

	for step := range 600 {
		var present []string
		for id := range tr.nodes {
			present = append(present, id)
		}
		slices.Sort(present)

		switch rng.IntN(9) {
		case 0, 1: // Toggle open/close (possibly 2 branches in one batch)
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

		case 2: // Check toggle
			id := present[rng.IntN(len(present))]
			tr.SetChecked(id, rng.IntN(2) == 0)
			assertAllMatch(step, "check")

		case 3: // SetAllChecked
			tr.SetAllChecked(rng.IntN(2) == 0)
			assertAllMatch(step, "check-all")

		case 4: // Sort change (none / id asc / id desc / branch-first)
			sorts := []SortOrder{
				{},
				{Column: "id"},
				{Column: "id", Descending: true},
				{Column: "branch"},
				{Column: "branch", Descending: true},
			}
			activeSort = sorts[rng.IntN(len(sorts))]
			syncProjection(true, nil)
			assertAllMatch(step, "sort")

		case 5: // RequestChildren
			id := present[rng.IntN(len(present))]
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

		case 6: // ReceiveChildren (success with subtree migration, empty, or error)
			if len(inFlight) == 0 {
				continue
			}
			idx := rng.IntN(len(inFlight))
			req := inFlight[idx]
			inFlight = append(inFlight[:idx], inFlight[idx+1:]...)
			if rng.IntN(3) == 0 {
				_ = receiveChildren(tr, req, nil, errors.New("net"))
				syncProjection(false, nil)
				assertAllMatch(step, "receive-err")
				continue
			}
			// Build a valid child reply reusing IDs not in any other branch.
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
				kids = buildRandomForest(freeIDs, true)
			}
			adopted, _ := tr.ReceiveChildren(req, rowSlice(kids), nil)
			if adopted {
				var nextOpen KeySet
				tr.PruneOpen(&open, &nextOpen, nil, false)
				open = nextOpen
				syncProjection(tr.OrderAllDirty(), []string{req.ID})
			} else {
				syncProjection(false, nil)
			}
			assertAllMatch(step, "receive-ok")

		case 7: // ReplaceRows (full snapshot with random disabled/structure/unloaded changes)
			nextRows := buildRandomForest(idPool, true)
			if err := tr.ReplaceRows(rowSlice(nextRows)); err != nil {
				t.Fatal(err)
			}
			inFlight = nil
			var nextOpen KeySet
			tr.PruneOpen(&open, &nextOpen, nil, false)
			open = nextOpen
			syncProjection(true, nil)
			assertAllMatch(step, "replace-rows")

		case 8: // Mixed toggle + out-of-sync ApplyBranch guard
			if len(inFlight) > 0 {
				req := inFlight[len(inFlight)-1]
				inFlight = inFlight[:len(inFlight)-1]
				id := present[rng.IntN(len(present))]
				if tr.Branch(id) {
					k := RowKey(id)
					if open.Has(k) {
						open.Remove(k)
					} else {
						open.Add(k)
					}
				}
				_ = receiveChildren(tr, req, nil, nil)
				var nextOpen KeySet
				tr.PruneOpen(&open, &nextOpen, nil, false)
				open = nextOpen
				syncProjection(true, nil)
				assertAllMatch(step, "mixed-batch")
			}
		}
	}
}
