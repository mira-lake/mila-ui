---
packages: ["ui/table"]
extended: true
---

# Table & Pagination (`ui/table`)

Theme-styled virtualized data table (`table.Table`), column visibility projection (`table.ColumnLayout`), inline magnitude bar cells (`table.ValueBarCell`), query/notice helpers (`table.QueryBar`, `table.CollectionNotice`), and bounded/cursor pagination controls (`table.PageNav`, `table.Pagination`).

## Use / Do Not Use

- Use `table.Table` for flat tabular collections backed by caller-owned `ui.ListState` and `[]ui.TableColumn`, optionally paired with `table.ColumnLayout` for toggleable column visibility and `table.ValueBarCell` for numeric ranking columns.
- Use `table.PageNav` for bounded 1-based page-number navigation (`Page`, `PageCount`, `OnPageChange`) and `table.Pagination` for collection counts or cursor-based `"Load more"` (`Total: -1`, `HasMore`, `More: true`).
- Do not use `table.Table` for expandable parent/child rows or lazy hierarchical data; use `ui/treetable`.
- Do not fabricate a synthetic `PageCount` when the backend total is unknown; use `table.Pagination` with `Total: -1` and `HasMore`.
- Do not mutate, sort, or fetch source rows inside `Table` or `HeaderCell` build closures; apply stable sorts only when sort criteria or data change.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/table`.
- Table & columns: `table.Table(c, state, columns, count, cell, o)`, `table.Options`, `table.ColumnLayout` (`ColumnLayout.Project(layout, catalog, hidden)`), `table.ApplyStyle(c, tbl, label)`, `table.ApplyBorderlessStyle(c, tbl, label)`, `table.ApplySelectionStyle(state, tok, subtle)`, `table.StyleTreeRow(c, row, depth, selected)`, `table.EmptyState(c, tbl, message)`.
- Value bars & collection helpers: `table.ValueBarCell(c, o)`, `table.ValueBarScale(n, at)`, `table.ValueBarEntranceProgress(c, host, o)`, `table.ValueBarOptions`, `table.ValueBarEntranceOptions`, `table.ValueBarAnchor` (`table.ValueBarEnd`, `table.ValueBarStart`), `table.ValueBarTone` (`table.ValueBarNeutral`, `table.ValueBarAccent`, `table.ValueBarBrand`, `table.ValueBarSuccess`, `table.ValueBarWarning`, `table.ValueBarDanger`), `table.QueryBar(c, children)`, `table.CollectionNotice(c, s)`, `table.CollectionStatus`.
- Pagination: `table.PageNav(c, o)` with `table.PageNavOptions`, and `table.Pagination(c, o)` with `table.PageOptions`.
- Forms: `Table-01..03` (sortable keyed rows with checkboxes and optional row motion, column visibility menu with `ColumnLayout`, inline `ValueBarCell` magnitude bars) and `Pagination-01..02` (5-page sliding `PageNav` with spring disc, `Pagination` status and `More` load-more footer).

## State, Identity & Host Ownership

- Key `table.Table`, `table.PageNav`, and `table.Pagination` with `c.Key(...)` and bound the table viewport via `.Height(...)` or `.Grow(...)`.
- Caller owns `ui.ListState` (with `ListState.Key` returning a unique stable row ID, plus `Selection` and `Sort`), `[]ui.TableColumn` catalog, hidden column `map[string]bool`, and pagination counters (`Page`, `PageCount`, `Loaded`, `Total`).
- Retain one `table.ColumnLayout` per table and window alongside `ListState` (zero value is ready; never copy after first use).
- No public `Close()` method exists on `ui/table` (`ColumnLayout`, `Options`, `PageNavOptions`, `PageOptions`); `Table` restores any prior `state.HeaderCell` automatically on return or panic.
- The host owns authoritative sorting, row fetching, deletion, column persistence, and page/cursor loading.

## Key Contracts & Pitfalls

- `table.ColumnLayout.Project` returns only visible columns, so `Table` cell builders and `Options.HeaderCell` receive indexes into the **projected slice**—dispatch by `ui.TableColumn.ID`, handle `ListState.HeaderMenu` `col == -1` for blank areas, and handle spanning `ListState.Header` rows before indexing the projected columns.
- Keep an unsorted authoritative snapshot separate from displayed rows so clearing `Sort` restores the original supplied order; hiding a sorted column preserves `Sort`, so render a visible sort summary or clear-sort control outside the table.
- In `table.ValueBarCell`, `Scale` is computed once per column via `table.ValueBarScale`; `Unknown: true`, nonfinite, or negative values show `UnknownText` (`"—"`) with no hairline, whereas measured `0` renders a baseline hairline and positive values keep at least a 3-DIP sliver.
- Pass `table.Options{HideSortColumnSurface: true}` when pairing enhanced-SDK sortable tables with `ValueBarCell`; pass `ReduceMotion` independently to `table.Options`, `ValueBarOptions`, and `ValueBarEntranceOptions` (match `RowIndex` and `EntranceKey` with a non-nil `*ui.ListState` to share one table clock via `ValueBarEntranceProgress`; nil state or standalone calls fall back to a host-scoped clock).
- `table.PageNav` clamps out-of-range `Page` into `1..PageCount` visually without mutating caller state or firing `OnPageChange`; `OnPageChange` only emits on explicit user activation of a different enabled page while not `Busy` or `Disabled`.
- In `table.Pagination`, `More: true` replaces `OnPrevious` with a `LoadingButton` wired to `OnNext` (enabled when `!Disabled && HasMore && !Busy && OnNext != nil`); `Busy: true` marks the root `.Busy(true)` with an inline `RoleStatus` hint.

## SDK Differences

- `Table` applies `Options.SubtleSelection` quiet semantic row fill on both official MyGo v0.10.0 and enhanced SDK builds; enhanced SDK builds additionally add opt-in whole-row position springs (`motion.SetRowMotion`), Pure Black 1 DIP row selection outlines (`ApplySelectionStyle`), and the sorted-column surface tint (suppressed by `Options.HideSortColumnSurface`).

## Related & Next Hop

- Data tables, collections, and chart patterns: [patterns-data.md](../patterns-data.md)
- Hierarchical lazy-loaded trees: [tree-table.md](tree-table.md)
