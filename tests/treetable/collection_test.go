package treetable_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestCollectionViewBatchToggleAndFloatingSelectionBar(t *testing.T) {
	rows := []treetable.TreeTableRow{
		{
			ID:    "proj-a",
			Label: "Project A",
			Children: []treetable.TreeTableRow{
				{ID: "leaf-1", Label: "Session 1", Children: []treetable.TreeTableRow{}},
				{ID: "leaf-2", Label: "Session 2", Children: []treetable.TreeTableRow{}},
			},
		},
	}
	st, err := treetable.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	st.ExpandLoaded()

	query := ui.NewSignal("")
	batchMode := ui.NewSignal(false)
	bulkCalls := 0

	h := testkit.New(t, func() {
		treetable.CollectionView(st, []ui.TableColumn{
			{ID: "name", Title: "Name"},
		}, func(id string, _ int) {
			ui.Text(id).Style(s.SingleLine(true))
		}, treetable.CollectionOptions{
			Title:             prop.Str("Archived"),
			Query:             query,
			SearchPlaceholder: prop.Str("Search items"),
			BatchMode:         batchMode,
			TotalLeaves:       func() int { return 2 },
			BulkNoun:          prop.Str("item"),
			BulkNounPlural:    prop.Str("items"),
			BulkActions: func() []selectionbar.Action {
				return []selectionbar.Action{
					{ID: "restore", Label: "Restore", Icon: icons.RotateCcw(), OnClick: func() { bulkCalls++ }},
				}
			},
			Tree: treetable.Options{Label: prop.Str("Archived")},
		})
	}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))

	// Resting state hides checkboxes and floating bulk actions.
	if err := h.Click("选择 Project A"); err == nil {
		t.Fatal("checkboxes should stay hidden before entering batch mode")
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Restore"); ok {
		t.Fatal("floating selection bar actions must stay hidden at count=0")
	}

	// Entering batch mode reveals cascading checkboxes.
	if err := h.Click("批量管理"); err != nil {
		t.Fatalf("enter batch mode: %v", err)
	}
	h.Frame()
	if !batchMode.Peek() {
		t.Fatal("BatchMode did not toggle on")
	}

	// Clicking parent checkbox checks both leaf children and surfaces floating SelectionBar.
	if err := h.Click("选择 Project A"); err != nil {
		t.Fatalf("click parent checkbox in batch mode: %v", err)
	}
	h.Frame()
	if st.CheckedLeafCount() != 2 {
		t.Fatalf("CheckedLeafCount = %d, want 2", st.CheckedLeafCount())
	}
	if err := h.Click("Restore"); err != nil {
		t.Fatalf("click floating Restore action: %v", err)
	}
	if bulkCalls != 1 {
		t.Fatalf("bulkCalls = %d, want 1", bulkCalls)
	}

	// Exiting batch mode clears all checked rows cleanly.
	if err := h.Click("完成"); err != nil {
		t.Fatalf("exit batch mode: %v", err)
	}
	h.Frame()
	if batchMode.Peek() || st.CheckedLeafCount() != 0 {
		t.Fatalf("exiting batch mode must clear selection: batchMode=%v checked=%d", batchMode.Peek(), st.CheckedLeafCount())
	}
}

func TestCollectionViewExpandsFullWidthByDefault(t *testing.T) {
	st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
		{ID: "r1", Label: "Row 1", Children: []treetable.TreeTableRow{}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	h := testkit.New(t, func() {
		treetable.CollectionView(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.CollectionOptions{
			Title: prop.Str("Projects"),
			Tree:  treetable.Options{Label: prop.Str("Projects")},
		})
	}, testkit.WithSize(1600, 600), testkit.WithReduceMotion(true))

	treeNode, ok := h.AccessByRole(ui.RoleTreeGrid, "Projects")
	if !ok {
		t.Fatal("missing TreeTable node")
	}
	if treeNode.Bounds.W < 1400 {
		t.Fatalf("CollectionView default width = %.0f, want full-canvas expansion (>= 1400 on 1600 viewport)", treeNode.Bounds.W)
	}
}

func TestCollectionViewDisabledBlocksFloatingSelectionBarAndEmptyAction(t *testing.T) {
	rows := []treetable.TreeTableRow{
		{
			ID:    "proj-a",
			Label: "Project A",
			Children: []treetable.TreeTableRow{
				{ID: "leaf-1", Label: "Session 1", Children: []treetable.TreeTableRow{}},
			},
		},
	}
	st, err := treetable.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	st.ExpandLoaded()

	batchMode := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	ancestorDisabled := ui.NewSignal(false)
	empty := ui.NewSignal(false)
	bulkCalls := 0
	emptyCalls := 0

	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill, s.Fill)).Disabled(ancestorDisabled).Children(func() {
			treetable.CollectionView(st, []ui.TableColumn{
				{ID: "name", Title: "Name"},
			}, func(id string, _ int) {
				ui.Text(id).Style(s.SingleLine(true))
			}, treetable.CollectionOptions{
				Title:            prop.Str("Archived"),
				BatchMode:        batchMode,
				TotalLeaves:      func() int { return 1 },
				BulkNoun:         prop.Str("item"),
				BulkNounPlural:   prop.Str("items"),
				Empty:            empty.Get,
				EmptyTitle:       prop.Str("No results"),
				EmptyActionLabel: prop.Str("Clear filter"),
				OnEmptyAction:    func() { emptyCalls++ },
				BulkActions: func() []selectionbar.Action {
					return []selectionbar.Action{
						{ID: "restore", Label: "Restore", Icon: icons.RotateCcw(), OnClick: func() { bulkCalls++ }},
					}
				},
				Tree: treetable.Options{Label: prop.Str("Archived")},
			}).Disabled(disabled)
		})
	}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))

	// Select leaf while enabled so the floating SelectionBar mounts.
	if err := h.Click("选择 Session 1"); err != nil {
		t.Fatalf("select leaf: %v", err)
	}
	h.Frame()
	if st.CheckedLeafCount() != 1 {
		t.Fatalf("CheckedLeafCount = %d, want 1", st.CheckedLeafCount())
	}

	// Disabling Tree.Disabled blocks both floating bulk actions and Clear selection.
	disabled.Set(true)
	h.Frame()
	_ = h.Click("Restore")
	_ = h.Click("取消选择")
	h.Frame()
	if bulkCalls != 0 {
		t.Fatalf("disabled CollectionView fired floating bulk action (%d)", bulkCalls)
	}
	if st.CheckedLeafCount() != 1 {
		t.Fatalf("disabled CollectionView allowed clearing selection: checked=%d", st.CheckedLeafCount())
	}

	// Ancestor Disabled also propagates into the floating SelectionBar.
	disabled.Set(false)
	ancestorDisabled.Set(true)
	h.Frame()
	_ = h.Click("Restore")
	_ = h.Click("取消选择")
	h.Frame()
	if bulkCalls != 0 || st.CheckedLeafCount() != 1 {
		t.Fatalf("ancestor-disabled CollectionView allowed floating action or clear: calls=%d checked=%d", bulkCalls, st.CheckedLeafCount())
	}

	// Empty-state action button also inherits disabled state.
	empty.Set(true)
	h.Frame()
	_ = h.Click("Clear filter")
	h.Frame()
	if emptyCalls != 0 {
		t.Fatalf("disabled CollectionView fired OnEmptyAction (%d)", emptyCalls)
	}
}
