---
packages: ["x/meter"]
---

# Usage Meter & Capacity Bars (`x/meter`)

Experimental meters with category inspection, reference ticks and shared scales.

## Use / Do Not Use

- Use `meter.UsageMeter` to compare categories against a positive `limit`.
- Use `meter.CapacityBar`, `meter.CapacityReading`, or `meter.ReadingRow` for single-metric consumption tracks with optional protruding `Reference` ticks (such as elapsed billing-cycle time).
- Use `meter.ContextUsage`, `meter.ContextWindow`, or `meter.ContextCapacity` ([context-meter.md](context-meter.md)) for LLM context-window token breakdowns, and `ui/progressring` for compact circular progress.
- Use `Unknown: prop.True` for missing readings. This omits the observed fill. The standard rail shows a dashed outline.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/meter` (experimental `x/*` package; with `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` / `prop.Bool` helpers).
- Positional value arguments: `meter.UsageMeter(used, limit, o)`, `meter.CapacityBar(value, capacity, o)`, `meter.CapacityReading(value, capacity, o)`, and `meter.ReadingRow(value, capacity, o)` take `ui.FloatValue` arguments (`~float32`, `~float64`, `~int`, `func() float64`, `*ui.Signal[float64]`, `*ui.Memo[float64]`, or `*ui.Async[float64]`).
- Option structs & helpers: `meter.UsageMeterOptions` (`Label`/`Unit` `prop.Text`, `Unknown` `prop.Bool`, `Segments` `func() []meter.UsageSegment`, `WarnAt` `func() float64`, static `Compact` and `Layout`), `meter.CapacityBarOptions` (`Unknown` `prop.Bool`, `Reference`/`Projection` `func() *float64`, `Label`/`Text` `prop.Text`, `Color` `func() s.Color`, static `Comparison` and `Size`: `meter.CapacityBarDefault`, `meter.CapacityBarCompact`, `meter.CapacityBarRegular`), `meter.CapacityReadingOptions` (`Label`/`ValueText`/`ValueLabel`/`Detail`/`Meta` `prop.Text`, `Bar`), `meter.ReadingRowOptions` (`Label`/`ValueText`/`ValueLabel`/`Meta` `prop.Text`, `Bar`, static `LabelWidth`/`ValueWidth`/`MetaWidth`), plus `meter.UsageSegment` and `meter.UsageColor(tok, index)` (passing `nil` for `tok *theme.Tokens` falls back to active window scoped tokens). Disable via native `Element.Disabled` on the returned `ui.Element` or an ancestor, and control reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `UsageMeter-01..06` (basic, segmented with pin/hover inspection, `Compact: true`, `WarnAt` near-limit, over-limit > 100%, `Unknown: prop.True`), `CapacityBar-01..02` (regular 16-DIP and `CapacityBarCompact` 6-DIP bare tracks with `Reference`), and `ReadingRow-01..04` (aligned regular/compact reading rows and full-width `CapacityReading` cycle cards).

- `CapacityBar-03` uses `CapacityBarOptions.Projection` for a forecast total on the same scale. Return nil for missing forecasts. Include both readings in `Text`. An exceeded forecast leaves a tick. An independent forecast remains visible with a missing observation.
- For `meter.CapacityBarOptions` with `Comparison: true`, share one positive maximum. The open scale hatches the projected increase. The image description and tooltip use `Label` and `Text` in the original units.
- `ReadingRow-05` aligns reset times via `ReadingRowOptions.Meta` and `MetaWidth`.
- `ReadingRow-06` sets `meter.ReadingRowOptions.Stacked` with a shared `ValueWidth` (120 DIPs by default, capped at 48%). Use `Status` beside the label, `MetaTooltip` for details and `ValueColor` for ink. `UnknownText` preserves an independent reading when the track is unknown. Set `meter.CapacityBarOptions.TextIncludesValue` if `Text` already gives the amount. Share one `meter.CapacityLegend` per group with `meter.CapacityLegendOptions` (`Fill`, `Reference`, matching `Color`).

## State, Identity & Host Ownership

- Keep meters mounted and update dynamic metrics through reactive `ui.FloatValue` arguments and `prop.Text` / `prop.Bool` / closure option readers (wrap structural toggles such as `Compact`, `Comparison`, `Size`, `LabelWidth`, or `ValueWidth` in `ui.DynamicOn`); give each `UsageSegment` a nonempty unique `ID` (and explicit `Color` if colors must survive reordering).
- `UsageMeter` retains hover/focus/pinned inspection state locally per mount; `CapacityBar`, `CapacityReading`, and `ReadingRow` are stateless readouts over caller-supplied values and options.
- No `Close()` is required for these meters or their legend.
- The host owns usage polling, cycle reset math, localized labels/units/reference meaning (`CapacityBarOptions.Text`), and splitting overview/breakdown containers via `UsageMeterOptions.Layout`.

## Key Contracts & Pitfalls

- `UsageMeterOptions.Segments` must contain nonnegative, finite values summing to `used` (within floating-point rounding tolerance); mismatches or duplicate/empty segment IDs fall back safely to the total bar with an explicit notice instead of distorting proportions.
- `UsageMeter` rescales its denominator to `used` with a vertical allowance marker when `used > limit` (warning threshold `WarnAt` defaults to `0.9`), whereas `CapacityBar` always uses `capacity` as denominator and clips the fill at 100% while preserving true overage text.
- On `UsageMeterOptions.Layout(overview, breakdown)`, call `overview` once and `breakdown` at most once synchronously during the current build without retaining either closure; `Compact: true` omits breakdown content while keeping track inspection keyboard-accessible, and native reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or system preference) snaps hover/roll transitions.
- On `ReadingRowOptions`, pass identical `LabelWidth` / `ValueWidth` (default 96/104 DIPs regular, 96/88 DIPs compact) across single-line rows. `CapacityBarOptions.Reference` omits nonfinite, negative and out-of-range values.

## Related & Next Hop

- LLM context window meters in the same package: [context-meter.md](context-meter.md)
- Data visualization conventions: [patterns-data.md](../patterns-data.md)
- Theme tokens and categorical scales: [theme-and-tokens.md](../theme-and-tokens.md)
