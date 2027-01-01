---
packages: ["x/working"]
extended: true
---

# Working & Activity Indicators (`x/working`)

Experimental AI execution status bar (`working.Bar`), decorative activity marks (`working.Activity`, `working.ParticleOrb`, `working.ParticleRing`), and round-ending metric strips/footers (`working.MetricStrip`, `working.RoundMetrics`) driven strictly by host-observed execution and snapshot facts.

## Use / Do Not Use

- Use `working.Bar` (with `Docked: true` above `x/composer`, `Minimal: true` for a frameless 28-DIP CLI strip, or standalone 36-DIP) to display current execution phase, connection state, and optional live metrics.
- Use `working.RoundMetrics` after a confirmed terminal round (`MetricsSnapshot.Terminal` true and `slot` matching `MetricsSnapshot.Ref`) for a 36-DIP resting single-line footer with a details popover and leading `Actions` slot. Mount expanding buttons synchronously in `Actions`. Hover labels, keyboard focus labels and copy receipts float over readings by default, keeping targets and footer height fixed. A tooltip shows labels that cannot fit before Details. Buttons with `button.Style.Selected` and custom actions that grow in width can still move readings to a second line. Delayed mounts miss registration. Width changes on hover or focus serve as a fallback only with no registered buttons.
- Use `working.Activity`, `working.ParticleOrb`, or `working.ParticleRing` when composing a standalone decorative activity mark beside a caller-owned `ui.RoleStatus` label.
- Do not use `x/working` to infer execution phases from animation flags, poll backends, compute token speeds, or invent missing metric values; animation never advances host state.
- Do not place another text editor or input queue inside `BarOptions.Trailing`; use `x/composer` for turn input and queuing.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/working` (experimental `x/*` package).
- Bars & footers: `working.Bar(data, o)` (`data func() BarData`, static `working.BarOptions` embedding `MetricsOptions` with `Activity`, `Docked` + `ShoulderInset` using `working.DockedShoulderInset`, `Minimal`, `HideActivity`, `Trailing`), `working.RoundMetrics(snapshot, slot, o)` (`snapshot func() MetricsSnapshot`, `slot func() MetricsRef`, static `working.MetricsOptions` with `IDs`, `DetailIDs`, `Actions`, `OnSettings`), and `working.MetricStrip(metrics, o)` (`func MetricStrip[V ui.ListValue[Metric]](metrics V, o MetricStripOptions) ui.Element`, static `IDs`, `Scroll`).
- Activity marks (positional `active` accepts any `ui.BoolValue`—bool, getter, signal, or memo): `working.Activity(active, o)` (`working.ActivityOptions` with static `Variant` and live `OrbPhase func() WorkingOrbPhase`), `working.ParticleOrb(active, o)` (`working.ParticleOrbOptions` with static `Size` and live `Phase func() WorkingOrbPhase`), `working.ParticleRing(active, o)` (`working.ParticleRingOptions`).
- Data & execution enums: `working.BarData` (`Snapshot`, `Slot`, `Visible`, `Status`, `Execution`, `Disconnected`, `AnimateActivity`, `OrbPhase`); `working.ExecutionState` (`working.ExecutionUnspecified`, `working.ExecutionWorking`, `working.ExecutionThinking`, `working.ExecutionWaiting`, `working.ExecutionPaused`, `working.ExecutionReady`, `working.ExecutionCompleted`, `working.ExecutionStopped`, `working.ExecutionFailed`); `working.ActivityVariant` (`working.ActivityCodex`, `working.ActivityKimi`, `working.ActivityClaude`, `working.ActivityGemini`, `working.ActivityRaster`, `working.ActivityOrb`, `working.ActivityParticles`, `working.ActivityParticleRing`); orb phases `working.OrbWorking`, `working.OrbThinking`, `working.OrbResting`, `working.OrbPaused`.
- Snapshot & metric types: `working.MetricsSnapshot`, `working.MetricsRef`, `working.Metric`, `working.MetricTone` (`working.MetricToneDefault`, `working.MetricToneWarning`, `working.MetricToneDanger`, `working.MetricTonePositive`), and default ID constants (`working.MetricIDModel`, `working.MetricIDThinking`, `working.MetricIDElapsed`, `working.MetricIDTotal`, `working.MetricIDSpeed`, `working.MetricIDHit`, `working.MetricIDInput`, `working.MetricIDRead`, `working.MetricIDWrite`, `working.MetricIDOutput`, `working.MetricIDReasoning`).
- Forms: `ParticleOrb-01`, `ParticleRing-01` (144-DIP `ParticleOrb` sphere and `ParticleRing` orbit) and `Working-01..11` (visual state directory, lifecycle with readings/details popover and connection/round controls, `ActivityCodex`, `ActivityKimi`, `ActivityClaude`, `ActivityGemini`, `ActivityRaster`, `ActivityOrb`, `ActivityParticles`, `ActivityParticleRing`, `RoundMetrics` footer).

## State, Identity & Host Ownership

- Mount each `working.*` control once and pass reactive data getters bound to the original session/thread/round/window identity (`MetricsRef`); use `ui.Show` to mount `Bar` only while an observation exists, `ui.For` for dynamic lists, `ui.DynamicOn` when switching static mount options (`Minimal`, `Docked`, `Activity`, `IDs`, `DetailIDs`), and dynamic subtrees inside `BarOptions.Trailing` / `MetricsOptions.Actions` directly. Keep collapsible controls mounted inside `BarOptions.Trailing`; when `Trailing` collapses to zero width, its separator and spacing shrink with it to leave the same room as omitting `Trailing`.
- Caller owns `MetricsSnapshot` (immutable observation snapshot), `BarData` (`Execution`, `Disconnected`, `Visible`), and optional `*ui.ScrollState` for `MetricStripOptions.Scroll`; give every `Metric` a nonempty unique `ID`.
- No public `Close()` method exists on `x/working`; paint clocks, particle projection buffers, and transition fades stop requesting frames automatically when paused, reduced, hidden, offscreen, or unmounted (`ui.OnCleanup`).
- The host owns backend telemetry, round lifecycle transitions (`MetricsOptions.OnSettings` emits `(MetricsRef, location)` intent for `"working"` or `"round"`), and closing/canceling tasks.

## Key Contracts & Pitfalls

- Prefer explicit `BarData.Execution` + independent `BarData.Disconnected` for new callers (`ExecutionUnspecified` keeps legacy `Status` / `AnimateActivity` / `OrbPhase` behavior); `AnimateActivity` gates decoration motion only and never implies execution on resting/terminal phases.
- When `BarData.Disconnected` is true, `Bar` shifts to a subdued warning face, pauses motion, and preserves the last `Execution` and `MetricsSnapshot` until reconnection delivers a new authoritative observation.
- Active `Bar` status graphemes animate with a phase-locked micro-hop wave and trailing decorative dots (with smooth word handoffs on host label changes) while readings remain steady; ambient reduced motion (`theme.WithReducedMotion` or `motion.Adopt`), inactive windows, hidden/clipped bars, and disconnection settle glyphs immediately. Chain native `.Disabled(...)` on the returned `ui.Element` to disable interactive controls.
- `BarData.Visible` set to false intentionally preserves the reserved bar height (`28` Minimal / `32` Docked / `36` default) with empty space so streaming messages do not jump; omit calling `Bar` (for example with `ui.Show`) before any observation exists.
- A `MetricsSnapshot.Ref` mismatch with `BarData.Slot` leaves the reserved bar empty. `RoundMetrics` takes no space unless the snapshot is terminal and matches `slot` (nil means zero `MetricsRef{}`). Details popovers keep exact `MetricsRef` identity while rendering explicit positive integer `Round` ordinals as numbered rounds and opaque, blank, or overlong IDs with the localized current-turn heading. Passing `IDs: nil` selects defaults in `Bar` (`elapsed`, `total`, `speed`) and `RoundMetrics` (`model`, `thinking`, `elapsed`, `total`, `speed`, `hit`), whereas an empty non-nil `[]string{}` hides all readings; standalone `working.MetricStrip` has no defaults and requires explicit `MetricStripOptions.IDs` (zero value renders empty).
- `Metric.Tone` applies semantic emphasis only when `Metric.Known` is true; unknown readings (`Known == false`) always render quiet regardless of `Tone`. `ParticleOrb` / `ParticleRing` are accessibility-hidden and keep a static single-frame silhouette under `ExecutionWaiting` (`OrbResting`) to represent awaiting external input (the companion status label distinguishes waiting from active loading); in `ActivityRaster`, `ExecutionThinking` runs at ~1.4x the `ExecutionWorking` period (~6.7s vs 4.8s), and both stay static under reduced motion.

## Related & Next Hop

- AI composer top utility tray and workflow patterns: [composer.md](composer.md), [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Single-operation and service status controls: [status-indicator.md](status-indicator.md), [status-bar.md](status-bar.md)
