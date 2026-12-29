package treetable_test

import (
	"errors"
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

func TestTreeTableChangedChecksReuseSelectionStorage(t *testing.T) {
	s := treeState(t)
	s.SetAllChecked(true)
	s.SetAllChecked(false)
	allocs := testing.AllocsPerRun(100, func() {
		s.SetChecked("prod", true)
		s.SetChecked("api", true)
		s.SetChecked("api", false)
		s.SetAllChecked(true)
		s.SetAllChecked(false)
	})
	if allocs != 0 {
		t.Errorf("changing leaf, branch and tree checks allocated %v times", allocs)
	}
}

func TestTreeTableMixedSubtreeUpdatesKnownAndUnknownChildren(t *testing.T) {
	s, err := treetable.NewState([]treetable.Row{
		{ID: "group", Children: []treetable.Row{
			{ID: "empty", HasChildren: true, Children: []treetable.Row{}},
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
	s.SetChecked("platform", true)
	rows := sampleTreeRows()
	rows[0].Disabled = true
	if err := s.ReplaceRows(rows); err != nil {
		t.Fatal(err)
	}
	s.SetChecked("prod", false)
	s.SetAllChecked(false)
	if s.CheckState("platform") != ui.CheckOff || s.CheckState("api") != ui.CheckOff || s.CheckState("prod") != ui.CheckOn {
		t.Fatal("disabled branches should ignore their children's retained checks")
	}
	if s.CanSelect("prod") || s.CheckedLeafCount() != 0 || s.AllCheckState() != ui.CheckOff {
		t.Fatal("disabled descendant participated in selection")
	}
	if err := s.ReplaceRows(sampleTreeRows()); err != nil {
		t.Fatal(err)
	}
	if got := s.CheckedLeafIDs(); !slices.Equal(got, []string{"prod", "stage"}) {
		t.Errorf("checked leaves after enabling the ancestor = %v", got)
	}
}

func TestTreeTableSelectedIDsAcrossChildReplies(t *testing.T) {
	s := treeState(t)
	s.SetAllChecked(true)
	req, ok := s.RequestChildren("legacy")
	if !ok {
		t.Fatal("could not load the checked branch")
	}
	if err := s.ReplaceRows([]treetable.Row{{ID: "prod"}, {ID: "prod"}}); err == nil {
		t.Fatal("accepted duplicate row IDs")
	}
	if err := s.ReceiveChildren(req, []treetable.Row{{ID: "new"}, {ID: "platform"}}, nil); err == nil {
		t.Fatal("accepted a child ID used by another branch")
	}
	if s.Label("new") != "" || s.LoadState("legacy") != treetable.LoadFailed || s.AllCheckState() != ui.CheckOn {
		t.Fatal("rejected child snapshot changed the hierarchy or selection")
	}
	retry, ok := s.RequestChildren("legacy")
	if !ok {
		t.Fatal("could not retry the checked branch")
	}
	rows := []treetable.Row{{ID: "last"}, {ID: "unknown-b", HasChildren: true}, {ID: "first"}, {ID: "unknown-a", HasChildren: true}}
	if err := s.ReceiveChildren(req, rows, nil); !errors.Is(err, treetable.ErrStaleRequest) {
		t.Errorf("superseded child reply returned %v", err)
	}
	if err := s.ReceiveChildren(retry, rows, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.ReceiveChildren(retry, nil, nil); !errors.Is(err, treetable.ErrStaleRequest) {
		t.Errorf("duplicate child reply returned %v", err)
	}
	wantLeaves, wantPending := []string{"prod", "stage", "last", "first"}, []string{"unknown-b", "unknown-a"}
	leaves, pending := s.CheckedLeafIDs(), s.PendingBranchIDs()
	if !slices.Equal(leaves, wantLeaves) || !slices.Equal(pending, wantPending) {
		t.Fatalf("checked leaves %v, pending %v after retry", leaves, pending)
	}
	leaves[0], pending[0] = "caller", "caller"
	if !slices.Equal(s.CheckedLeafIDs(), wantLeaves) || !slices.Equal(s.PendingBranchIDs(), wantPending) {
		t.Fatal("caller edits changed the selection")
	}
	s.SetAllChecked(false)
	if !slices.Equal(leaves[1:], wantLeaves[1:]) || !slices.Equal(pending[1:], wantPending[1:]) {
		t.Fatal("clearing selection changed previously returned IDs")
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

func TestTreeTableReenabledRowsKeepTheirChecks(t *testing.T) {
	for _, method := range []string{"ReplaceRows", "ReceiveChildren"} {
		t.Run(method, func(t *testing.T) {
			children := []treetable.Row{{ID: "a"}, {ID: "b"}, {ID: "c"}}
			rows := []treetable.Row{{ID: "parent", Children: children}}
			s, err := treetable.NewState(rows)
			if err != nil {
				t.Fatal(err)
			}
			s.SetChecked("c", true)
			children[1].Disabled = true
			children[2].Disabled = true
			if err := s.ReplaceRows(rows); err != nil {
				t.Fatal(err)
			}
			s.SetChecked("a", true)
			children[1].Disabled = false
			children[2].Disabled = false
			rows[0].Children = append(children, treetable.Row{ID: "new"})
			if method == "ReceiveChildren" {
				req, ok := s.RequestChildren("parent")
				if !ok {
					t.Fatal("reload failed")
				}
				err = s.ReceiveChildren(req, rows[0].Children, nil)
			} else {
				err = s.ReplaceRows(rows)
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := s.CheckedLeafIDs(); !slices.Equal(got, []string{"a", "c", "new"}) {
				t.Fatalf("checked leaves after enabling rows = %v", got)
			}
		})
	}
}

func TestTreeTableNewLeavesFollowNearestExistingBranch(t *testing.T) {
	for _, method := range []string{"ReplaceRows", "ReceiveChildren"} {
		t.Run(method, func(t *testing.T) {
			rows := []treetable.Row{{ID: "parent", Children: []treetable.Row{
				{ID: "a"}, {ID: "sub", Disabled: true, HasChildren: true},
			}}}
			s, err := treetable.NewState(rows)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(s.Close)
			s.SetChecked("a", true)
			rows[0].Children = []treetable.Row{
				{ID: "a"},
				{ID: "sub", Children: []treetable.Row{{ID: "restored"}}},
				{ID: "fresh", Children: []treetable.Row{{ID: "added"}}},
			}
			if method == "ReceiveChildren" {
				req, ok := s.RequestChildren("parent")
				if !ok {
					t.Fatal("reload failed")
				}
				err = s.ReceiveChildren(req, rows[0].Children, nil)
			} else {
				err = s.ReplaceRows(rows)
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := s.CheckedLeafIDs(); !slices.Equal(got, []string{"a", "added"}) {
				t.Errorf("checked leaves = %v", got)
			}
		})
	}
}
