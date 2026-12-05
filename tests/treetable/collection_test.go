package treetable_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
	"github.com/mira-lake/mila-ui/ui/theme"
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

	query := ""
	batchMode := false
	bulkCalls := 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		treetable.CollectionView(c, st, []ui.TableColumn{
			{ID: "name", Title: "Name"},
		}, func(id string, _ int) {
			ui.Text(c, id).SingleLine()
		}, treetable.CollectionOptions{
			Title:             "Archived",
			Query:             &query,
			SearchPlaceholder: "Search items",
			BatchMode:         &batchMode,
			TotalLeaves:       2,
			BulkNoun:          "item",
			BulkNounPlural:    "items",
			BulkActions: []selectionbar.Action{
				{ID: "restore", Label: "Restore", Icon: icons.RotateCcw(), OnClick: func() { bulkCalls++ }},
			},
			Tree: treetable.Options{Label: "Archived", ReduceMotion: true},
		})
	}, 900, 500)

	// Resting state hides checkboxes and floating bulk actions.
	if err := tt.Click("选择 Project A"); err == nil {
		t.Fatal("checkboxes should stay hidden before entering batch mode")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Restore"); ok {
		t.Fatal("floating selection bar actions must stay hidden at count=0")
	}

	// Entering batch mode reveals cascading checkboxes.
	if err := tt.Click("批量管理"); err != nil {
		t.Fatalf("enter batch mode: %v", err)
	}
	tt.Frame()
	if !batchMode {
		t.Fatal("BatchMode did not toggle on")
	}

	// Clicking parent checkbox checks both leaf children and surfaces floating SelectionBar.
	if err := tt.Click("选择 Project A"); err != nil {
		t.Fatalf("click parent checkbox in batch mode: %v", err)
	}
	tt.Frame()
	if st.CheckedLeafCount() != 2 {
		t.Fatalf("CheckedLeafCount = %d, want 2", st.CheckedLeafCount())
	}
	if err := tt.Click("Restore"); err != nil {
		t.Fatalf("click floating Restore action: %v", err)
	}
	if bulkCalls != 1 {
		t.Fatalf("bulkCalls = %d, want 1", bulkCalls)
	}

	// Exiting batch mode clears all checked rows cleanly.
	if err := tt.Click("完成"); err != nil {
		t.Fatalf("exit batch mode: %v", err)
	}
	tt.Frame()
	if batchMode || st.CheckedLeafCount() != 0 {
		t.Fatalf("exiting batch mode must clear selection: batchMode=%v checked=%d", batchMode, st.CheckedLeafCount())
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

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		treetable.CollectionView(c, st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.CollectionOptions{
			Title: "Projects",
			Tree:  treetable.Options{Label: "Projects", ReduceMotion: true},
		})
	}, 1600, 600)

	treeNode, ok := tt.AccessByRole(ui.RoleTree, "Projects")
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

	batchMode := true
	disabled := false
	ancestorDisabled := false
	empty := false
	bulkCalls := 0
	emptyCalls := 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Box(c).Fill().Disabled(ancestorDisabled).Children(func() {
			treetable.CollectionView(c, st, []ui.TableColumn{
				{ID: "name", Title: "Name"},
			}, func(id string, _ int) {
				ui.Text(c, id).SingleLine()
			}, treetable.CollectionOptions{
				Title:            "Archived",
				BatchMode:        &batchMode,
				TotalLeaves:      1,
				BulkNoun:         "item",
				BulkNounPlural:   "items",
				Empty:            empty,
				EmptyTitle:       "No results",
				EmptyActionLabel: "Clear filter",
				OnEmptyAction:    func() { emptyCalls++ },
				BulkActions: []selectionbar.Action{
					{ID: "restore", Label: "Restore", Icon: icons.RotateCcw(), OnClick: func() { bulkCalls++ }},
				},
				Tree: treetable.Options{Label: "Archived", Disabled: disabled, ReduceMotion: true},
			})
		})
	}, 900, 500)

	// Select leaf while enabled so the floating SelectionBar mounts.
	if err := tt.Click("选择 Session 1"); err != nil {
		t.Fatalf("select leaf: %v", err)
	}
	tt.Frame()
	if st.CheckedLeafCount() != 1 {
		t.Fatalf("CheckedLeafCount = %d, want 1", st.CheckedLeafCount())
	}

	// Disabling Tree.Disabled blocks both floating bulk actions and Clear selection.
	disabled = true
	tt.Frame()
	_ = tt.Click("Restore")
	_ = tt.Click("取消选择")
	tt.Frame()
	if bulkCalls != 0 {
		t.Fatalf("disabled CollectionView fired floating bulk action (%d)", bulkCalls)
	}
	if st.CheckedLeafCount() != 1 {
		t.Fatalf("disabled CollectionView allowed clearing selection: checked=%d", st.CheckedLeafCount())
	}

	// Ancestor Disabled also propagates into the floating SelectionBar.
	disabled = false
	ancestorDisabled = true
	tt.Frame()
	_ = tt.Click("Restore")
	_ = tt.Click("取消选择")
	tt.Frame()
	if bulkCalls != 0 || st.CheckedLeafCount() != 1 {
		t.Fatalf("ancestor-disabled CollectionView allowed floating action or clear: calls=%d checked=%d", bulkCalls, st.CheckedLeafCount())
	}

	// Empty-state action button also inherits disabled state.
	empty = true
	tt.Frame()
	_ = tt.Click("Clear filter")
	tt.Frame()
	if emptyCalls != 0 {
		t.Fatalf("disabled CollectionView fired OnEmptyAction (%d)", emptyCalls)
	}
}
