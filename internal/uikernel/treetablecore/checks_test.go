package treetablecore

import (
	"slices"
	"testing"
)

func TestCascadingThreeStateChecksAndDisabledExclusion(t *testing.T) {
	tr, err := newTree(sampleRows())
	if err != nil {
		t.Fatal(err)
	}
	if !tr.HasSelectableRows() {
		t.Fatal("expected selectable rows")
	}
	if tr.CanSelect("locked") || !tr.CanSelect("platform") || !tr.CanSelect("legacy") {
		t.Fatal("CanSelect mismatch")
	}
	if tr.SetChecked("locked", true) || tr.SetChecked("missing", true) {
		t.Fatal("disabled or unknown row should not change checks")
	}

	// Partial selection propagates Mixed to ancestors.
	if !tr.SetChecked("prod", true) {
		t.Fatal("checking prod should report change")
	}
	if tr.SetChecked("prod", true) {
		t.Fatal("rechecking prod should be no-op")
	}
	if tr.CheckState("prod") != CheckOn ||
		tr.CheckState("api") != CheckMixed ||
		tr.CheckState("platform") != CheckMixed ||
		tr.AllCheckState() != CheckMixed {
		t.Fatal("partial check propagation failed")
	}

	// Checking remaining sibling turns ancestors On while skipping disabled sibling.
	tr.SetChecked("stage", true)
	if tr.CheckState("api") != CheckOn ||
		tr.CheckState("platform") != CheckOn ||
		tr.CheckState("locked") != CheckOff ||
		tr.AllCheckState() != CheckMixed {
		t.Fatal("full branch check failed with disabled sibling")
	}

	// SetAllChecked checks unloaded branches as pending and excludes disabled rows.
	if !tr.SetAllChecked(true) {
		t.Fatal("SetAllChecked(true) should report change")
	}
	if tr.SetAllChecked(true) {
		t.Fatal("redundant SetAllChecked(true) should be no-op")
	}
	if tr.AllCheckState() != CheckOn {
		t.Fatal("AllCheckState should be CheckOn")
	}
	if got := tr.CheckedLeafIDs(); !slices.Equal(got, []string{"prod", "stage"}) || tr.CheckedLeafCount() != 2 {
		t.Fatalf("CheckedLeafIDs = %v", got)
	}
	if got := tr.PendingBranchIDs(); !slices.Equal(got, []string{"legacy"}) || tr.PendingBranchCount() != 1 {
		t.Fatalf("PendingBranchIDs = %v", got)
	}

	// Inherit check when pending branch resolves, skipping disabled arriving child.
	req, ok := tr.RequestChildren("legacy")
	if !ok {
		t.Fatal("could not request legacy")
	}
	err = receiveChildren(tr, req, []row{
		{ID: "child-ok"},
		{ID: "child-disabled", Disabled: true},
		{ID: "child-pending", HasChildren: true},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if tr.CheckState("child-ok") != CheckOn ||
		tr.CheckState("child-disabled") != CheckOff ||
		tr.CheckState("child-pending") != CheckOn ||
		tr.CheckState("legacy") != CheckOn {
		t.Fatal("inherited check on arriving children failed")
	}
	if got := tr.CheckedLeafIDs(); !slices.Equal(got, []string{"prod", "stage", "child-ok"}) {
		t.Fatalf("CheckedLeafIDs after resolve = %v", got)
	}
	if got := tr.PendingBranchIDs(); !slices.Equal(got, []string{"child-pending"}) {
		t.Fatalf("PendingBranchIDs after resolve = %v", got)
	}

	// Clearing a mixed parent clears all descendants.
	tr.SetChecked("child-ok", false)
	if tr.CheckState("legacy") != CheckMixed {
		t.Fatal("expected legacy mixed")
	}
	tr.SetChecked("legacy", false)
	if tr.CheckState("child-pending") != CheckOff || tr.PendingBranchCount() != 0 {
		t.Fatal("clearing mixed parent left pending child checked")
	}

	// Empty reply on checked pending branch converts it into a checked leaf.
	tr.SetChecked("child-pending", true)
	req2, _ := tr.RequestChildren("child-pending")
	if err := receiveChildren(tr, req2, nil, nil); err != nil {
		t.Fatal(err)
	}
	if tr.PendingBranchCount() != 0 || !slices.Contains(tr.CheckedLeafIDs(), "child-pending") {
		t.Fatal("empty reply did not convert pending branch to checked leaf")
	}
}

func TestDisabledAncestorRetainsDescendantCheckAcrossReplacement(t *testing.T) {
	tr, err := newTree(sampleRows())
	if err != nil {
		t.Fatal(err)
	}
	tr.SetChecked("platform", true)
	rows := sampleRows()
	rows[0].Disabled = true
	if err := tr.ReplaceRows(rowSlice(rows)); err != nil {
		t.Fatal(err)
	}
	if tr.CanSelect("prod") || tr.CheckState("platform") != CheckOff ||
		tr.CheckState("prod") != CheckOn || tr.CheckedLeafCount() != 0 {
		t.Fatal("disabled ancestor did not suppress eligibility while retaining leaf check")
	}
	tr.SetAllChecked(false)
	if err := tr.ReplaceRows(rowSlice(sampleRows())); err != nil {
		t.Fatal(err)
	}
	if got := tr.CheckedLeafIDs(); !slices.Equal(got, []string{"prod", "stage"}) {
		t.Fatalf("re-enabling ancestor lost retained checks: %v", got)
	}

	// Close freezes checks while keeping them readable.
	tr.Close()
	if tr.SetChecked("prod", false) || tr.SetAllChecked(false) || tr.CanSelect("prod") || tr.HasSelectableRows() {
		t.Fatal("closed tree allowed check mutations or reported selectable")
	}
	if got := tr.CheckedLeafIDs(); !slices.Equal(got, []string{"prod", "stage"}) {
		t.Fatalf("closed tree lost readable checks: %v", got)
	}
}

func TestCheckTogglesReuseStorageWithoutAllocations(t *testing.T) {
	tr, err := newTree(sampleRows())
	if err != nil {
		t.Fatal(err)
	}
	tr.SetAllChecked(true)
	tr.SetAllChecked(false)
	allocs := testing.AllocsPerRun(100, func() {
		tr.SetChecked("prod", true)
		tr.SetChecked("api", true)
		tr.SetChecked("api", false)
		tr.SetAllChecked(true)
		tr.SetAllChecked(false)
	})
	if allocs != 0 {
		t.Fatalf("toggling checks allocated %v times", allocs)
	}
}

func TestCloseDropsDirtyCheckIDCache(t *testing.T) {
	kids := make([]row, 256)
	for i := range kids {
		kids[i] = row{ID: string(rune('a'+i/26)) + string(rune('a'+i%26))}
	}
	tr, err := newTree([]row{
		{ID: "root", Children: kids},
		{ID: "pending", HasChildren: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	tr.SetAllChecked(true)
	if got := tr.CheckedLeafIDs(); len(got) != 256 {
		t.Fatalf("CheckedLeafIDs len = %d, want 256", len(got))
	}
	if got := tr.PendingBranchIDs(); len(got) != 1 {
		t.Fatalf("PendingBranchIDs len = %d, want 1", len(got))
	}
	tr.SetAllChecked(false)
	tr.Close()
	if cap(tr.leafIDs) != 0 || cap(tr.pendingIDs) != 0 {
		t.Fatalf("Close retained dirty check ID buffers: leafCap=%d pendingCap=%d", cap(tr.leafIDs), cap(tr.pendingIDs))
	}
	if got := tr.CheckedLeafIDs(); len(got) != 0 || tr.CheckedLeafCount() != 0 {
		t.Fatalf("post-close CheckedLeafIDs = %v (count=%d), want empty", got, tr.CheckedLeafCount())
	}
	if got := tr.PendingBranchIDs(); len(got) != 0 || tr.PendingBranchCount() != 0 {
		t.Fatalf("post-close PendingBranchIDs = %v (count=%d), want empty", got, tr.PendingBranchCount())
	}
	if cap(tr.leafIDs) != 0 || cap(tr.pendingIDs) != 0 {
		t.Fatalf("post-close empty ensure retained buffers: leafCap=%d pendingCap=%d", cap(tr.leafIDs), cap(tr.pendingIDs))
	}

	// Partial dirty selection before Close still reads accurately with trimmed capacity.
	tr2, err := newTree([]row{{ID: "root", Children: kids}})
	if err != nil {
		t.Fatal(err)
	}
	tr2.SetAllChecked(true)
	_ = tr2.CheckedLeafIDs()
	tr2.SetAllChecked(false)
	tr2.SetChecked(kids[0].ID, true)
	tr2.Close()
	if cap(tr2.leafIDs) != 0 {
		t.Fatalf("Close did not discard dirty leaf cache: cap=%d", cap(tr2.leafIDs))
	}
	if got := tr2.CheckedLeafIDs(); !slices.Equal(got, []string{kids[0].ID}) {
		t.Fatalf("post-close partial CheckedLeafIDs = %v, want [%s]", got, kids[0].ID)
	}
	if cap(tr2.leafIDs) > 4 {
		t.Fatalf("post-close partial rebuild over-allocated: cap=%d", cap(tr2.leafIDs))
	}
}
