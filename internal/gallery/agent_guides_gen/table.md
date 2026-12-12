---
packages: ["ui/table"]
extended: true
---

# Table & Pagination (`ui/table`)

Theme-styled virtualized data table (`table.Table`), column visibility projection (`table.ColumnLayout`), inline magnitude bar cells (`table.ValueBarCell`), query/notice helpers (`table.QueryBar`, `table.CollectionNotice`), and bounded/cursor pagination controls (`table.PageNav`, `table.Pagination`).

## Use / Do Not Use

- Use `table.Table` for flat tabular collections backed by a keyed item source and `[]ui.TableColumn`, optionally paired with `table.ColumnLayout` for toggleable column visibility and `table.ValueBarCell` for numeric ranking columns.
- Use `table.PageNav` for bounded 1-based page-number navigation (`Page`, `PageCount`, `OnPageChange`) and `table.Pagination` for collection counts or cursor-based `"Load more"` (`Total: -1`, `HasMore`, `More: true`).
- Do not use `table.Table` for expandable parent/child rows or lazy hierarchical data; use `ui/treetable`.
- Do not fabricate a synthetic `PageCount` when the backend total is unknown; use `table.Pagination` with `Total: -1` and `HasMore`.
- Do not mutate, sort, or fetch source rows inside `Table` or `HeaderCell` build closures; apply stable sorts only when sort criteria or data change.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/table`.
- Table & columns: `table.Table(items, key, columns, cell, o)` (accepting `[]T`, `func() []T`, `*ui.Signal[[]T]`, `*ui.Memo[[]T]`, or `*ui.Async[[]T]`, returning `*ui.TableElement[T, K]`), `table.Options` (`HeaderCell`, `Label`/`LabelFunc`, `ReduceMotion`/`ReduceMotionFunc`, `EmptyMessage`/`EmptyMessageFunc`, `SubtleSelection`/`SubtleSelectionFunc`, `HideSortColumnSurface`/`HideSortColumnSurfaceFunc`, `Layout`, `Sort`, `SortBy`, `CellSelect`, `Borderless`), `table.ColumnLayout` (`ColumnLayout.Project(layout, catalog, hidden)`), `table.ApplyStyle(tbl, label)`, `table.ApplyBorderlessStyle(tbl, label)`, `table.ApplySelectionStyle(list, tok, subtle)`, `table.StyleTreeRow(row, depth, selected)`, `table.EmptyState(tbl, show, message)`.
- Value bars & collection helpers: `table.ValueBarCell(o)`, `table.ValueBarScale(n, at)`, `table.ValueBarEntranceProgress(host, o)`, `table.ValueBarOptions`, `table.ValueBarEntranceOptions`, `table.ValueBarAnchor` (`table.ValueBarEnd`, `table.ValueBarStart`), `table.ValueBarTone` (`table.ValueBarNeutral`, `table.ValueBarAccent`, `table.ValueBarBrand`, `table.ValueBarSuccess`, `table.ValueBarWarning`, `table.ValueBarDanger`), `table.QueryBar(children)`, `table.CollectionNotice(s)`, `table.CollectionStatus`.
- Pagination: `table.PageNav(o)` with `table.PageNavOptions`, and `table.Pagination(o)` with `table.PageOptions` (`ValueBarCell`, `ValueBarEntranceProgress`, `CollectionNotice`, `PageNav`, and `Pagination` accept static values or `func()`, `*ui.Signal`, `*ui.Memo`, or `*ui.Async` sources).
- Forms: `Table-01..03` (sortable keyed rows with checkboxes and row motion, column visibility menu with `ColumnLayout`, inline `ValueBarCell` magnitude bars) and `Pagination-01..02` (5-page sliding `PageNav` with spring disc, `Pagination` status and `More` load-more footer).

## State, Identity & Host Ownership

- Bound the table viewport with `Height` or `Grow` on the returned `*ui.TableElement[T, K]`.
- The host supplies a stable, unique comparable key per row via `key`, the column catalog, selection sets (`SelectMany`) and sorting signals (`Options.Sort` / `Options.SortBy`), column visibility (`hidden map[string]bool`), and pagination counters (`Page`, `PageCount`, `Loaded`, `Total`).
- Retain `table.ColumnLayout` and `*ui.Signal[ui.TableLayout]` per table and window (zero `ColumnLayout` is ready; never copy after first use).
- `ui/table` has no public `Close()` method (`ColumnLayout`, `Options`, `PageNavOptions`, `PageOptions`).
- The host owns authoritative sorting, row fetching, deletion, column persistence, and page/cursor loading.

## Key Contracts & Pitfalls

- `table.ColumnLayout.Project` returns only visible columns, so `Table` cell builders and `Options.HeaderCell` receive indexes into the **projected slice**—dispatch by the projected column’s `ID`, handle `TableElement.HeaderMenu` `col == -1` for blank header areas, and handle spanning `TableElement.Header` rows before indexing projected columns.
- Keep an unsorted authoritative snapshot separate from displayed rows so clearing `Sort` restores the original supplied order; hiding a sorted column preserves `Sort`, so render a visible sort summary or clear-sort control outside the table.
- In `table.ValueBarCell`, `Scale` is computed once per column via `table.ValueBarScale`; `Unknown: true`, nonfinite, or negative values show `UnknownText` (`"—"`) with no bar, known `0` renders `Text` cleanly without a bar or baseline hairline, and positive values keep at least a 3-DIP sliver.
- Set `Options.HideSortColumnSurface: true` when sorted columns already carry value bars; set `ReduceMotion` independently on `table.Options`, `ValueBarOptions`, and `ValueBarEntranceOptions` (inside a `Table`, `ValueBarCell` and `ValueBarEntranceProgress` share the table's entrance clock; outside a `Table`, the clock belongs to `host`).
- `table.PageNav` clamps out-of-range `Page` into `1..PageCount` visually without mutating caller state or firing `OnPageChange`; `OnPageChange` only emits on explicit user activation of a different enabled page while not `Busy` or `Disabled`.
- In `table.Pagination`, `More: true` replaces `OnPrevious` with a `LoadingButton` wired to `OnNext` (enabled when `!Disabled && HasMore && !Busy && OnNext != nil`); `Busy: true` marks the root `.Busy(true)` with an inline `RoleStatus` hint.

## SDK Differences

- `Options.SubtleSelection` uses a quiet semantic fill and a 1px inset outline in pure-black OLED mode; `motion.ApplyTableRowMotion` binds row transitions to the table and its reduced-motion policy.

## Related & Next Hop

- Data tables, collections, and chart patterns: [patterns-data.md](../patterns-data.md)
- Hierarchical lazy-loaded trees: [tree-table.md](tree-table.md)
