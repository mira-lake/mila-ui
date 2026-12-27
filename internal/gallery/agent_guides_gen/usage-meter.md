---
packages: ["ui/meter"]
---

# Usage Meter & Capacity Bars (`ui/meter`)

Meters with category inspection, reference ticks, shared scales, and selectable bar strips.

## Use / Do Not Use

- Use `meter.UsageMeter` to compare non-overlapping categories against a positive `limit`.
- Use `meter.CapacityBar`, `meter.CapacityReading`, or `meter.ReadingRow` for single-metric consumption tracks with optional protruding `Reference` ticks, and `meter.BarStrip` for clickable vertical-bar strips comparing buckets on one shared scale.
- Use `contextmeter.ContextUsage`, `contextmeter.ContextWindow`, or `contextmeter.ContextCapacity` ([context-meter.md](context-meter.md)) for LLM context-window token breakdowns, and `ui/progressring` for compact circular progress.
- Use `Unknown: prop.True` (`prop.Bool` on `UsageMeterOptions`/`CapacityBarOptions`) or `BarStripItem.Unknown: true` (`bool`) for missing readings instead of fabricating zero; standard rails show a dashed outline while preserving independent forecasts.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/meter` (pair with `github.com/mira-lake/mila-ui/ui/prop`).
- Positional `ui.FloatValue` entry points: `meter.UsageMeter(used, limit, o)`, `meter.CapacityBar(value, capacity, o)`, `meter.CapacityReading(value, capacity, o)`, `meter.ReadingRow(value, capacity, o)`.
- For an explicit total and nonnegative parts, use `meter.CompositionTrack(total, parts, o)` with `meter.CompositionPart` and `meter.CompositionOptions` (`Fallback` `prop.Text` shown when total or part amounts are invalid or exceed total). Supply adjacent text legends and a fallback for invalid values.
- Selectable bar strip: `meter.BarStrip(items, o)` (`items` accepts `ui.ListValue[meter.BarStripItem]`; `BarStripItem`: `ID`, `Label`, `ValueText`, `Value`, `Projection`, `Unknown`, `Tooltip`, `AccessibleLabel`, `Color`, `Disabled`; `BarStripOptions`: `Label`, `SelectedID`, `OnSelect`, `Scale`, `BarHeight`, `MinTileWidth`, `MaxTileWidth`).
- Option structs & helpers: `meter.UsageMeterOptions` (`Label`/`Unit`, `Unknown`, `Segments`, `WarnAt`, `Compact`, `Layout`), `meter.CapacityBarOptions` (`Unknown`, `Reference`/`Projection`, `Label`/`Text`, `TextIncludesValue`, `Color`, `Comparison`, `Size`: `CapacityBarDefault`/`CapacityBarCompact`/`CapacityBarRegular`), `meter.CapacityReadingOptions` (`Label`/`ValueText`/`ValueLabel`/`Detail`/`Meta`, `Bar`), `meter.ReadingRowOptions` (`Label`/`ValueText`/`ValueLabel`/`Meta`, `Bar`, `LabelWidth`/`ValueWidth`/`MetaWidth`, `Stacked`, `Status`, `MetaTooltip`, `ValueColor`, `UnknownText`), `meter.CapacityLegend` / `CapacityLegendOptions`, `meter.UsageSegment`, and `meter.UsageColor(tok, index)`.
- Forms: `UsageMeter-01..06`, `CapacityBar-01..03` (regular, compact, `Comparison: true` + `Projection`), `ReadingRow-01..06` (aligned regular/compact, `CapacityReading` cycles, `Meta` reset time, and `Stacked` full-width quiet header + `CapacityLegend`), and `BarStrip-01` (selectable vertical-bar bucket strip).

## State, Identity & Host Ownership

- Keep meters mounted and publish changing values through reactive `ui.FloatValue`, `ui.ListValue`, `prop.Text`, `prop.Bool`, and closure options (wrap structural toggles like `Compact`, `Comparison`, `Size`, or `Stacked` in `ui.DynamicOn`); give each `UsageSegment` and `BarStripItem` a unique stable `ID`.
- `UsageMeter` owns hover/focus/pinned inspection per mount; `CapacityBar`, `CapacityReading`, `ReadingRow`, and `BarStrip` are stateless views over host-owned state. No `Close()` is required.
- Disable via native `Element.Disabled` on the returned `ui.Element` or an ancestor, and control reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- The host owns polling, reset math, localized units/text, and splitting overview/breakdown containers via `UsageMeterOptions.Layout`.

## Key Contracts & Pitfalls

- `UsageMeterOptions.Segments` must sum to `used` within rounding tolerance; mismatches or invalid IDs fall back to the total bar with a notice. On `UsageMeterOptions.Layout(overview, breakdown)`, call `overview` once and `breakdown` at most once synchronously during the current build without retaining either closure.
- `UsageMeter` rescales its denominator to `used` when `used > limit` (default `WarnAt` 0.9), whereas `CapacityBar` always uses `capacity` as denominator and clips the fill at 100% while preserving overage text.
- On `ReadingRowOptions`, pass identical `LabelWidth`/`ValueWidth` across single-line rows. `Stacked: true` gives the bar full row width with a single-line header, aligns monospace `Meta` by positive `MetaWidth`, and renders `ValueText` in quiet tertiary regular ink unless a semantic `ValueColor` is supplied.
- On `BarStrip`, items with an empty ID, and later occurrences of a repeated ID, render non-selectable and disabled; the first occurrence of each non-empty ID stays selectable; omitting `Scale` auto-scales across visible positive `Value`/`Projection`, keeps an 8% minimum positive fill, and preserves independent `Projection` caps on unknown items.

## Related & Next Hop

- LLM context window meters in `x/contextmeter`: [context-meter.md](context-meter.md)
- Data visualization conventions: [patterns-data.md](../patterns-data.md)
- Theme tokens and categorical scales: [theme-and-tokens.md](../theme-and-tokens.md)
