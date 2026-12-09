# Table and shared row motion

`table.Table` presents structured records through native MyGo `ui.Table`.
The first gallery form, `Table-01`, demonstrates sortable project records,
keyed native row selection, explicit checkboxes/select-all and finite whole-row position transitions. In enhanced builds the primary sort
column has a subtle theme surface from its full header through the body cells;
changing the sort column moves the treatment by stable column ID. Selected
rows and cell blocks keep their native selection fill. Official builds retain
the upstream table appearance.

The host retains its `ui.ListState`, rows, `ui.Selection` and `ui.SortOrder`.
Set `ListState.Key` to a unique stable object ID and apply a stable sort only
when the requested order or source data changes. `Table` never sorts or fetches
data during rendering. Call `Height` or `Grow` on the returned native element
to bound its viewport. Column widths, resize/reorder state and horizontal
scrolling remain native. Every supplied field remains reachable in narrow
containers.

Example imports for this page:

```go
import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/checkbox"
    "github.com/mira-lake/mila-ui/ui/motion"
    "github.com/mira-lake/mila-ui/ui/table"
)
```

```go
list.Key = func(i int) any { return rows[i].ID }
list.Selection = &selected
list.Sort = &sort
list.KeepOffset = true
table.Table(c, &list, columns, len(rows), cell, table.Options{
    Label: "Projects",
}).Height(318)
```

A click chooses a row, Ctrl/Cmd-click changes one choice, and Shift-click
extends the choice. Up/Down, Home/End and native range shortcuts remain MyGo's.
Column headers request sorting through `Sort`/`SortBy`; the host then supplies
rows in that order. Interactive cell contents retain their own native actions.
`table.Options.ReduceMotion` flushes row position animation. System ReduceMotion
is also respected.

## Reuse with other native collections

`motion.SetRowMotion(&list, reduced)` enables the same row position spring for
native `ui.List`, `ui.Table`, `ui.Outline` and `ui.OutlineTable`. It returns
whether the selected SDK has the capability. Call it before constructing the
collection; for an outline, pass `&outline.List`. It holds no elements, data
snapshots, timers or host callbacks. The existing MyGo `Element.Transition`
engine supplies the spring; this is a collection integration, not another
animation engine.

Row motion requires the explicit [enhanced SDK build](../architecture/sdk-enhancements.md).
Official MyGo v0.10.0 provides the same table and native interactions with
immediate reordering; `SetRowMotion` returns false. Both builds use the same
component source and host models.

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
`checkbox.CheckboxState` with `checkbox.Options.HideLabel`. The label remains its
accessible name. `table.Options.HeaderCell` takes a `func(ui.Element, int)` that
can build the all/mixed checkbox in that column. For a non-nil state, the
handler overrides `state.HeaderCell` only during the current build. `Table`
restores the previous hook after nested builds and during panic unwinding. A
nil option uses the state's handler, and a nil state uses native headers.
Checkbox clicks update the same stable-ID selection without also selecting a row.
Native row Ctrl/Cmd and Shift selection remains available.

Keep an authoritative source snapshot separately from sorted rows. Derive order
from that snapshot when `Sort` changes; clearing Sort must restore supplied order,
not apply an implicit name sort. The gallery's Restore supplied order button
keeps selected IDs. Its empty-data setting replaces the sample and clears choices
of omitted rows. Both the settings and matching usage stay local to the example.

`table.Options.EmptyMessage` replaces the localized empty message; an empty string
uses the library default. The native header remains visible for zero rows.
`SubtleSelection` opts into a quiet semantic chosen-row fill and regular text
color in `Table` across both official MyGo v0.10.0 and enhanced SDK builds
(while preserving column-resize grip accents); Pure Black adds a 1 DIP
selection outline in the enhanced SDK. These options never change which rows
are chosen. `Table` already applies `SubtleSelection` and builds the empty
state from `EmptyMessage`. Use `ApplySelectionStyle` (enhanced SDK hook for
direct native collection callers) and `EmptyState` when composing those
features directly with native collections.

Parent/child selection, lazy children and row reveal/exit poses are provided by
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

The reproducible native integration benchmark uses 10,000 supplied rows in a
600×400 software Tester and compares opt-in position tracking with the same
native collection without it (idle rebuilds, not browser frame rate):

```sh
python3 enhancements/mygo-v0.10.0/build.py test github.com/egoist/mygo/ui \
    -run '^$' -bench '^BenchmarkCollectionRowMotion$' -benchmem
```

## Column visibility

`Table-02` (`#components/table-columns`, numeric alias `460`) adds a compact
Columns check-menu to the same native table. The trailing trigger opens checked field
choices, and each choice updates the table immediately. The table reuses native
Table, `menu.DropdownMenu` check items and existing checkbox styling; it adds no
external runtime.

The host retains the complete `[]ui.TableColumn` catalog, a `map[string]bool` of
hidden IDs, default hidden IDs, `ui.ListState`, row data, selection and sorting.
Give every column a unique nonempty ID; translated or duplicate titles are
safe. Keep required IDs out of the hidden map. The gallery requires `selection`
and `name`; their disabled checked menu entries say “Required, always visible”.
Do not derive defaults or identities from titles.

Retain one `table.ColumnLayout` per table/window. Its zero value is ready:

```go
// Retained with the host's ListState, initialized once per table/window:
var columnLayout table.ColumnLayout
hidden := map[string]bool{} // Host defaults: all fields visible.

// During each build, including builds with no hidden fields:
columns := columnLayout.Project(&list.Columns, catalog, hidden)
headerCell := func(header ui.Element, col int) {
    if columns[col].ID == "selection" { renderSelectAll(header) }
}
table.Table(c, &list, columns, len(rows), func(row, col int) {
    renderCellByID(rows[row], columns[col].ID)
}, table.Options{HeaderCell: headerCell, Label: "Projects"}).Height(336)
```

The `HeaderCell` hook and native Table cell builder receive indexes into the
**projected slice**, even when the visual order changes. Dispatch regular cells,
column headers and their actions by `columns[col].ID`. Handle `ListState.HeaderMenu`'s `col == -1` separately for
the blank header area. If you supply spanning rows with `ListState.Header`,
handle those rows before indexing. MyGo calls their cell builder with `col == 0`
even when no columns are visible. The [executable public example](../../tests/table/columns_test.go)
shows the callback boundary. The [complete menu consumer](../../tests/table/columns_example_test.go)
is also exercised through the public API. `Table-02`'s copyable usage includes the
original row checkboxes, header selection and complete menu composition.

For each entry in the **complete** catalog, derive a local bool `on :=
!hidden[id]` and pass `Checked: &on, KeepOpen: true` to a `menu.Entry`.
Store those pointers by ID for the current build. `menu.Options.OnAction`
consumes `hidden[id] = !*checked[id]` after the menu edits that bool; it must not
invert the bool again. Give the trigger its own stable key and retained open
bool. `Disabled` required entries remain readable. Native menu scrolling,
ellipsis with full accessible labels, keyboard reveal, Space/Enter, Escape and
focus return handle constrained windows and longer finite catalogs.

### Layout and defaults

MyGo preserves resized widths by ID, but dragging visible headers writes only
visible IDs to `ListState.Columns.Order`. `ColumnLayout.Project` fills that gap:
visible movable IDs replace their prior slots while hidden IDs retain theirs.
For example, `name, owner, due, score` → hide owner → move score before due →
restore owner becomes `name, owner, score, due`. The owner's resized width
survives. MyGo places fixed columns using the projected catalog. A partial
order preserves their retained slots even when MyGo reports a different screen
position.
The adapter reconciles order and projects columns. Table keeps its identity, row
selection, focus and scroll state. A scroll offset beyond the new extent clamps
naturally. Hiding a control removes that control; it cannot retain focus while
absent. An in-progress native drag ends when its pressed column disappears.

Pass host changes to `Columns.Order` before projection. A complete order replaces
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
non-nil for future edits. In `Table-02` that map is empty, so all six fields return.
It preserves widths, order, selected rows, sorting and data. Applications can
provide a different default set while retaining their required fields. Restoring
widths/order is a separate host action; assigning a complete `Columns.Order` is
sufficient for an explicit order reset.

Hiding a sorted column keeps `Sort`/`SortBy` unchanged. Keep a host-owned visible
sort summary (translated title, direction, and hidden marker) plus a clear-sort
action outside the table. `Table-02` uses Restore supplied order to cancel that
sort without changing selected IDs. Hiding/showing fields neither deletes row
data nor fetches anything. Row identity, source changes and sorting remain host
responsibilities as in `Table-01`.
## Value bar ranking

`Table-03` (`#components/table-value-bars`, numeric alias `784`) pairs native
sortable `table.Table` columns with inline low-contrast magnitude bars rendered
by `table.ValueBarCell`. Callers retain their rows, `ui.ListState`, sort order,
formatting, and unit labels; `table.ValueBarScale` derives one shared positive
upper bound per metric column so every row in that column is judged on the same
scale.

```go
hoursScale := table.ValueBarScale(len(rows), func(i int) (float64, bool) {
    return rows[i].Hours, rows[i].Known
})
table.ValueBarCell(c, table.ValueBarOptions{
    Value:        r.Hours,
    Scale:        hoursScale,
    Text:         fmt.Sprintf("%.1f", r.Hours),
    Unit:         "h",
    Unknown:      !r.Known,
    Tone:         table.ValueBarAccent,
    RowIndex:     row,
    EntranceKey:  entranceKey,
    ReduceMotion: reduceMotion,
})
```

Pass `table.Options{HideSortColumnSurface: true}` to suppress the enhanced
SDK's sorted-column vertical surface tint behind inline value bars while
keeping the native sort arrow in the header. The official SDK has no
sorted-column surface tint and is unaffected by this option.

Each value-bar cell keeps tabular numerals (`FontFeatures("tnum")`) pinned to
the trailing edge of the cell so exact readings remain the visual focus across
Light, Dark, Pure Black OLED, and High Contrast themes. Readout ink retains full
semantic token contrast on every frame, and assistive technology receives the
exact `Text` and `Unit` from frame 0 even while visual count-up motion is
running. Measured zero draws its formatted zero reading alongside a subtle
anchor-edge baseline hairline, whereas unknown or missing values
(`Unknown: true`, nonfinite, or negative inputs) display `UnknownText` (default
`"—"`) with no bar and no hairline. Any positive finite value with a valid scale
retains a `min(width, 3 DIP)` settled sliver so tiny non-zero magnitudes are
never conflated with zero. If `Value` exceeds a valid `Scale`, the bar length
saturates at the full available width and the readout keeps the original value.

By default (`ValueBarEnd`), bars anchor to the trailing edge behind the numeric
reading; callers may opt into `ValueBarStart` for leading-edge alignment. On
first mount—or when `EntranceKey` changes—rows keep fixed geometry while an
entrance clock sweeps each horizontal bar from its anchor edge
(`2100ms`, `200ms` capped row stagger; customizable via `EntranceDuration` and
`EntranceStagger`) and counts up numeric readouts in lockstep before settling
idle. Inside a `table.Table` with a non-nil `*ui.ListState`, cells share one
table-scoped clock (and plain numeric columns can join it via
`table.ValueBarEntranceProgress`); with a nil state or outside a `Table`, the
clock belongs to each cell host instead. Supply `FormatValue` whenever custom or rescaled formatting (such as
percentages where `Value: 0.123` renders `"12.3%"`) should animate; when
`FormatValue` is nil, `ValueBarCell` animates `Text` only when it contains a
single unambiguous decimal readout matching `Value` and otherwise displays
`Text` verbatim. In a cell callback,
pass the same row index and entrance key as the corresponding bar. This example
uses a known `cost` and passes matching entrance options in `o`. The readout
keeps the exact value in its accessible label.

```go
host := ui.Row(c).FillWidth().MinWidth(0).MinHeight(26).AlignItems(ui.Center).Justify(ui.End)
p := table.ValueBarEntranceProgress(c, host, o)
shown, exact := fmt.Sprintf("$%.2f", cost*float64(p)), fmt.Sprintf("$%.2f", cost)
host.Children(func() { ui.Text(c, shown).FontFeatures("tnum").Label(exact) })
```

With a non-nil `*ui.ListState`, the entrance clock belongs to the `table.Table`
instance rather than virtualized row elements, so scrolling rows out of view and
back or reordering keyed rows preserves the settled generation without replaying
from zero (with a nil state or outside a `Table`, each cell host owns its own
clock). Inside
a `Hidden(true)` container the table stays mounted and elapsed entrance time
continues advancing, matching native MyGo `Hidden` semantics; unmounting and
remounting the table starts a fresh entrance. Enabling
system `Preferences.ReduceMotion` or `Context.Instant()` settles the shared
clock, as does hiding or deactivating the window. For a host-level motion
setting, pass it to `ValueBarOptions.ReduceMotion` and
`ValueBarEntranceOptions.ReduceMotion` as well as to
`table.Options.ReduceMotion`, which only controls row motion.

The entrance uses native MyGo layout, canvas painting and `Element.AnimateTo`.

[Implementation](../../ui/table)
