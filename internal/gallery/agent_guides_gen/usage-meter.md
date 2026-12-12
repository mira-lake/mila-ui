---
packages: ["ui/meter"]
---

# Usage Meter & Capacity Bars (`ui/meter`)

Allowance and capacity meters (`meter.UsageMeter`, `meter.CapacityBar`, `meter.CapacityReading`, `meter.ReadingRow`) with interactive segmented breakdown inspection, over-limit markers, and protruding reference ticks.

## Use / Do Not Use

- Use `meter.UsageMeter` for multi-category usage against a positive `Limit` (with hover/focus/pinned category inspection and over-limit marker when `Used > Limit`).
- Use `meter.CapacityBar`, `meter.CapacityReading`, or `meter.ReadingRow` for single-metric consumption tracks with optional protruding `Reference` ticks (such as elapsed billing-cycle time).
- Use `meter.ContextUsage` / `meter.ContextUsagePanel` / `meter.ContextCapacityWith` ([context-meter.md](context-meter.md)) for LLM context-window token breakdowns, and `ui/progressring` for compact circular progress.
- Do not fabricate zero or a synthetic `Limit` when data is unavailable; set `Unknown: true` (or `UnknownFunc`) to render an honest dashed rail.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/meter`.
- Allowance meter: `meter.UsageMeter(o)` with `meter.UsageMeterOptions` (including `*Func` overrides for `Label`, `Unit`, `Used`, `Limit`, `Unknown`, `Compact`, `Disabled`, `ReduceMotion`, `Segments`, and `WarnAt`), `meter.UsageSegment`, `meter.UsageColor(index)`, `meter.UsageColorFor(t, index)`.
- Capacity tracks & rows: `meter.CapacityBar(o)` (`meter.CapacityBarOptions` with `*Func` overrides, `meter.CapacityBarDefault`, `meter.CapacityBarCompact`, `meter.CapacityBarRegular`), `meter.CapacityReading(o)` (`meter.CapacityReadingOptions` with `*Func` overrides), `meter.ReadingRow(o)` (`meter.ReadingRowOptions` with `*Func` overrides).
- Forms: `UsageMeter-01..06` (basic, segmented with pin/hover inspection, `Compact: true`, `WarnAt` near-limit, over-limit > 100%, `Unknown: true`), `CapacityBar-01..02` (regular 16-DIP and `CapacityBarCompact` 6-DIP bare tracks with `Reference`), and `ReadingRow-01..04` (aligned regular/compact reading rows and full-width `CapacityReading` cycle cards).

## State, Identity & Host Ownership

- Keep meters mounted and update dynamic metrics through `*Func` option getters (or wrap view switches in `ui.DynamicOn`); give each `UsageSegment` a nonempty unique `ID` (and explicit `Color` if colors must survive reordering).
- `UsageMeter` retains hover/focus/pinned inspection state locally per mount; `CapacityBar`, `CapacityReading`, and `ReadingRow` are stateless readouts over caller-supplied options.
- No public `Close()` method exists on `UsageMeterOptions`, `CapacityBarOptions`, `CapacityReadingOptions`, or `ReadingRowOptions` (`ContextCapacityState.Close` belongs to `context-meter`).
- The host owns usage polling, cycle reset math, localized labels/units/reference meaning (`CapacityBarOptions.Text`), and splitting overview/breakdown containers via `UsageMeterOptions.Layout`.

## Key Contracts & Pitfalls

- `UsageMeterOptions.Segments` must contain nonnegative, finite values summing to `Used` (within floating-point rounding tolerance); mismatches or duplicate/empty segment IDs fall back safely to the total bar with an explicit notice instead of distorting proportions.
- `UsageMeter` rescales its denominator to `Used` with a vertical allowance marker when `Used > Limit` (warning threshold `WarnAt` defaults to `0.9`), whereas `CapacityBar` always uses `Capacity` as denominator and clips the fill at 100% while preserving true overage text.
- On `UsageMeterOptions.Layout(overview, breakdown)`, call `overview` once and `breakdown` at most once synchronously during the current build without retaining either closure; `Compact: true` omits breakdown content while keeping track inspection keyboard-accessible, and `UsageMeterOptions.ReduceMotion` snaps hover/roll transitions alongside system reduced motion.
- On `ReadingRowOptions`, pass identical `LabelWidth` / `ValueWidth` (default 96/104 DIPs regular, 96/88 DIPs compact) across stacked rows so columns align cleanly; nonfinite, negative, or out-of-range `CapacityBarOptions.Reference` values are omitted rather than clamped.

## Related & Next Hop

- LLM context window meters in the same package: [context-meter.md](context-meter.md)
- Data visualization conventions: [patterns-data.md](../patterns-data.md)
- Theme tokens and categorical scales: [theme-and-tokens.md](../theme-and-tokens.md)
