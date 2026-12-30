---
packages: ["ui/table"]
extended: true
---

# Table & Pagination (`ui/table`)

Theme-styled virtualized data table (`table.Table`), column visibility projection (`table.ColumnLayout`), inline magnitude bar cells (`table.ValueBarCell`), query/notice helpers (`table.QueryBar`, `table.CollectionNotice`), and bounded/cursor pagination controls (`table.PageNav`, `table.Pagination`).

## Use / Do Not Use

- Use `table.Table` for flat tabular collections backed by a keyed item source and `[]ui.TableColumn`, optionally paired with `table.ColumnLayout` for toggleable column visibility and `table.ValueBarCell` for numeric ranking columns. Use `table.DetailTable` when rows need independent, full-width inline panels.
- Use `table.PageNav` for bounded 1-based page-number navigation (`Page`, `PageCount`, `OnPageChange`) and `table.Pagination` for collection counts or cursor-based `"Load more"` (`Total: -1`, `HasMore`, `More: true`).
- Do not use `table.Table` for expandable parent/child rows or lazy hierarchical data; use `ui/treetable`.
- Do not fabricate a synthetic `PageCount` when the backend total is unknown; use `table.Pagination` with `Total: -1` and `HasMore`.
- Do not mutate, sort, or fetch source rows inside `Table` or `HeaderCell` build closures; apply stable sorts only when sort criteria or data change.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/table`.
- Table & columns: `table.Table(items, key, columns, cell, o)` (accepting `[]T`, `func() []T`, `*ui.Signal[[]T]`, or `*ui.Memo[[]T]` with `key func(T) string`, returning `*ui.TableElement[T, string]`), `table.Options` (`HeaderCell`, `Label prop.Text`, `EmptyMessage prop.Text`, `SubtleSelection prop.Bool`, `HideSortColumnSurface prop.Bool`, `Layout`, `Sort`, `SortBy`, `CellSelect`, `Borderless`, `SkipEntrance`), `table.ColumnLayout` (`ColumnLayout.Project(layout, catalog, hidden)`), `table.ApplyStyle(tbl, label)`, `table.ApplyBorderlessStyle(tbl, label)`, `table.ApplySelectionStyle(list, tok, subtle)`, `table.StyleTreeRow(row, depth, selected)`, `table.EmptyState(tbl, show, message)`.
- Value bars & collection helpers: `table.ValueBarCell(value, o)` (`value` satisfies `ui.FloatValue`), `table.ValueBarScale(n, at)`, `table.ValueBarEntranceProgress(host, o)`, `table.ValueBarOptions`, `table.ValueBarEntranceOptions` (including `Stagger`), `table.ValueBarAnchor` (`table.ValueBarEnd`, `table.ValueBarStart`), `table.ValueBarTone` (`table.ValueBarNeutral`, `table.ValueBarAccent`, `table.ValueBarBrand`, `table.ValueBarSuccess`, `table.ValueBarWarning`, `table.ValueBarDanger`), `table.QueryBar(children)`, `table.CollectionNotice(o)` with `table.CollectionNoticeOptions`.
- Pagination: `table.PageNav(page, pageCount, o)` (`page`, `pageCount` satisfy `prop.IntValue`: static `int` or `func() int` getter from a signal or memo, not `*ui.Signal` or `*ui.Memo` directly) with `table.PageNavOptions`, and `table.Pagination(o)` with `table.PageOptions`. Disable pagination controls via native `.Disabled(...)`, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- `Table-01..03` cover sortable keyed rows with checkboxes and row motion, column visibility with `ColumnLayout`, and `ValueBarCell` side-by-side magnitude bars with trailing tabular readouts.
- `Table-04` uses `table.DetailTable(items, key, columns, cell, o)` with `table.DetailOptions[T]`. Pass ordinary options in `Table`, retain `Expanded *ui.Set[string]`, and render full-width content in `Detail`. Bind a cell button's expanded state to membership and toggle the parent key. Order only the parent records. Metric columns can pair `ValueBarCell` on the active sort column so bars stay separated from right-aligned readouts. For short readings, place `descriptions.Descriptions` with `descriptions.Options{Inline: true}` in the panel so labels and values wrap together.
- `Pagination-01..02` cover a five-page sliding `PageNav` and a `Pagination` status with a `More` footer.

## State, Identity & Host Ownership

- For short tables in a scrolling page, use `table.Options{FitContent: true}` without a height. Rows and open panels determine the height. For large collections, keep the default and set `Height` or `Grow` to bound and virtualize the viewport.
- For checkable rows, bind the cursor with `ui.TableElement.Select` alongside `ui.TableElement.SelectMany` and handle plain Space in tbl.OnKey so the list gets first use for typeahead. While the row list has focus, consume the key and toggle a visible cursor key once per press. Changing the set directly does not fire tbl.OnChange.
- The host supplies a stable, unique string key per row via `key`, the column catalog, selection sets (`SelectMany`) and sorting signals (`Options.Sort` / `Options.SortBy`), column visibility (`hidden map[string]bool`), and pagination counters (`page`, `pageCount`, `Loaded`, `Total`).
- Retain `table.ColumnLayout` and `*ui.Signal[ui.TableLayout]` per table and window (zero `ColumnLayout` is ready; never copy after first use).
- `ui/table` has no public `Close()` method (`ColumnLayout`, `Options`, `PageNavOptions`, `PageOptions`).
- The host owns authoritative sorting, row fetching, deletion, column persistence, and page/cursor loading.

## Key Contracts & Pitfalls

- `table.ColumnLayout.Project` returns only visible columns, so `Table` cell builders and `Options.HeaderCell` receive indexes into the **projected slice**—dispatch by the projected column’s `ID`, handle `TableElement.HeaderMenu` `col == -1` for blank header areas, and handle spanning `TableElement.Header` rows before indexing projected columns.
- Keep an unsorted authoritative snapshot separate from displayed rows so clearing `Sort` restores the original supplied order; hiding a sorted column preserves `Sort`, so render a visible sort summary or clear-sort control outside the table.
- In `table.ValueBarCell`, the default layout places a dedicated leading bar lane beside a trailing right-aligned tabular readout column (`tnum`) whose width stabilizes per table column to the widest reading and shrinks the bar to zero before truncating the readout in narrow columns; `Scale` is computed once per column via `table.ValueBarScale`, `Unknown` (`prop.Bool`), nonfinite, or negative values show `UnknownText` (`"—"`) with no bar, known `0` renders `Text` cleanly without a bar or baseline hairline, positive values keep at least a 3-DIP sliver, and values above `Scale` saturate the bar lane while keeping exact `Text`.
- Set `table.Options.HideSortColumnSurface` to `prop.True` to hide the sorted column tint. Set `table.Options.SkipEntrance` to true to settle the shared bars and readouts on mount. Row reordering and later `EntranceKey` changes still animate unless motion is reduced. Outside a table, each host owns its entrance clock.
- `table.PageNav` clamps out-of-range `page` into `1..pageCount` visually without mutating caller state or firing `OnPageChange`; `OnPageChange` only emits on explicit user activation of a different enabled page while not `Busy` or disabled via `.Disabled(...)`.
- In `table.Pagination`, `More: true` replaces `OnPrevious` with a `LoadingButton` wired to `OnNext` (enabled when not disabled, `HasMore` is true, not `Busy`, and `OnNext != nil`); `Busy` (`prop.Bool`) marks the root `.Busy(true)` with an inline `RoleStatus` hint.

## SDK Differences

- `Options.SubtleSelection` uses a quiet semantic fill and a 1px inset outline in pure-black OLED mode; `motion.ApplyTableRowMotion` binds row transitions to the table and its reduced-motion policy.

## Related & Next Hop

- Data tables, collections, and chart patterns: [patterns-data.md](../patterns-data.md)
- Hierarchical lazy-loaded trees: [tree-table.md](tree-table.md)
