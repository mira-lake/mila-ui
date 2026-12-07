---
packages: ["ui/treetable"]
---

# TreeTable (`ui/treetable`)

Hierarchical data table (`treetable.TreeTable`) over MyGo `ui.OutlineTable` with sibling-only sorting, cascading mixed parent/child checkbox selection, known-leaf vs pending-branch aggregation, and single-flight lazy child loading.

## Use / Do Not Use

- Use `treetable.TreeTable` for expandable parent/child tabular records, cascading tri-state selection, or lazy on-demand branch loading (`OnLoad` + `State.ReceiveChildren`).
- Use `ui/table` for flat virtualized tables without hierarchy, or `ui/sidebar` / `ui/filetree` for navigation and file-path trees.
- Do not perform network or disk I/O inside `TreeTable` cell builders or `Options.Compare`; run `Options.OnLoad` off the UI thread and publish via `State.ReceiveChildren` on `Window.Update`.
- Do not mount the same `*treetable.State` in two visible lists in the same build pass.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/treetable`.
- Primary calls & constructor: `treetable.NewTreeTableState(rows)` returning `(*treetable.State, error)`, `treetable.TreeTable(c, s, columns, cell, o)` (`treetable.Options` including `Borderless`, `HideSortColumnSurface`, and `ExpandMode` via `treetable.RowExpandMode`: `treetable.ExpandOnRowClick` default or `treetable.ExpandOnChevronOrDoubleClick`, `treetable.TreeTableRow`, `treetable.TreeTableRequest`), and `treetable.CollectionView(c, s, columns, cell, o)` (`treetable.CollectionOptions` composing header search, on-demand batch toggle, borderless full-width default or `Boxed`/`MaxWidth` opt-in, empty notice, and floating `selectionbar.Bar`).
- State methods: `State.ReplaceRows(rows)`, `State.ReceiveChildren(req, rows, loadErr)`, `State.RequestChildren(id)`, `State.Close()`, `State.SetExpanded(id, open)`, `State.ExpandLoaded()`, `State.CollapseAll()`, `State.SetChecked(id, on)`, `State.SetAllChecked(on)`, `State.CheckState(id)`, `State.AllCheckState()`, `State.CheckedLeafIDs()`, `State.CheckedLeafCount()`, `State.PendingBranchIDs()`, `State.PendingBranchCount()`, `State.LoadState(id)`, `State.LoadError(id)`, `State.CurrentID()`.
- Load states: `treetable.TreeTableReady`, `treetable.TreeTableUnloaded`, `treetable.TreeTableLoading`, `treetable.TreeTableLoadFailed`.
- Forms: `TreeTable-01..03` (hierarchical sibling-sorted rows, mixed parent/child selection with leaf-only totals, lazy unloaded/loading/failed/retry branches).

## State, Identity & Host Ownership

- Key `treetable.TreeTable` with `c.Key(...)` and retain one `*treetable.State` per instance and window (mutated only on the UI thread).
- Call `State.Close()` when retiring the tree table to permanently disable interaction and new child requests, reject late `ReceiveChildren` replies (`ErrTreeTableStaleRequest`), and release native expansion callbacks (post-close `ReplaceRows` returns `ErrTreeTableClosed` while keeping existing rows readable).
- The host owns business cell data, async child loading (`OnLoad`), and job cancellation.

## Key Contracts & Pitfalls

- Every `TreeTableRow.ID` must be nonempty and unique across the entire tree; `Children != nil` declares a complete known child list (empty slice = terminal leaf), whereas `HasChildren: true` with `Children == nil` marks an unloaded branch.
- `Options.Compare` sorts roots and each sibling list independently (never flattening levels); call `State.ReplaceRows` whenever values used by `Compare` change, even if tree structure is unchanged.
- `State.CheckedLeafIDs()` and `CheckedLeafCount()` count only known terminal leaves (never double-counting ancestor rollups), while `PendingBranchIDs()` / `PendingBranchCount()` report checked unloaded branches separately; a fully checked unloaded parent propagates checks to eligible loaded children.
- `Options.ExpandMode` defaults to `treetable.ExpandOnRowClick` so single-clicking anywhere on a branch row toggles expansion; set `treetable.ExpandOnChevronOrDoubleClick` when single-clicks should select a row without toggling disclosure.
- At most one in-flight `TreeTableRequest` exists per branch; `State.ReceiveChildren` rejects stale/superseded/post-close replies with `ErrTreeTableStaleRequest` and preserves prior rows if `childRows` validation fails.

## SDK Differences

- Enhanced SDK builds emit expansion callbacks immediately on pointer/keyboard/accessibility expand and provide row position springs; official MyGo v0.10.0 builds render an explicit `"Load children"` action row when expanding an unloaded branch.

## Related & Next Hop

- Flat sortable tables and pagination: [table.md](table.md)
- Collection patterns and lazy data rules: [patterns-data.md](../patterns-data.md)
