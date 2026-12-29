---
packages: ["ui/heatmap"]
---

# ActivityHeatmap (`ui/heatmap`)

Calendar-grid activity heatmap (`ActivityHeatmap`) with host-supplied civil UTC day counts, level legend filtering, roving keyboard navigation, and bounded loading/error states.

## Use / Do Not Use

- Use `heatmap.ActivityHeatmap` for daily activity, commit, or token-usage matrices spanning `1..366` civil dates with interactive date selection (`ActivityHeatmapOptions.OnSelect`) and legend level filtering.
- Use `ActivityHeatmapState.Summary` to read exact `Total`, `ActiveDays`, `LongestStreak`, and `Peak` statistics computed from the validated snapshot.
- Do not use for continuous multi-series time-series curves or categorical comparisons; use `ui/chart` ([area-chart.md](area-chart.md), [bar-chart.md](bar-chart.md)).
- Do not pass raw timestamps without aggregating in the host's chosen timezone first; `ActivityHeatmapState.Replace` indexes civil `YYYY-MM-DD` dates.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/heatmap`.
- Primary call: `heatmap.ActivityHeatmap(st, o)` (passing `nil` `st` returns an empty `ui.Element{}`) with `*heatmap.ActivityHeatmapState`, `heatmap.ActivityHeatmapOptions` (dynamic fields use `prop.Text`, `prop.Bool`, and getter functions directly: `Label`, `Unit`, `Color`, `Thresholds`, `Loading`, `Error`; disable via `.Disabled(...)` on the returned `ui.Element` and control reduced motion via `theme.WithReducedMotion`), `heatmap.HeatmapDay`, and `heatmap.HeatmapSummary`.
- State methods: `ActivityHeatmapState.Replace(start, end, days)`, `ActivityHeatmapState.SetCellSize(dip)`, `ActivityHeatmapState.Summary()`, `ActivityHeatmapState.Select(date)`, `ActivityHeatmapState.Clear()`.
- Forms: `ActivityHeatmap-01..06` (annual activity, annual token heatmap, legend level highlight, custom color scale, quarter range, loading/error/empty data states).

## State, Identity & Host Ownership

- Retain one `*heatmap.ActivityHeatmapState` per chart and window (swap states via `ui.DynamicOn`); call `ActivityHeatmapState.Replace`, `SetCellSize`, `Select`, or `Clear` on the owning UI thread outside rendering.
- No public `Close()` method exists on `ui/heatmap`; hidden charts may retain `*heatmap.ActivityHeatmapState` and release it on disposal.
- The host owns timezone aggregation, `ActivityHeatmapOptions.Loading` / `Error`, formatting (`FormatValue`), and selection actions (`OnSelect`).

## Key Contracts & Pitfalls

- `ActivityHeatmapState.Replace(start, end, days)` validates an inclusive `1..366` day range; duplicate dates, out-of-range dates, malformed `YYYY-MM-DD` strings, negative/non-finite values, or overflowing totals reject the entire update and keep the prior snapshot and `ActivityHeatmapState.Selected`.
- Missing dates within `[start, end]` are zero-filled and included in `ActivityHeatmapState.Summary`; repeating equivalent days in any order preserves ongoing paint waves without restarting animation.
- `ActivityHeatmapOptions.Thresholds` expects three strictly increasing positive upper bounds; an all-zero or invalid array falls back to quartiles of the peak value.
- `ActivityHeatmapState.SetCellSize` clamps cell size to `9..32` DIP (non-positive or non-finite defaults to `9`); `ActivityHeatmapOptions.WeekStartsOn` supports `time.Sunday` (default) or `time.Monday`.
- Keyboard navigation: `Up`/`Down` move by one day (crossing weeks and wrapping at the range ends), `Left`/`Right` step by week (clamped at range endpoints), `Home`/`End` jump to range endpoints, and `Enter`/`Space` activate `OnSelect`.

## Related & Next Hop

- Data visualization and telemetry patterns: [patterns-data.md](../patterns-data.md)
- Continuous and categorical charts: [area-chart.md](area-chart.md)
