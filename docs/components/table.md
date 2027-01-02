# Table and shared row motion

`table.Table` presents structured records through native MyGo `ui.Table`.
The first gallery form, `Table-01`, demonstrates sortable project records,
keyed native row selection, checkboxes, select-all and row movement. The primary sort
column has a subtle theme surface from its header through the body cells.
Changing the sort column moves the treatment by stable column ID. Selected
rows and cell blocks keep their selection fill.

The host owns the rows, key function, selection and sort order. Pass a slice,
signal, memo or function as the row source. Each key must uniquely identify
one record across reorders. Bind changing fields inside retained cells.
Use `s.Height` or `s.Grow` to bound a virtualized viewport. Column resizing, reordering
and horizontal scrolling remain native.

Example imports for this page:

```go
import (
	"cmp"
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
)
```

```go
type project struct{ ID, Name string }
source := ui.NewSignalFunc([]project{
	{ID: "orbit", Name: "Orbit"},
	{ID: "atlas", Name: "Atlas"},
}, nil)
selected := ui.NewSet[string]()
order := ui.NewSignal(ui.SortOrder{})
rows := ui.NewMemoFunc(func() []project {
	data, by := source.Get(), order.Get()
	if by.Column != "name" {
		return data
	}
	sorted := slices.Clone(data)
	slices.SortStableFunc(sorted, func(a, b project) int {
		if by.Descending {
			return cmp.Compare(b.Name, a.Name)
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return sorted
}, nil)
key := func(r project) string { return r.ID }
columns := []ui.TableColumn{{ID: "name", Title: "Project", Sortable: true}}
table.Table(rows, key, columns, func(r project, col int) {
	ui.Text(r.Name)
}, table.Options{Label: prop.Str("Projects"), Sort: order}).
	SelectMany(selected).KeepOffset(true).Style(s.Height(318))
```

`table.Table` returns `*ui.TableElement[T, string]`. Its `.Style(...)` method
preserves the concrete `*ui.TableElement[T, string]` pointer, whereas generic
embedded `ui.Element` modifiers such as `.Key(...)` return `ui.Element`—chain
table-specific methods (`.RowLabel(...)`, `.SelectMany(...)`, `.KeepOffset(...)`)
before calling `.Key(...)` or other `ui.Element` modifiers.

A click chooses a row, Ctrl/Cmd-click changes one choice, and Shift-click
extends the choice. Up/Down, Home/End and native range shortcuts remain MyGo's.
Column headers request sorting through `Sort`/`SortBy`; the host then supplies
rows in that order. Interactive cell contents retain their own native actions.
Scoped `theme.WithReducedMotion`, window `motion.Adopt`, and system
`ReduceMotion` flush row position animation immediately.

## Reuse with other native collections

Use `motion.ApplyRowMotion(list, reduced)` for a native list or a
tree's embedded `ListElement`, and `motion.ApplyTableRowMotion(tbl, reduced)` for a
native table. Both return the supplied control for chaining and configure
native `MoveAnimation`. A boolean signal or function lets the host change
motion policy in place. `table.Table` already applies this policy.

Only retained materialized rows travel between positions. Newly materialized
virtual rows appear immediately. Scrolling, viewport resizing, hiding and
reduced motion interrupt movement; scrolling never waits for a row spring.
Table gives every row an opaque theme-matched base fill, so moving text does
not bleed through another row; native selection and hover keep their fills.
Finite transitions settle without a permanent refresh loop. The native list
continues building only its visible/overscan rows, although key lookup or tree
flattening may still inspect the supplied data. This is not a bound on total
source-data processing.

The gallery adds a fixed, unsortable checkbox column using
`checkbox.TriState` with `checkbox.Options.HideLabel`. The label remains its
accessible name. `table.Options.HeaderCell` takes a `func(ui.Element, int)` that
can build the all/mixed checkbox in that column. Because `checkbox.TriState`
takes a writable `*ui.Signal[ui.CheckState]`, mirror a derived `ui.CheckState`
memo into a writable signal with `ui.Watch`, pass that signal to
`checkbox.TriState`, and update `selected` in its `OnClick` handler. Checkbox clicks update the same stable-ID selection without also selecting a row.
Native row Ctrl/Cmd and Shift selection remains available.

Keep an authoritative source snapshot separately from sorted rows. Derive order
from that snapshot when `Sort` changes; clearing Sort must restore supplied order,
not apply an implicit name sort. The gallery's Restore supplied order button
keeps selected IDs. Its empty-data setting replaces the sample and clears choices
of omitted rows. Both the settings and matching usage stay local to the example.

For checkable rows, bind `tbl.Select(cursor).SelectMany(selected)` and handle plain Space in `tbl.OnKey` so the list gets first use for typeahead. While the row list has focus, consume the key and toggle a visible cursor key once per press. Changing the set directly does not fire `tbl.OnChange`.

`table.Options.EmptyMessage` replaces the localized empty message; an empty string
uses the library default. The native header remains visible for zero rows.
`SubtleSelection` opts into a quiet semantic chosen-row fill and regular text
color. Pure Black adds a 1 DIP inset outline. When using the native
`CellSelect` method, also set `table.Options.CellSelect` to preserve the
cell selection styling. For direct composition, `ApplySelectionStyle`
accepts the native list (such as `tbl.Rows`), tokens and a subtle flag;
`ApplyStyle` and `ApplyBorderlessStyle` apply the shared canvas, focus ring,
optional label, and framed or borderless perimeter to a native table element;
`StyleTreeRow` styles a native `TreeBase` row; and
`EmptyState` takes the table element, a visibility binding and a message.

Parent/child selection, lazy children and branch expansion are provided by
[TreeTable](tree-table.md), with their own interaction contracts. Tree expansion
must not be inferred from an animation or a row's visual position. Bounded
1-based page-number navigation (`table.PageNav`, `Pagination-01`) and unknown-total
status or load-more controls (`table.Pagination`, `Pagination-02`) are documented
in [Pagination](pagination.md). With `PageOptions.More` enabled, Load more
uses the `OnNext` callback. The host supplies the page's rows to `Table`.

`table.QueryBar` wraps caller-built search and filter fields in a toolbar with
a localized accessible name. `table.CollectionNotice` uses the window locale
for availability status and preserves the host's error detail and retained rows.

Software-native tests verify interaction and motion timing; they do not
establish hardware GPU or browser frame rates. The pinned Web accessibility
bridge limitation remains documented in [publishing](../architecture/publish-web.md#web-accessibility-support).

The native scrolling benchmark exercises 1,000 supplied rows in a
480×260 software Tester with reduced motion enabled.

```sh
go test ./tests/table -run '^$' -bench '^BenchmarkTableUnadoptedScroll$' -benchmem
```

## Column visibility

`Table-02` (`#components/Table-02`) adds a compact
Columns check-menu to the same native table. The trailing trigger opens checked field
choices, and each choice updates the table immediately. The menu uses
`menu.DropdownMenu` check items.

The host retains the complete `[]ui.TableColumn` catalog, a map of hidden
IDs, default hidden IDs, a layout signal, row data, selection and sorting.
Give every column a unique nonempty ID; translated or duplicate titles are
safe. Keep required IDs out of the hidden map. The gallery requires `selection`
and `name`; their disabled checked menu entries say “Required, always visible”.
Do not derive defaults or identities from titles.

Retain one `table.ColumnLayout` per table/window. Its zero value is ready.
Replace the first example from `columns :=` onward, keeping `rows`, `key`,
`order` and `selected`. The host supplies `catalog`, `renderSelectAll` and `renderCellByID`.
Only a visibility change remounts the table here.

```go
var columnLayout table.ColumnLayout
hidden := map[string]bool{}
initial := ui.TableLayout{}
visible := ui.NewSignalFunc(columnLayout.Project(&initial, catalog, hidden), nil)
layout := ui.NewSignalFunc(initial, ui.TableLayout.Equal)
checked := make(map[string]*ui.Signal[bool])
group := menu.MenuGroup{ID: "fields"}
for _, field := range catalog {
	id := field.ID
	checked[id] = ui.NewSignal(!hidden[id])
	group.Items = append(group.Items, menu.Entry{
		ID: id, Label: field.Title, Checked: checked[id], KeepOpen: true,
		Disabled: id == "selection" || id == "name",
	})
}
menu.DropdownMenu(ui.NewSignal(false), []menu.MenuGroup{group}, menu.Options{
	Label: prop.Str("Columns"),
	OnAction: func(id string) {
		hidden[id] = !checked[id].Peek()
		current := layout.Peek()
		columns := columnLayout.Project(&current, catalog, hidden)
		layout.Set(current)
		visible.Set(columns)
	},
})
ui.Dynamic(func() {
	columns := visible.Get()
	headerCell := func(header ui.Element, col int) {
		if columns[col].ID == "selection" {
			renderSelectAll(header)
		}
	}
	table.Table(rows, key, columns, func(r project, col int) {
		renderCellByID(r, columns[col].ID)
	}, table.Options{HeaderCell: headerCell, Label: prop.Str("Projects"), Layout: layout, Sort: order}).
		SelectMany(selected).KeepOffset(true).Style(s.Height(336))
})
```

The `HeaderCell` hook and native Table cell builder receive indexes into the
**projected slice**, even when the visual order changes. Dispatch regular cells,
column headers and their actions by `columns[col].ID`. Handle `TableElement.HeaderMenu`'s `col == -1` separately for
the blank header area. If you supply spanning rows with `TableElement.Header`,
handle those rows before indexing. MyGo calls their cell builder with `col == 0`
even when no columns are visible. The [executable public example](../../tests/table/columns_test.go)
shows the callback boundary. The [complete menu consumer](../../tests/table/columns_example_test.go)
is also exercised through the public API. `Table-02`'s copyable usage includes the
original row checkboxes, header selection and complete menu composition.

Each checkable entry has a writable signal. `OnAction` reads the updated
value and records its inverse as the hidden flag. Keep the trigger and open
signal outside the dynamic table so the menu stays open.
`Disabled` required entries remain readable. Native menu scrolling,
ellipsis with full accessible labels, keyboard reveal, Space/Enter, Escape and
focus return handle constrained windows and longer finite catalogs.

### Layout and defaults

MyGo preserves resized widths by ID, but dragging visible headers writes only
visible IDs to `TableLayout.Order`. `ColumnLayout.Project` fills that gap:
visible movable IDs replace their prior slots while hidden IDs retain theirs.
For example, `name, owner, due, score` → hide owner → move score before due →
restore owner becomes `name, owner, score, due`. The owner's resized width
survives. MyGo places fixed columns using the projected catalog. A partial
order preserves their retained slots even when MyGo reports a different screen
position.

`Project` reconciles the order on its layout argument. To persist the full
order, publish the reconciled layout from the host's visibility handler
before updating the visible column signal. Widths stay in the layout signal.
The selection and sort bindings survive a remount. Focus, scroll position
and in-progress drags belong to the old table. Restore focus or scroll
explicitly when required.

Pass host changes to `TableLayout.Order` before projection. A complete order replaces
all slots. A subset reorders the movable IDs it names. Existing catalog IDs
retain their slots. Removed IDs leave the retained order, and newly added IDs
append in catalog order. The host's widths and hidden map remain untouched,
including preferences for removed IDs. Prune those explicitly when their
retention is inappropriate.
Reintroducing a removed ID appends its slot and uses any host-retained width and
visibility. Changing an ID creates a new identity. This is a bounded catalog
reconciliation rule, not an arbitrary schema migration facility. No global state,
persistence service or render-time reinitialization is involved.

Restore default visible columns copies the host's default hidden map, keeping it
non-nil for future edits. Update the check signals and project the visible
columns again. In `Table-02` that map is empty, so all six fields return.
It preserves widths, order, selected rows, sorting and data. Applications can
provide a different default set while retaining their required fields. Restoring
widths/order is a separate host action; assigning a complete `TableLayout.Order` is
sufficient for an explicit order reset.

Hiding a sorted column keeps `Sort`/`SortBy` unchanged. Keep a host-owned visible
sort summary (translated title, direction, and hidden marker) plus a clear-sort
action outside the table. `Table-02` uses Restore supplied order to cancel that
sort without changing selected IDs. Hiding/showing fields neither deletes row
data nor fetches anything. Row identity, source changes and sorting remain host
responsibilities as in `Table-01`.

## Value bar ranking

`Table-03` (`#components/Table-03`) pairs native
sortable `table.Table` columns with inline low-contrast magnitude bars rendered
by `table.ValueBarCell`. Callers retain their rows, layout, sort order,
formatting, and unit labels; `table.ValueBarScale` derives one shared positive
upper bound per metric column so every row in that column is judged on the same
scale. Compute it once per data snapshot. In this example `rows` is a slice
of readings. Call `renderHours` with the reading index from the host's cell
builder. For live data, pass a reactive value getter as the first argument to
`table.ValueBarCell` with a concrete `table.ValueBarOptions` whose reactive
fields bind the current reading and memoized scale.

```go
hoursScale := table.ValueBarScale(len(rows), func(i int) (float64, bool) {
	return rows[i].Hours, rows[i].Known
})
renderHours := func(row int) {
	r := rows[row]
	table.ValueBarCell(r.Hours, table.ValueBarOptions{
		Scale:       func() float64 { return hoursScale },
		Text:        prop.Str(fmt.Sprintf("%.1f", r.Hours)),
		Unit:        prop.Str("h"),
		Unknown:     prop.Flag(!r.Known),
		Tone:        table.ValueBarAccent,
		RowIndex:    row,
		EntranceKey: entranceKey,
	})
}
```

Set `HideSortColumnSurface: prop.True` in `table.Options` to suppress the
sorted-column tint behind inline bars while keeping the native sort arrow.

Each value-bar cell pairs a dedicated leading bar lane with a trailing
right-aligned tabular numeric readout column (`s.FontFeatures("tnum")`)
separated by a clean gap, so bars never overlap digits across Light, Dark, Pure
Black OLED, and High Contrast themes. Inside `table.Table` and
`table.DetailTable`, cells in the same column share a stable readout column
width sized to the column's widest reading so bar baselines stay aligned across
rows, sorts, and virtualized scrolling without row-to-row jitter. As a column
narrows, the bar lane shrinks first and collapses cleanly to zero width before
the readout truncates. Readout ink retains full semantic token contrast on
every frame, and assistive technology receives the exact `Text` and `Unit` from
frame 0 even while visual count-up motion is running. Measured zero shows its
formatted reading in secondary text. Unknown or missing values
(`Unknown: prop.True`, nonfinite or negative inputs) display `UnknownText`
(default `"—"`). Neither draws a bar or a baseline. Any positive finite value
with a valid scale retains a `min(trackWidth, 3 DIP)` settled sliver so tiny
non-zero magnitudes are never conflated with zero. If `Value` exceeds a valid
`Scale`, the bar saturates the available bar lane without encroaching on the
readout column and keeps the exact readout.

By default (`ValueBarEnd`), bars anchor to the trailing edge of the bar lane
beside the readout column and grow toward the leading edge; callers may opt into
`ValueBarStart` to anchor at the leading edge of the bar lane and grow toward
the readout. Both anchors mirror automatically in RTL. On
first mount—or when `EntranceKey` changes—rows keep fixed geometry while an
entrance clock sweeps each horizontal bar from its anchor edge
(`2100ms`, `200ms` capped row stagger; customizable via `EntranceDuration` and
`EntranceStagger`) and counts up numeric readouts in lockstep before settling
idle. Cells built directly in the `table.Table` cell callback share
one clock. Plain numeric columns can join it via
`table.ValueBarEntranceProgress`. Outside the callback each cell host
owns its own clock. Supply `FormatValue` whenever custom or rescaled formatting (such as
percentages where `Value: 0.123` renders `"12.3%"`) should animate; when
`FormatValue` is nil, `ValueBarCell` animates `Text` only when it contains a
single unambiguous decimal readout matching `Value` and otherwise displays
`Text` verbatim. In a cell callback,
pass the same row index and entrance key as the corresponding bar (and matching `ValueBarEntranceOptions.Stagger` when overriding the per-row stagger); set
`ValueBarEntranceOptions.Static: true` for cells whose visual output does not
vary during entrance (such as known zero or unknown values) so they join the
table's entrance generation without scheduling animation frames on their own. This example
uses a known `cost` and matching `table.ValueBarEntranceOptions` in `o`. The readout
keeps the exact value in its accessible label.

```go
host := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(26), s.Align(s.Center), s.Justify(s.End))
progress := table.ValueBarEntranceProgress(host, o)
exact := fmt.Sprintf("$%.2f", cost)
host.Children(func() {
	ui.Text(func() string {
		return fmt.Sprintf("$%.2f", cost*float64(progress.Get()))
	}).Style(s.FontFeatures("tnum")).Label(exact)
})
```

Set `table.Options.SkipEntrance` to `true` when restoring a table or mounting
refreshed data. Bars and readouts render their final values on the first frame,
and `table.ValueBarEntranceProgress` returns a reader at 1. Later changes to
a live `EntranceKey` replay the entrance. Sorting still moves retained rows.

The shared clock preserves the settled generation when virtual rows leave
and return or keyed rows reorder. Inside a `Hidden(true)` container the table stays mounted and elapsed entrance time
continues advancing, matching native MyGo `Hidden` semantics; unmounting and
remounting the table starts a fresh entrance by default. Enabling system `Preferences.ReduceMotion`, `Context.Instant()`, window
`motion.Adopt`, or scoped `theme.WithReducedMotion` settles both row motion
and the shared entrance clock, as does hiding or deactivating the window.

The entrance uses native MyGo layout, canvas painting and `ui.OnFrame`.

## Inline details

`Table-04` uses `table.DetailTable` for independently expandable rows. Pass
ordinary sort and layout signals in `table.DetailOptions[T].Table`. Retain
a `*ui.Set[string]` in `Expanded`, bind the disclosure button's expanded
state to `Has(id)` and call `Toggle(id)` on activation. Sort and filter
the parent records only. Each open key inserts one measured panel below
its record. A hidden row keeps its expansion until the host clears the key.
For a short table in a scrolling page, set `table.Options{FitContent: true}`
and omit `Height` and `Grow`. The table measures rows and panels together.
The header scrolls with the page. For large collections, keep a bounded
viewport to virtualize rows and keep the header visible. Render details
from available data and perform I/O outside the renderer.
For short fields, use [Descriptions](descriptions.md) with `Inline: true`
inside the panel. Each value stays next to its label as the table narrows.
Metric columns that render `table.ValueBarCell` for the active sort column
keep the same dedicated leading bar lane and stable trailing readout alignment,
while inactive metric columns align their readings cleanly with their headers.

[Implementation](../../ui/table)
