package treetable_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableNilStateSafeNoOp(t *testing.T) {
	var st *treetable.State
	if st.CheckState("a") != ui.CheckOff || st.AllCheckState() != ui.CheckOff {
		t.Fatal("nil check states should be CheckOff")
	}
	if len(st.CheckedLeafIDs()) != 0 || st.CheckedLeafCount() != 0 ||
		st.PendingBranchCount() != 0 || len(st.PendingBranchIDs()) != 0 ||
		st.CanSelect("a") || st.HasSelectableRows() {
		t.Fatal("nil selection queries should return zero/false")
	}
	st.SetChecked("a", true)
	st.SetAllChecked(true)
	if st.IsExpanded("a") || st.Label("a") != "" || st.HasChildren("a") ||
		st.LoadState("a") != treetable.TreeTableReady || st.LoadError("a") != "" ||
		st.CurrentID() != "" || st.Sort() != (ui.SortOrder{}) || st.SortSignal() != nil || st.LayoutSignal() != nil {
		t.Fatal("nil tree queries should return zero values")
	}
	st.SetSort(ui.SortOrder{Column: "name"})
	st.SetLayout(ui.TableLayout{Order: []string{"name"}})
	if _, ok := st.RequestChildren("a"); ok {
		t.Fatal("nil RequestChildren should return false")
	}
	if err := st.ReplaceRows(nil); err != treetable.ErrTreeTableClosed {
		t.Fatalf("nil ReplaceRows = %v, want ErrTreeTableClosed", err)
	}
	if err := st.ReceiveChildren(treetable.TreeTableRequest{}, nil, nil); err != treetable.ErrTreeTableStaleRequest {
		t.Fatalf("nil ReceiveChildren = %v, want ErrTreeTableStaleRequest", err)
	}
	st.SetExpanded("a", true)
	st.ExpandLoaded()
	st.CollapseAll()
	st.Close()

	// Zero-value State is also safe outside a window and loses no early writes.
	var zero treetable.State
	zero.SetSort(ui.SortOrder{Column: "name", Descending: true})
	if zero.Sort() != (ui.SortOrder{Column: "name", Descending: true}) {
		t.Fatalf("zero-value State lost SetSort before first read: %+v", zero.Sort())
	}
	zero.SetLayout(ui.TableLayout{Order: []string{"b", "a"}})
	if got := zero.Layout(); len(got.Order) != 2 || got.Order[0] != "b" {
		t.Fatalf("zero-value State lost SetLayout before first read: %+v", got)
	}
	if zero.CurrentID() != "" || zero.IsExpanded("x") || zero.CheckedLeafCount() != 0 {
		t.Fatal("zero-value State queries returned non-zero values")
	}

	var el ui.Element
	h := testkit.New(t, func() {
		el = treetable.TreeTable(nil, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{})
	}, testkit.WithSize(320, 200))
	h.Frame()
	if el.Valid() {
		t.Fatal("nil TreeTable state should return zero Element")
	}
}
