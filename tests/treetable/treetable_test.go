package treetable_test

import (
	"errors"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func sampleTreeRows() []treetable.TreeTableRow {
	return []treetable.TreeTableRow{
		{ID: "platform", Label: "Platform", Children: []treetable.TreeTableRow{{ID: "api", Label: "API", Children: []treetable.TreeTableRow{{ID: "prod", Label: "Production"}, {ID: "stage", Label: "Staging"}}}, {ID: "locked", Label: "Locked", Disabled: true}}},
		{ID: "legacy", Label: "Legacy", HasChildren: true},
	}
}
func treeState(t *testing.T) *treetable.State {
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

func TestTreeTableNestedReplyConflictsAreAtomic(t *testing.T) {
	rows := append(benchmarkTreeRows(20), treetable.TreeTableRow{ID: "branch", Children: []treetable.TreeTableRow{
		{ID: "kept", Label: "Original"}, {ID: "other"},
	}})
	s, err := treetable.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	s.SetChecked("kept", true)
	for _, clash := range []string{"branch", "row-0019", "kept"} {
		req, ok := s.RequestChildren("branch")
		if !ok {
			t.Fatal("could not refresh branch")
		}
		err := s.ReceiveChildren(req, []treetable.TreeTableRow{{ID: "kept", Label: "Replaced"}, {ID: "new",
			Children: []treetable.TreeTableRow{{ID: clash}, {}},
		}}, nil)
		if err == nil || !strings.Contains(err.Error(), clash) || s.LoadError("branch") != err.Error() {
			t.Fatalf("first conflicting ID %q, got %v", clash, err)
		}
		if s.Label("kept") != "Original" || s.CheckState("kept") != ui.CheckOn || s.Label("other") == "" ||
			s.Label("new") != "" || s.Label("row-0019") == "" {
			t.Fatal("rejected nested reply partially changed the tree")
		}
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
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name", Sortable: true}, {ID: "score", Title: "Score", Width: 90, Sortable: true}}, nil, treetable.Options{Label: "Tree", Selectable: true, ReduceMotion: true, OnLoad: func(r treetable.TreeTableRequest) { requests = append(requests, r) }, OnActivate: func(id string) { activated = id }}).Fill()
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
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name", Sortable: true}}, nil, treetable.Options{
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
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{ReduceMotion: true}).Fill()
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
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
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
		}, treetable.Options{Label: "Resources", Selectable: true, ReduceMotion: true, OnLoad: func(req treetable.TreeTableRequest) { requests = append(requests, req) }}).Fill()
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
			table.Table(c, nil, []ui.TableColumn{{ID: "name", Title: "Projects"}}, 0, nil, table.Options{Label: "Empty projects"}).Height(180)
			treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Resources"}}, nil, treetable.Options{Label: "Empty resources", EmptyMessage: "No matching resources"}).Height(180)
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

func TestTreeTableInteractiveExpandRevealsOffscreenChildAndFeedback(t *testing.T) {
	rows := []treetable.TreeTableRow{
		{ID: "r1", Label: "Row 01", Children: []treetable.TreeTableRow{{ID: "r1a", Label: "Child 01A"}}},
		{ID: "r2", Label: "Row 02"},
		{ID: "r3", Label: "Row 03"},
		{ID: "r4", Label: "Row 04"},
		{ID: "r5", Label: "Row 05"},
		{ID: "r6", Label: "Row 06"},
		{ID: "r7", Label: "Row 07"},
		{ID: "r8", Label: "Row 08", Children: []treetable.TreeTableRow{{ID: "r8a", Label: "Child 08A"}}},
		{ID: "legacy", Label: "Legacy services", HasChildren: true},
	}
	s, err := treetable.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	// Programmatic expansion of a bottom branch before first mount must keep
	// the viewport anchored at the top rather than jumping to the bottom.
	s.SetExpanded("r8", true)

	const viewportH = 220
	var requests []treetable.TreeTableRequest
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		treetable.TreeTable(c, s, []ui.TableColumn{
			{ID: "name", Title: "Name", MinWidth: 260},
		}, nil, treetable.Options{
			Label:        "Resources",
			ReduceMotion: true,
			OnLoad: func(req treetable.TreeTableRequest) {
				requests = append(requests, req)
			},
		}).Height(viewportH)
	}, 520, viewportH)
	tt.SetLocale("en")
	tt.Frame()

	r1Initial, ok := tt.Find("Row 01")
	if !ok || r1Initial.Y < 0 || r1Initial.Y >= viewportH/2 {
		t.Fatalf("programmatic bottom expand moved initial viewport away from top: r1=%+v ok=%v", r1Initial, ok)
	}
	if r8a, ok := tt.Find("Child 08A"); ok && r8a.Y+r8a.H <= viewportH {
		t.Fatalf("programmatic bottom expand unexpectedly scrolled bottom child into view: %+v", r8a)
	}

	// Scroll to the bottom so "Legacy services" sits right at the bottom edge of the viewport.
	tt.Scroll(200, viewportH/2, 0, 800)
	tt.Frame()
	legacyBefore, ok := tt.Find("Legacy services")
	if !ok || legacyBefore.Y+legacyBefore.H > viewportH {
		t.Fatalf("Legacy services should sit inside viewport after scrolling to bottom: %+v ok=%v", legacyBefore, ok)
	}

	// Interactively expand Legacy services at the bottom of the viewport.
	clickTreeRow(t, tt, "Legacy services")
	tt.Frame()
	if !s.IsExpanded("legacy") {
		t.Fatal("clicking Legacy services did not expand it")
	}
	if len(requests) != 1 || requests[0].ID != "legacy" {
		t.Fatalf("expected 1 lazy load request for legacy, got %+v", requests)
	}

	// Its newly revealed loading notice row must be scrolled into the visible
	// viewport rather than hidden below viewportH.
	notice, ok := tt.Find("Loading children…")
	if !ok || notice.H <= 0 || notice.Y < 0 || notice.Y+notice.H > viewportH {
		t.Fatalf("expanded bottom branch loading notice fell outside viewport [0,%d]: bounds=%+v ok=%v",
			viewportH, notice, ok)
	}

	// Failure state on the revealed notice row stays visible inside the viewport.
	if err := s.ReceiveChildren(requests[0], nil, errors.New("mock timeout")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	retry, ok := tt.Find("Retry loading")
	if !ok || retry.H <= 0 || retry.Y < 0 || retry.Y+retry.H > viewportH {
		t.Fatalf("failed lazy branch Retry control fell outside viewport [0,%d]: bounds=%+v ok=%v",
			viewportH, retry, ok)
	}

	// Expanding a branch near the top whose first child is already inside the viewport
	// must not disturb scroll position.
	tt.Scroll(200, viewportH/2, 0, -800)
	tt.Frame()
	r1Before, ok := tt.Find("Row 01")
	if !ok {
		t.Fatal("missing Row 01 at top of viewport")
	}
	clickTreeRow(t, tt, "Row 01") // expand while child fits in viewport
	tt.Frame()
	r1After, ok := tt.Find("Row 01")
	childAfter, okChild := tt.Find("Child 01A")
	if !ok || !okChild || r1After.Y < 0 || childAfter.Y+childAfter.H > viewportH {
		t.Fatalf("top branch expand misplaced row or child: r1=%+v child=%+v", r1After, childAfter)
	}
	if r1After.Y != r1Before.Y {
		t.Fatalf("expanding already-visible top branch unexpectedly moved Row 01: before=%+v after=%+v", r1Before, r1After)
	}
}

func TestTreeTableRecursiveExpandRevealsOutermostTrigger(t *testing.T) {
	rows := []treetable.TreeTableRow{
		{ID: "r1", Label: "Row 01"},
		{ID: "r2", Label: "Row 02"},
		{ID: "r3", Label: "Row 03"},
		{ID: "r4", Label: "Row 04"},
		{ID: "r5", Label: "Row 05"},
		{ID: "r6", Label: "Row 06"},
		{ID: "r7", Label: "Row 07"},
		{ID: "r8", Label: "Row 08"},
		{
			ID:    "legacy",
			Label: "Legacy services",
			Children: []treetable.TreeTableRow{
				{
					ID:    "sub1",
					Label: "Subsystem A",
					Children: []treetable.TreeTableRow{
						{
							ID:    "sub2",
							Label: "Module B",
							Children: []treetable.TreeTableRow{
								{ID: "leaf1", Label: "Leaf 01"},
								{ID: "leaf2", Label: "Leaf 02"},
								{ID: "leaf3", Label: "Leaf 03"},
								{ID: "leaf4", Label: "Leaf 04"},
								{ID: "leaf5", Label: "Leaf 05"},
								{ID: "leaf6", Label: "Leaf 06"},
							},
						},
					},
				},
			},
		},
	}
	s, err := treetable.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	const viewportH = 220
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		treetable.TreeTable(c, s, []ui.TableColumn{
			{ID: "name", Title: "Name", MinWidth: 260},
		}, nil, treetable.Options{
			Label:        "Resources",
			ReduceMotion: true,
		}).Height(viewportH)
	}, 520, viewportH)
	tt.SetLocale("en")
	tt.Frame()

	// Scroll to bottom and move keyboard focus onto the closed bottom branch.
	tt.Scroll(200, viewportH/2, 0, 800)
	tt.Frame()
	r8, ok := tt.Find("Row 08")
	if !ok {
		t.Fatal("missing Row 08 near bottom")
	}
	tt.ClickAt(r8.X+120, r8.Y+r8.H/2)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if s.CurrentID() != "legacy" || s.IsExpanded("legacy") {
		t.Fatalf("expected closed legacy focused before recursive expand: current=%q expanded=%v", s.CurrentID(), s.IsExpanded("legacy"))
	}

	// Trigger recursive expansion of legacy and all nested branches.
	recursiveMod := ui.Shift
	if runtime.GOOS == "darwin" {
		recursiveMod = ui.Alt
	}
	tt.Key(recursiveMod, ui.KeyRight)
	tt.Frame()
	if !s.IsExpanded("legacy") || !s.IsExpanded("sub1") || !s.IsExpanded("sub2") {
		t.Fatalf("recursive expand did not open all nested branches: legacy=%v sub1=%v sub2=%v",
			s.IsExpanded("legacy"), s.IsExpanded("sub1"), s.IsExpanded("sub2"))
	}

	// The triggered parent and its first child must both remain visible instead
	// of scrolling down to the deepest expanded descendant.
	legacy, okLegacy := tt.Find("Legacy services")
	sub1, okSub1 := tt.Find("Subsystem A")
	if !okLegacy || legacy.Y < 0 || legacy.Y+legacy.H > viewportH {
		t.Fatalf("recursive expand scrolled triggered parent out of viewport [0,%d]: bounds=%+v ok=%v", viewportH, legacy, okLegacy)
	}
	if !okSub1 || sub1.Y < 0 || sub1.Y+sub1.H > viewportH {
		t.Fatalf("recursive expand failed to keep first child inside viewport [0,%d]: bounds=%+v ok=%v", viewportH, sub1, okSub1)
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
