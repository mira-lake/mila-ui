---
packages: ["ui/gauge"]
---

# Gauge (`ui/gauge`)

Clockwise radial ring gauge starting at twelve o'clock with semantic threshold bands, smooth paint-only retargeting, and a compact 18-DIP inline variant.

## Use / Do Not Use

- Use `gauge.Gauge` for single bounded scalar measurements (CPU, latency budget, health score, completion ratio) in either full ring (`Size` 80..240 DIP, default 144) or inline `Options.Compact` (18 DIP) form.
- Use `Options.Unknown` (`prop.Bool`, e.g. `prop.True`) whenever an observation is unavailable so missing data never masquerades as zero.
- Do not use for linear multi-category capacity breakdowns or token budgets; use `ui/meter` or `x/contextmeter` ([context-meter.md](context-meter.md)).
- Do not use `gauge.Gauge` to represent indeterminate waits; use `ui/spinner`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/gauge`.
- Primary call: `gauge.Gauge(value, o)` (`value` satisfies `ui.FloatValue`: static float, `func() float64`, `*ui.Signal`, or `*ui.Memo`) with `gauge.Options` (`Label`, `Detail`, `Unit` `prop.Text`; `Min`, `Max` `func() float64`; `Decimals`; `Tone func() gauge.Tone`; `Thresholds func() []gauge.GaugeThreshold`; `Size`; `Compact`; `Unknown prop.Bool`), `gauge.GaugeThreshold`, and `gauge.Tone` (`gauge.Accent`, `gauge.Success`, `gauge.Warning`, `gauge.Danger`). Configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `Gauge-01..05` (full ring gauge, threshold bands gauge, custom range/unit gauge, compact inline gauge, unavailable/unknown gauge).

## State, Identity & Host Ownership

- Keep `gauge.Gauge` mounted for the lifetime of a measurement and drive updates through a reactive `value` (`ui.FloatValue`) plus reactive `Options` getters (`Min`, `Max`, `Thresholds`, `Unknown`) so smooth ring interpolation tracks the same underlying metric (wrap identity switches in `ui.DynamicOn` if needed).
- No caller-retained state struct or public `Close()` method exists on `ui/gauge`; transition smoothing lives in native local element state.
- The host owns sampling, the `value` source, `Options.Min`/`Max`, and localized `Options.Label`, `Options.Detail`, and threshold labels.

## Key Contracts & Pitfalls

- The dial repaints when an asynchronous `Tone` getter first resolves, even if the reading stays constant.
- Leaving both `Options.Min` and `Options.Max` nil (or both returning `0`) defaults the range to `0..100`; custom bounds must be finite and strictly increasing (`Max > Min`) with a finite span—otherwise `Gauge` displays an unavailable reading (`RoleGroup` instead of `RoleMeter`).
- Values are clamped to `[Min, Max]` for arc geometry, and `Options.Decimals` clamps to `0..2`. Empty `Options.Unit` formats a normalized percentage; non-empty `Unit` renders original units.
- In `Options.Thresholds`, the highest finite `GaugeThreshold.From <= value` wins regardless of slice order (equal `From` values pick the last entry); accessible meter metadata always reflects the live supplied value rather than animated intermediate frames.
- `Options.Size` clamps to `80..240` DIP (default `144`), while `Options.Compact: true` switches to an 18-DIP inline ring and label readout.

## Related & Next Hop

- Meters, charts, and telemetry patterns: [patterns-data.md](../patterns-data.md)
- Categorical and area charts: [bar-chart.md](bar-chart.md)
