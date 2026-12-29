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
	rows := []treetable.Row{
		{
			ID:    "proj-a",
			Label: "Project A",
			Children: []treetable.Row{
				{ID: "leaf-1", Label: "Session 1", Children: []treetable.Row{}},
				{ID: "leaf-2", Label: "Session 2", Children: []treetable.Row{}},
			},
		},
	}
	st, err := treetable.NewState(rows)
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
	st, err := treetable.NewState([]treetable.Row{
		{ID: "r1", Label: "Row 1", Children: []treetable.Row{}},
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
	rows := []treetable.Row{
		{
			ID:    "proj-a",
			Label: "Project A",
			Children: []treetable.Row{
				{ID: "leaf-1", Label: "Session 1", Children: []treetable.Row{}},
			},
		},
	}
	st, err := treetable.NewState(rows)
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

	// Disabling CollectionView blocks both floating bulk actions and Clear selection.
	disabled.Set(true)
	h.Frame()
	restoreBtn := h.MustAccessByRole(ui.RoleButton, "Restore")
	clearBtn := h.MustAccessByRole(ui.RoleButton, "清除选择")
	if !restoreBtn.Disabled || !clearBtn.Disabled {
		t.Fatalf("disabled CollectionView left floating controls enabled: restore=%v clear=%v",
			restoreBtn.Disabled, clearBtn.Disabled)
	}
	h.ClickAt(restoreBtn.Bounds.Center())
	h.ClickAt(clearBtn.Bounds.Center())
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
	restoreBtn = h.MustAccessByRole(ui.RoleButton, "Restore")
	clearBtn = h.MustAccessByRole(ui.RoleButton, "清除选择")
	if !restoreBtn.Disabled || !clearBtn.Disabled {
		t.Fatalf("ancestor-disabled CollectionView left floating controls enabled: restore=%v clear=%v",
			restoreBtn.Disabled, clearBtn.Disabled)
	}
	h.ClickAt(restoreBtn.Bounds.Center())
	h.ClickAt(clearBtn.Bounds.Center())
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

func TestCollectionViewCloseBlocksBulkActionsAndPreservesReadOnlyQueries(t *testing.T) {
	for _, withFrame := range []bool{true, false} {
		name := "after_frame"
		if !withFrame {
			name = "zero_frame"
		}
		t.Run(name, func(t *testing.T) {
			rows := []treetable.Row{
				{
					ID:    "proj-a",
					Label: "Project A",
					Children: []treetable.Row{
						{ID: "leaf-1", Label: "Session 1", Children: []treetable.Row{}},
					},
				},
			}
			st, err := treetable.NewState(rows)
			if err != nil {
				t.Fatal(err)
			}
			defer st.Close()
			st.ExpandLoaded()

			batchMode := ui.NewSignal(true)
			bulkCalls := 0
			h := testkit.New(t, func() {
				treetable.CollectionView(st, []ui.TableColumn{
					{ID: "name", Title: "Name"},
				}, func(id string, _ int) {
					ui.Text(id).Style(s.SingleLine(true))
				}, treetable.CollectionOptions{
					Title:          prop.Str("Archived"),
					BatchMode:      batchMode,
					TotalLeaves:    func() int { return 1 },
					BulkNoun:       prop.Str("item"),
					BulkNounPlural: prop.Str("items"),
					BulkActions: func() []selectionbar.Action {
						return []selectionbar.Action{
							{ID: "restore", Label: "Restore", Icon: icons.RotateCcw(), OnClick: func() { bulkCalls++ }},
						}
					},
					Tree: treetable.Options{Label: prop.Str("Archived")},
				})
			}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))

			if err := h.Click("选择 Session 1"); err != nil {
				t.Fatalf("select leaf: %v", err)
			}
			h.Frame()
			restoreBtn := h.MustAccessByRole(ui.RoleButton, "Restore")
			if restoreBtn.Disabled {
				t.Fatal("Restore button should be enabled before Close")
			}

			st.Close()
			if withFrame {
				h.Frame()
				if btn, ok := h.AccessByRole(ui.RoleButton, "Restore"); ok && !btn.Disabled {
					t.Fatal("Restore button remained visible and enabled after Close + Frame")
				}
			}
			h.ClickAt(restoreBtn.Bounds.Center())
			h.Frame()
			if bulkCalls != 0 {
				t.Fatalf("bulk action executed %d time(s) after State.Close()", bulkCalls)
			}
			// Read-only selection queries must remain intact after Close.
			if st.CheckedLeafCount() != 1 {
				t.Fatalf("CheckedLeafCount after Close = %d, want 1", st.CheckedLeafCount())
			}
			if got := st.CheckedLeafIDs(); len(got) != 1 || got[0] != "leaf-1" {
				t.Fatalf("CheckedLeafIDs after Close = %v, want [leaf-1]", got)
			}
		})
	}
}

func TestCollectionViewBatchExitClearNotificationAndFocusReturn(t *testing.T) {
	makeState := func(t *testing.T) *treetable.State {
		t.Helper()
		st, err := treetable.NewState([]treetable.Row{
			{
				ID:    "proj-a",
				Label: "Project A",
				Children: []treetable.Row{
					{ID: "leaf-1", Label: "Session 1", Children: []treetable.Row{}},
					{ID: "leaf-2", Label: "Session 2", Children: []treetable.Row{}},
				},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(st.Close)
		st.ExpandLoaded()
		return st
	}

	t.Run("external_batch_mode_exit_clears_checks", func(t *testing.T) {
		st := makeState(t)
		batchMode := ui.NewSignal(true)
		selChanges := 0
		h := testkit.New(t, func() {
			treetable.CollectionView(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.CollectionOptions{
				Title:     prop.Str("Archived"),
				BatchMode: batchMode,
				Tree: treetable.Options{
					Label:             prop.Str("Archived"),
					OnSelectionChange: func() { selChanges++ },
				},
			})
		}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))

		if err := h.Click("选择 Session 1"); err != nil {
			t.Fatalf("select leaf: %v", err)
		}
		h.Frame()
		if st.CheckedLeafCount() != 1 || selChanges != 1 {
			t.Fatalf("precondition failed: checked=%d selChanges=%d", st.CheckedLeafCount(), selChanges)
		}

		// Programmatic BatchMode.Set(false) clears checked rows without firing user OnSelectionChange.
		batchMode.Set(false)
		h.Frame()
		if st.CheckedLeafCount() != 0 || st.AllCheckState() != ui.CheckOff {
			t.Fatalf("BatchMode.Set(false) retained checked rows: count=%d all=%v", st.CheckedLeafCount(), st.AllCheckState())
		}
		if selChanges != 1 {
			t.Fatalf("programmatic BatchMode.Set(false) fired OnSelectionChange: got %d, want 1", selChanges)
		}
	})

	t.Run("done_button_notifies_selection_change_once", func(t *testing.T) {
		st := makeState(t)
		batchMode := ui.NewSignal(true)
		selChanges := 0
		h := testkit.New(t, func() {
			treetable.CollectionView(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.CollectionOptions{
				Title:     prop.Str("Archived"),
				BatchMode: batchMode,
				Tree: treetable.Options{
					Label:             prop.Str("Archived"),
					OnSelectionChange: func() { selChanges++ },
				},
			})
		}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))

		if err := h.Click("选择 Session 1"); err != nil {
			t.Fatalf("select leaf: %v", err)
		}
		h.Frame()
		selChanges = 0

		if err := h.Click("完成"); err != nil {
			t.Fatalf("click Done: %v", err)
		}
		h.Frame()
		if batchMode.Peek() || st.CheckedLeafCount() != 0 {
			t.Fatalf("Done did not exit and clear: batch=%v checked=%d", batchMode.Peek(), st.CheckedLeafCount())
		}
		if selChanges != 1 {
			t.Fatalf("Done OnSelectionChange count = %d, want 1", selChanges)
		}

		// Exiting batch mode when nothing is checked must not fire a spurious notification.
		batchMode.Set(true)
		h.Frame()
		if err := h.Click("完成"); err != nil {
			t.Fatalf("click Done with empty selection: %v", err)
		}
		h.Frame()
		if selChanges != 1 {
			t.Fatalf("Done with zero checks fired OnSelectionChange: got %d, want 1", selChanges)
		}
	})

	t.Run("floating_clear_notifies_and_returns_focus_to_rows", func(t *testing.T) {
		st := makeState(t)
		batchMode := ui.NewSignal(true)
		selChanges := 0
		h := testkit.New(t, func() {
			treetable.CollectionView(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.CollectionOptions{
				Title:          prop.Str("Archived"),
				BatchMode:      batchMode,
				TotalLeaves:    func() int { return 2 },
				BulkNoun:       prop.Str("item"),
				BulkNounPlural: prop.Str("items"),
				BulkActions: func() []selectionbar.Action {
					return []selectionbar.Action{
						{ID: "restore", Label: "Restore", Icon: icons.RotateCcw(), OnClick: func() {}},
					}
				},
				Tree: treetable.Options{
					Label:             prop.Str("Archived"),
					ExpandMode:        treetable.ExpandOnChevronOrDoubleClick,
					OnSelectionChange: func() { selChanges++ },
				},
			})
		}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))

		// Set current row cursor on Session 1, then check it.
		clickTreeRow(t, h.Tester, "Session 1")
		if st.CurrentID() != "leaf-1" {
			t.Fatalf("expected cursor on leaf-1, got %q", st.CurrentID())
		}
		if err := h.Click("选择 Session 1"); err != nil {
			t.Fatalf("select leaf: %v", err)
		}
		h.Frame()
		selChanges = 0

		// Focus the floating selection bar's Clear button and activate via keyboard.
		if err := h.Focus("清除选择"); err != nil {
			t.Fatalf("focus clear button: %v", err)
		}
		h.Key(0, ui.KeyEnter)
		h.Frame()

		if st.CheckedLeafCount() != 0 {
			t.Fatalf("Clear did not reset checks: count=%d", st.CheckedLeafCount())
		}
		if selChanges != 1 {
			t.Fatalf("floating Clear OnSelectionChange count = %d, want 1", selChanges)
		}

		// Focus must return directly to the native row list so Down moves the cursor.
		h.Key(0, ui.KeyDown)
		h.Frame()
		if got := st.CurrentID(); got != "leaf-2" {
			t.Fatalf("Down after floating bar keyboard clear left cursor at %q, want leaf-2", got)
		}
	})
}

func TestBulkActionRequiresOriginalSelection(t *testing.T) {
	for _, kind := range []string{"pointer", "space"} {
		t.Run(kind, func(t *testing.T) {
			rows := func(id string) []treetable.Row {
				return []treetable.Row{{ID: "root", Children: []treetable.Row{{ID: id, Children: []treetable.Row{}}}}}
			}
			st, err := treetable.NewState(rows("a"))
			if err != nil {
				t.Fatal(err)
			}
			defer st.Close()
			st.SetChecked("root", true)
			hits := 0
			h := testkit.New(t, func() {
				treetable.CollectionView(st, []ui.TableColumn{{ID: "name"}}, nil, treetable.CollectionOptions{
					Tree: treetable.Options{Selectable: prop.True},
					BulkActions: func() []selectionbar.Action {
						return []selectionbar.Action{{ID: "remove", Label: "Remove", OnClick: func() { hits++ }}}
					},
				})
			}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))
			p := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Remove"))
			if kind == "pointer" {
				h.Press(p, 0)
			} else {
				if err := h.Focus("Remove"); err != nil {
					t.Fatal(err)
				}
				h.KeyPress(0, ui.KeySpace)
			}
			if err := st.ReplaceRows(rows("b")); err != nil {
				t.Fatal(err)
			}
			h.Frame()
			if ids := st.CheckedLeafIDs(); len(ids) != 1 || ids[0] != "b" {
				t.Fatalf("checked %v", ids)
			}
			if kind == "pointer" {
				h.Release(p)
			} else {
				h.KeyRelease(0, ui.KeySpace)
			}
			if hits != 0 {
				t.Fatal("activated on replacement selection")
			}
			h.MustClick("Remove")
			if hits != 1 {
				t.Fatalf("fresh click count = %d", hits)
			}
		})
	}
}

func TestBatchExitPreservesCallbackSelection(t *testing.T) {
	st, err := treetable.NewState([]treetable.Row{{ID: "a", Children: []treetable.Row{}}, {ID: "b", Children: []treetable.Row{}}})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	st.SetChecked("a", true)
	batch := ui.NewSignal(true)
	h := testkit.New(t, func() {
		treetable.CollectionView(st, []ui.TableColumn{{ID: "name"}}, nil, treetable.CollectionOptions{
			BatchMode: batch,
			Tree:      treetable.Options{OnSelectionChange: func() { st.SetChecked("b", true) }},
		})
	}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))
	h.MustClick("完成")
	h.Frame()
	if ids := st.CheckedLeafIDs(); len(ids) != 1 || ids[0] != "b" {
		t.Fatalf("callback selection = %v", ids)
	}
}

func TestClosedCollectionBlocksActions(t *testing.T) {
	st, err := treetable.NewState(nil)
	if err != nil {
		t.Fatal(err)
	}
	query := ui.NewSignal("abc")
	hits := 0
	h := testkit.New(t, func() {
		treetable.CollectionView(st, []ui.TableColumn{{ID: "name"}}, nil, treetable.CollectionOptions{
			Query: query, SearchLabel: prop.Str("Filter"),
			Empty: prop.True, EmptyActionLabel: prop.Str("Reset"),
			OnEmptyAction: func() { hits++ },
		})
	}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))
	st.Close()
	h.Frame()
	h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Reset")))
	h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, "Filter")))
	h.Key(0, ui.KeyEscape)
	if hits != 0 || query.Peek() != "abc" {
		t.Fatalf("hits=%d query=%q", hits, query.Peek())
	}
}

func TestBulkSelectionKeepsButtonFocus(t *testing.T) {
	st, err := treetable.NewState([]treetable.Row{{ID: "a"}, {ID: "b"}})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	st.SetAllChecked(true)
	calls := 0
	h := testkit.New(t, func() {
		treetable.CollectionView(st, []ui.TableColumn{{ID: "name"}}, nil, treetable.CollectionOptions{
			Tree: treetable.Options{Selectable: prop.True},
			BulkActions: func() []selectionbar.Action {
				return []selectionbar.Action{{ID: "remove", Label: "Remove", OnClick: func() { calls++ }}}
			},
		})
	}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))
	if err := h.Focus("Remove"); err != nil {
		t.Fatal(err)
	}
	st.SetChecked("b", false)
	h.Frame()
	if !h.Focused("Remove") {
		t.Fatal("selection change dropped bulk focus")
	}
	h.KeyPress(0, ui.KeySpace)
	st.SetChecked("b", true)
	h.Frame()
	st.SetChecked("b", false)
	h.Frame()
	h.KeyRelease(0, ui.KeySpace)
	if calls != 0 {
		t.Fatal("space survived an intervening selection")
	}
	h.Key(0, ui.KeySpace)
	if calls != 1 {
		t.Fatal("fresh activation lost")
	}
}

func TestBatchExitVetoDoesNotArmNextExit(t *testing.T) {
	st, err := treetable.NewState([]treetable.Row{{ID: "a"}})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	st.SetAllChecked(true)
	calls := 0
	batch := ui.NewSignal(true)
	veto := true
	h := testkit.New(t, func() {
		ui.Watch(batch.Get, func(active, _ bool) {
			if !active && veto {
				batch.Set(true)
			}
		})
		treetable.CollectionView(st, []ui.TableColumn{{ID: "name"}}, nil, treetable.CollectionOptions{
			BatchMode: batch, BatchExitLabel: prop.Str("Done"),
			Tree: treetable.Options{OnSelectionChange: func() { calls++ }},
		})
	}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))
	h.MustClick("Done")
	h.Frame()
	if !batch.Peek() {
		t.Fatal("veto failed")
	}
	calls = 0
	veto = false
	st.SetChecked("a", true)
	batch.Set(false)
	h.Frame()
	if calls != 0 {
		t.Fatalf("programmatic exit notified %d times", calls)
	}
}

func TestBatchExitUnmountClearsSelection(t *testing.T) {
	st, err := treetable.NewState([]treetable.Row{{ID: "a"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	st.SetChecked("a", true)
	mode := ui.NewSignal(true)
	calls := 0
	h := testkit.New(t, func() {
		ui.Show(mode.Get, func() {
			treetable.CollectionView(st, []ui.TableColumn{{ID: "name"}},
				nil,
				treetable.CollectionOptions{
					BatchMode:      mode,
					BatchExitLabel: prop.Str("Done"),
					Tree: treetable.Options{
						OnSelectionChange: func() {
							calls++
							if mode.Peek() || st.CheckedLeafCount() != 0 {
								t.Error("exit callback saw stale state")
							}
						},
					},
				},
			)
		})
	}, testkit.WithSize(800, 400), testkit.WithReduceMotion(true))
	h.MustClick("Done")
	h.SettleFrames(3)
	if mode.Peek() || st.CheckedLeafCount() != 0 || calls != 1 {
		t.Fatalf("mode=%v checked=%v changes=%d", mode.Peek(), st.CheckedLeafIDs(), calls)
	}
}

func TestCollectionUnmountPreservesBatchSelection(t *testing.T) {
	st, err := treetable.NewState([]treetable.Row{{ID: "a"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	st.SetChecked("a", true)
	visible, mode := ui.NewSignal(true), ui.NewSignal(true)
	var view ui.Element
	calls := 0
	h := testkit.New(t, func() {
		ui.Show(visible.Get, func() {
			view = treetable.CollectionView(st, []ui.TableColumn{{ID: "name"}}, nil, treetable.CollectionOptions{
				BatchMode: mode,
				Tree:      treetable.Options{OnSelectionChange: func() { calls++ }},
			})
		})
	}, testkit.WithSize(800, 400), testkit.WithReduceMotion(true))
	h.Frame()
	if !view.Valid() {
		t.Fatal("collection did not mount")
	}
	visible.Set(false)
	h.SettleFrames(3)
	if view.Valid() || !mode.Peek() || st.CheckState("a") != ui.CheckOn || calls != 0 {
		t.Fatalf("mounted=%t mode=%t checked=%v changes=%d", view.Valid(), mode.Peek(), st.CheckedLeafIDs(), calls)
	}
}
