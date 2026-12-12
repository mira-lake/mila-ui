---
packages: ["ui/meter"]
---

# ContextMeter (`ui/meter`)

Token and context-window occupancy readouts (`ContextPercent`, `ContextUsage`, `ContextUsagePanel`, `ContextWindow`, `ContextCapacity`, `ContextCapacityWith`) driven by host-reported observations.

## Use / Do Not Use

- Use `meter.ContextPercent` and `meter.ContextRing` for compact occupancy badges, `meter.ContextUsage` / `meter.ContextUsagePanel` for category breakdowns, and `meter.ContextWindow` or `meter.ContextCapacityWith` for interactive inspection and compaction triggers.
- Use `meter.ContextPercentColor`, `meter.ContextPercentColorForTokens`, and `meter.ContextRatio` to align surrounding host chrome with occupancy thresholds (`<70%` success, `70%..90%` warning, `>=90%` danger).
- Do not use for generic disk, memory, or CPU progress bars; use `meter.CapacityBar`, `meter.UsageMeter`, or `meter.ReadingRow`.
- Do not expect `ui/meter` to count tokens, estimate buffers, or trigger automatic compaction; every `ContextSnapshot` and compaction phase comes from the host.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/meter`.
- Primary calls: `meter.ContextPercent(v)`, `meter.ContextUsage(v, expanded)`, `meter.ContextUsagePanel(v, o)`, `meter.ContextWindow(v, o)`, `meter.ContextCapacity(s, read)`, `meter.ContextCapacityWith(s, o)`, `meter.ContextCapacityTrack(v)`, and `meter.ContextRing(v)` (functions taking `v` accept `meter.ContextSnapshotSource`: static `ContextSnapshot`, `func() ContextSnapshot`, `*ui.Signal[ContextSnapshot]`, `*ui.Memo[ContextSnapshot]`, or `*ui.Async[ContextSnapshot]`; `ContextUsage` takes `expanded *ui.Signal[bool]`).
- State & data types: `meter.ContextCapacityState` (`Snapshot`, `Update`, `Close`, `Open`, `SetOpen`, `Expanded`, `SetExpanded`, `AnchorFocused`), `meter.NewContextCapacityState`, `meter.ContextSnapshot`, `meter.ContextAmount`, `meter.ContextCategory`, `meter.ContextRef`, `meter.ContextRead`, `meter.ContextUsageOptions`, `meter.ContextWindowOptions`, `meter.ContextCapacityOptions` (all three option structs include `*Func` reactive overrides, plus `ContextCapacityOptions.StateFunc`), `meter.ContextCompaction`, `meter.ContextCompactionTarget`, and `meter.ContextCompactionPhase` (`meter.ContextCompactionIdle`, `meter.ContextCompactionRunning`, `meter.ContextCompactionDone`, `meter.ContextCompactionFailed`, `meter.ContextCompactionCancelled`).
- Forms: `Context-01..03` (context percent readout, context usage category breakdown, advanced context window with occupancy map and compaction).

## State, Identity & Host Ownership

- Give each `ContextCategory.ID` a stable unique identifier; swap `ContextCapacityWith` owners cleanly with `ContextCapacityOptions.StateFunc` (returning `nil` hides the trigger; passing `nil` state with `nil` `StateFunc` returns an empty `ui.Element{}`) or `ui.DynamicOn`.
- Retain one `*meter.ContextCapacityState` per object and window via `meter.NewContextCapacityState(snapshot)` (zero value is also safe outside a window); update observations on the owning UI thread via `ContextCapacityState.Update`.
- Call `ContextCapacityState.Close` when dismissing or retiring a context capacity trigger to close its local popover presentation while preserving category disclosure preference; dispose the host reference once retired.
- The host owns token accounting, `ContextCapacityOptions.Read`, `ContextWindowOptions.OnCompact`, and publishing confirmed `ContextSnapshot` updates.

## Key Contracts & Pitfalls

- Unknown capacity (`ContextAmount.Known == false`) renders a neutral dash and empty/dashed track, distinct from `0`; over-100% observations stay un-clamped in percentages while clamping ring/track fills.
- `ContextCapacityState.Update(expected, next)` rejects stale snapshots whose `ContextRef` does not match the currently retained program/session/window/snapshot.
- `ContextWindowOptions.OnCompact` and `ContextCapacityOptions.OnCompact` emit an intent only; `ContextWindowOptions.Threshold` (`(0, 1]`) is a visual marker, not an automatic compaction trigger. `ContextUsageOptions.ReduceMotion`, `ContextWindowOptions.ReduceMotion`, and `ContextCapacityOptions.ReduceMotion` snap disclosure and compaction motion alongside system reduced motion.
- Setting `ContextCategory.Readable` alone never triggers reads; the host must also supply a non-nil `Read` callback on `ContextCapacity` or `ContextCapacityOptions`.

## Related & Next Hop

- AI workbench and composer integration: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Data and status meters: [patterns-data.md](../patterns-data.md)
