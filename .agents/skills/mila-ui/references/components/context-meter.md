---
packages: ["x/meter"]
---

# ContextMeter (`x/meter`)

Experimental token and context-window occupancy readouts (`ContextPercent`, `ContextUsage`, `ContextWindow`, `ContextCapacity`, `ContextCapacityTrack`, `ContextRing`) driven by host-reported observations.

## Use / Do Not Use

- Use `meter.ContextPercent` and `meter.ContextRing` for compact occupancy badges, `meter.ContextUsage` for inline category breakdowns, and `meter.ContextWindow` or `meter.ContextCapacity` for interactive inspection and compaction triggers.
- Use `meter.ContextPercentColor` and `meter.ContextRatio` to align surrounding host chrome with occupancy thresholds (`<70%` success, `70%..90%` warning, `>=90%` danger); passing `nil` for `tok *theme.Tokens` falls back to active window scoped tokens.
- Do not use for generic disk, memory, or CPU progress bars; use `meter.CapacityBar`, `meter.UsageMeter`, or `meter.ReadingRow`.
- Do not expect `x/meter` to count tokens, estimate buffers, or trigger automatic compaction; every `ContextSnapshot` and compaction phase comes from the host.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/meter` (experimental `x/*` package; with `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` / `prop.Bool` helpers).
- Primary calls: `meter.ContextPercent(read)`, `meter.ContextRing(read)`, `meter.ContextCapacityTrack(read)`, and `meter.ContextUsage(read, expanded)` take a `func() meter.ContextSnapshot` reader (`ContextUsage` also takes `expanded *ui.Signal[bool]`); `meter.ContextCapacity(st, o)` and `meter.ContextWindow(st, o)` take a retained `*meter.ContextCapacityState` (a `nil` state returns an empty `ui.Element{}`) and `meter.ContextCapacityOptions` or `meter.ContextWindowOptions`.
- State, options & data types: `meter.ContextCapacityState` (`meter.NewContextCapacityState`, `Snapshot`, `Update`, `ContextCapacityState.Dismiss`, `Open`, `SetOpen`, `Expanded`, `SetExpanded`, `WindowExpanded`, `SetWindowExpanded`, `CategoriesExpanded`, `SetCategoriesExpanded`, `AnchorFocused`), `meter.ContextSnapshot` (carries `Ref`, `Used`, `Window`, `Remaining`, `Categories`, `Model`, `Reasoning`, `ModelIcon`, `Threshold`, `Buffer`, `Compaction`), `meter.ContextAmount`, `meter.ContextCategory`, `meter.ContextRef`, `meter.ContextRead`, `meter.ContextCapacityOptions` (`Read`, `OnCompact`, `CompactDisabled` `prop.Bool`, `ReserveLabel` `prop.Text`, static `Compact`, `Placement`), `meter.ContextWindowOptions` (`ReserveLabel` `prop.Text`, `OnCompact`, `CompactDisabled` `prop.Bool`), `meter.ContextCompaction`, `meter.ContextCompactionTarget`, and `meter.ContextCompactionPhase` (`meter.ContextCompactionIdle`, `meter.ContextCompactionRunning`, `meter.ContextCompactionDone`, `meter.ContextCompactionFailed`, `meter.ContextCompactionCancelled`). Disable via native `Element.Disabled` on the returned `ui.Element` or an ancestor, and control reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `Context-01..03` (context percent readout and capacity trigger, context usage category breakdown, advanced context window with occupancy map and compaction).

## State, Identity & Host Ownership

- Give each `ContextCategory.ID` a stable unique identifier; swap `ContextCapacity` or `ContextWindow` owners (or structural `Compact` / `Placement` choices) with `ui.DynamicOn` keyed by state pointer (passing `nil` state returns an empty `ui.Element{}`).
- Retain one `*meter.ContextCapacityState` per object and window via `meter.NewContextCapacityState(snapshot)` (zero value is also safe outside a window); update observations on the owning UI thread via `ContextCapacityState.Update`.
- No public `Close()` method exists on `x/meter`. Call `ContextCapacityState.Dismiss()` to close its local popover presentation while preserving category disclosure preferences and keeping the state reusable.
- The host owns token accounting, `ContextCapacityOptions.Read`, `OnCompact`, and publishing confirmed `ContextSnapshot` updates (including `Buffer`, `Threshold`, `Model`, `Reasoning`, `ModelIcon`, and `Compaction`).

## Key Contracts & Pitfalls

- Unknown capacity (`ContextAmount.Known == false`) renders a neutral dash and empty/dashed track, distinct from `0`; over-100% observations stay un-clamped in percentages while clamping ring/track fills.
- `ContextCapacityState.Update(expected, next)` rejects stale snapshots whose `ContextRef` does not match the currently retained program/session/window/snapshot.
- `ContextWindowOptions.OnCompact` and `ContextCapacityOptions.OnCompact` emit an intent only; `ContextSnapshot.Threshold` (`(0, 1]`) is a visual marker, not an automatic compaction trigger. Native reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or system preference) snaps disclosure and compaction motion.
- Setting `ContextCategory.Readable` alone never triggers reads; the host must also supply a non-nil `Read` callback on `ContextCapacityOptions`.

## Related & Next Hop

- AI workbench and composer integration: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Data and status meters: [patterns-data.md](../patterns-data.md)
