package treetablecore_test

import (
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/treetablecore"
)

func TestCascadingThreeStateChecksAndDisabledExclusion(t *testing.T) {
	tr, err := treetablecore.New(sampleRows())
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
	if tr.CheckState("prod") != treetablecore.CheckOn ||
		tr.CheckState("api") != treetablecore.CheckMixed ||
		tr.CheckState("platform") != treetablecore.CheckMixed ||
		tr.AllCheckState() != treetablecore.CheckMixed {
		t.Fatal("partial check propagation failed")
	}

	// Checking remaining sibling turns ancestors On while skipping disabled sibling.
	tr.SetChecked("stage", true)
	if tr.CheckState("api") != treetablecore.CheckOn ||
		tr.CheckState("platform") != treetablecore.CheckOn ||
		tr.CheckState("locked") != treetablecore.CheckOff ||
		tr.AllCheckState() != treetablecore.CheckMixed {
		t.Fatal("full branch check failed with disabled sibling")
	}

	// SetAllChecked checks unloaded branches as pending and excludes disabled rows.
	if !tr.SetAllChecked(true) {
		t.Fatal("SetAllChecked(true) should report change")
	}
	if tr.SetAllChecked(true) {
		t.Fatal("redundant SetAllChecked(true) should be no-op")
	}
	if tr.AllCheckState() != treetablecore.CheckOn {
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
	err = receiveChildren(tr, req, []treetablecore.Row{
		{ID: "child-ok"},
		{ID: "child-disabled", Disabled: true},
		{ID: "child-pending", HasChildren: true},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if tr.CheckState("child-ok") != treetablecore.CheckOn ||
		tr.CheckState("child-disabled") != treetablecore.CheckOff ||
		tr.CheckState("child-pending") != treetablecore.CheckOn ||
		tr.CheckState("legacy") != treetablecore.CheckOn {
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
	if tr.CheckState("legacy") != treetablecore.CheckMixed {
		t.Fatal("expected legacy mixed")
	}
	tr.SetChecked("legacy", false)
	if tr.CheckState("child-pending") != treetablecore.CheckOff || tr.PendingBranchCount() != 0 {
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
	tr, err := treetablecore.New(sampleRows())
	if err != nil {
		t.Fatal(err)
	}
	tr.SetChecked("platform", true)
	rows := sampleRows()
	rows[0].Disabled = true
	if err := tr.ReplaceRows(treetablecore.RowSlice(rows)); err != nil {
		t.Fatal(err)
	}
	if tr.CanSelect("prod") || tr.CheckState("platform") != treetablecore.CheckOff ||
		tr.CheckState("prod") != treetablecore.CheckOn || tr.CheckedLeafCount() != 0 {
		t.Fatal("disabled ancestor did not suppress eligibility while retaining leaf check")
	}
	tr.SetAllChecked(false)
	if err := tr.ReplaceRows(treetablecore.RowSlice(sampleRows())); err != nil {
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
	tr, err := treetablecore.New(sampleRows())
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
