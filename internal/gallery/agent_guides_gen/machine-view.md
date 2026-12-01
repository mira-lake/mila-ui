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
- Primary calls: `machineview.View(c, &state, o)`, `machineview.RollupMachine(c, machine, statuses)`, `machineview.Summarize(c, machines, statuses)`.
- Types: `machineview.State`, `machineview.Options`, `machineview.Machine`, `machineview.Service`, `machineview.Summary`, `machineview.RollupResult`.
- Forms: `MachineView-01` (grouped compute fleet status panel with shared legend, disclosure toggles, collapsed rollups, and healthy-collapse actions).

## State, Identity & Host Ownership

- Key `machineview.View` with `c.Key(...)` and retain one `machineview.State` (zero value ready; passing `nil` falls back to element-local disclosure and inspection state).
- Provide unique, non-empty `Machine.ID` values across `Options.Machines` and unique `Service.ID` values within each machine so disclosure overrides and element keys stay stable.
- No public `Close()` method exists on `ui/machineview`; disclosure overrides (`State.SetExpanded`, `State.ExpandAll`, `State.CollapseAll`, `State.CollapseHealthy`) and `State.Inspection` live in `State` without goroutines or handles.
- Host owns machine polling, `Options.Machines`, custom `Options.Statuses` dictionaries, `Options.HeaderActions`, and time-range captions (`Options.StartLabel`, `Options.EndLabel`).

## Key Contracts & Pitfalls

- `State.SetExpanded` and bulk helpers record sticky overrides that take precedence over later `Options.DefaultCollapsed` changes.
- `State.CollapseHealthy` collapses only machines with at least one service whose live status and every historical segment are at or below the lowest severity in `statuses`.
- `Service.Current` overrides the final segment of `Service.Segments` for live status; when both are empty, status resolves to `status.BarUnknown`.
- Collapsed machines compute worst-case aligned rollups via `machineview.RollupMachine`; unaligned service segment counts or labels yield `RollupResult{Aligned: false}` unless `Machine.SummarySegments` is supplied.

## Related & Next Hop

- Data and operational status patterns: [patterns-data.md](../patterns-data.md)
- Semantic status colors and surfaces: [theme-and-tokens.md](../theme-and-tokens.md)
