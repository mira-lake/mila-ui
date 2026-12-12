---
packages: ["ui/machineview"]
---

# Machine View (`ui/machineview`)

Composite fleet status panel grouping monitored services by machine atop `ui/status` uptime bars and a shared interactive legend, with per-machine disclosure and worst-case collapsed rollups.

## Use / Do Not Use

- Use `machineview.View` when presenting multi-machine service health timelines with shared legend spotlighting, bulk expand/collapse controls, and worst-case machine rollups.
- Use `machineview.RollupMachine` and `machineview.Summarize` when computing collapsed bar summaries or fleet header counts outside the panel.
- Do not use `ui/machineview` for single-service uptime bars; use `status.Bar` in `ui/status` directly.
- Do not synthesize mismatched time buckets when services have unaligned segment slices; supply `Machine.SummarySegments` explicitly when intervals differ.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/machineview`.
- Primary calls: `machineview.View(state, o)`, `machineview.RollupMachine(machine, statuses)`, `machineview.RollupMachineIn(c, machine, statuses)`, `machineview.Summarize(machines, statuses)`, `machineview.SummarizeIn(c, machines, statuses)`.
- Types: `machineview.State`, `machineview.Options`, `machineview.Machine`, `machineview.Service`, `machineview.Summary`, `machineview.RollupResult`.
- Forms: `MachineView-01` (Machine Status View: grouped compute fleet status panel with shared legend, disclosure toggles, collapsed rollups, and healthy-collapse actions).

## State, Identity & Host Ownership

- Chain `.Key(...)` on `machineview.View(state, o)` among siblings and retain one `machineview.State` (zero value ready; passing `nil` falls back to element-local disclosure and inspection state). Use `Options.StateFunc` to swap the bound `*State` reactively while mounted (remounting `HeaderActions` cleanly for the new owner).
- Supply reactive updates via `Options` `*Func` fields (`MachinesFunc`, `StatusesFunc`, `TitleFunc`, `SubtitleFunc`, `StartLabelFunc`, `EndLabelFunc`, `BarStyleFunc`, `DefaultCollapsedFunc`, `HideHeaderFunc`, `HideLegendFunc`, `FlatFunc`, `DisabledFunc`, `ReduceMotionFunc`).
- Provide unique, non-empty `Machine.ID` values across `Options.Machines` / `MachinesFunc` and unique `Service.ID` values within each machine so disclosure overrides and row identity stay stable across reorders and live updates.
- No public `Close()` method exists on `ui/machineview`; disclosure overrides (`State.SetExpanded`, `State.ExpandAll`, `State.CollapseAll`, `State.CollapseHealthy`) and `State.Inspection()` live in `State` without goroutines or handles (`State.Expanded` tracks changes inside reactive bindings).
- Host owns machine polling, `Options.Machines`, custom `Options.Statuses` dictionaries, `Options.HeaderActions`, and time-range captions (`Options.StartLabel`, `Options.EndLabel`).

## Key Contracts & Pitfalls

- `State.SetExpanded` and bulk helpers record sticky overrides that take precedence over later `Options.DefaultCollapsed` / `DefaultCollapsedFunc` changes.
- `State.CollapseHealthy` collapses only machines with at least one service whose live status and every historical segment are at or below the lowest severity in `statuses`.
- `Service.Current` overrides the final segment of `Service.Segments` for live status; when both are empty, status resolves to `status.BarUnknown`.
- Collapsed machines compute worst-case aligned rollups via `machineview.RollupMachine`; unaligned service segment counts or labels yield `RollupResult{Aligned: false}` unless `Machine.SummarySegments` is supplied. `RollupMachine` and `Summarize` read the current window locale (or library default outside a window); use `RollupMachineIn` and `SummarizeIn` when passing an explicit `*ui.Context`.

## Related & Next Hop

- Data and operational status patterns: [patterns-data.md](../patterns-data.md)
- Semantic status colors and surfaces: [theme-and-tokens.md](../theme-and-tokens.md)
