# Line charts

`LineChart` displays host-supplied trends through native MyGo `ui/chart`.
The six discoverable forms are `LineChart-01..06`: straight, smooth,
multi-series, step-after, threshold and live observations. They share one
component. The live example uses synthetic data, with a 36-point window.

Import the chart and property packages alongside `fmt`.

```go
import (
	"fmt"

	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

In a setup function that returns an error, prepare one state per chart and
window. Pass `view` to the window or call it inside a container's `Children`
callback. Call `Replace` on the same state on the UI thread for later updates.

```go
var state chart.LineChartState
err := state.Replace(chart.LineChartSnapshot{
	Points: []chart.LineChartPoint{
		{ID: "a", Label: "10:00", X: 0},
		{ID: "b", Label: "10:05", X: 5},
		{ID: "c", Label: "10:15", X: 15},
	},
	Series: []chart.LineChartSeries{
		{ID: "output", Label: "Output", Values: []float64{42, 51, 46}},
	},
})
if err != nil {
	return err
}

view := func() {
	chart.LineChart(&state, chart.LineChartOptions{
		Label: prop.Str("Generation speed"), Unit: prop.Str("Token/s"), Height: 250,
		Curve:       chart.CurveMonotone,
		FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
	})
}
```

`fmt` formats host units above.

## Data and ownership

`Replace` validates and copies the entire snapshot before adopting it. Point IDs
and series IDs are unique within their respective collections. Point X values
are finite and strictly increasing, and the span from first to last must be
finite. Each series has one value per point. NaN represents a missing value.
Infinity and magnitudes above `math.MaxFloat64 / 8` are rejected to leave
numerical headroom for padded domains and round ticks. Empty snapshots are valid.
Unequal X intervals keep their actual spacing. Labels, units, series names and
exact-value formatting come from the host; labels do not determine identity.
For time series the host can supply Unix timestamps in X and local-time Labels.
The component does not infer time zones, synthesize missing samples or aggregate.

An invalid update retains the previous data, inspection and hidden-series state.
Accepted updates preserve an inspected point by ID, clearing it only when that
point disappears. Series visibility and default palette assignments follow
original IDs through reordering. Removed IDs release their state.

The zero state is usable. Do not share the same state between windows or
independent chart instances. Publish real observations on the original UI thread
(for example, inside `Window.Update`); retain and cancel the sampling operation
with its actual host. The chart starts no job, goroutine or external request.

## Reading and activation

The MyGo plot uses native Tab focus and nearest-X lookup. Left/Right and
Home/End keep control while the pointer rests. Pointer movement over the plot
or a fresh primary press takes control back. Keyboard focus displays the navigation
hint under the plot. Escape clears inspection and
yields to the host when there is nothing to clear. One readout shows all visible
series at that point, including missing observations. Narrow panels wrap rows
and shorten long text with an ellipsis. Tall readings scroll within the plot,
and its accessible value gives the full reading. `OnInspect` reports a
changed original point ID (empty clears). If `Replace` removes the inspected
point inside `OnInspect`, read `InspectedID()` after the replacement to refresh
external details. The chart skips the follow-up clear callback for that replacement.
`OnActivate` reports a primary click
or Enter on the inspected point. Holding Enter activates once. With no point
under inspection, Enter passes to the host. The host decides whether to open
details or apply a filter.

The readout follows the selected point along the top of the plot. It starts
to the right of the cursor and keeps its side until it runs out of room.
On narrow plots it can move to the bottom to keep the selected marks visible.
Clearing inspection resets the side preference.

The horizontal axis runs left to right in every locale. Readout rows follow the host text direction.

Legend controls are native pressed toggles: hover/focus highlights a series,
click/Space changes its local visibility. All series may be hidden; axes retain
the domain of the supplied data so legend changes do not move the scale.
Disabled blocks plot and legend input while keeping observations readable.

## Appearance and states

Dynamic option fields (`Label`, `Description`, `Unit`, `Range`, `Thresholds`,
`Loading`, `Error`) accept getter functions directly. Disable via `.Disabled(...)`
on the returned `ui.Element` and swap static curve/point settings with `ui.DynamicOn`.

- `Curve`: native linear, monotone (no overshoot), step-before/after/midpoint.
- `ShowPoints`: display each sample; singleton series always show their point.
- `Height`: plot height, default 240 DIPs; the header and keyboard hint sit outside the plot.
- `Range` supplies an optional increasing Y domain with a finite span and
  endpoint magnitudes at most `math.MaxFloat64 / 8`. Automatic Y ranges include
  all supplied series and thresholds within that magnitude bound, with room
  around constant values.
  Very small domains use endpoint ticks when native round ticks cannot represent
  the scale. Default tick labels remain compact at extreme magnitudes.
  A line that enters or leaves an explicit domain follows the selected
  curve up to the edge of the plot. For example, a straight line from
  −2e307 to 1e307 crosses zero two thirds of the way between the samples,
  even in a window from −1 to 1. Inspection reports the original values.
- `Thresholds`: host-labelled dashed reference lines; optional color.
- `Series.Color`: optional stable host color; defaults use native theme roles.
- `Loading` and `Error`: host facts; existing observations remain readable.
  Empty is distinct from a valid all-zero or all-missing observation range.
- Reduced motion (`theme.WithReducedMotion` or the system preference): snaps immediately.

When point IDs change order, monotone curves use a horizontal tangent
where the animated path reverses X direction. This keeps the curve visible
as points cross, including at the edge of an explicit range.

Line and Area share the projection and interpolation of clipped curves.
See the [shared clipping code](../../ui/chart/trend_clip.go) and
[public Line rendering tests](../../tests/chart/line_clip_test.go).

Initial reveal and data geometry changes finish after a finite paint-only
transition. Interrupting an update on the same state continues from the
displayed geometry. A newly mounted chart starts with its own
geometry. Resizing and inspecting keep the current transition, and all-hidden
or all-missing observations settle immediately. This is a native implementation,
with the Web accessibility bridge limits documented in
[publishing](../architecture/publish-web.md#web-accessibility-support).

Bottom X ticks are measured and thinned to fit the plot width. There is no
general label collision solver, zoom, brush selection, panning or logarithmic
axis.
The gallery demonstrates small time series; it is not a measured large-data
streaming engine or a real telemetry collector.

[Implementation](../../ui/chart/line.go)
