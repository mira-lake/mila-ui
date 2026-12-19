# Lists, Trees, Tables, Badges, Meters & Data Visualization Patterns

Packages covered include `ui/list`, `ui/reorderlist`, `ui/table`, `ui/treetable`, `ui/filetree`, `ui/descriptions`, `ui/badge`, `ui/tag`, `x/meter`, `ui/status`, `x/machineview`, `ui/chart`, `ui/gauge`, `ui/timer`, `ui/skeleton`, `ui/spinner`, `ui/progressring`, and `ui/scrollprogress`.

## 1. Choosing Collection & Status Primitives

| Need | Package & API | Notes |
| --- | --- | --- |
| Status label, icon and ink | `status.State` | Use `Text()`, `Glyph()` and `Color()` for the same state. |
| Discrete service status history & legend | `status.Bar` / `BarLegend` (`StatusBar-01`) | Share `*status.BarInspection` for bidirectional legend spotlighting; stable `BarSegment.ID` enables in-place color updates |
| Collapsible multi-machine service status overview | `machineview.View` (`MachineView-01`) | Retain `machineview.State`; collapsed rows synthesize worst-case rollups across aligned service intervals |
| Compact rows, actions, timeline | `list.List` (`List-01`..`03`, `Timeline-01`) | Finite `Limit` window; host owns `SelectedID` & expansion |
| Drag/keyboard-reordered priority list | `reorderlist.List` / `Groups` (`ReorderableList-01`..`06`) | Grip, row or `HandleHeader` |
| Reorder tiles | `reorderlist.Grid` (`ReorderableGrid-01`) | Apply `reorderlist.MoveSlice` in `OnReorder` |
| Expand a row across columns | `table.DetailTable` (`Table-04`) | Keep open keys across sorting and filtering. Use `FitContent` for short tables inside a scrolling page |
| Virtualized sortable data table & pagination | `table.Table` + `table.ColumnLayout` (`Table-01`..`04`), `table.PageNav` (`Pagination-01`), `table.Pagination` (`Pagination-02`) | Retain the layout and sort signals, page state and source rows |
| Hierarchical table w/ cascading checks | `treetable.TreeTable` (`TreeTable-01`..`03`) | `NewTreeTableState`; call `State.Close()` on teardown |
| Workspace explorer & file status | `filetree.FileTree` (`FileTree-01`..`10`) | Virtualized; `RetainFileNodes` preserves expansion |
| Key-value object metadata | `descriptions.Descriptions` + `PathValue` (`Descriptions-01`..`09`) | `Compact`, `Bordered`, `Vertical`, `MinColumnWidth` |
| Label, primary value, and note | `descriptions.Statistic` (`Statistic-01`) | `Compact`, `ValueEnd`, `InlineLabel`, `Color` |
| Counts, dots, online presence | `badge.Badge` / `Box` / `PresenceAvatar` (`Badge-01`..`06`) | Wrap with `badge.WithCutoutColor` on tinted cards |
| Status/category/removable pills | `tag.Tag` / `LinkTag` / `CheckableTag` (`Tag-01`..`07`) | `OnClose` shows remove button; host owns slice |
| Capacity, usage, reading rows & bar strips | `meter.CapacityBar` / `CapacityReading` / `ReadingRow` / `BarStrip` / `UsageMeter` (`UsageMeter-01`..`06`, `CapacityBar-01`..`03`, `ReadingRow-01`..`06`, `BarStrip-01`) | `Projection` compares totals; `Stacked` gives full-width tracks with quiet header readings and `CapacityLegend`; `BarStrip` selects discrete buckets on one shared vertical scale |
| Time-series, distributions & 3D telemetry | `chart.Sparkline` / `LineChart` / `AreaChart` / `BarChart` / `PieChart`, `gauge.Gauge`, `heatmap.ActivityHeatmap`, `terrain.ActivityTerrain` | Host supplies snapshots; `BarChart` supports segmented stacks, shares & external highlight; zero background sampling |
| Duration & event timestamps | `timer.Timer`, `timer.Controls`, `timer.RelativeTime` (`Timer-01`..`07`, `RelativeTime-01`..`02`) | Host supplies `Now` and owns clock ticks |
| Loading states | `spinner.Spinner`, `progressring.Ring`, `skeleton.Group` (`Spinner-01`, `ProgressRing-01`, `Skeleton-01`..`08`) | Indeterminate orbit vs discrete steps vs layout shell |
| Scroll reading progress | `scrollprogress.Scroll` / `Bar` / `Ring` (`ScrollProgress-01`) | Four-edge hairline (`Top`/`Bottom`/`Right`/`Left`, optional `Scrub`), compact hollow ring, and `HideScrollbar` wrapper |

## 2. Key Composition Patterns

### Virtualized Table & TreeTable

Use the record ID for identity. Keep the source order intact so clearing the sort restores it. This example uses `cmp`, `slices`, and the MyGo style package imported as `s`.

```go
type run struct{ ID, Name string }
source := ui.NewSignalFunc([]run{
    {ID: "build", Name: "Build"},
    {ID: "audit", Name: "Audit"},
}, nil)
layout := ui.NewSignalFunc(ui.TableLayout{}, nil)
order := ui.NewSignal(ui.SortOrder{})
rows := ui.NewMemoFunc(func() []run {
    data, by := source.Get(), order.Get()
    if by.Column != "name" {
        return data
    }
    sorted := slices.Clone(data)
    slices.SortStableFunc(sorted, func(a, b run) int {
        if by.Descending {
            return cmp.Compare(b.Name, a.Name)
        }
        return cmp.Compare(a.Name, b.Name)
    })
    return sorted
}, nil)
cols := []ui.TableColumn{{ID: "name", Title: "Name", Sortable: true}}
table.Table(rows, func(r run) string { return r.ID }, cols, func(r run, col int) {
    ui.Text(r.Name)
}, table.Options{Label: "Runs", Layout: layout, Sort: order}).Style(s.Height(320))
```

Publish new data through `source.Set`. For column visibility, retain a `table.ColumnLayout` and use its `Project` method with the complete catalog, the current layout and the hidden-ID map. See the [table guide](components/table.md) for projection and custom headers.

For a hierarchy, create `w.treeState` with `treetable.NewTreeTableState(rows)`, check the error, and call `Close()` on disposal. The host provides the cell renderer and child loader.

```go
treetable.TreeTable(w.treeState, cols, w.renderCell, treetable.Options{
    Label: "Resources", Selectable: true, OnLoad: w.loadChildren,
}).Style(s.Grow(1))
```

### Aligned Meters, Badges & Reorderable Lists

```go
// Share LabelWidth & ValueWidth across independent ReadingRow widgets:
meter.ReadingRow(64, 100, meter.ReadingRowOptions{
    Label:      prop.Str("Cache"),
    ValueText:  prop.Str("64 / 100 MB"),
    LabelWidth: 96, ValueWidth: 104,
    Bar:        meter.CapacityBarOptions{Text: prop.Str("64%")},
})

// Use a live cutout color and unread count on a tinted card.
tokens := theme.TokensOf()
badge.WithCutoutColor(func() s.Color { return tokens.Get().Surface.Base }, func() {
    badge.Box(func() badge.Options {
        return badge.Options{Count: w.unread.Get()}
    }, w.icon)
})
```

- For `reorderlist.List`, supply unique stable `ID`s on every `reorderlist.Item` and apply `OnReorder` synchronously via `w.items.Set(reorderlist.MoveSlice(w.items.Peek(), m.From, m.To))`.

### Loading Indicators vs. Placeholders

- Use `spinner.Spinner` only for indeterminate waits; never attach a percentage.
- Use `progressring.Ring` for discrete step progress with the real step count in `Total`. The ring draws a continuous arc above `MaxSegments` (default 8, or 6 below 22 DIP), or when round stroke caps leave less than 0.75 DIP of clear gap.
- Wrap decorative `skeleton.Block` / `Circle` / `Paragraph` placeholders in `skeleton.Group("Loading", func() { ... })`, replacing the group immediately when content or an error arrives.

## 3. Common Anti-Patterns

- **Never put interactive controls inside `skeleton.Group`**: `skeleton.Group` hides its child accessibility subtree; real buttons or inputs inside it become unreachable to assistive tech.
- **Never use `Spinner` for measurable progress**: Switch to `progressring.Ring` or `meter.CapacityBar` whenever total/completed counts exist.
- Keep tree state and selection with the owner. Closing the tree state releases its pending work.
- **Never render missing meter data as `0`**: Set `Unknown: prop.True` on `CapacityBarOptions`, `UsageMeterOptions`, and `gauge.Options` so an unavailable observation is never mistaken for zero usage.
- **Never read clocks inside `timer.RelativeTime` builds**: Always pass an explicit `Now` from the host and schedule periodic refreshes externally if needed.
