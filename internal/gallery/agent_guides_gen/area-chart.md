---
packages: ["ui/chart"]
---

# AreaChart (`ui/chart`)

Interactive time-series and continuous-domain area chart supporting overlaid, stacked, and 100% normalized modes, optional gradient fills, thresholds, and pointer/keyboard inspection.

## Use / Do Not Use

- Use `chart.AreaChart` for continuous X-axis series where filled volume, cumulative totals (`chart.AreaStacked`), or composition shares (`chart.AreaNormalized`) matter.
- Use `chart.AreaChartOptions.Gradient` for single-series or overlaid emphasis; leave it off or prefer `chart.LineChart` when many series overlap densely without stacking.
- Do not use for categorical comparisons or discrete ranked bars; use `chart.BarChart` ([bar-chart.md](bar-chart.md)).
- Do not use for compact inline KPI sparks; use `chart.Sparkline` ([sparkline.md](sparkline.md)).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/chart`. Set `LineChartOptions.Curve` with `chart.CurveLinear`, `chart.CurveMonotone`, `chart.CurveStepBefore`, `chart.CurveStepAfter`, or `chart.CurveStep`.
- Primary call: `chart.AreaChart(s, o)` (`nil` `*AreaChartState` panics) with `*chart.AreaChartState` (alias of `chart.LineChartState`), `chart.AreaChartOptions` (embeds `chart.LineChartOptions` plus `Mode` and `Gradient`), `chart.AreaChartSnapshot`, `chart.AreaChartSeries`, `chart.AreaChartPoint`, `chart.LineChartThreshold`, and `AreaGeometry` (`LineChartState.Geometry(mode)`, `LineChartState.HasCachedGeometry()`). Disable via `.Disabled(...)` on the returned `ui.Element` and control reduced motion via `theme.WithReducedMotion`.
- Mode constants: `chart.AreaOverlay` (default, fills to zero), `chart.AreaStacked` (separate positive/negative stacks), and `chart.AreaNormalized` (0..100% share of visible nonnegative total).
- Forms: `AreaChart-01..05` (basic area, gradient area, overlaid areas, stacked area, 100% normalized stacked area).

## State, Identity & Host Ownership

- Retain one `*chart.AreaChartState` per chart instance and window (use `ui.DynamicOn` if swapping chart states); update via `LineChartState.Replace` on the UI thread when host data changes.
- No public `Close()` method exists on `ui/chart`; inspection and mount state clean up automatically on retirement.
- The host owns data sampling, polling, error messages (`LineChartOptions.Error`), and activation side effects (`LineChartOptions.OnInspect`, `LineChartOptions.OnActivate`).

## Key Contracts & Pitfalls

- `AreaChartSnapshot.Points` must have unique non-empty IDs and strictly increasing finite `X` values; `AreaChartSeries` requires unique non-empty IDs and one value per point, using `math.NaN()` for missing observations (never `0`). In stacked modes, `math.NaN()` in any visible series breaks the whole stack at that point.
- With `chart.AreaNormalized`, zero of either sign has a `0.0%` share when the total is positive. Monotone boundaries use horizontal tangents at X reversals during reordering.
- Hiding a series via `LineChartState.SetSeriesVisible` removes it from both the stack and the `chart.AreaNormalized` denominator.
- `LineChartThreshold.Value` always uses Y-axis units—meaning fractions `0..1` when `AreaChartOptions.Mode` is `chart.AreaNormalized`—and is drawn only when finite and within the displayed domain (`AreaNormalized` ignores `Range`).
- Hover and arrows update `LineChartOptions.OnInspect`. A click or `Enter` on the inspected point calls `LineChartOptions.OnActivate` once. Without inspection, the host can handle `Enter`.
- The readout follows the selected point near the top of the plot. It starts on the right and switches sides only when space runs out. Clearing inspection resets the preference.
- The horizontal axis runs left to right in every locale. Readout rows follow the host text direction.

## Related & Next Hop

- Data visualization and chart patterns: [patterns-data.md](../patterns-data.md)
- Categorical and stacked bar charts: [bar-chart.md](bar-chart.md)
