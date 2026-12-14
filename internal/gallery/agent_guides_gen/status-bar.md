---
packages: ["ui/status"]
---

# Status Bar (`ui/status`)

Discrete service status history bar (`status.Bar`) with gap-snapping interval inspection, floating period tooltips, and bidirectional legend coordination (`status.BarLegend`, `status.BarInspection`).

## Use / Do Not Use

- Use `status.Bar` for chronological uptime or health strips where each interval belongs to a discrete status category.
- Use `status.BarLegend` with a shared `*status.BarInspection` and `status.CountBarSegments` when coordinating spotlighting and counts across multiple service bars.
- Do not use `status.Bar` for continuous time-series metrics or multi-series curves; use `chart.Sparkline`, `chart.LineChart`, or `chart.BarChart` in `ui/chart`.
- Do not use `status.Bar` for single-operation task progress; use `status.StatusIndicator`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/status`.
- Primary calls: `status.Bar(segments, o)` (generic over `ui.ListValue[BarSegment]`, with `status.BarOptions`) and `status.BarLegend(statuses, o)` (generic over `ui.ListValue[BarStatus]`, with `status.BarLegendOptions`), alongside `status.BarInspection`, `status.BarSegment`, and `status.BarStatus`.
- Helpers & defaults: `status.DefaultBarStatuses()`, `status.DefaultBarStatusesIn(c)`, `status.CountBarSegments(segments, statuses)`, `status.ResolveBarTone(tok, st)`.
- Built-in status IDs & styling: `status.BarOperational`, `status.BarUnknown`, `status.BarMaintenance`, `status.BarDegraded`, `status.BarOutage`; `status.BarStyleStrip` (default), `status.BarStyleBlock`; `status.BarToneNeutral`, `status.BarToneSuccess`, `status.BarToneWarning`, `status.BarToneDanger`, `status.BarToneInfo`.
- Forms: `StatusBar-01` (Service Status Bar: service status history bar with period tooltips, start/end labels, counts, and bidirectional legend).

## State, Identity & Host Ownership

- Chain `.Key(...)` on `status.Bar` and `status.BarLegend` when needed among siblings, and give each `BarSegment` a stable nonempty `ID` so live `segments` updates transition colors in place without replaying entrance animations.
- Dynamic option fields on `BarOptions` (`Label`, `Statuses`, `StartLabel`, `EndLabel`) and `BarLegendOptions` (`Counts`) use `prop.Text` and getter functions directly, updating in place without rebuilding; disable via `.Disabled(...)` on the returned `ui.Element` and control reduced motion via `theme.WithReducedMotion`.
- Retain `*status.BarInspection` on the window or group model to share spotlight state across bars and legends (`ActiveStatus()`, `Pinned()`, `SetPinned(id)`, `Clear()` are nil-safe, and `ActiveStatus()`/`Pinned()` track changes inside reactive bindings); passing `nil` falls back to component-local hover/focus state.
- No public `Close()` method exists on `status.BarInspection`; active tooltips and transitions clean up automatically on unmount.
- The host owns telemetry polling, segment aggregation, custom status dictionaries, and localized `BarSegment.Label` / `Description` strings.

## Key Contracts & Pitfalls

- `BarOptions.Statuses` defaults to `status.DefaultBarStatuses()` (or `DefaultBarStatusesIn(c)` for an explicit `*ui.Context`); custom dictionaries still map unknown segment `Status` IDs to `status.BarUnknown` without inserting `BarUnknown` into the legend if omitted.
- On `BarLegendOptions`, `ShowCounts` and `HideZero` only take effect when `Counts` is non-nil.
- Narrow gaps between segments snap to the nearest bar on hover; `Tab` moves focus to the plot for `Left`/`Right`/`Home`/`End` stepping, while pointer clicks never pin tooltips (only legend clicks pin a status spotlight).
- Scoped `Escape` dismisses one layer at a time: first `Escape` on a focused `Bar` clears active segment inspection/tooltip, and a second `Escape` clears the pinned legend spotlight.

## Related & Next Hop

- Single-task phase indicators in the same package: [status-indicator.md](status-indicator.md)
- Data visualization and inspection patterns: [patterns-data.md](../patterns-data.md)
