---
packages: ["ui/terrain"]
---

# Activity Terrain (`ui/terrain`)

Interactive 3D-projected seven-by-24-hour activity chart (`terrain.ActivityTerrain`) with smooth top-view heatmap transition, spring camera orbit/zoom/fly-to-hour, and known-only summary metrics.

## Use / Do Not Use

- Use `terrain.ActivityTerrain` to visualize a 7-day by 24-hour distribution (`168` hourly slots) with interactive inspection, fly-to-hour focus, and optional `TopView` heatmap mode.
- Use `ui/chart` (`Sparkline`, `BarChart`, `LineChart`, `AreaChart`) for arbitrary time-series spans or multi-series comparisons.
- Do not expect `ui/terrain` to parse timestamps, aggregate timezones, or distinguish missing data from zero automatically; omit unknown hours and pass explicit `Value: 0` for known zero hours.
- Do not mutate `ActivityTerrainState` from background goroutines or inside render closures; call `ActivityTerrainState.Replace` (or `Clear` / `SetSelected` / `SetTopView`) on the UI thread.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/terrain`.
- Primary call & state: `terrain.ActivityTerrain(s, o)` (returns an empty `ui.Element{}` when `s` is `nil`) with `*terrain.ActivityTerrainState`, `terrain.ActivityTerrainOptions` (dynamic fields use `prop.Text`, `prop.Bool`, and getter functions directly: `Unit`, `Error`, `Loading`, `Color`, plus `LeadingControls func()`; disable via `.Disabled(...)` on the returned `ui.Element` and control reduced motion via `theme.WithReducedMotion`), `terrain.TerrainHour`, and `terrain.TerrainSummary`.
- State methods: `ActivityTerrainState.Replace(days, hours)`, `ActivityTerrainState.Clear()`, `ActivityTerrainState.Hour(day, hour)`, `ActivityTerrainState.Summary()`, `ActivityTerrainState.SetSelected(id)`, `ActivityTerrainState.SetTopView(top)`.
- Forms: `ActivityTerrain-01..04` (weekly activity with `LeadingControls` metric switcher, token usage scale, `TopView` flat heatmap, missing/loading/error/zero states).

## State, Identity & Host Ownership

- Retain one `*terrain.ActivityTerrainState` per chart and window (use `ui.DynamicOn` if swapping chart states).
- Call `ActivityTerrainState.Replace(days, hours)` on the UI thread with `[7]string` day labels and unique nonempty `TerrainHour.ID` values (`Day` `0..6`, `Hour` `0..23`, finite nonnegative `Value`); invalid input or float64 overflow rejects the entire snapshot cleanly, and editing `Days`/`Hours` directly without `Replace` leaves the adopted week unchanged. Call `ActivityTerrainState.Clear()` to remove the adopted snapshot and clear `Selected` (returning to the empty unavailable state while preserving `TopView`).
- No public `Close()` method exists on `terrain.ActivityTerrainState`; springs and wave animations settle to zero idle frames and clean up on unmount.
- The host owns timezone aggregation, metric switching (`LeadingControls`), retry actions (`Error` / `Loading`), and selection handling (`OnSelect`).

## Key Contracts & Pitfalls

- Omitted `(Day, Hour)` coordinates render as unknown hatched cells and are excluded from `Summary()` (`KnownHours`, `Total`, `DayTotals`, `Peak`), whereas explicit `Value: 0` is a known low hour.
- `OnSelect` fires when activating a known column or peak button (repeating the active fly target or pressing `Escape` once returns to the full-week camera; a second `Escape` clears `Selected`); unknown hatched cells can be browsed but never trigger `OnSelect`.
- `ActivityTerrainOptions.Loading` and `ActivityTerrainOptions.Error` preserve the previously adopted snapshot while disabling chart actions until cleared.
- `ActivityTerrainOptions.Height` defaults to 420 DIPs (280 DIPs when narrower than 560 DIPs); `ShowSummary` moves below the plot below 880 DIPs.

## Related & Next Hop

- Data visualization patterns and inspection conventions: [patterns-data.md](../patterns-data.md)
- Compact metric trends: [sparkline.md](sparkline.md)
