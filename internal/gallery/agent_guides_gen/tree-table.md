---
packages: ["ui/treetable"]
---

# TreeTable (`ui/treetable`)

Hierarchical data table (`treetable.TreeTable`) built on `table.Table` with sibling-only sorting, cascading mixed parent/child checkbox selection, known-leaf vs pending-branch aggregation, and single-flight lazy child loading.

## Use / Do Not Use

- Use `treetable.TreeTable` for expandable parent/child tabular records, cascading tri-state selection, or lazy on-demand branch loading (`OnLoad` + `State.ReceiveChildren`).
- Use `ui/table` for flat virtualized tables without hierarchy, or `x/sidebar` / `ui/filetree` for navigation and file-path trees.
- Do not perform network or disk I/O inside `TreeTable` cell builders or `Options.Compare`; run `Options.OnLoad` off the UI thread and publish via `State.ReceiveChildren` on `Window.Update`.
- Do not mount the same `*treetable.State` in two visible trees in the same build pass.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/treetable`.
- Primary calls & constructor: `treetable.NewState(rows)` returning `(*treetable.State, error)`, `treetable.TreeTable(st, columns, cell, o)` (`columns` accepts `ui.ListValue[ui.TableColumn]`; `treetable.Options` with `Label`, `EmptyMessage`, `Selectable`, `Borderless`, `HideSortColumnSurface`, `ExpandMode` via `treetable.RowExpandMode`: `treetable.ExpandOnRowClick` default or `treetable.ExpandOnChevronOrDoubleClick`, `RetainCells`, `Layout`, `Compare`, `OnLoad`, `OnSelectionChange`, `OnActivate`; `treetable.Row`, `treetable.Request`), and `treetable.CollectionView(st, columns, cell, o)` (`treetable.CollectionOptions` composing `Title`/`Subtitle`/`HeaderActions`, `Query`/`SearchPlaceholder`/`SearchLabel`/`SearchWidth`/`OnSearchClear`, `BatchMode`/`BatchEnterLabel`/`BatchExitLabel`/`BatchDisabled`, borderless default or `Boxed`/`MaxWidth`, `Empty`/`EmptyIcon`/`EmptyTitle`/`EmptyDetail`/`EmptyActionLabel`/`OnEmptyAction`, and floating `selectionbar.Bar` via `TotalLeaves`/`BulkNoun`/`BulkNounPlural`/`BulkActions`).
- State methods: `State.ReplaceRows(rows)`, `State.ReceiveChildren(req, rows, loadErr)`, `State.RequestChildren(id)`, `State.Close()`, `State.SetExpanded(id, open)`, `State.IsExpanded(id)`, `State.ExpandLoaded()`, `State.CollapseAll()`, `State.SetChecked(id, on)`, `State.SetAllChecked(on)`, `State.CheckState(id)`, `State.AllCheckState()`, `State.CanSelect(id)`, `State.HasSelectableRows()`, `State.CheckedLeafIDs()`, `State.CheckedLeafCount()`, `State.PendingBranchIDs()`, `State.PendingBranchCount()`, `State.LoadState(id)`, `State.LoadError(id)`, `State.CurrentID()`, `State.Sort()`, `State.SetSort(order)`, `State.SortSignal()`, `State.Layout()`, `State.SetLayout(layout)`, `State.LayoutSignal()`, `State.Label(id)`, `State.HasChildren(id)`.
- Load states & errors: `treetable.LoadReady`, `treetable.LoadUnloaded`, `treetable.LoadLoading`, `treetable.LoadFailed`; `treetable.ErrStaleRequest`, `treetable.ErrClosed`.
- Forms: `TreeTable-01..03` (hierarchical sibling-sorted rows, mixed parent/child selection with leaf-only totals, lazy unloaded/loading/failed/retry branches).

## State, Identity & Host Ownership

- Retain one `*treetable.State` per instance and window (mutated only on the UI thread); passing `nil` `st` returns an empty `ui.Element{}` from `TreeTable` (whereas `CollectionView` keeps its outer chrome and renders the empty state). Use `ui.DynamicOn` to swap `State` owners cleanly, and control reduced motion via `theme.WithReducedMotion`.
- Call `State.Close()` (for example via `ui.OnCleanup(model.Close)`) when retiring the tree table to permanently disable interaction and new child requests, reject late `ReceiveChildren` replies (`ErrStaleRequest`), and close interaction while leaving existing rows readable (post-close `ReplaceRows` returns `ErrClosed`).
- The host owns cell data, async loading (`OnLoad`), and job cancellation. Rows regain focus when the focused bulk bar disappears unless the host intervenes.

## Key Contracts & Pitfalls

- Every `Row.ID` must be nonempty and unique across the entire tree; `Children != nil` declares a complete known child list (empty slice = terminal leaf), whereas `HasChildren: true` with `Children == nil` marks an unloaded branch.
- `Options.Compare` sorts roots and each sibling list independently (never flattening levels); call `State.ReplaceRows` whenever values used by `Compare` change, even if tree structure is unchanged.
- Always pass the full known snapshot to `State.ReplaceRows`. Filtering by omission discards those selections. Returning rows count as new and can inherit a checked parent, which matters for approvals. Rows that stay in the snapshot retain their leaf checks while disabled.
- `State.CheckedLeafIDs()` and `CheckedLeafCount()` count only known terminal leaves (never double-counting ancestor rollups), while `PendingBranchIDs()` / `PendingBranchCount()` report checked unloaded branches separately; a fully checked unloaded parent propagates checks to eligible loaded children.
- `Options.ExpandMode` defaults to `treetable.ExpandOnRowClick` so single-clicking anywhere on a branch row toggles expansion; set `treetable.ExpandOnChevronOrDoubleClick` when single-clicks should select a row without toggling disclosure.
- At most one in-flight `Request` exists per branch; `State.ReceiveChildren` rejects stale/superseded/post-close replies with `ErrStaleRequest` and preserves prior rows if `childRows` validation fails. By default `ReplaceRows` and `ReceiveChildren` rerun cell builders; enable `Options.RetainCells` only when cells bind reactive values and retire callbacks whose targets change.

## SDK Differences

- Interactive expansion of an unloaded branch dispatches `OnLoad` once when set, while `SetExpanded` changes open state without starting a fetch (use `RequestChildren` for explicit loads). `TreeTable` shares `table.Table`'s sorted-column surface, row position motion, and Pure Black 1 DIP current-row outline, settling under reduced motion.

## Related & Next Hop

- Flat sortable tables and pagination: [table.md](table.md)
- Collection patterns and lazy data rules: [patterns-data.md](../patterns-data.md)
