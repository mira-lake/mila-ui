package treetable_test

import (
	"errors"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func sampleTreeRows() []treetable.Row {
	return []treetable.Row{
		{ID: "platform", Label: "Platform", Children: []treetable.Row{{ID: "api", Label: "API", Children: []treetable.Row{{ID: "prod", Label: "Production"}, {ID: "stage", Label: "Staging"}}}, {ID: "locked", Label: "Locked", Disabled: true}}},
		{ID: "legacy", Label: "Legacy", HasChildren: true},
	}
}

func treeState(t *testing.T) *treetable.State {
	t.Helper()
	st, err := treetable.NewState(sampleTreeRows())
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestTreeTableCascadeAndLazyInheritance(t *testing.T) {
	st := treeState(t)
	st.SetChecked("prod", true)
	if st.CheckState("api") != ui.CheckMixed || st.CheckState("platform") != ui.CheckMixed {
		t.Fatal("parent did not become mixed")
	}
	st.SetExpanded("platform", true)
	st.SetExpanded("api", true)
	st.CollapseAll()
	if !reflect.DeepEqual(st.CheckedLeafIDs(), []string{"prod"}) {
		t.Fatal("collapse lost checked leaf")
	}
	st.SetAllChecked(true)
	if st.AllCheckState() != ui.CheckOn || st.CheckState("locked") != ui.CheckOff {
		t.Fatal("disabled choice changed or blocked all selection")
	}
	if !reflect.DeepEqual(st.PendingBranchIDs(), []string{"legacy"}) {
		t.Fatal("unknown selected descendants not disclosed")
	}
	req, ok := st.RequestChildren("legacy")
	if !ok {
		t.Fatal("first load not requested")
	}
	if _, again := st.RequestChildren("legacy"); again {
		t.Fatal("load repeated while in flight")
	}
	if err := st.ReceiveChildren(req, []treetable.Row{{ID: "old-api", Label: "Old API"}, {ID: "old-job", Label: "Old job"}}, nil); err != nil {
		t.Fatal(err)
	}
	if st.CheckState("old-api") != ui.CheckOn || st.CheckState("old-job") != ui.CheckOn || len(st.PendingBranchIDs()) != 0 {
		t.Fatal("selected unloaded parent failed to pass selection to arriving children")
	}
	st.SetChecked("old-job", false)
	if st.CheckState("legacy") != ui.CheckMixed {
		t.Fatal("uncheck did not update parent")
	}
}

func TestTreeTableStaleReplyAtomicValidationAndRetainedRows(t *testing.T) {
	st := treeState(t)
	req, _ := st.RequestChildren("legacy")
	other := treeState(t)
	otherRequest, _ := other.RequestChildren("legacy")
	if err := other.ReceiveChildren(req, nil, nil); !errors.Is(err, treetable.ErrStaleRequest) {
		t.Fatal("another original model accepted a matching ID/token")
	}
	if err := other.ReceiveChildren(otherRequest, nil, nil); err != nil {
		t.Fatal("foreign reply invalidated the original request")
	}
	if err := st.ReceiveChildren(req, []treetable.Row{{ID: "old", Label: "Kept"}}, nil); err != nil {
		t.Fatal(err)
	}
	refresh, _ := st.RequestChildren("legacy")
	if err := st.ReceiveChildren(refresh, nil, errors.New("offline")); err != nil {
		t.Fatal(err)
	}
	if st.Label("old") != "Kept" || st.LoadState("legacy") != treetable.LoadFailed {
		t.Fatal("failed refresh discarded data")
	}
	retry, _ := st.RequestChildren("legacy")
	if err := st.ReceiveChildren(refresh, nil, nil); !errors.Is(err, treetable.ErrStaleRequest) {
		t.Fatal("accepted superseded reply")
	}
	if err := st.ReceiveChildren(retry, []treetable.Row{{ID: "platform"}}, nil); err == nil {
		t.Fatal("accepted ID colliding with another branch")
	}
	if st.Label("old") != "Kept" || st.Label("platform") != "Platform" {
		t.Fatal("invalid child result mutated the tree")
	}
	pending, _ := st.RequestChildren("legacy")
	if err := st.ReplaceRows(sampleTreeRows()); err != nil {
		t.Fatal(err)
	}
	if err := st.ReceiveChildren(pending, nil, nil); !errors.Is(err, treetable.ErrStaleRequest) {
		t.Fatal("source replacement accepted old reply")
	}
	final, _ := st.RequestChildren("legacy")
	st.Close()
	if err := st.ReceiveChildren(final, nil, nil); !errors.Is(err, treetable.ErrStaleRequest) {
		t.Fatal("closed state accepted reply")
	}
}

func TestTreeTableNestedReplyConflictsAreAtomic(t *testing.T) {
	rows := append(benchmarkTreeRows(20), treetable.Row{ID: "branch", Children: []treetable.Row{
		{ID: "kept", Label: "Original"}, {ID: "other"},
	}})
	st, err := treetable.NewState(rows)
	if err != nil {
		t.Fatal(err)
	}
	st.SetChecked("kept", true)
	for _, clash := range []string{"branch", "row-0019", "kept"} {
		req, ok := st.RequestChildren("branch")
		if !ok {
			t.Fatal("could not refresh branch")
		}
		err := st.ReceiveChildren(req, []treetable.Row{{ID: "kept", Label: "Replaced"}, {ID: "new",
			Children: []treetable.Row{{ID: clash}, {}},
		}}, nil)
		if err == nil || !strings.Contains(err.Error(), clash) || st.LoadError("branch") != err.Error() {
			t.Fatalf("first conflicting ID %q, got %v", clash, err)
		}
		if st.Label("kept") != "Original" || st.CheckState("kept") != ui.CheckOn || st.Label("other") == "" ||
			st.Label("new") != "" || st.Label("row-0019") == "" {
			t.Fatal("rejected nested reply partially changed the tree")
		}
	}
}

func TestTreeTableSnapshotOwnsMetadataAndRejectsCycles(t *testing.T) {
	rows := sampleTreeRows()
	st, err := treetable.NewState(rows)
	if err != nil {
		t.Fatal(err)
	}
	rows[0].Label = "changed"
	rows[0].Children[0].ID = "changed"
	if st.Label("platform") != "Platform" || st.Label("api") != "API" {
		t.Fatal("snapshot retained caller mutable slices")
	}
	invalid := []treetable.Row{{ID: "same"}, {ID: "same"}}
	if err := st.ReplaceRows(invalid); err == nil {
		t.Fatal("accepted duplicate IDs")
	}
	cycle := make([]treetable.Row, 1)
	cycle[0] = treetable.Row{ID: "cycle", Children: cycle}
	if err := st.ReplaceRows(cycle); err == nil {
		t.Fatal("accepted cyclic snapshot")
	}
	if st.Label("platform") != "Platform" {
		t.Fatal("rejected snapshot replaced current rows")
	}
}

func TestTreeTableOfficialKeyboardAndLoadButton(t *testing.T) {
	st := treeState(t)
	var requests []treetable.Request
	activated := ""
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{
			{ID: "name", Title: "Name", Sortable: true},
			{ID: "score", Title: "Score", Width: 90, Sortable: true},
		}, nil, treetable.Options{
			Label:      prop.Str("Tree"),
			Selectable: prop.True,
			OnLoad:     func(r treetable.Request) { requests = append(requests, r) },
			OnActivate: func(id string) { activated = id },
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
	clickTreeRow(t, h.Tester, "Platform")
	if !st.IsExpanded("platform") {
		t.Fatal("single click did not expand parent")
	}
	h.Key(0, ui.KeyLeft)
	h.Key(0, ui.KeyRight)
	if !st.IsExpanded("platform") || !h.HasText("API") {
		t.Fatal("Right did not expand parent")
	}
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyRight)
	if !st.IsExpanded("api") {
		t.Fatal("nested branch keyboard expansion failed")
	}
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeySpace)
	if st.CheckState("prod") != ui.CheckOn {
		t.Fatal("row Space did not toggle checked ID")
	}
	if err := h.Click("选择 Production"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeySpace)
	if st.CheckState("prod") != ui.CheckOn {
		t.Fatal("focused checkbox Space was intercepted or toggled twice")
	}
	clickTreeRow(t, h.Tester, "Production")
	h.Key(0, ui.KeyEnter)
	if activated != "prod" {
		t.Fatal("Enter did not activate original leaf")
	}
	clickTreeRow(t, h.Tester, "Legacy")
	if len(requests) != 1 || requests[0].ID != "legacy" {
		t.Fatalf("load request missing or repeated: requests=%+v current=%q state=%v expanded=%v", requests, st.CurrentID(), st.LoadState("legacy"), st.IsExpanded("legacy"))
	}
}

func TestTreeTableReplacementDoesNotRestoreObsoleteParentClick(t *testing.T) {
	st := treeState(t)
	st.SetAllChecked(true)
	st.SetChecked("prod", false)
	if st.CheckState("platform") != ui.CheckMixed {
		t.Fatal("expected partial selection")
	}
	rows := sampleTreeRows()
	rows[0].Children = nil
	rows[0].HasChildren = true
	if err := st.ReplaceRows(rows); err != nil {
		t.Fatal(err)
	}
	if st.CheckState("platform") == ui.CheckOn {
		t.Fatal("source replacement revived an obsolete parent check")
	}
	disabled, err := treetable.NewState([]treetable.Row{{ID: "group", Children: []treetable.Row{{ID: "disabled", Disabled: true}}}, {ID: "active"}})
	if err != nil {
		t.Fatal(err)
	}
	disabled.SetAllChecked(true)
	if disabled.CanSelect("group") || disabled.AllCheckState() != ui.CheckOn {
		t.Fatal("unavailable group blocked aggregate selection")
	}
}

func TestTreeTableRefreshUsesKnownSelectionUntilReply(t *testing.T) {
	st := treeState(t)
	st.SetChecked("prod", true)
	req, ok := st.RequestChildren("api")
	if !ok {
		t.Fatal("could not refresh a loaded branch")
	}
	st.SetChecked("stage", true)
	if got := st.CheckState("api"); got != ui.CheckOn {
		t.Errorf("checking all retained children during refresh gave %v, want checked", got)
	}
	if got := st.PendingBranchIDs(); len(got) != 0 {
		t.Errorf("refresh of a known snapshot reported unknown branches: %v", got)
	}
	if err := st.ReceiveChildren(req, []treetable.Row{{ID: "prod"}, {ID: "stage"}, {ID: "new"}}, nil); err != nil {
		t.Fatal(err)
	}
	if got := st.CheckState("new"); got != ui.CheckOn {
		t.Errorf("new child received %v after all retained children were checked", got)
	}

	st.SetChecked("api", true)
	req, ok = st.RequestChildren("api")
	if !ok {
		t.Fatal("could not refresh again")
	}
	if got := st.PendingBranchIDs(); len(got) != 0 {
		t.Errorf("a checked branch with retained children became pending: %v", got)
	}
	st.SetChecked("stage", false)
	if err := st.ReceiveChildren(req, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got := st.CheckState("api"); got != ui.CheckOff {
		t.Errorf("empty reply revived an obsolete check: %v", got)
	}
}

func TestTreeTableSortKeepsCurrentAcrossLargeReorder(t *testing.T) {
	rows := benchmarkTreeRows(1200)[0].Children
	st, err := treetable.NewState(rows)
	if err != nil {
		t.Fatal(err)
	}
	var activated []string
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Sortable: true}}, nil, treetable.Options{
			Compare:    func(_, a, b string) int { return strings.Compare(a, b) },
			OnActivate: func(id string) { activated = append(activated, id) },
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
	clickTreeRow(t, h.Tester, rows[0].Label)
	activated = nil
	st.SetSort(ui.SortOrder{Column: "name", Descending: true})
	h.Frame()
	if got := st.CurrentID(); got != rows[0].ID {
		t.Errorf("current row after reverse sort = %q, want %q", got, rows[0].ID)
	}
	h.Key(0, ui.KeyEnter)
	if !reflect.DeepEqual(activated, []string{rows[0].ID}) {
		t.Errorf("Enter after reverse sort activated %v, want %q", activated, rows[0].ID)
	}
}

func TestTreeTableExpansionAboveCurrentKeepsRowIdentity(t *testing.T) {
	rows := append(benchmarkTreeRows(1200), treetable.Row{ID: "current", Label: "Current"})
	st, err := treetable.NewState(rows)
	if err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
	clickTreeRow(t, h.Tester, "Current")
	st.SetExpanded("root", true)
	h.Frame()
	if got := st.CurrentID(); got != "current" {
		t.Errorf("current row after expanding above it = %q, want current", got)
	}
}

func TestTreeTableEmptySnapshotClearsCurrentRow(t *testing.T) {
	st := treeState(t)
	var activated []string
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
			OnActivate: func(id string) { activated = append(activated, id) },
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
	clickTreeRow(t, h.Tester, "Platform")
	if got := st.CurrentID(); got != "platform" {
		t.Fatalf("current row = %q, want platform", got)
	}
	if err := st.ReplaceRows(nil); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if err := st.ReplaceRows([]treetable.Row{{ID: "unrelated"}}); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if got := st.CurrentID(); got != "" {
		t.Errorf("repopulated tree moved the current row to %q", got)
	}
	h.Key(0, ui.KeyEnter)
	if len(activated) != 0 {
		t.Errorf("Enter activated an unrelated row: %v", activated)
	}
}

func TestTreeTablePointerActionsKeepChecksAndControlsIndependent(t *testing.T) {
	st := treeState(t)
	var requests []treetable.Request
	menus := 0
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}, {ID: "owner", Title: "Owner", Width: 140}}, func(id string, col int) {
			if col == 0 {
				ui.Text(func() string { return st.Label(id) })
				if id == "platform" {
					ui.Button("Object action").OnClick(func() { menus++ })
				}
			}
		}, treetable.Options{
			Label:      prop.Str("Resources"),
			Selectable: prop.True,
			OnLoad:     func(req treetable.Request) { requests = append(requests, req) },
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(700, 420), testkit.WithReduceMotion(true))
	clickTreeRow(t, h.Tester, "Platform")
	if !st.IsExpanded("platform") || st.CurrentID() != "platform" || st.CheckState("platform") != ui.CheckOff {
		t.Fatal("row click failed to expand without checking")
	}
	if err := h.Click("选择 Platform"); err != nil {
		t.Fatal(err)
	}
	if !st.IsExpanded("platform") || st.CheckState("platform") != ui.CheckOn {
		t.Fatal("checkbox also collapsed or failed to check")
	}
	if err := h.Click("Object action"); err != nil {
		t.Fatal(err)
	}
	if menus != 1 || !st.IsExpanded("platform") {
		t.Fatal("embedded action triggered parent action")
	}
	clickTreeRow(t, h.Tester, "Platform")
	if st.IsExpanded("platform") || st.CheckState("platform") != ui.CheckOn {
		t.Fatal("collapse changed checked descendants")
	}
	h.Key(0, ui.KeyEnter)
	if !st.IsExpanded("platform") {
		t.Fatal("row click did not retain native keyboard focus")
	}
	clickTreeRow(t, h.Tester, "Legacy")
	if len(requests) != 1 || requests[0].ID != "legacy" || !st.IsExpanded("legacy") {
		t.Fatal("pointer expansion did not dispatch one original load")
	}
	if err := h.Click("选择 Legacy"); err != nil {
		t.Fatal(err)
	}
	if len(requests) != 1 || !st.IsExpanded("legacy") {
		t.Fatal("checkbox repeated the load or toggled expansion")
	}
}

func TestTreeTableAndTableEmptyStatesKeepHeaders(t *testing.T) {
	st, err := treetable.NewState(nil)
	if err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
			table.Table([]string(nil), func(v string) string { return v }, []ui.TableColumn{{ID: "name", Title: "Projects"}}, nil, table.Options{Label: prop.Str("Empty projects")}).Style(s.Height(180))
			treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Resources"}}, nil, treetable.Options{Label: prop.Str("Empty resources"), EmptyMessage: prop.Str("No matching resources")}).Style(s.Height(180))
		})
	}, testkit.WithSize(500, 400))
	for _, label := range []string{"Projects", "Resources", "暂无数据", "No matching resources"} {
		if !h.HasText(label) {
			t.Fatalf("empty state missing %q", label)
		}
	}
	body, _ := h.Find("暂无数据")
	head, _ := h.Find("Projects")
	if body.Y <= head.Y+head.H || body.Y+body.H > 180 {
		t.Fatal("empty message covers header or escapes viewport")
	}
}

func TestTreeTableInteractiveExpandRevealsOffscreenChildAndFeedback(t *testing.T) {
	rows := []treetable.Row{
		{ID: "r1", Label: "Row 01", Children: []treetable.Row{{ID: "r1a", Label: "Child 01A"}}},
		{ID: "r2", Label: "Row 02"},
		{ID: "r3", Label: "Row 03"},
		{ID: "r4", Label: "Row 04"},
		{ID: "r5", Label: "Row 05"},
		{ID: "r6", Label: "Row 06"},
		{ID: "r7", Label: "Row 07"},
		{ID: "r8", Label: "Row 08", Children: []treetable.Row{{ID: "r8a", Label: "Child 08A"}}},
		{ID: "legacy", Label: "Legacy services", HasChildren: true},
	}
	st, err := treetable.NewState(rows)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	// Programmatic expansion of a bottom branch before first mount must keep
	// the viewport anchored at the top rather than jumping to the bottom.
	st.SetExpanded("r8", true)

	const viewportH = 220
	var requests []treetable.Request
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{
			{ID: "name", Title: "Name", MinWidth: 260},
		}, nil, treetable.Options{
			Label: prop.Str("Resources"),
			OnLoad: func(req treetable.Request) {
				requests = append(requests, req)
			},
		}).Style(s.Height(viewportH))
	}, testkit.WithSize(520, viewportH), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	r1Initial, ok := h.Find("Row 01")
	if !ok || r1Initial.Y < 0 || r1Initial.Y >= viewportH/2 {
		t.Fatalf("programmatic bottom expand moved initial viewport away from top: r1=%+v ok=%v", r1Initial, ok)
	}
	if r8a, ok := h.Find("Child 08A"); ok && r8a.Y+r8a.H <= viewportH {
		t.Fatalf("programmatic bottom expand unexpectedly scrolled bottom child into view: %+v", r8a)
	}

	// Scroll to the bottom so "Legacy services" sits right at the bottom edge of the viewport.
	h.Scroll(ui.Point{X: 200, Y: viewportH / 2}, 0, 800)
	h.Frame()
	legacyBefore, ok := h.Find("Legacy services")
	if !ok || legacyBefore.Y+legacyBefore.H > viewportH {
		t.Fatalf("Legacy services should sit inside viewport after scrolling to bottom: %+v ok=%v", legacyBefore, ok)
	}

	// Interactively expand Legacy services at the bottom of the viewport.
	clickTreeRow(t, h.Tester, "Legacy services")
	h.Frame()
	if !st.IsExpanded("legacy") {
		t.Fatal("clicking Legacy services did not expand it")
	}
	if len(requests) != 1 || requests[0].ID != "legacy" {
		t.Fatalf("expected 1 lazy load request for legacy, got %+v", requests)
	}

	// Its newly revealed loading notice row must be scrolled into the visible
	// viewport rather than hidden below viewportH.
	notice, ok := h.Find("Loading children…")
	if !ok || notice.H <= 0 || notice.Y < 0 || notice.Y+notice.H > viewportH {
		t.Fatalf("expanded bottom branch loading notice fell outside viewport [0,%d]: bounds=%+v ok=%v",
			viewportH, notice, ok)
	}

	// Failure state on the revealed notice row stays visible inside the viewport.
	if err := st.ReceiveChildren(requests[0], nil, errors.New("mock timeout")); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	retry, ok := h.Find("Retry loading")
	if !ok || retry.H <= 0 || retry.Y < 0 || retry.Y+retry.H > viewportH {
		t.Fatalf("failed lazy branch Retry control fell outside viewport [0,%d]: bounds=%+v ok=%v",
			viewportH, retry, ok)
	}

	// Expanding a branch near the top whose first child is already inside the viewport
	// must not disturb scroll position.
	h.Scroll(ui.Point{X: 200, Y: viewportH / 2}, 0, -800)
	h.Frame()
	r1Before, ok := h.Find("Row 01")
	if !ok {
		t.Fatal("missing Row 01 at top of viewport")
	}
	clickTreeRow(t, h.Tester, "Row 01") // expand while child fits in viewport
	h.Frame()
	r1After, ok := h.Find("Row 01")
	childAfter, okChild := h.Find("Child 01A")
	if !ok || !okChild || r1After.Y < 0 || childAfter.Y+childAfter.H > viewportH {
		t.Fatalf("top branch expand misplaced row or child: r1=%+v child=%+v", r1After, childAfter)
	}
	if r1After.Y != r1Before.Y {
		t.Fatalf("expanding already-visible top branch unexpectedly moved Row 01: before=%+v after=%+v", r1Before, r1After)
	}
}

func TestTreeTableRecursiveExpandRevealsOutermostTrigger(t *testing.T) {
	rows := []treetable.Row{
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
			Children: []treetable.Row{
				{
					ID:    "sub1",
					Label: "Subsystem A",
					Children: []treetable.Row{
						{
							ID:    "sub2",
							Label: "Module B",
							Children: []treetable.Row{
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
	st, err := treetable.NewState(rows)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	const viewportH = 220
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{
			{ID: "name", Title: "Name", MinWidth: 260},
		}, nil, treetable.Options{
			Label: prop.Str("Resources"),
		}).Style(s.Height(viewportH))
	}, testkit.WithSize(520, viewportH), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// Scroll to bottom and move keyboard focus onto the closed bottom branch.
	h.Scroll(ui.Point{X: 200, Y: viewportH / 2}, 0, 800)
	h.Frame()
	r8, ok := h.Find("Row 08")
	if !ok {
		t.Fatal("missing Row 08 near bottom")
	}
	h.ClickAt(ui.Point{X: r8.X + 120, Y: r8.Y + r8.H/2})
	h.Frame()
	h.Key(0, ui.KeyDown)
	h.Frame()
	if st.CurrentID() != "legacy" || st.IsExpanded("legacy") {
		t.Fatalf("expected closed legacy focused before recursive expand: current=%q expanded=%v", st.CurrentID(), st.IsExpanded("legacy"))
	}

	// Trigger recursive expansion of legacy and all nested branches.
	recursiveMod := ui.Shift
	if runtime.GOOS == "darwin" {
		recursiveMod = ui.Alt
	}
	h.Key(recursiveMod, ui.KeyRight)
	h.Frame()
	if !st.IsExpanded("legacy") || !st.IsExpanded("sub1") || !st.IsExpanded("sub2") {
		t.Fatalf("recursive expand did not open all nested branches: legacy=%v sub1=%v sub2=%v",
			st.IsExpanded("legacy"), st.IsExpanded("sub1"), st.IsExpanded("sub2"))
	}

	// The triggered parent and its first child must both remain visible instead
	// of scrolling down to the deepest expanded descendant.
	legacy, okLegacy := h.Find("Legacy services")
	sub1, okSub1 := h.Find("Subsystem A")
	if !okLegacy || legacy.Y < 0 || legacy.Y+legacy.H > viewportH {
		t.Fatalf("recursive expand scrolled triggered parent out of viewport [0,%d]: bounds=%+v ok=%v", viewportH, legacy, okLegacy)
	}
	if !okSub1 || sub1.Y < 0 || sub1.Y+sub1.H > viewportH {
		t.Fatalf("recursive expand failed to keep first child inside viewport [0,%d]: bounds=%+v ok=%v", viewportH, sub1, okSub1)
	}
}

// Click a non-control part of the name cell.
func clickTreeRow(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok || r.H == 0 {
		t.Fatalf("row %q is not visible: %+v", label, r)
	}
	x := r.X + min(r.W/2, 120)
	if r.W > 120 {
		x = r.X + 120
	}
	tt.ClickAt(ui.Point{X: x, Y: r.Y + r.H/2})
}

func TestTreeTableRevealAfterSynchronousLoad(t *testing.T) {
	recursive := ui.Shift
	if runtime.GOOS == "darwin" {
		recursive = ui.Alt
	}
	for _, tc := range []struct {
		name     string
		mod      ui.Modifiers
		collapse bool
	}{
		{"ordinary", 0, false},
		{"recursive", recursive, false},
		{"collapsed", recursive, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var rows []treetable.Row
			for i := range 8 {
				rows = append(rows, treetable.Row{ID: strconv.Itoa(i), Label: strconv.Itoa(i)})
			}
			rows = append(rows, treetable.Row{ID: "parent", Label: "Parent", HasChildren: true})
			st, err := treetable.NewState(rows)
			if err != nil {
				t.Fatal(err)
			}
			defer st.Close()
			const height = 220
			var loads int
			h := testkit.New(t, func() {
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}, nil, treetable.Options{
					ExpandMode: treetable.ExpandOnChevronOrDoubleClick,
					OnLoad: func(req treetable.Request) {
						loads++
						if tc.collapse {
							st.CollapseAll()
							return
						}
						if err := st.ReceiveChildren(req, []treetable.Row{{ID: "child", Label: "Child"}}, nil); err != nil {
							t.Fatal(err)
						}
					},
				}).Style(s.Height(height))
			}, testkit.WithSize(520, height), testkit.WithReduceMotion(true))
			h.Scroll(ui.Point{X: 200, Y: height / 2}, 0, 800)
			h.Frame()
			clickTreeRow(t, h.Tester, "Parent")
			before := h.MustFind("Parent").Y
			h.Key(tc.mod, ui.KeyRight)
			h.Frame()
			if loads != 1 || st.IsExpanded("parent") == tc.collapse {
				t.Fatalf("loads=%d expanded=%v", loads, st.IsExpanded("parent"))
			}
			after := h.MustFind("Parent").Y
			if tc.collapse {
				if after != before {
					t.Fatalf("collapse moved parent from %v to %v", before, after)
				}
				return
			}
			child := h.MustFind("Child")
			if after >= before || child.Y != before || child.Y+child.H > height {
				t.Fatalf("parent moved from %v to %v, child=%+v, want child in former parent position", before, after, child)
			}
		})
	}
}

func TestRecursiveLoadStopsAtReplacement(t *testing.T) {
	b := treetable.Row{ID: "b", Label: "B", HasChildren: true}
	st, err := treetable.NewState([]treetable.Row{{ID: "parent", Label: "Parent", Children: []treetable.Row{{ID: "a", Label: "A", HasChildren: true}, b}}})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	var loads []string
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}, nil, treetable.Options{
			ExpandMode: treetable.ExpandOnChevronOrDoubleClick,
			OnLoad: func(req treetable.Request) {
				loads = append(loads, req.ID)
				if req.ID == "a" {
					if err := st.ReplaceRows([]treetable.Row{b}); err != nil {
						t.Fatal(err)
					}
				}
			},
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
	clickTreeRow(t, h.Tester, "Parent")
	mod := ui.Shift
	if runtime.GOOS == "darwin" {
		mod = ui.Alt
	}
	h.Key(mod, ui.KeyRight)
	h.Frame()
	if !reflect.DeepEqual(loads, []string{"a"}) || st.IsExpanded("b") {
		t.Fatalf("loads=%v b expanded=%v", loads, st.IsExpanded("b"))
	}
}

func TestDoubleClickActivatesOnlyOnce(t *testing.T) {
	st, err := treetable.NewState([]treetable.Row{{ID: "leaf", Label: "Leaf"}})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	hits := 0
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}, nil, treetable.Options{
			ExpandMode: treetable.ExpandOnChevronOrDoubleClick,
			OnActivate: func(string) { hits++ },
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
	r, ok := h.Find("Leaf")
	if !ok {
		t.Fatal("missing leaf")
	}
	for clicks := 1; clicks <= 3; clicks++ {
		h.ClickCount(r.Center(), clicks)
	}
	if hits != 1 {
		t.Fatalf("triple click activated %d times", hits)
	}
}

func TestRecursiveLoadStopsWhenDisabled(t *testing.T) {
	st, err := treetable.NewState([]treetable.Row{{ID: "parent", Label: "Parent", Children: []treetable.Row{
		{ID: "a", Label: "A", HasChildren: true}, {ID: "b", Label: "B", HasChildren: true},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	var loads []string
	h := testkit.New(t, func() {
		host := ui.Column().Style(s.Size(s.Fill, s.Fill))
		host.Children(func() {
			treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}, nil, treetable.Options{
				ExpandMode: treetable.ExpandOnChevronOrDoubleClick,
				OnLoad: func(req treetable.Request) {
					loads = append(loads, req.ID)
					host.Disabled(true)
				},
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
	clickTreeRow(t, h.Tester, "Parent")
	mod := ui.Shift
	if runtime.GOOS == "darwin" {
		mod = ui.Alt
	}
	h.Key(mod, ui.KeyRight)
	h.Frame()
	if !reflect.DeepEqual(loads, []string{"a"}) || st.IsExpanded("b") {
		t.Fatalf("loads=%v b expanded=%v", loads, st.IsExpanded("b"))
	}
}

func TestRecursiveLoadBatchesUpdates(t *testing.T) {
	children := make([]treetable.Row, 150)
	for i := range children {
		children[i] = treetable.Row{ID: strconv.Itoa(i), HasChildren: true}
	}
	for _, kind := range []string{"outside", "move-focus", "sorted", "unsorted", "collapse"} {
		t.Run(kind, func(t *testing.T) {
			st, err := treetable.NewState([]treetable.Row{{ID: "root", Label: "root", Children: children}})
			if err != nil {
				t.Fatal(err)
			}
			defer st.Close()
			var loads, compares int
			if kind == "sorted" {
				st.SetSort(ui.SortOrder{Column: "name"})
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill)).Children(func() {
					outside := ui.Button("Outside")
					host := ui.Column().Style(s.Size(s.Fill))
					if kind == "outside" {
						host.KeepFocus()
					}
					host.Children(func() {
						treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260, Sortable: true}}, nil, treetable.Options{
							ExpandMode: treetable.ExpandOnChevronOrDoubleClick,
							Compare:    func(_, a, b string) int { compares++; return strings.Compare(a, b) },
							OnLoad: func(q treetable.Request) {
								loads++
								if loads == 1 {
									switch kind {
									case "collapse":
										st.CollapseAll()
									case "move-focus":
										outside.Focus()
									}
								}
							},
						}).Style(s.Size(s.Fill))
					})
				})
			}, testkit.WithSize(460, 300), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			mod := ui.Shift
			if runtime.GOOS == "darwin" {
				mod = ui.Alt
			}
			if kind == "outside" {
				h.MustFocus("Outside")
			} else {
				clickTreeRow(t, h.Tester, "root")
			}
			compares = 0
			before := h.Stats().Bindings
			if kind == "outside" {
				p := h.MustAccessByRole(ui.RoleDisclosure, "Expand root").Bounds.Center()
				h.Press(p, mod)
				h.Release(p)
			} else {
				h.Key(mod, ui.KeyRight)
			}
			bindings := h.Stats().Bindings - before
			if kind == "collapse" {
				if loads != 1 || st.IsExpanded("root") || st.IsExpanded("1") {
					t.Fatalf("continued after collapse: %d", loads)
				}
				return
			}
			if loads != len(children) {
				t.Fatalf("loaded %d branches", loads)
			}
			if (kind == "outside" || kind == "move-focus") && !h.Focused("Outside") {
				t.Fatal("lost external focus")
			}
			// Leave headroom for ordinary layout variation, but reject a flush per load.
			if kind == "sorted" && (compares == 0 || compares > 4*len(children)) || bindings > 200 {
				t.Fatalf("recursive load repeated layout or sorting: comparisons=%d bindings=%d", compares, bindings)
			}
		})
	}
}
