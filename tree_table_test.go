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
	clickTreeRow(t, tt, "Platform")
	if !s.IsExpanded("platform") {
		t.Fatal("single click did not expand parent")
	}
	tt.Key(0, ui.KeyLeft)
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
	clickTreeRow(t, tt, "Production")
	tt.Key(0, ui.KeyEnter)
	if activated != "prod" {
		t.Fatal("Enter did not activate original leaf")
	}
	clickTreeRow(t, tt, "Legacy")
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

func TestTreeTablePointerActionsKeepChecksAndControlsIndependent(t *testing.T) {
	s := treeState(t)
	var requests []mila.TreeTableRequest
	menus := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(false))
		mila.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}, {ID: "owner", Title: "Owner", Width: 140}}, func(id string, col int) {
			if col == 0 {
				ui.Text(c, s.Label(id))
				if id == "platform" {
					ui.Button(c, "Object action").OnClick(func() { menus++ })
				}
			}
		}, mila.TreeTableOptions{Label: "Resources", Selectable: true, ReduceMotion: true, OnLoad: func(req mila.TreeTableRequest) { requests = append(requests, req) }}).Fill()
	}, 700, 420)
	clickTreeRow(t, tt, "Platform")
	if !s.IsExpanded("platform") || s.CurrentID() != "platform" || s.CheckState("platform") != ui.CheckOff {
		t.Fatal("row click failed to expand without checking")
	}
	if err := tt.Click("选择 Platform"); err != nil {
		t.Fatal(err)
	}
	if !s.IsExpanded("platform") || s.CheckState("platform") != ui.CheckOn {
		t.Fatal("checkbox also collapsed or failed to check")
	}
	if err := tt.Click("Object action"); err != nil {
		t.Fatal(err)
	}
	if menus != 1 || !s.IsExpanded("platform") {
		t.Fatal("embedded action triggered parent action")
	}
	clickTreeRow(t, tt, "Platform")
	if s.IsExpanded("platform") || s.CheckState("platform") != ui.CheckOn {
		t.Fatal("collapse changed checked descendants")
	}
	tt.Key(0, ui.KeyEnter)
	if !s.IsExpanded("platform") {
		t.Fatal("row click did not retain native keyboard focus")
	}
	clickTreeRow(t, tt, "Legacy")
	if len(requests) != 1 || requests[0].ID != "legacy" || !s.IsExpanded("legacy") {
		t.Fatal("pointer expansion did not dispatch one original load")
	}
	if err := tt.Click("选择 Legacy"); err != nil {
		t.Fatal(err)
	}
	if len(requests) != 1 || !s.IsExpanded("legacy") {
		t.Fatal("checkbox repeated the load or toggled expansion")
	}
}

func TestTreeTableAndTableEmptyStatesKeepHeaders(t *testing.T) {
	s, err := mila.NewTreeTableState(nil)
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			mila.Table(c, nil, []ui.TableColumn{{ID: "name", Title: "Projects"}}, 0, nil, mila.TableOptions{Label: "Empty projects"}).Height(180)
			mila.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Resources"}}, nil, mila.TreeTableOptions{Label: "Empty resources", EmptyMessage: "No matching resources"}).Height(180)
		})
	}, 500, 400)
	for _, label := range []string{"Projects", "Resources", "暂无数据", "No matching resources"} {
		if !tt.HasText(label) {
			t.Fatalf("empty state missing %q", label)
		}
	}
	body, _ := tt.Find("暂无数据")
	head, _ := tt.Find("Projects")
	if body.Y <= head.Y+head.H || body.Y+body.H > 180 {
		t.Fatal("empty message covers header or escapes viewport")
	}
}

// Click a non-control part of the name cell. In the official fallback it
// is a native action inside the row; the enhanced SDK keeps the row itself.
func clickTreeRow(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok || r.W <= 120 || r.H == 0 {
		t.Fatalf("row %q is not visible: %+v", label, r)
	}
	tt.ClickAt(r.X+120, r.Y+r.H/2)
}
