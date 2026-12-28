---
packages: ["x/contextmeter"]
---

# ContextMeter (`x/contextmeter`)

Experimental token and context-window occupancy readouts (`ContextPercent`, `ContextUsage`, `ContextWindow`, `ContextCapacity`, `ContextCapacityTrack`, `ContextRing`) driven by host-reported observations.

## Use / Do Not Use

- Use `contextmeter.ContextPercent` and `contextmeter.ContextRing` for compact occupancy badges, `contextmeter.ContextUsage` for inline category breakdowns, and `contextmeter.ContextWindow` or `contextmeter.ContextCapacity` for interactive inspection and compaction triggers.
- Use `contextmeter.ContextPercentColor` and `contextmeter.ContextRatio` to align surrounding host chrome with occupancy thresholds (`<70%` success, `70%..90%` warning, `>=90%` danger); passing `nil` for `tok *theme.Tokens` falls back to active window scoped tokens.
- Do not use for generic disk, memory, or CPU progress bars; use `meter.CapacityBar`, `meter.UsageMeter`, or `meter.ReadingRow`.
- Do not expect `x/contextmeter` to count tokens, estimate buffers, or trigger automatic compaction; every `ContextSnapshot` and compaction phase comes from the host.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/contextmeter` (experimental `x/*` package; with `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` / `prop.Bool` helpers).
- Primary calls: `contextmeter.ContextPercent(read)`, `contextmeter.ContextRing(read)`, `contextmeter.ContextCapacityTrack(read)`, and `contextmeter.ContextUsage(read, expanded)` take a `func() contextmeter.ContextSnapshot` reader (`ContextUsage` also takes `expanded *ui.Signal[bool]`); `contextmeter.ContextCapacity(st, o)` and `contextmeter.ContextWindow(st, o)` take a retained `*contextmeter.ContextCapacityState` (a `nil` state returns an empty `ui.Element{}`) and `contextmeter.ContextCapacityOptions` or `contextmeter.ContextWindowOptions`.
- State, options & data types: `contextmeter.ContextCapacityState` (`contextmeter.NewContextCapacityState`, `Snapshot`, `Update`, `ContextCapacityState.Dismiss`, `Open`, `SetOpen`, `Expanded`, `SetExpanded`, `WindowExpanded`, `SetWindowExpanded`, `CategoriesExpanded`, `SetCategoriesExpanded`, `AnchorFocused`), `contextmeter.ContextSnapshot` (carries `Ref`, `Used`, `Window`, `Remaining`, `Categories`, `Model`, `Reasoning`, `ModelIcon`, `Threshold`, `Buffer`, `Compaction`), `contextmeter.ContextAmount`, `contextmeter.ContextCategory`, `contextmeter.ContextRef`, `contextmeter.ContextRead`, `contextmeter.ContextCapacityOptions` (`Read`, `OnCompact`, `CompactDisabled` `prop.Bool`, `ReserveLabel` `prop.Text`, static `Compact`, `Placement`), `contextmeter.ContextWindowOptions` (`ReserveLabel` `prop.Text`, `OnCompact`, `CompactDisabled` `prop.Bool`), `contextmeter.ContextCompaction`, `contextmeter.ContextCompactionTarget`, and `contextmeter.ContextCompactionPhase` (`contextmeter.ContextCompactionIdle`, `contextmeter.ContextCompactionRunning`, `contextmeter.ContextCompactionDone`, `contextmeter.ContextCompactionFailed`, `contextmeter.ContextCompactionCancelled`). Disable via native `Element.Disabled` on the returned `ui.Element` or an ancestor, and control reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `Context-01..03` (context percent readout and capacity trigger, context usage category breakdown, advanced context window with occupancy map and compaction).

## State, Identity & Host Ownership

- Give each `ContextCategory.ID` a stable unique identifier; swap `ContextCapacity` or `ContextWindow` owners (or structural `Compact` / `Placement` choices) with `ui.DynamicOn` keyed by state pointer (passing `nil` state returns an empty `ui.Element{}`).
- Retain one `*contextmeter.ContextCapacityState` per object and window via `contextmeter.NewContextCapacityState(snapshot)` (zero value is also safe outside a window); update observations on the owning UI thread via `ContextCapacityState.Update`.
- No public `Close()` method exists on `x/contextmeter`. Call `ContextCapacityState.Dismiss()` to close its local popover presentation while preserving category disclosure preferences and keeping the state reusable.
- The host owns token accounting, `ContextCapacityOptions.Read`, `OnCompact`, and publishing confirmed `ContextSnapshot` updates (including `Buffer`, `Threshold`, `Model`, `Reasoning`, `ModelIcon`, and `Compaction`).

## Key Contracts & Pitfalls

- When a pending snapshot resolves to known zero usage, `ContextRing` replaces the dashed unknown track with an empty meter.
- Unknown capacity (`ContextAmount.Known == false`) renders a neutral dash and empty/dashed track, distinct from `0`; over-100% observations stay un-clamped in percentages while clamping ring/track fills.
- `ContextCapacityState.Update(expected, next)` rejects stale snapshots whose `ContextRef` does not match the currently retained program/session/window/snapshot.
- `ContextWindowOptions.OnCompact` and `ContextCapacityOptions.OnCompact` emit an intent only; `ContextSnapshot.Threshold` (`(0, 1]`) is a visual marker, not an automatic compaction trigger. Native reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or system preference) snaps disclosure and compaction motion.
- Setting `ContextCategory.Readable` alone never triggers reads; the host must also supply a non-nil `Read` callback on `ContextCapacityOptions`.

## Related & Next Hop

- AI workbench and composer integration: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Data and status meters: [patterns-data.md](../patterns-data.md)
