---
packages: ["ui/working"]
extended: true
---

# Working & Activity Indicators (`ui/working`)

AI execution status bar (`working.WorkingBar`), decorative activity marks (`working.WorkingActivity`, `working.ParticleOrb`, `working.ParticleRing`), and round-ending metric strips/footers (`working.MetricStrip`, `working.RoundMetrics`) driven strictly by host-observed execution and snapshot facts.

## Use / Do Not Use

- Use `working.WorkingBar` (with `Docked: true` above `ui/composer`, `Minimal: true` for a frameless 28-DIP CLI strip, or standalone 36-DIP) to display current execution phase, connection state, and optional live metrics.
- Use `working.RoundMetrics` after a confirmed terminal round (`MetricsSnapshot.Terminal` true and `MetricsOptions.Slot` matching `MetricsSnapshot.Ref`) for a fixed 36-DIP single-line footer with a details popover and leading `Actions` slot.
- Use `working.WorkingActivity`, `working.ParticleOrb`, or `working.ParticleRing` when composing a standalone decorative activity mark beside a caller-owned `ui.RoleStatus` label.
- Do not use `ui/working` to infer execution phases from animation flags, poll backends, compute token speeds, or invent missing metric values; animation never advances host state.
- Do not place another text editor or input queue inside `BarOptions.Trailing`; use `ui/composer` for turn input and queuing.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/working`.
- Bars & footers (each accepts a static options struct, `func() Options`, `*ui.Signal[Options]`, or `*ui.Memo[Options]`): `working.WorkingBar(v)` (`working.BarOptions` with `Docked` + `ShoulderInset` using `working.DockedShoulderInset`, `Minimal`, `HideActivity`, `Trailing`, `TrailingKey`), `working.RoundMetrics(v)` (`working.MetricsOptions` with `Actions`, `ActionsKey`), `working.MetricStrip(v)` (`working.MetricStripOptions`).
- Activity marks (accept static options, `func() Options`, `*ui.Signal[Options]`, or `*ui.Memo[Options]`): `working.WorkingActivity(o)` (`working.ActivityOptions`), `working.ParticleOrb(o)` (`working.ParticleOrbOptions`), `working.ParticleRing(o)` (`working.ParticleRingOptions`).
- Execution & orb enums: `working.ExecutionState` (`working.ExecutionUnspecified`, `working.ExecutionWorking`, `working.ExecutionThinking`, `working.ExecutionWaiting`, `working.ExecutionPaused`, `working.ExecutionReady`, `working.ExecutionCompleted`, `working.ExecutionStopped`, `working.ExecutionFailed`); `working.ActivityVariant` (`working.ActivityCodex`, `working.ActivityKimi`, `working.ActivityClaude`, `working.ActivityGemini`, `working.ActivityRaster`, `working.ActivityOrb`, `working.ActivityParticles`, `working.ActivityParticleRing`); orb phases `working.OrbWorking`, `working.OrbThinking`, `working.OrbResting`, `working.OrbPaused`.
- Snapshot & metric types: `working.MetricsSnapshot`, `working.MetricsRef`, `working.Metric`, `working.MetricTone` (`working.MetricToneDefault`, `working.MetricToneWarning`, `working.MetricToneDanger`, `working.MetricTonePositive`), and default ID constants (`working.MetricIDModel`, `working.MetricIDThinking`, `working.MetricIDElapsed`, `working.MetricIDTotal`, `working.MetricIDSpeed`, `working.MetricIDHit`, `working.MetricIDInput`, `working.MetricIDRead`, `working.MetricIDWrite`, `working.MetricIDOutput`, `working.MetricIDReasoning`).
- Forms: `ActivityIndicator-01..02` (144-DIP `ParticleOrb` sphere and `ParticleRing` orbit) and `Working-01..11` (visual state directory, lifecycle with readings/details popover and connection/round controls, `ActivityCodex`, `ActivityKimi`, `ActivityClaude`, `ActivityGemini`, `ActivityRaster`, `ActivityOrb`, `ActivityParticles`, `ActivityParticleRing`, `RoundMetrics` footer).

## State, Identity & Host Ownership

- Mount each `working.*` control once and pass a reactive options getter, signal, or memo bound to the original session/thread/round/window identity (`MetricsRef`); use `ui.Show` to mount `WorkingBar` only while an observation exists, `ui.For` for dynamic lists, and `BarOptions.TrailingKey` / `MetricsOptions.ActionsKey` when changing control owners inside those slots.
- Caller owns `MetricsSnapshot` (immutable observation snapshot), `ExecutionState`, `Disconnected`, `Visible`, and optional `*ui.ScrollState` for details/metric strips; give every `Metric` a nonempty unique `ID`.
- No public `Close()` method exists on `ui/working`; paint clocks, particle projection buffers, and transition fades stop requesting frames automatically when paused, reduced, hidden, offscreen, or unmounted (`ui.OnCleanup`).
- The host owns backend telemetry, round lifecycle transitions (`MetricsOptions.OnSettings` emits `(MetricsRef, location)` intent for `"working"` or `"round"`), and closing/canceling tasks.

## Key Contracts & Pitfalls

- Prefer explicit `BarOptions.Execution` + independent `Disconnected` for new callers (`ExecutionUnspecified` keeps legacy `Status` / `AnimateActivity` / `OrbPhase` behavior); `AnimateActivity` gates decoration motion only and never implies execution on resting/terminal phases.
- When `Disconnected` is true, `WorkingBar` shifts to a subdued warning face, pauses motion, and preserves the last `Execution` and `MetricsSnapshot` until reconnection delivers a new authoritative observation.
- Active `WorkingBar` status graphemes animate with a phase-locked micro-hop wave and trailing decorative dots (with smooth word handoffs on host label changes) while readings remain steady; `ReduceMotion`, inactive windows, hidden/clipped bars, and disconnection settle glyphs immediately.
- `BarOptions.Visible = false` intentionally preserves the reserved bar height (`28` Minimal / `32` Docked / `36` default) with empty space so streaming messages do not jump; omit calling `WorkingBar` (for example with `ui.Show`) before any observation exists.
- `MetricsOptions.Snapshot.Ref` must match `MetricsOptions.Slot` (a mismatch renders the reserved slot empty); passing `IDs: nil` selects defaults (`elapsed`, `total`, `speed` in `WorkingBar`; `model`, `thinking`, `elapsed`, `total`, `speed`, `hit` in `RoundMetrics`), whereas an empty non-nil `[]string{}` hides all readings.
- `Metric.Tone` applies semantic emphasis only when `Metric.Known` is true; unknown readings (`Known == false`) always render quiet regardless of `Tone`, and `ParticleOrb` / `ParticleRing` are accessibility-hidden so the host must supply a neighboring status label.

## Related & Next Hop

- AI composer top utility tray and workflow patterns: [composer.md](composer.md), [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Single-operation and service status controls: [status-indicator.md](status-indicator.md), [status-bar.md](status-bar.md)
