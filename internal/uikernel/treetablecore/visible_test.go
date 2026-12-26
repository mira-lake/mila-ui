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
