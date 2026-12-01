---
packages: ["ui/chart"]
---

# Sparkline (`ui/chart`)

Compact trend curve, optional area wash, and micro-bar strip (`chart.Sparkline`) for metric cards, sidebars, and dense table rows without axes, legends, or floating tooltips.

## Use / Do Not Use

- Use `chart.Sparkline` for a single metric's recent trajectory inside 24–52 DIPs of vertical space, either as a card (`Inline: false`) or inline table strip (`Inline: true`).
- Use full `chart.LineChart`, `chart.AreaChart`, or `chart.BarChart` from `ui/chart` when you need axes, tick labels, multi-series legends, or floating cross-series tooltips.
- Do not leave scrubbing enabled on dozens of stacked table rows unless needed; set `Static: true` on multi-row table cells to keep Tab order clean and scroll unblocked.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/chart`.
- Primary call & state: `chart.Sparkline(c, s, o)` with `*chart.SparklineState`, `chart.SparklineOptions`, `chart.SparklineSnapshot`, and `chart.SparklinePoint`.
- State methods: `SparklineState.Replace(data)`, `SparklineState.Inspect(id)`, `SparklineState.SelectedID()`.
- Modes & styling: `chart.SparklineLine` (default) / `chart.SparklineBar`; curves `chart.SparklineSmooth`, `chart.SparklineLinear`, `chart.SparklineStep`; tones `chart.SparklineAccent`, `chart.SparklineSuccess`, `chart.SparklineWarning`, `chart.SparklineDanger`, `chart.SparklineNeutral`.
- Forms: `Sparkline-01..03` (metric card sparkline with area wash and scrubbing, inline static/scrubbable row sparkline, baseline-anchored bar sparkline with signed values).

## State, Identity & Host Ownership

- Key every `chart.Sparkline` with `c.Key(...)` among siblings.
- Retain one `chart.SparklineState` per instance outside the render closure (zero value is ready on the UI thread); call `SparklineState.Replace` with complete snapshots rather than mutating slices in place.
- No public `Close()` method exists on `chart.SparklineState`; paint-only animations settle to zero idle frames and unmount automatically.
- The host owns data sampling, async polling, unit formatting, and drill-down navigation inside `OnInspect` / `OnActivate`.

## Key Contracts & Pitfalls

- Point `ID` strings in `SparklineSnapshot.Points` must be nonempty and unique; `Inf` or magnitudes above `math.MaxFloat64/8` cause `Replace` to fail while preserving prior points and `SelectedID()`.
- `math.NaN()` marks a missing observation (breaks line segments and leaves bar slots empty), whereas `0` is a real observation (renders a 1-DIP baseline hairline in `SparklineBar`).
- `SparklineLine` fits observed `min..max` by default (set `IncludeZero: true` or pass `Range: &chart.LineChartRange{Min: ..., Max: ...}` for explicit bounds); `SparklineBar` always includes `0` in its domain.
- Hovering or keyboard-scrubbing updates the fixed header or inline readout (`OnInspect`) instead of floating over neighboring rows; `Enter`/`Space` or click while inspecting fires `OnActivate(pointID)`.
- Set `ReadoutWidth` when stacking `Inline: true` sparklines with varying units so right-aligned tabular figures stay aligned without jitter.

## Related & Next Hop

- Full data visualization patterns: [patterns-data.md](../patterns-data.md)
- Sibling chart guides: `components/line-chart.md`, `components/area-chart.md`, `components/bar-chart.md`
