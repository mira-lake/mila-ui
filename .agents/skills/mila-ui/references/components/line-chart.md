---
packages: ["ui/chart"]
---

# Line Chart (`ui/chart`)

Interactive trend line visualization with multi-series legends, nearest-X pointer and keyboard inspection, threshold rules, gap-preserving missing samples, and animated geometry transitions.

## Use / Do Not Use

- Use `chart.LineChart` for continuous or stepped trends across strictly increasing numeric or time-axis positions (`X`) with one or more series.
- Use `chart.AreaChart` for filled/stacked bands, `chart.BarChart` for discrete categories, or `chart.Sparkline` for compact inline trends without axes.
- Do not aggregate, infer time zones, or synthesize missing values inside the chart; pass exact host-prepared `chart.LineChartSnapshot` samples (`math.NaN()` for gaps).
- Do not call `LineChartState.Replace` inside a render closure or share one `chart.LineChartState` across independent charts or windows.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/chart`. Set `LineChartOptions.Curve` with `chart.CurveLinear`, `chart.CurveMonotone`, `chart.CurveStepBefore`, `chart.CurveStepAfter`, or `chart.CurveStep`.
- Primary call: `chart.LineChart(&state, o)` (`nil` `*LineChartState` panics) with `chart.LineChartState` and `chart.LineChartOptions` (dynamic fields use `prop.Text`, `prop.Bool`, and getter functions directly: `Label`, `Description`, `Unit`, `Error`, `Loading`, `Range`, `Thresholds`; disable via `.Disabled(...)` on the returned `ui.Element` and control reduced motion via `theme.WithReducedMotion`).
- Data & config types: `chart.LineChartSnapshot`, `chart.LineChartPoint`, `chart.LineChartSeries`, `chart.LineChartRange`, `chart.LineChartThreshold`.
- Forms: `LineChart-01..LineChart-06` (straight, monotone smooth, multi-series, step-after, threshold reference rule, live sliding observation window).

## State, Identity & Host Ownership

- Retain one `chart.LineChartState` per chart and window (zero value is usable; use `ui.DynamicOn` if swapping chart states).
- No public `Close()` method exists on `chart.LineChartState` (nor elsewhere in `ui/chart`); unmount cleanup is automatic, while the host owns and cancels any background sampling goroutines.
- Update snapshots on the UI thread via `LineChartState.Replace(snapshot)` (inside `Window.Update` for async streams). Invalid snapshots return an error and retain prior data, inspection, and series visibility.
- Inspection (`LineChartState.Inspect`, `LineChartState.InspectedID`) and legend visibility (`LineChartState.SetSeriesVisible`, `LineChartState.SeriesVisible`) track stable point and series `ID`s without mutating host data.

## Key Contracts & Pitfalls

- `LineChartSnapshot` requires unique non-empty `ID`s, strictly increasing finite `LineChartPoint.X` values, finite X span, and one `float64` per point per series (`math.NaN()` creates a gap, never zero).
- Magnitudes above `math.MaxFloat64 / 8` and infinities are rejected by `LineChartState.Replace` to preserve headroom for padded Y domains and round ticks.
- With `chart.CurveMonotone`, reordered points can cross during a transition. The tangent flattens at a reversal in X.
- The readout follows the selected point near the top of the plot. It starts on the right and switches sides only when space runs out. Clearing inspection resets the preference.
- Hiding series in the legend keeps the full Y domain. The X axis runs left to right in every locale. Readout rows follow the host text direction.
- `LineChartOptions.OnInspect` reports point changes (empty string clears). After calling `Replace` inside `OnInspect`, read `InspectedID()` because removal there emits no second callback. A primary click or `Enter` on the inspected point calls `LineChartOptions.OnActivate` once. Without inspection, the host can handle `Enter`.
- Setting `LineChartOptions.Loading` or `LineChartOptions.Error` keeps existing observations readable; `theme.WithReducedMotion` (alongside system reduced motion) snaps geometry transitions immediately.

## Related & Next Hop

- Chart, table, and data presentation patterns: [patterns-data.md](../patterns-data.md)
- Semantic tokens and chart series palette: [theme-and-tokens.md](../theme-and-tokens.md)
