---
packages: ["ui/chart"]
---

# BarChart (`ui/chart`)

Interactive categorical bar chart supporting grouped, stacked, 100% normalized, horizontal ranking, diverging negative values, category targets, and segmented pill stacks.

## Use / Do Not Use

- Use `chart.BarChart` for discrete categories compared side by side (`chart.BarGrouped`), summed (`chart.BarStacked`), normalized (`chart.BarNormalized`), or ranked horizontally (`BarChartOptions.Horizontal: true`).
- Use `BarChartOptions.Segmented: true` on stacked or normalized bars for gapped rounded segments with a minimum visible segment floor and empty slots.
- Do not use for continuous time-series trends; use `chart.LineChart` or `chart.AreaChart` ([area-chart.md](area-chart.md)).
- Do not use for single-value capacity bars or radial gauges; use `ui/meter` or [gauge.md](gauge.md).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/chart`.
- Primary call: `chart.BarChart(state, o)` (a `nil` `*BarChartState` returns an empty `ui.Element{}`) with `*chart.BarChartState`, `chart.BarChartOptions` (dynamic fields use `prop.Text`, `prop.Bool`, and getter functions directly: `Label`, `Description`, `Unit`, `Error`, `HighlightSeriesID`, `Loading`, `Range`; disable via `.Disabled(...)` on the returned `ui.Element` and control reduced motion via `theme.WithReducedMotion`), `chart.BarChartSnapshot`, `chart.BarChartCategory`, `chart.BarChartSeries` (alias of `LineChartSeries`), and `chart.BarChartTarget`.
- Mode constants: `chart.BarGrouped` (default), `chart.BarStacked`, and `chart.BarNormalized`.
- Forms: `BarChart-01..09` (basic bar, horizontal ranking, grouped, stacked, 100% normalized, diverging positive/negative, target markers, segmented stacked, horizontal segmented).

## State, Identity & Host Ownership

- Retain one `*chart.BarChartState` per chart and window (use `ui.DynamicOn` if swapping chart states); call `BarChartState.Replace` on the UI thread when data changes, and use `BarChartState.Inspect`, `BarChartState.InspectedID`, `BarChartState.SetSeriesVisible`, `BarChartState.SeriesVisible`, or `BarChartState.SeriesColor(tok, id)` (`*theme.Tokens`) to coordinate external legends/tables.
- No public `Close()` method exists on `ui/chart`.
- The host owns category sorting, data fetching, `BarChartOptions.Error`, and `BarChartOptions.OnInspect` / `BarChartOptions.OnActivate` / `BarChartOptions.OnVisibilityChange` handlers.

## Key Contracts & Pitfalls

- `BarChartSnapshot.Categories` and `BarChartSnapshot.Series` require unique non-empty IDs with one `float64` per category per series (`math.NaN()` marks missing values, distinct from `0`).
- `BarChartSnapshot.Targets` must reference distinct existing `CategoryID` values in series units; `chart.BarNormalized` rejects non-empty `Targets` (rendering an invalid-data error) and ignores `Range`, while `BarChartOptions.Segmented` applies only to `chart.BarStacked` and `chart.BarNormalized`.
- In segmented stacks a narrow `Range` can reveal a small contribution even when cumulative endpoints round to the same value. A block spanning both limits fills the displayed range.
- Use `BarChartOptions.HighlightSeriesID` (`prop.Text`) to emphasize a series from an external legend or hover table; built-in legend hover still takes precedence while active.
- `BarChartOptions.HideLabel`, `BarChartOptions.HideValueAxis`, and `BarChartOptions.HideHelp` omit visible chrome while preserving assistive labels and keyboard instructions.
- Pressing `Enter` activates the inspected category once. Without inspection, the host can handle `Enter`. The horizontal axis runs left to right in every locale. Readout rows follow the host text direction.

## Related & Next Hop

- Data visualization patterns: [patterns-data.md](../patterns-data.md)
- Continuous area charts: [area-chart.md](area-chart.md)
