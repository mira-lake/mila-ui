package treetable_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableUnchangedChecksDoNotAllocate(t *testing.T) {
	s := treeState(t)
	for _, on := range []bool{false, true} {
		s.SetAllChecked(on)
		allocs := testing.AllocsPerRun(100, func() {
			s.SetChecked("absent", on)
			s.SetChecked("locked", on)
			s.SetChecked("prod", on)
			s.SetAllChecked(on)
		})
		if allocs != 0 {
			t.Errorf("unchanged checks with on=%t allocated %v times", on, allocs)
		}
	}
}

func TestTreeTableMixedSubtreeUpdatesKnownAndUnknownChildren(t *testing.T) {
	s, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
		{ID: "group", Children: []treetable.TreeTableRow{
			{ID: "empty", HasChildren: true, Children: []treetable.TreeTableRow{}},
			{ID: "pending", HasChildren: true},
		}},
		{ID: "other"},
	})
	if err != nil {
		t.Fatal(err)
	}
	s.SetChecked("empty", true)
	if s.CheckState("group") != ui.CheckMixed {
		t.Fatal("checking the known leaf should leave its parent mixed")
	}
	s.SetChecked("group", false)
	if s.CheckState("empty") != ui.CheckOff || s.AllCheckState() != ui.CheckOff {
		t.Fatal("clearing a mixed parent left a child checked")
	}

	s.SetAllChecked(true)
	req, ok := s.RequestChildren("pending")
	if !ok {
		t.Fatal("could not request the unknown children")
	}
	s.SetChecked("pending", false)
	s.SetChecked("group", true)
	if got := s.PendingBranchIDs(); !slices.Equal(got, []string{"pending"}) {
		t.Fatalf("pending checks after rechecking the parent = %v", got)
	}
	if got := s.CheckedLeafIDs(); !slices.Equal(got, []string{"empty", "other"}) {
		t.Fatalf("known checks before reply = %v", got)
	}
	if err := s.ReceiveChildren(req, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got := s.CheckedLeafIDs(); !slices.Equal(got, []string{"empty", "pending", "other"}) {
		t.Errorf("known checks after empty reply = %v", got)
	}
	if s.PendingBranchCount() != 0 || s.AllCheckState() != ui.CheckOn {
		t.Error("empty reply did not reconcile the pending and aggregate checks")
	}
}

func TestTreeTableDisabledAncestorRetainsLeafCheckAcrossReplacement(t *testing.T) {
	s := treeState(t)
	s.SetChecked("prod", true)
	rows := sampleTreeRows()
	rows[0].Disabled = true
	if err := s.ReplaceRows(rows); err != nil {
		t.Fatal(err)
	}
	s.SetChecked("prod", false)
	s.SetAllChecked(false)
	if s.CanSelect("prod") || s.CheckedLeafCount() != 0 || s.AllCheckState() != ui.CheckOff {
		t.Fatal("disabled descendant participated in selection")
	}
	if err := s.ReplaceRows(sampleTreeRows()); err != nil {
		t.Fatal(err)
	}
	if got := s.CheckedLeafIDs(); !slices.Equal(got, []string{"prod"}) {
		t.Errorf("checked leaves after enabling the ancestor = %v", got)
	}
}

func TestTreeTableClosedChecksRemainReadable(t *testing.T) {
	s := treeState(t)
	s.SetChecked("prod", true)
	s.SetChecked("legacy", true)
	s.Close()
	s.SetChecked("prod", false)
	s.SetAllChecked(false)
	if got := s.CheckedLeafIDs(); !slices.Equal(got, []string{"prod"}) {
		t.Errorf("checked leaves after Close = %v", got)
	}
	if got := s.PendingBranchIDs(); !slices.Equal(got, []string{"legacy"}) {
		t.Errorf("pending checks after Close = %v", got)
	}
	if s.CanSelect("prod") || s.HasSelectableRows() || s.AllCheckState() != ui.CheckMixed {
		t.Error("closed tree should retain its mixed aggregate and disable selection")
	}
}
