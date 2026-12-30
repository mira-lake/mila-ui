# Activity heatmap

`ActivityHeatmap` shows a civil-date range as seven weekday rows and one column
per week. Use it for daily rhythm and quiet weeks, such as contributions, token
usage or exercise. Exact rankings across people need a separate comparison.

The horizontally scrolling grid uses the `Plot` function in `github.com/egoist/mygo/ui/chart`. Each day is a
native `ui.ButtonBase` in the plot's focus group. The legend uses
`button.ToggleButton`.

Example imports for this page:

```go
import (
	"github.com/mira-lake/mila-ui/ui/heatmap"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

## Adopt data

Keep one state per chart/window. Aggregate events in the host's chosen timezone
before converting them to `YYYY-MM-DD`. Use the following setup in a function
that returns an error. Call `Replace` on the same state on the UI thread when
the data changes.

```go
var activity heatmap.ActivityHeatmapState
err := activity.Replace("2025-01-01", "2025-12-31", []heatmap.HeatmapDay{
	{Date: "2025-03-18", Value: 42000, Label: "2025-03-18 · 42,000 tokens"},
})
if err != nil {
	return err
}
```

Ranges contain 1–366 inclusive days. Missing dates mean zero; unknown/future
coverage must be excluded from the range by the host. Values must be finite and
nonnegative. Malformed dates, duplicates, out-of-range entries and a cumulative
total that overflows `float64` all reject the entire update. The previous data
and selection remain available. The adopted snapshot is independent of the
caller's input slice. `Summary()` returns a `heatmap.HeatmapSummary` containing the exact `Total`,
`ActiveDays` count, `LongestStreak` of nonzero days, and `Peak`
(`heatmap.HeatmapDay`, selecting the earliest maximum day), independent of
display animation.

## Render

Mount the grid once in the view. The host supplies `openDay func(string)`.
Dynamic option fields (`Label`, `Unit`, `Color`, `Thresholds`, `Loading`, `Error`)
accept getter functions directly; call `activity.SetCellSize(dip)` on the state
to resize cells in place, and use `ui.DynamicOn` to switch between independent
activity states.

```go
activity.SetCellSize(24)
heatmap.ActivityHeatmap(&activity, heatmap.ActivityHeatmapOptions{
	Label: prop.Str("Daily token usage in 2025"), Unit: prop.Str("tokens · 2025"),
	ShowLegend: true,
	OnSelect: func(day heatmap.HeatmapDay) { openDay(day.Date) },
})
```

A click, Enter or Space updates `Selected` to the original date and then invokes
`OnSelect`. The callback requests a view of that day. Call
`activity.Select(date)` to update a mounted chart from the host or
`activity.Select("")` to clear the selection. `activity.Clear()` also removes
the adopted data. A new range clears a selection outside it. Hover and focus
leave the selected date unchanged. A keyboard action makes the readout follow the focused
date even while the pointer rests over another cell; moving or clicking the
pointer returns the readout to the hovered date. `HeatmapDay.Label` supplies each day's tooltip and
accessible name; the default is the ISO date plus its exact numeric value.

Up/Down move by one day through native roving focus (crossing week boundaries and wrapping between the first and last day); Left/Right move a week
(clamped at the endpoints); Home/End reach the first/last day. Tab enters and
leaves the day group once. Native focus scrolling reveals the focused date.
An adopted selection uses a thin neutral inner outline; the native blue outer
ring identifies keyboard focus, which may browse another date without selecting it.
Escape dismisses the active readout; choosing a different date shows it again.
Default cell size keeps the dense 9-DIP squares and 3-DIP gaps. Call
`activity.SetCellSize(24)` for an enlarged flat calendar with 24-DIP squares, 4-DIP gaps
and 4-DIP corners. Finite positive sizes clamp to 9–32 DIPs; zero, negative
and nonfinite sizes use 9. Gaps grow from 3 DIPs to one sixth of the cell side;
corners grow from 2 DIPs to at most 4. Typography stays at its normal reading
size, and legend swatches stop at 14 DIPs. Changing size retains selection and
data, and keeps the view on the weeks being browsed. A retained focused date
comes into view when resizing or shifting the range moves it. On narrow windows
the calendar preserves its chosen geometry with native horizontal scrolling.
Weekday labels stay fixed beside the scrolling months and cells. Month labels
appear where the full text fits in the visible area without overlapping a
preceding label. The horizontal scrollbar has its own space below the last row.
The shared readout floats above the month labels,
leaving all seven rows visible.

`ShowLegend` adds five native toggle buttons: click to emphasize one level,
click again to clear emphasis. The data and selected date remain unchanged.
The toggle labels name their numeric upper bounds. `Thresholds` supplies three
strictly increasing positive upper bounds; zero has its own level. Omitted or
invalid bounds use quarters of the current peak. Supply fixed thresholds when
comparing ranges with a shared scale. `Color` supplies the highest intensity;
other levels mix that hue with the current neutral surface. Default is the
semantic success color. `WeekStartsOn` supports Sunday (default) or Monday.

Cells fade in column by column and recolor in a sweep as data changes. When the
range shifts, overlapping dates keep their current color as the sweep starts.
One shared readout moves between cells. The total uses `motion.NumericText`
to roll changed digits. The readout shows the current day label. Text and
`Summary` expose exact facts throughout. `FormatValue` is an optional pure
total formatter. The host supplies day labels.
The cell sweep is paint-driven and settles within 600 ms.
System or scoped `theme.WithReducedMotion` snaps to the supplied state without replay.

Disabling the returned `ui.Element` (via `.Disabled(...)`) blocks day activation. `Loading` or a nonempty `Error` also blocks
activation, retains the visible snapshot and shows the corresponding status;
loading does not start a loop. A reserved line below the summary holds status text or the floating readout,
so the calendar and surrounding controls keep their positions.
Long errors are truncated visually and remain available in their tooltip.
Empty state (no adopted range) and an all-zero
range are different. Render retry/range controls with the host's own actions.

## Gallery

| Code | Purpose |
| --- | --- |
| `ActivityHeatmap-01` | Annual activity, year switching and 9/16/24-DIP sizing |
| `ActivityHeatmap-02` | Enlarged annual token usage, size switching and exact summary facts |
| `ActivityHeatmap-03` | Fixed intensity thresholds, legend emphasis, Monday start |
| `ActivityHeatmap-04` | Blue, clay and violet palette choices |
| `ActivityHeatmap-05` | A three-month range |
| `ActivityHeatmap-06` | Loaded, loading, failed and all-zero states |

Annual forms open at 9 DIPs. Their size controls sit below the preview while
the footer shows a static compiled Go example. Daily fixtures include activity
on both Saturday and Sunday, without a weekday-based consumption rule. Global
catalog thumbnails retain the compact geometry.

All examples use synthetic data. The public component performs no accounting,
network reads or persistent preference writes. The global catalog uses labelled static native thumbnails; module and detail
stages remain fully interactive. The Web SDK draws to a canvas. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/heatmap)
