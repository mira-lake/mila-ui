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
- Primary call & state: `chart.Sparkline(s, o)` (passing `nil` `s` renders in static, non-interactive mode without point scrubbing state) with `*chart.SparklineState`, `chart.SparklineOptions` (dynamic fields use `prop.Text` and getter functions directly: `Label`, `Description`, `Value`, `Change`, `Unit`, `Range`, `Tone`, `Color`; disable via `.Disabled(...)` on the returned `ui.Element` and control reduced motion via `theme.WithReducedMotion`), `chart.SparklineSnapshot`, and `chart.SparklinePoint`.
- State methods: `SparklineState.Replace(data)`, `SparklineState.Inspect(id)`, `SparklineState.InspectedID()`.
- Modes & styling: `chart.SparklineLine` (default) / `chart.SparklineBar`; curves `chart.SparklineSmooth`, `chart.SparklineLinear`, `chart.SparklineStep`; tones `chart.SparklineAccent`, `chart.SparklineSuccess`, `chart.SparklineWarning`, `chart.SparklineDanger`, `chart.SparklineNeutral`.
- Forms: `Sparkline-01..03` (metric card sparkline with area wash and scrubbing, inline static/scrubbable row sparkline, baseline-anchored bar sparkline with signed values).

## State, Identity & Host Ownership

- Retain one `chart.SparklineState` per instance and window (use `ui.DynamicOn` if swapping states; call `.Key(...)` on the returned `ui.Element` only when naming it for automation); call `SparklineState.Replace` on the UI thread with complete snapshots.
- No public `Close()` method exists on `chart.SparklineState`; paint-only animations settle to zero idle frames and unmount automatically.
- The host owns data sampling, async polling, unit formatting, and drill-down navigation inside `OnInspect` / `OnActivate`.

## Key Contracts & Pitfalls

- Point `ID` strings in `SparklineSnapshot.Points` must be nonempty and unique; `Inf` or magnitudes above `math.MaxFloat64/8` cause `Replace` to fail while preserving prior points and `InspectedID()`.
- `math.NaN()` marks a missing observation (breaks line segments and leaves bar slots empty), whereas `0` is a real observation (renders a 1-DIP baseline hairline in `SparklineBar`).
- `SparklineLine` fits observed `min..max` by default (set `IncludeZero: true` or pass `Range` returning `*chart.LineChartRange` for explicit bounds); `SparklineBar` includes `0` in its automatic domain. Explicit ranges clip lines and fills at the plot edges and hide each out-of-range stroke between gaps.
- Hover and arrow keys update the fixed header or inline readout (`OnInspect`). A click or `Enter`/`Space` while inspecting fires `OnActivate(pointID)` once per press. Without inspection, the host can handle `Enter`.
- A successful host `SparklineState.Inspect` supersedes pending static cleanup and survives touch release or cancellation until another scrub. During updates the cursor glides from its last painted position. Lone observations fade uniformly across missing values even during inspection.
- Set `ReadoutWidth` when stacking `Inline: true` sparklines with varying units so right-aligned tabular figures stay aligned without jitter.

## Related & Next Hop

- Full data visualization patterns: [patterns-data.md](../patterns-data.md)
- Sibling chart guides: [line-chart.md](line-chart.md), [area-chart.md](area-chart.md), [bar-chart.md](bar-chart.md)
