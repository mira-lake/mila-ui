package treetable_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableNilStateSafeNoOp(t *testing.T) {
	var s *treetable.State
	if s.CheckState("a") != ui.CheckOff || s.AllCheckState() != ui.CheckOff {
		t.Fatal("nil check states should be CheckOff")
	}
	if len(s.CheckedLeafIDs()) != 0 || s.CheckedLeafCount() != 0 ||
		s.PendingBranchCount() != 0 || len(s.PendingBranchIDs()) != 0 ||
		s.CanSelect("a") || s.HasSelectableRows() {
		t.Fatal("nil selection queries should return zero/false")
	}
	s.SetChecked("a", true)
	s.SetAllChecked(true)
	if s.IsExpanded("a") || s.Label("a") != "" || s.HasChildren("a") ||
		s.LoadState("a") != treetable.TreeTableReady || s.LoadError("a") != "" ||
		s.CurrentID() != "" {
		t.Fatal("nil tree queries should return zero values")
	}
	if _, ok := s.RequestChildren("a"); ok {
		t.Fatal("nil RequestChildren should return false")
	}
	if err := s.ReplaceRows(nil); err != treetable.ErrTreeTableClosed {
		t.Fatalf("nil ReplaceRows = %v, want ErrTreeTableClosed", err)
	}
	if err := s.ReceiveChildren(treetable.TreeTableRequest{}, nil, nil); err != treetable.ErrTreeTableStaleRequest {
		t.Fatalf("nil ReceiveChildren = %v, want ErrTreeTableStaleRequest", err)
	}
	s.SetExpanded("a", true)
	s.ExpandLoaded()
	s.CollapseAll()
	s.Close()

	var el ui.Element
	tt := ui.NewTester(func(c *ui.Context) {
		el = treetable.TreeTable(c, nil, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{})
	}, 320, 200)
	tt.Frame()
	if el.Valid() {
		t.Fatal("nil TreeTable state should return zero Element")
	}
}
