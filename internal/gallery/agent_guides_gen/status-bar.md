---
packages: ["ui/statusbar"]
---

# Status Bar (`ui/statusbar`)

Discrete service status history bar (`statusbar.Bar`) with gap-snapping interval inspection, floating period tooltips, and bidirectional legend coordination (`statusbar.Legend`, `statusbar.Inspection`).

## Use / Do Not Use

- Use `statusbar.Bar` for chronological uptime or health strips where each interval belongs to a discrete status category.
- Use `statusbar.Legend` with a shared `*statusbar.Inspection` and `statusbar.CountSegments` when coordinating spotlighting and counts across multiple service bars.
- Do not use `statusbar.Bar` for continuous time-series metrics or multi-series curves; use `chart.Sparkline`, `chart.LineChart`, or `chart.BarChart` in `ui/chart`.
- Do not use `statusbar.Bar` for single-operation task progress; use `status.Indicator` in `ui/status`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/statusbar`.
- Primary calls: `statusbar.Bar(segments, o)` (generic over `ui.ListValue[Segment]`, with `statusbar.Options`) and `statusbar.Legend(statuses, o)` (generic over `ui.ListValue[Status]`, with `statusbar.LegendOptions`), alongside `statusbar.Inspection`, `statusbar.Segment`, `statusbar.Status`, and `statusbar.StatusID`.
- Helpers & defaults: `statusbar.DefaultStatuses()`, `statusbar.CountSegments(segments, statuses)`, `statusbar.ResolveTone(tok, st)` (`tok` is `*theme.Tokens`, nil-safe).
- Built-in status IDs & styling: `statusbar.Operational`, `statusbar.Unknown`, `statusbar.Maintenance`, `statusbar.Degraded`, `statusbar.Outage`; `statusbar.StyleStrip` (default), `statusbar.StyleBlock`; `statusbar.ToneNeutral`, `statusbar.ToneSuccess`, `statusbar.ToneWarning`, `statusbar.ToneDanger`, `statusbar.ToneInfo`.
- Forms: `StatusBar-01` (Service Status Bar: service status history bar with period tooltips, start/end labels, counts, and bidirectional legend).

## State, Identity & Host Ownership

- Chain `.Key(...)` on `statusbar.Bar` and `statusbar.Legend` when needed among siblings, and give each `Segment` a stable nonempty `ID` so live `segments` updates transition colors in place without replaying entrance animations.
- Dynamic option fields on `Options` (`Label`, `Statuses`, `StartLabel`, `EndLabel`) and `LegendOptions` (`Counts`) use `prop.Text` and getter functions directly, updating in place without rebuilding; disable via `.Disabled(...)` on the returned `ui.Element` and control reduced motion via `theme.WithReducedMotion`.
- Retain `*statusbar.Inspection` on the window or group model to share spotlight state across bars and legends (`ActiveStatus()`, `Pinned()`, `SetPinned(id)`, `Clear()` are nil-safe, and `ActiveStatus()`/`Pinned()` track changes inside reactive bindings); passing `nil` falls back to component-local hover/focus state.
- No public `Close()` method exists on `statusbar.Inspection`; active tooltips and transitions clean up automatically on unmount.
- The host owns telemetry polling, segment aggregation, custom status dictionaries, and localized `Segment.Label` / `Description` strings.

## Key Contracts & Pitfalls

- `Options.Statuses` defaults to `statusbar.DefaultStatuses()`; custom dictionaries still map unknown segment `Status` IDs to `statusbar.Unknown` without inserting `Unknown` into the legend if omitted.
- On `LegendOptions`, `ShowCounts` and `HideZero` only take effect when `Counts` is non-nil.
- Narrow gaps between segments snap to the nearest bar on hover; `Tab` moves focus to the plot for `Left`/`Right`/`Home`/`End` stepping, while pointer clicks never pin tooltips (only legend clicks pin a status spotlight).
- Scoped `Escape` dismisses one layer at a time: first `Escape` on a focused `Bar` clears active segment inspection/tooltip, and a second `Escape` clears the pinned legend spotlight.

## Related & Next Hop

- Single-task phase indicators in `ui/status`: [status-indicator.md](status-indicator.md)
- Data visualization and inspection patterns: [patterns-data.md](../patterns-data.md)
