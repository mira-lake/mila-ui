# Sparkline

`Sparkline` presents a single host-supplied metric and its recent trajectory in
cards, narrow sidebars, and dense table rows through native MyGo `ui/chart`.
It omits axes, tick labels, legends, and floating tooltips. The plot defaults
to 24 DIP high inline, 48 DIP with a header and 32 DIP on its own. See also
[line](line-chart.md), [area](area-chart.md), and [bar](bar-chart.md).

The three discoverable forms share one public component and state type:

- `Sparkline-01` (**Metric Sparkline**, `sparkline-metric`): metric header
  (label, rolling tabular figure, delta or timestamp aside) above a compact
  scrubbable curve with optional soft area wash.
- `Sparkline-02` (**Inline Row Sparkline**, `sparkline-inline`): single-row
  (`Inline: true`) trend strip beside row titles and tabular figures. Set
  `Static: true` in multi-row lists and tables to keep a clean Tab order
  and unimpeded vertical scroll. Inline plots support scrubbing by default.
- `Sparkline-03` (**Bar Sparkline**, `sparkline-bar`): discrete baseline-anchored
  micro-columns (`Kind: SparklineBar`) for interval counts, burst usage, and
  signed positive/negative deltas.

```go
package sparklinedoc

import (
	"fmt"

	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type MetricCard struct {
	Trend chart.SparklineState
}

func (m *MetricCard) Load() error {
	return m.Trend.Replace(chart.SparklineSnapshot{
		Points: []chart.SparklinePoint{
			{ID: "t1", Label: "14:00", Value: 68},
			{ID: "t2", Label: "14:05", Value: 74},
			{ID: "t3", Label: "14:10", Value: 81},
			{ID: "t4", Label: "14:15", Value: 86},
		},
	})
}

func (m *MetricCard) View() {
	chart.Sparkline(&m.Trend, chart.SparklineOptions{
		Label:     prop.Str("Output speed"),
		ShowValue: true,
		Change:    prop.Str("+18 tok/s"),
		Unit:      prop.Str("tok/s"),
		Area:      true,
		Tone:      func() chart.SparklineTone { return chart.SparklineAccent },
		FormatValue: func(v float64) string {
			return fmt.Sprintf("%.0f", v)
		},
	}).Key("output-speed")
}
```

## Variant boundaries

- **Area wash (`Area: true`)** is an option on `SparklineLine`, not a separate
  component or multi-series stack.
- **Multi-series and stacked comparisons** belong in [LineChart](line-chart.md)
  or [AreaChart](area-chart.md), where legends and axes disambiguate series.
- **No floating hover tooltips**: hovering or keyboard-scrubbing updates the
  sparkline's own fixed header or inline value slot so neighboring table rows
  are never occluded.
- **Signed bars subsume win/loss**: `SparklineBar` anchors to a zero baseline;
  negative deltas extend downward in the series tone by default, or use
  `NegativeColor` when explicit directional contrast is desired.

## Data and ownership

Retain one `SparklineState` per instance and window. Its zero value is ready
to use on the UI thread. Call `Load` before mounting `View` and handle its error.
Later calls to `m.Trend.Replace` update the mounted plot in place. The example
uses `ShowValue: true` and leaves `Value` empty so the resting readout follows
the latest finite sample. An explicit `Value` overrides that reading.
`Change` is a fixed label supplied by the host. The optional
`.Key("output-speed")` names the element for automation.

`Replace` validates and copies the entire `SparklineSnapshot` atomically.

- Point `ID` strings must be non-empty and unique within the snapshot.
- `math.NaN()` marks a missing observation: line segments break cleanly across
  the gap, and bar slots stay empty.
- Zero (`0`) is a real observation: in `SparklineBar` it renders a 1-DIP
  baseline hairline rather than disappearing like `NaN`.
- `Inf` and magnitudes above `math.MaxFloat64/8` are rejected; rejected updates
  preserve the prior points and `InspectedID()`.
- Empty snapshots render an understated neutral baseline without fabricating
  values; a single known observation renders one centered sample dot without a
  synthetic connecting line; constant series center cleanly without division by
  zero; tiny layout boxes degrade safely without out-of-bounds drawing.
- Accepted updates keep `InspectedID()` on the matching point `ID` when it still
  exists, or return to the resting summary when removed. Repeating the same
  snapshot preserves animation progress. Rendering and scrubbing leave caller
  slices untouched. The host owns data collection.

Dynamic option fields (`Label`, `Description`, `Value`, `Change`, `Unit`, `Range`,
`Tone`, `Color`) accept getter functions directly. Disable via `.Disabled(...)` on
the returned `ui.Element` and control reduced motion via `theme.WithReducedMotion`.

- `SparklineLine` fits the observed `min..max` span with breathing room by
  default; set `IncludeZero: true` when zero-anchored magnitude matters, or pass
  a `Range` getter returning `&LineChartRange{Min, Max}`. Graphics clip to the plot
  and readouts report the original samples.
- An explicit range requires ascending endpoints, a finite span and endpoint
  magnitudes at most `math.MaxFloat64 / 8`. An invalid range clears inspection
  and renders an error. With an explicit range, strokes and fills stop at
  the plot edges. Each continuous line between gaps is tested separately.
  A stroke entirely above or below the range is hidden, even if the fill
  extends into view.
- `SparklineBar` always includes `0` in its automatic domain so column lengths
  remain proportional to zero, splitting upward and downward from the zero line
  when negative values are present.

## Inspection, activation, and table ergonomics

When `Static` is `false` (default) and the sparkline element is enabled:

- **Pointer hover** scrubs the nearest sample slot across horizontal plot
  movement (reporting missing `NaN` slots honestly rather than fabricating or
  skipping them) and returns to the resting reading (`Value` / latest known
  sample and `Change`) as soon as the pointer leaves.
- **Touch drag** scrubs across sample slots while pressed and returns to the
  resting reading on release or gesture cancellation, without capturing vertical
  table wheel scrolling. If the host takes over with `Inspect` during a press,
  releasing or canceling without further movement preserves that selection.
- **Keyboard** (`Tab` focus on the plot): `Left`/`Down` and `Right`/`Up` step by
  one sample slot, `PageDown`/`PageUp` jump by roughly one-sixth of the window
  (`max(1, (n+5)/6)`), `Home`/`End` jump to the first or last sample slot, and
  `Escape` or focus loss clears inspection back to the resting reading.
- **Mode transitions**: disabling the plot via `.Disabled(...)` or mounting it
  with `Static: true` clears active inspection and reports `""` through
  `OnInspect`. A newer host `Inspect` takes precedence over pending static
  cleanup, including when it selects the same ID. To change `Static` at runtime, use `ui.DynamicOn` around the
  sparkline and keep its state outside that subtree.
- **Intent separation**: `OnInspect(pointID)` reports changes to the inspected
  point (`""` when cleared). Clicking a point or pressing `Enter`/`Space` while
  inspecting invokes `OnActivate(pointID)` separately so hosts decide whether to
  drill down or filter. Holding an activation key fires once. With no point
  under inspection, `Enter` passes to the host.

Set `Static: true` when embedding many sparklines inside dense rows where no
per-row scrubbing is needed: the plot skips focus registration (`Tab` stops = 0)
and pointer hover listeners while keeping exact vector rendering. Set
`ReadoutWidth` on `Inline: true` rows when stacked rows carry different units
so both the compact plots and right-aligned tabular figures stay vertically
aligned without horizontal jitter during scrubbing.

## Motion and idle cost

The plot animates at paint time. Initial reveal (left-to-right curve draw or
baseline bar rise) and data transitions take 240 ms. The cursor glides over
120 ms from its last painted position toward the moving sample. A lone
sample fades uniformly when it becomes missing or reappears, including
during inspection. The tabular
readout uses the 320 ms `motion.NumericMetric` spring. Rapid mid-flight
`Replace` calls continue from the currently painted geometry.
Both `theme.WithReducedMotion` and system reduced-motion preferences
snap immediately. Once settled, the sparkline requests zero animation frames at
rest. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/chart/sparkline.go)
