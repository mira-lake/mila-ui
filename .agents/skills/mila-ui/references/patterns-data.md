# Lists, Trees, Tables, Badges, Meters & Data Visualization Patterns

Package sources include [list](../../../../ui/list), [reorderlist](../../../../ui/reorderlist), [table](../../../../ui/table), [treetable](../../../../ui/treetable), [filetree](../../../../ui/filetree), [descriptions](../../../../ui/descriptions), [badge](../../../../ui/badge), [tag](../../../../ui/tag), [meter](../../../../ui/meter), [status](../../../../ui/status), [machineview](../../../../ui/machineview), [chart](../../../../ui/chart), [gauge](../../../../ui/gauge), [timer](../../../../ui/timer), [skeleton](../../../../ui/skeleton), [spinner](../../../../ui/spinner), [progressring](../../../../ui/progressring), [scrollprogress](../../../../ui/scrollprogress).

## 1. Choosing Collection & Status Primitives

| Need | Package & API | Notes |
| --- | --- | --- |
| Status label, icon and ink | `status.State` | Use `Text(c)`, `Glyph()` and `Color(c)` for the same state. |
| Discrete service status history & legend | `status.Bar` / `BarLegend` (`StatusBar-01`) | Share `*status.BarInspection` for bidirectional legend spotlighting; stable `BarSegment.ID` enables in-place color updates |
| Collapsible multi-machine service status overview | `machineview.View` (`MachineView-01`) | Retain `machineview.State`; collapsed rows synthesize worst-case rollups across aligned service intervals |
| Compact rows, actions, timeline | `list.List` (`List-01`..`03`, `Timeline-01`) | Finite `Limit` window; host owns `SelectedID` & expansion |
| Drag/keyboard-reordered priority list | `reorderlist.List` / `Groups` (`ReorderableList-01`..`05`) | Use `reorderlist.MoveSlice` in `OnReorder`; grip drag |
| Virtualized sortable data table & pagination | `table.Table` + `table.ColumnLayout` (`Table-01`..`03`), `table.PageNav` (`Pagination-01`), `table.Pagination` (`Pagination-02`) | Host owns `ui.ListState`, sort order, page state & cell data |
| Hierarchical table w/ cascading checks | `treetable.TreeTable` (`TreeTable-01`..`03`) | `NewTreeTableState`; call `State.Close()` on teardown |
| Workspace explorer & file status | `filetree.FileTree` (`FileTree-01`..`10`) | Virtualized; `RetainFileNodes` preserves expansion |
| Key-value object metadata | `descriptions.Descriptions` + `PathValue` (`Descriptions-01`..`09`) | `Compact`, `Bordered`, `Vertical`, `MinColumnWidth` |
| Counts, dots, online presence | `badge.Badge` / `BadgeBox` / `PresenceAvatar` (`Badge-01`..`06`) | Wrap with `badge.WithCutoutColor` on tinted cards |
| Status/category/removable pills | `tag.Tag` / `LinkTag` / `CheckableTag` (`Tag-01`..`07`) | `OnClose` shows remove button; host owns slice |
| Capacity, usage & reading rows | `meter.CapacityBar` / `CapacityReading` / `ReadingRow` / `UsageMeter` (`UsageMeter-01`..`06`, `CapacityBar-01`..`02`, `ReadingRow-01`..`04`) | `Unknown: true` renders empty track distinct from `0` |
| Time-series, distributions & 3D telemetry | `chart.Sparkline` / `LineChart` / `AreaChart` / `BarChart` / `PieChart`, `gauge.Gauge`, `heatmap.ActivityHeatmap`, `terrain.ActivityTerrain` | Host supplies snapshots; `BarChart` supports segmented stacks, shares & external highlight; zero background sampling |
| Duration & event timestamps | `timer.Timer`, `timer.Controls`, `timer.RelativeTime` (`Timer-01`..`07`, `RelativeTime-01`..`02`) | Host supplies `Now` and owns clock ticks |
| Loading states | `spinner.Spinner`, `progressring.Ring`, `skeleton.Group` (`Spinner-01`, `ProgressRing-01`, `Skeleton-01`..`08`) | Indeterminate orbit vs discrete steps vs layout shell |
| Scroll reading progress | `scrollprogress.Scroll` / `Bar` / `Ring` (`ScrollProgress-01`) | Four-edge hairline (`Top`/`Bottom`/`Right`/`Left`, optional `Scrub`), compact hollow ring, and `HideScrollbar` wrapper |

## 2. Key Composition Patterns

### Virtualized Table & TreeTable

Retain the column layout alongside the native list state. For a one-column
table of run names, keep the source order so clearing the sort restores it:

```go
type runsTable struct {
    list          ui.ListState
    layout        table.ColumnLayout
    columns       []ui.TableColumn
    source, rows  []string
    order, sorted ui.SortOrder
}

func (w *runsTable) build(c *ui.Context) {
    w.list.Sort = &w.order
    if w.rows == nil || w.order != w.sorted {
        w.rows = slices.Clone(w.source)
        if w.order.Column == "name" {
            slices.Sort(w.rows)
            if w.order.Descending {
                slices.Reverse(w.rows)
            }
        }
        w.sorted = w.order
    }
    cols := w.layout.Project(&w.list.Columns, w.columns, nil)
    c.Key("runs-table")
    table.Table(c, &w.list, cols, len(w.rows), func(row, col int) {
        ui.Text(c, w.rows[row])
    }, table.Options{Label: "Runs", SubtleSelection: true}).Height(320)
}
```

Initialize `w.columns` with `[]ui.TableColumn{{ID: "name", Title: "Name", Sortable: true}}`
and set `w.rows = nil` when replacing the source data. A non-nil
`Options.HeaderCell` overrides the retained state's callback during the build
and restores it on return. The subtle OLED selection outline requires the
enhanced SDK. Official MyGo uses native accent selection.

```go
// Hierarchical tree table: allocate once via treetable.NewTreeTableState(rows), Close() on retire:
c.Key("resources-tree")
treetable.TreeTable(c, w.treeState, cols, func(id string, col int) {
    // Dispatch by stable row id
}, treetable.Options{Label: "Resources", Selectable: true, OnLoad: w.loadChildren}).Grow(1)
```

### Aligned Meters, Badges & Reorderable Lists

```go
// Share LabelWidth & ValueWidth across independent ReadingRow widgets:
meter.ReadingRow(c, meter.ReadingRowOptions{
    Label:      "Cache",
    ValueText:  "64 / 100 MB",
    LabelWidth: 96, ValueWidth: 104,
    Bar:        meter.CapacityBarOptions{Value: 64, Capacity: 100, Text: "64%"},
})

// Match corner badge cutout ring to an enclosing card's surface:
badge.WithCutoutColor(c, tok.Surface.Base, func() {
    badge.BadgeBox(c, badge.Options{Count: w.unread}, func() { /* target icon */ })
})
```

- For `reorderlist.List`, supply unique stable `ID`s on every `reorderlist.Item` and apply `OnReorder` synchronously via `w.items = reorderlist.MoveSlice(w.items, m.From, m.To)`.

### Loading Indicators vs. Placeholders

- Use `spinner.Spinner` only for indeterminate waits; never attach a percentage.
- Use `progressring.Ring` for discrete step progress with the real step count in `Total`. The ring draws a continuous arc above `MaxSegments` (default 8, or 6 below 22 DIP), or when round stroke caps leave less than 0.75 DIP of clear gap.
- Wrap decorative `skeleton.Block` / `Circle` / `Paragraph` placeholders in `skeleton.Group(c, "Loading", func() { ... })`, replacing the group immediately when content or an error arrives.

## 3. Common Anti-Patterns

- **Never put interactive controls inside `skeleton.Group`**: `skeleton.Group` hides its child accessibility subtree; real buttons or inputs inside it become unreachable to assistive tech.
- **Never use `Spinner` for measurable progress**: Switch to `progressring.Ring` or `meter.CapacityBar` whenever total/completed counts exist.
- **Never skip `State.Close()` on `treetable.State` or leak `ui.ListState` per frame**: Both belong on the window/object model, keyed cleanly via `c.Key(...)`.
- **Never render missing meter data as `0`**: Set `Unknown: true` on `CapacityBarOptions`, `UsageMeterOptions`, and `gauge.Options` so an unavailable observation is never mistaken for zero usage.
- **Never read clocks inside `timer.RelativeTime` builds**: Always pass an explicit `Now` from the host and schedule periodic refreshes externally if needed.
