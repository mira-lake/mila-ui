---
packages: ["ui/chart"]
---

# Pie Chart (`ui/chart`)

Interactive pie and donut proportion visualization with clockwise category slices, center totals, interactive legend toggles, and separate hover/keyboard inspection vs click/Enter activation.

## Use / Do Not Use

- Use `chart.PieChart` for part-to-whole proportions across a small set of nonnegative categories, or `PieChartOptions{Donut: true}` with `ShowTotal` / `CenterLabel` for ring totals.
- Use `chart.BarChart` or `chart.LineChart` when comparing precise magnitudes across many items or time series.
- Do not confuse inspection with selection: `PieChartOptions.OnInspect` tracks reading focus, while `PieChartOptions.OnActivate` and `PieChartOptions.SelectedID` control host selection or filtering.
- Do not pass negative or non-finite values other than `math.NaN()`; `PieChartState.Replace` rejects negative or infinite values and keeps prior state intact.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/chart`.
- Primary call: `chart.PieChart(&state, o)` (`nil` `*PieChartState` panics) with `chart.PieChartState` and `chart.PieChartOptions` (dynamic fields use `prop.Text` and `prop.Bool` directly: `Label`, `Description`, `Unit`, `CenterLabel`, `Error`, `SelectedID`, `Loading`; disable via `.Disabled(...)` on the returned `ui.Element` and control reduced motion via `theme.WithReducedMotion`).
- Data types: `chart.PieChartSnapshot` and `chart.PieChartItem`.
- State methods: `PieChartState.Replace(snapshot)`, `PieChartState.Inspect(id)`, `PieChartState.InspectedID()`, `PieChartState.SetItemVisible(id, visible)`, `PieChartState.ItemVisible(id)`.
- Forms: `PieChart-01..PieChart-04` (basic pie, donut, donut with center total, linked category selection).

## State, Identity & Host Ownership

- Retain one `chart.PieChartState` per chart and window (zero value is ready; use `ui.DynamicOn` if swapping chart states); update snapshots on the UI thread via `PieChartState.Replace`.
- Assign every `PieChartItem` a unique, non-empty `ID` so colors, inspection, and legend visibility follow items across reordering.
- No public `Close()` method exists on `chart.PieChartState`; unmount cleanup runs automatically, and host owns filtering, `SelectedID`, and data fetching.

## Key Contracts & Pitfalls

- `PieChartItem.Value` must be nonnegative (known sum within `math.MaxFloat64 / 8`); `math.NaN()` represents an unknown observation (never zero), while `PieChartSnapshot` keeps items clockwise from 12 o'clock.
- Toggling legend items hides or shows slices locally (`SetItemVisible`) without altering the host's data snapshot; `PieChartOptions.HideReadout` and `PieChartOptions.HideLegend` suppress auxiliary readouts when compact.
- `PieChartOptions.Loading` and `PieChartOptions.Error` report host status while keeping previously accepted slices readable.
- `theme.WithReducedMotion` (alongside system reduced motion) snaps slice and selection transitions immediately.
- With plot focus, `Enter` activates the legend-highlighted category first, otherwise the inspected category, once per keypress. With neither target, the host can handle `Enter` even when `SelectedID` is set.

## Related & Next Hop

- Line and area trend charts: [line-chart.md](line-chart.md)
- Data visualization and selection patterns: [patterns-data.md](../patterns-data.md)
