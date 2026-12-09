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
- Do not place another text editor or input queue inside `WorkingBarOptions.Trailing`; use `ui/composer` for turn input and queuing.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/working`.
- Bars & footers: `working.WorkingBar(c, o)` (`working.WorkingBarOptions` with `Docked` + `ShoulderInset` using `working.DockedShoulderInset`), `working.RoundMetrics(c, o)` (`working.MetricsOptions`), `working.MetricStrip(c, o)` (`working.MetricStripOptions`).
- Activity marks: `working.WorkingActivity(c, o)` (`working.WorkingActivityOptions`), `working.ParticleOrb(c, o)` (`working.ParticleOrbOptions`), `working.ParticleRing(c, o)` (`working.ParticleRingOptions`).
- Execution & orb enums: `working.ExecutionState` (`working.ExecutionUnspecified`, `working.ExecutionWorking`, `working.ExecutionThinking`, `working.ExecutionWaiting`, `working.ExecutionPaused`, `working.ExecutionReady`, `working.ExecutionCompleted`, `working.ExecutionStopped`, `working.ExecutionFailed`); `working.WorkingActivityVariant` (`working.WorkingCodex`, `working.WorkingKimi`, `working.WorkingClaude`, `working.WorkingGemini`, `working.WorkingRaster`, `working.WorkingOrb`, `working.WorkingParticles`, `working.WorkingParticleRing`); orb phases `working.OrbWorking`, `working.OrbThinking`, `working.OrbResting`, `working.OrbPaused`.
- Snapshot & metric types: `working.MetricsSnapshot`, `working.MetricsRef`, `working.Metric`, `working.MetricTone` (`working.MetricToneDefault`, `working.MetricToneWarning`, `working.MetricToneDanger`, `working.MetricTonePositive`), and default ID `working.MetricIDModel`.
- Forms: `ActivityIndicator-01..02` (144-DIP `ParticleOrb` sphere and `ParticleRing` orbit) and `Working-01..11` (visual state directory, lifecycle with readings/details popover and connection/round controls, `WorkingCodex`, `WorkingKimi`, `WorkingClaude`, `WorkingGemini`, `WorkingRaster`, `WorkingOrb`, `WorkingParticles`, `WorkingParticleRing`, `RoundMetrics` footer).

## State, Identity & Host Ownership

- Key every `working.WorkingBar`, `working.RoundMetrics`, `working.MetricStrip`, `working.WorkingActivity`, `working.ParticleOrb`, and `working.ParticleRing` call with `c.Key(...)` using the original session/thread/round/window identity (`MetricsRef`).
- Caller owns `MetricsSnapshot` (immutable observation snapshot), `ExecutionState`, `Disconnected`, `Visible`, and optional `*ui.ScrollState` for details/metric strips; give every `Metric` a nonempty unique `ID`.
- No public `Close()` method exists on `ui/working`; paint clocks, particle projection buffers, and transition fades stop requesting frames automatically when paused, reduced, hidden, offscreen, or unmounted.
- The host owns backend telemetry, round lifecycle transitions (`MetricsOptions.Settings` emits `(MetricsRef, location)` intent for `"working"` or `"round"`), and closing/canceling tasks.

## Key Contracts & Pitfalls

- Prefer explicit `WorkingBarOptions.Execution` + independent `Disconnected` for new callers (`ExecutionUnspecified` keeps legacy `Status` / `AnimateActivity` / `OrbPhase` behavior); `AnimateActivity` gates decoration motion only and never implies execution on resting/terminal phases.
- When `Disconnected` is true, `WorkingBar` shifts to a subdued warning face, pauses motion, and preserves the last `Execution` and `MetricsSnapshot` until reconnection delivers a new authoritative observation.
- `WorkingBarOptions.Visible = false` intentionally preserves the reserved bar height (`28` Minimal / `32` Docked / `36` default) with empty space so streaming messages do not jump; omit calling `WorkingBar` before any observation exists.
- `MetricsOptions.Snapshot.Ref` must match `MetricsOptions.Slot` (a mismatch renders the reserved slot empty); passing `IDs: nil` selects defaults (`elapsed`, `total`, `speed` in `WorkingBar`; `model`, `thinking`, `elapsed`, `total`, `speed`, `hit` in `RoundMetrics`), whereas an empty non-nil `[]string{}` hides all readings.
- `Metric.Tone` applies semantic emphasis only when `Metric.Known` is true; unknown readings (`Known == false`) always render quiet regardless of `Tone`, and `ParticleOrb` / `ParticleRing` are accessibility-hidden so the host must supply a neighboring status label.

## SDK Differences

- Enhanced SDK builds animate active `WorkingBar` status graphemes with a phase-locked micro-hop wave and trailing decorative dots (plus smooth word handoffs on host label changes), whereas official MyGo v0.10.0 builds render ordinary static text beside the same animated activity marks.

## Related & Next Hop

- AI composer top utility tray and workflow patterns: [composer.md](composer.md), [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Single-operation and service status controls: [status-indicator.md](status-indicator.md), [status-bar.md](status-bar.md)
