---
packages: ["ui/gauge"]
---

# Gauge (`ui/gauge`)

Clockwise radial ring gauge starting at twelve o'clock with semantic threshold bands, smooth paint-only retargeting, and a compact 18-DIP inline variant.

## Use / Do Not Use

- Use `gauge.Gauge` for single bounded scalar measurements (CPU, latency budget, health score, completion ratio) in either full ring (`Size` 80..240 DIP, default 144) or inline `Options.Compact` (18 DIP) form.
- Use `Options.Unknown: true` (or `UnknownFunc`) whenever an observation is unavailable so missing data never masquerades as zero.
- Do not use for linear multi-category capacity breakdowns or token budgets; use `ui/meter` ([context-meter.md](context-meter.md)).
- Do not use `gauge.Gauge` to represent indeterminate waits; use `ui/spinner`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/gauge`.
- Primary call: `gauge.Gauge(o)` with `gauge.Options` (including `*Func` reactive overrides for `Label`, `Detail`, `Value`, `Min`, `Max`, `Thresholds`, `Unknown`, and `ReduceMotion`), `gauge.GaugeThreshold`, and `gauge.Tone` (`gauge.GaugeAccent`, `gauge.GaugeSuccess`, `gauge.GaugeWarning`, `gauge.GaugeDanger`).
- Forms: `Gauge-01..05` (full ring gauge, threshold bands gauge, custom range/unit gauge, compact inline gauge, unavailable/unknown gauge).

## State, Identity & Host Ownership

- Keep `gauge.Gauge` mounted for the lifetime of a measurement and drive updates through `*Func` getters (`ValueFunc`, `MaxFunc`, `ThresholdsFunc`, `UnknownFunc`) so smooth ring interpolation tracks the same underlying metric (wrap identity switches in `ui.DynamicOn` if needed).
- No caller-retained state struct or public `Close()` method exists on `ui/gauge`; transition smoothing lives in native local element state.
- The host owns sampling, `Options.Value`/`ValueFunc`, `Options.Min`/`Max`, and localized `Options.Label`, `Options.Detail`, and threshold labels.

## Key Contracts & Pitfalls

- Setting both `Options.Min` and `Options.Max` to `0` defaults the range to `0..100`; custom bounds must be finite and strictly increasing (`Max > Min`) with a finite span—otherwise `Gauge` displays an unavailable reading (`RoleGroup` instead of `RoleMeter`).
- Values are clamped to `[Min, Max]` for arc geometry, and `Options.Decimals` clamps to `0..2`. Empty `Options.Unit` formats a normalized percentage; non-empty `Unit` renders original units.
- In `Options.Thresholds`, the highest finite `GaugeThreshold.From <= Value` wins regardless of slice order (equal `From` values pick the last entry); accessible meter metadata always reflects the live supplied value rather than animated intermediate frames.
- `Options.Size` clamps to `80..240` DIP (default `144`), while `Options.Compact: true` switches to an 18-DIP inline ring and label readout.

## Related & Next Hop

- Meters, charts, and telemetry patterns: [patterns-data.md](../patterns-data.md)
- Categorical and area charts: [bar-chart.md](bar-chart.md)
