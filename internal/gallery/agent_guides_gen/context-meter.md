---
packages: ["ui/meter"]
---

# ContextMeter (`ui/meter`)

Token and context-window occupancy readouts (`ContextPercent`, `ContextUsage`, `ContextUsagePanel`, `ContextWindow`, `ContextCapacity`, `ContextCapacityWith`) driven by host-reported observations.

## Use / Do Not Use

- Use `meter.ContextPercent` and `meter.ContextRing` for compact occupancy badges, `meter.ContextUsage` / `meter.ContextUsagePanel` for category breakdowns, and `meter.ContextWindow` or `meter.ContextCapacityWith` for interactive inspection and compaction triggers.
- Use `meter.ContextPercentColor` and `meter.ContextRatio` to align surrounding host chrome with occupancy thresholds (`<70%` success, `70%..90%` warning, `>=90%` danger).
- Do not use for generic disk, memory, or CPU progress bars; use `meter.CapacityBar`, `meter.UsageMeter`, or `meter.ReadingRow`.
- Do not expect `ui/meter` to count tokens, estimate buffers, or trigger automatic compaction; every `ContextSnapshot` and compaction phase comes from the host.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/meter`.
- Primary calls: `meter.ContextPercent(c, v)`, `meter.ContextUsage(c, v, expanded)`, `meter.ContextUsagePanel(c, v, o)`, `meter.ContextWindow(c, v, o)`, `meter.ContextCapacity(c, s, read)`, `meter.ContextCapacityWith(c, s, o)`, `meter.ContextCapacityTrack(c, v)`, and `meter.ContextRing(c, v)`.
- State & data types: `meter.ContextCapacityState`, `meter.NewContextCapacityState`, `meter.ContextSnapshot`, `meter.ContextAmount`, `meter.ContextCategory`, `meter.ContextRef`, `meter.ContextRead`, `meter.ContextUsageOptions`, `meter.ContextWindowOptions`, `meter.ContextCapacityOptions`, `meter.ContextCompaction`, and `meter.ContextCompactionPhase` (`meter.ContextCompactionIdle`, `meter.ContextCompactionRunning`, `meter.ContextCompactionDone`, `meter.ContextCompactionFailed`, `meter.ContextCompactionCancelled`).
- Forms: `Context-01..03` (context percent readout, context usage category breakdown, advanced context window with occupancy map and compaction).

## State, Identity & Host Ownership

- Key every `meter.ContextWindow`, `meter.ContextCapacity`, and `meter.ContextCapacityWith` with `c.Key(...)`, and give each `ContextCategory.ID` a stable unique identifier.
- Retain one `*meter.ContextCapacityState` per object and window via `meter.NewContextCapacityState(snapshot)`; update observations on the owning UI thread via `ContextCapacityState.Update`.
- Call `ContextCapacityState.Close` when dismissing or retiring a context capacity trigger to close its local popover presentation while preserving category disclosure preference; dispose the host reference once retired.
- The host owns token accounting, `ContextCapacityOptions.Read`, `ContextWindowOptions.OnCompact`, and publishing confirmed `ContextSnapshot` updates.

## Key Contracts & Pitfalls

- Unknown capacity (`ContextAmount.Known == false`) renders a neutral dash and empty/dashed track, distinct from `0`; over-100% observations stay un-clamped in percentages while clamping ring/track fills.
- `ContextCapacityState.Update(expected, next)` rejects stale snapshots whose `ContextRef` does not match the currently retained program/session/window/snapshot.
- `ContextWindowOptions.OnCompact` and `ContextCapacityOptions.OnCompact` emit an intent only; `ContextWindowOptions.Threshold` (`(0, 1]`) is a visual marker, not an automatic compaction trigger. `ContextUsageOptions.ReduceMotion` and `ContextWindowOptions.ReduceMotion` snap disclosure and compaction motion alongside system reduced motion.
- Setting `ContextCategory.Readable` alone never triggers reads; the host must also supply a non-nil `Read` callback on `ContextCapacity` or `ContextCapacityOptions`.

## Related & Next Hop

- AI workbench and composer integration: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Data and status meters: [patterns-data.md](../patterns-data.md)
