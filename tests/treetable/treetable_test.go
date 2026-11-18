package treetable_test

import (
	"errors"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
	"reflect"
	"strings"
	"testing"
)

func sampleTreeRows() []treetable.TreeTableRow {
	return []treetable.TreeTableRow{
		{ID: "platform", Label: "Platform", Children: []treetable.TreeTableRow{{ID: "api", Label: "API", Children: []treetable.TreeTableRow{{ID: "prod", Label: "Production"}, {ID: "stage", Label: "Staging"}}}, {ID: "locked", Label: "Locked", Disabled: true}}},
		{ID: "legacy", Label: "Legacy", HasChildren: true},
	}
}
func treeState(t *testing.T) *treetable.TreeTableState {
	t.Helper()
	s, err := treetable.NewTreeTableState(sampleTreeRows())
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
	if err := s.ReceiveChildren(req, []treetable.TreeTableRow{{ID: "old-api", Label: "Old API"}, {ID: "old-job", Label: "Old job"}}, nil); err != nil {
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
	if err := other.ReceiveChildren(req, nil, nil); !errors.Is(err, treetable.ErrTreeTableStaleRequest) {
		t.Fatal("another original model accepted a matching ID/token")
	}
	if err := other.ReceiveChildren(otherRequest, nil, nil); err != nil {
		t.Fatal("foreign reply invalidated the original request")
	}
	if err := s.ReceiveChildren(req, []treetable.TreeTableRow{{ID: "old", Label: "Kept"}}, nil); err != nil {
		t.Fatal(err)
	}
	refresh, _ := s.RequestChildren("legacy")
	if err := s.ReceiveChildren(refresh, nil, errors.New("offline")); err != nil {
		t.Fatal(err)
	}
	if s.Label("old") != "Kept" || s.LoadState("legacy") != treetable.TreeTableLoadFailed {
		t.Fatal("failed refresh discarded data")
	}
	retry, _ := s.RequestChildren("legacy")
	if err := s.ReceiveChildren(refresh, nil, nil); !errors.Is(err, treetable.ErrTreeTableStaleRequest) {
		t.Fatal("accepted superseded reply")
	}
	if err := s.ReceiveChildren(retry, []treetable.TreeTableRow{{ID: "platform"}}, nil); err == nil {
		t.Fatal("accepted ID colliding with another branch")
	}
	if s.Label("old") != "Kept" || s.Label("platform") != "Platform" {
		t.Fatal("invalid child result mutated the tree")
	}
	pending, _ := s.RequestChildren("legacy")
	if err := s.ReplaceRows(sampleTreeRows()); err != nil {
		t.Fatal(err)
	}
	if err := s.ReceiveChildren(pending, nil, nil); !errors.Is(err, treetable.ErrTreeTableStaleRequest) {
		t.Fatal("source replacement accepted old reply")
	}
	final, _ := s.RequestChildren("legacy")
	s.Close()
	if err := s.ReceiveChildren(final, nil, nil); !errors.Is(err, treetable.ErrTreeTableStaleRequest) {
		t.Fatal("closed state accepted reply")
	}
}

func TestTreeTableSnapshotOwnsMetadataAndRejectsCycles(t *testing.T) {
	rows := sampleTreeRows()
	s, err := treetable.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	rows[0].Label = "changed"
	rows[0].Children[0].ID = "changed"
	if s.Label("platform") != "Platform" || s.Label("api") != "API" {
		t.Fatal("snapshot retained caller mutable slices")
	}
	invalid := []treetable.TreeTableRow{{ID: "same"}, {ID: "same"}}
	if err := s.ReplaceRows(invalid); err == nil {
		t.Fatal("accepted duplicate IDs")
	}
	cycle := make([]treetable.TreeTableRow, 1)
	cycle[0] = treetable.TreeTableRow{ID: "cycle", Children: cycle}
	if err := s.ReplaceRows(cycle); err == nil {
		t.Fatal("accepted cyclic snapshot")
	}
	if s.Label("platform") != "Platform" {
		t.Fatal("rejected snapshot replaced current rows")
	}
}

func TestTreeTableOfficialKeyboardAndLoadButton(t *testing.T) {
	s := treeState(t)
	var requests []treetable.TreeTableRequest
	activated := ""
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name", Sortable: true}, {ID: "score", Title: "Score", Width: 90, Sortable: true}}, nil, treetable.TreeTableOptions{Label: "Tree", Selectable: true, ReduceMotion: true, OnLoad: func(r treetable.TreeTableRequest) { requests = append(requests, r) }, OnActivate: func(id string) { activated = id }}).Fill()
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
	disabled, err := treetable.NewTreeTableState([]treetable.TreeTableRow{{ID: "group", Children: []treetable.TreeTableRow{{ID: "disabled", Disabled: true}}}, {ID: "active"}})
	if err != nil {
		t.Fatal(err)
	}
	disabled.SetAllChecked(true)
	if disabled.CanSelect("group") || disabled.AllCheckState() != ui.CheckOn {
		t.Fatal("unavailable group blocked aggregate selection")
	}
}

func TestTreeTableRefreshUsesKnownSelectionUntilReply(t *testing.T) {
	s := treeState(t)
	s.SetChecked("prod", true)
	req, ok := s.RequestChildren("api")
	if !ok {
		t.Fatal("could not refresh a loaded branch")
	}
	s.SetChecked("stage", true)
	if got := s.CheckState("api"); got != ui.CheckOn {
		t.Errorf("checking all retained children during refresh gave %v, want checked", got)
	}
	if got := s.PendingBranchIDs(); len(got) != 0 {
		t.Errorf("refresh of a known snapshot reported unknown branches: %v", got)
	}
	if err := s.ReceiveChildren(req, []treetable.TreeTableRow{{ID: "prod"}, {ID: "stage"}, {ID: "new"}}, nil); err != nil {
		t.Fatal(err)
	}
	if got := s.CheckState("new"); got != ui.CheckOn {
		t.Errorf("new child received %v after all retained children were checked", got)
	}

	s.SetChecked("api", true)
	req, ok = s.RequestChildren("api")
	if !ok {
		t.Fatal("could not refresh again")
	}
	if got := s.PendingBranchIDs(); len(got) != 0 {
		t.Errorf("a checked branch with retained children became pending: %v", got)
	}
	s.SetChecked("stage", false)
	if err := s.ReceiveChildren(req, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got := s.CheckState("api"); got != ui.CheckOff {
		t.Errorf("empty reply revived an obsolete check: %v", got)
	}
}

func TestTreeTableSortKeepsCurrentAcrossLargeReorder(t *testing.T) {
	rows := benchmarkTreeRows(1200)[0].Children
	s, err := treetable.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	var activated []string
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name", Sortable: true}}, nil, treetable.TreeTableOptions{
			ReduceMotion: true,
			Compare:      func(_, a, b string) int { return strings.Compare(a, b) },
			OnActivate:   func(id string) { activated = append(activated, id) },
		}).Fill()
	}, 600, 400)
	clickTreeRow(t, tt, rows[0].Label)
	activated = nil
	s.Sort = ui.SortOrder{Column: "name", Descending: true}
	tt.Frame()
	if got := s.CurrentID(); got != rows[0].ID {
		t.Errorf("current row after reverse sort = %q, want %q", got, rows[0].ID)
	}
	tt.Key(0, ui.KeyEnter)
	if !reflect.DeepEqual(activated, []string{rows[0].ID}) {
		t.Errorf("Enter after reverse sort activated %v, want %q", activated, rows[0].ID)
	}
}

func TestTreeTableExpansionAboveCurrentKeepsRowIdentity(t *testing.T) {
	rows := append(benchmarkTreeRows(1200), treetable.TreeTableRow{ID: "current", Label: "Current"})
	s, err := treetable.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.TreeTableOptions{ReduceMotion: true}).Fill()
	}, 600, 400)
	clickTreeRow(t, tt, "Current")
	s.SetExpanded("root", true)
	tt.Frame()
	if got := s.CurrentID(); got != "current" {
		t.Errorf("current row after expanding above it = %q, want current", got)
	}
}

func TestTreeTableEmptySnapshotClearsCurrentRow(t *testing.T) {
	s := treeState(t)
	var activated []string
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.TreeTableOptions{
			ReduceMotion: true,
			OnActivate:   func(id string) { activated = append(activated, id) },
		}).Fill()
	}, 600, 400)
	clickTreeRow(t, tt, "Platform")
	if got := s.CurrentID(); got != "platform" {
		t.Fatalf("current row = %q, want platform", got)
	}
	if err := s.ReplaceRows(nil); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := s.ReplaceRows([]treetable.TreeTableRow{{ID: "unrelated"}}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := s.CurrentID(); got != "" {
		t.Errorf("repopulated tree moved the current row to %q", got)
	}
	tt.Key(0, ui.KeyEnter)
	if len(activated) != 0 {
		t.Errorf("Enter activated an unrelated row: %v", activated)
	}
}

func TestTreeTablePointerActionsKeepChecksAndControlsIndependent(t *testing.T) {
	s := treeState(t)
	var requests []treetable.TreeTableRequest
	menus := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}, {ID: "owner", Title: "Owner", Width: 140}}, func(id string, col int) {
			if col == 0 {
				ui.Text(c, s.Label(id))
				if id == "platform" {
					ui.Button(c, "Object action").OnClick(func() { menus++ })
				}
			}
		}, treetable.TreeTableOptions{Label: "Resources", Selectable: true, ReduceMotion: true, OnLoad: func(req treetable.TreeTableRequest) { requests = append(requests, req) }}).Fill()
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
	s, err := treetable.NewTreeTableState(nil)
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			table.Table(c, nil, []ui.TableColumn{{ID: "name", Title: "Projects"}}, 0, nil, table.TableOptions{Label: "Empty projects"}).Height(180)
			treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Resources"}}, nil, treetable.TreeTableOptions{Label: "Empty resources", EmptyMessage: "No matching resources"}).Height(180)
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
