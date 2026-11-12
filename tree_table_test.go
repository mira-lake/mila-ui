package mila_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func sampleTreeRows() []mila.TreeTableRow {
	return []mila.TreeTableRow{
		{ID: "platform", Label: "Platform", Children: []mila.TreeTableRow{{ID: "api", Label: "API", Children: []mila.TreeTableRow{{ID: "prod", Label: "Production"}, {ID: "stage", Label: "Staging"}}}, {ID: "locked", Label: "Locked", Disabled: true}}},
		{ID: "legacy", Label: "Legacy", HasChildren: true},
	}
}
func treeState(t *testing.T) *mila.TreeTableState {
	t.Helper()
	s, err := mila.NewTreeTableState(sampleTreeRows())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestTreeTableCascadeAndLazyInheritance(t *testing.T) {
	s := treeState(t)
	s.SetChecked("prod", true)
	if s.CheckState("api") != ui.CheckMixed || s.CheckState("platform") != ui.CheckMixed {
		t.Fatal("parent did not become mixed")
	}
	s.SetExpanded("platform", true)
	s.SetExpanded("api", true)
	s.CollapseAll()
	if !reflect.DeepEqual(s.CheckedLeafIDs(), []string{"prod"}) {
		t.Fatal("collapse lost checked leaf")
	}
	s.SetAllChecked(true)
	if s.AllCheckState() != ui.CheckOn || s.CheckState("locked") != ui.CheckOff {
		t.Fatal("disabled choice changed or blocked all selection")
	}
	if !reflect.DeepEqual(s.PendingBranchIDs(), []string{"legacy"}) {
		t.Fatal("unknown selected descendants not disclosed")
	}
	req, ok := s.RequestChildren("legacy")
	if !ok {
		t.Fatal("first load not requested")
	}
	if _, again := s.RequestChildren("legacy"); again {
		t.Fatal("load repeated while in flight")
	}
	if err := s.ReceiveChildren(req, []mila.TreeTableRow{{ID: "old-api", Label: "Old API"}, {ID: "old-job", Label: "Old job"}}, nil); err != nil {
		t.Fatal(err)
	}
	if s.CheckState("old-api") != ui.CheckOn || s.CheckState("old-job") != ui.CheckOn || len(s.PendingBranchIDs()) != 0 {
		t.Fatal("selected unloaded parent failed to pass selection to arriving children")
	}
	s.SetChecked("old-job", false)
	if s.CheckState("legacy") != ui.CheckMixed {
		t.Fatal("uncheck did not update parent")
	}
}

func TestTreeTableStaleReplyAtomicValidationAndRetainedRows(t *testing.T) {
	s := treeState(t)
	req, _ := s.RequestChildren("legacy")
	other := treeState(t)
	otherRequest, _ := other.RequestChildren("legacy")
	if err := other.ReceiveChildren(req, nil, nil); !errors.Is(err, mila.ErrTreeTableStaleRequest) {
		t.Fatal("another original model accepted a matching ID/token")
	}
	if err := other.ReceiveChildren(otherRequest, nil, nil); err != nil {
		t.Fatal("foreign reply invalidated the original request")
	}
	if err := s.ReceiveChildren(req, []mila.TreeTableRow{{ID: "old", Label: "Kept"}}, nil); err != nil {
		t.Fatal(err)
	}
	refresh, _ := s.RequestChildren("legacy")
	if err := s.ReceiveChildren(refresh, nil, errors.New("offline")); err != nil {
		t.Fatal(err)
	}
	if s.Label("old") != "Kept" || s.LoadState("legacy") != mila.TreeTableLoadFailed {
		t.Fatal("failed refresh discarded data")
	}
	retry, _ := s.RequestChildren("legacy")
	if err := s.ReceiveChildren(refresh, nil, nil); !errors.Is(err, mila.ErrTreeTableStaleRequest) {
		t.Fatal("accepted superseded reply")
	}
	if err := s.ReceiveChildren(retry, []mila.TreeTableRow{{ID: "platform"}}, nil); err == nil {
		t.Fatal("accepted ID colliding with another branch")
	}
	if s.Label("old") != "Kept" || s.Label("platform") != "Platform" {
		t.Fatal("invalid child result mutated the tree")
	}
	pending, _ := s.RequestChildren("legacy")
	if err := s.ReplaceRows(sampleTreeRows()); err != nil {
		t.Fatal(err)
	}
	if err := s.ReceiveChildren(pending, nil, nil); !errors.Is(err, mila.ErrTreeTableStaleRequest) {
		t.Fatal("source replacement accepted old reply")
	}
	final, _ := s.RequestChildren("legacy")
	s.Close()
	if err := s.ReceiveChildren(final, nil, nil); !errors.Is(err, mila.ErrTreeTableStaleRequest) {
		t.Fatal("closed state accepted reply")
	}
}

func TestTreeTableSnapshotOwnsMetadataAndRejectsCycles(t *testing.T) {
	rows := sampleTreeRows()
	s, err := mila.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	rows[0].Label = "changed"
	rows[0].Children[0].ID = "changed"
	if s.Label("platform") != "Platform" || s.Label("api") != "API" {
		t.Fatal("snapshot retained caller mutable slices")
	}
	invalid := []mila.TreeTableRow{{ID: "same"}, {ID: "same"}}
	if err := s.ReplaceRows(invalid); err == nil {
		t.Fatal("accepted duplicate IDs")
	}
	cycle := make([]mila.TreeTableRow, 1)
	cycle[0] = mila.TreeTableRow{ID: "cycle", Children: cycle}
	if err := s.ReplaceRows(cycle); err == nil {
		t.Fatal("accepted cyclic snapshot")
	}
	if s.Label("platform") != "Platform" {
		t.Fatal("rejected snapshot replaced current rows")
	}
}

func TestTreeTableOfficialKeyboardAndLoadButton(t *testing.T) {
	s := treeState(t)
	var requests []mila.TreeTableRequest
	activated := ""
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(false))
		mila.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name", Sortable: true}, {ID: "score", Title: "Score", Width: 90, Sortable: true}}, nil, mila.TreeTableOptions{Label: "Tree", Selectable: true, ReduceMotion: true, OnLoad: func(r mila.TreeTableRequest) { requests = append(requests, r) }, OnActivate: func(id string) { activated = id }}).Fill()
	}, 600, 400)
	if err := tt.Click("Platform"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if !s.IsExpanded("platform") || !tt.HasText("API") {
		t.Fatal("Right did not expand parent")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if !s.IsExpanded("api") {
		t.Fatal("nested branch keyboard expansion failed")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	if s.CheckState("prod") != ui.CheckOn {
		t.Fatal("row Space did not toggle checked ID")
	}
	if err := tt.Click("选择 Production"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	if s.CheckState("prod") != ui.CheckOn {
		t.Fatal("focused checkbox Space was intercepted or toggled twice")
	}
	if err := tt.Click("Production"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if activated != "prod" {
		t.Fatal("Enter did not activate original leaf")
	}
	if err := tt.Click("Legacy"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if len(requests) == 0 {
		if err := tt.Click("读取子项"); err != nil {
			t.Fatal(err)
		}
	}
	if len(requests) != 1 || requests[0].ID != "legacy" {
		t.Fatalf("load request missing or repeated: requests=%+v current=%q state=%v expanded=%v", requests, s.CurrentID(), s.LoadState("legacy"), s.IsExpanded("legacy"))
	}
}

func TestTreeTableReplacementDoesNotRestoreObsoleteParentClick(t *testing.T) {
	s := treeState(t)
	s.SetAllChecked(true)
	s.SetChecked("prod", false)
	if s.CheckState("platform") != ui.CheckMixed {
		t.Fatal("expected partial selection")
	}
	rows := sampleTreeRows()
	rows[0].Children = nil
	rows[0].HasChildren = true
	if err := s.ReplaceRows(rows); err != nil {
		t.Fatal(err)
	}
	if s.CheckState("platform") == ui.CheckOn {
		t.Fatal("source replacement revived an obsolete parent check")
	}
	disabled, err := mila.NewTreeTableState([]mila.TreeTableRow{{ID: "group", Children: []mila.TreeTableRow{{ID: "disabled", Disabled: true}}}, {ID: "active"}})
	if err != nil {
		t.Fatal(err)
	}
	disabled.SetAllChecked(true)
	if disabled.CanSelect("group") || disabled.AllCheckState() != ui.CheckOn {
		t.Fatal("unavailable group blocked aggregate selection")
	}
}
