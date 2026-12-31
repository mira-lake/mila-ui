# Area charts

`AreaChart` adds zero-baseline fill, gradients and visible-series composition to
the native trend chart. The gallery shows basic, gradient, overlay, stacked
and normalized charts with synthetic daily usage.

Use `chart.CurveMonotone` to smooth the area boundary.

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

Initialize one `AreaChartState` per chart in each window. This setup fragment
assumes the enclosing function can return an error.

```go
var state chart.AreaChartState
mode := ui.NewSignal(chart.AreaStacked)
if err := state.Replace(chart.AreaChartSnapshot{
	Points: []chart.AreaChartPoint{
		{ID: "day-1", Label: "Nov 1", X: 0},
		{ID: "day-2", Label: "Nov 2", X: 1},
		{ID: "day-3", Label: "Nov 3", X: 2},
	},
	Series: []chart.AreaChartSeries{
		{ID: "input", Label: "Input", Values: []float64{30, 42, 38}},
		{ID: "output", Label: "Output", Values: []float64{12, 18, 15}},
	},
}); err != nil {
	return err
}
```

Mount the chart inside the view. To publish a new snapshot, call `Replace`
on the UI thread. Invalid updates preserve the previous data, inspection
and series visibility. An empty snapshot clears the chart.

```go
ui.DynamicOn(mode.Get, func(m chart.AreaChartMode) {
	chart.AreaChart(&state, chart.AreaChartOptions{
		LineChartOptions: chart.LineChartOptions{
			Label: prop.Str("Daily usage"), Unit: prop.Str("kToken"), Height: 250,
			Curve: chart.CurveMonotone,
		},
		Mode: m,
	})
})
```

Area point, series, snapshot and state types are aliases of the corresponding
[Line chart](line-chart.md) types. Both charts copy the supplied snapshot
and share the same legend, keyboard navigation and host callbacks. Use
`state.Inspect(pointID)` and `state.SetSeriesVisible(seriesID, visible)`
with original IDs to change the presentation of this chart.

Call `mode.Set(chart.AreaNormalized)` from an action to switch the mounted
chart to percentages via `ui.DynamicOn`. Bind shared dynamic settings (`Label`,
`Description`, `Unit`, `Range`, `Thresholds`, `Loading`, `Error`) directly
inside `LineChartOptions`, disable via `.Disabled(...)` on the returned
`ui.Element`, and control reduced motion via `theme.WithReducedMotion`.

## Modes

| Mode | Geometry | Reading |
| --- | --- | --- |
| `AreaOverlay` (default) | Each series fills to zero with transparent overlap | Original values |
| `AreaStacked` | Positive values stack up and negative values stack down | Original parts and their signed sum |
| `AreaNormalized` | Nonnegative visible parts scaled to 0..100% | Original values, share and original total |

`Gradient` fills from a stronger color at the curve to a lighter color near the
baseline. Curves use native linear, monotone or step interpolation. Auto domains
include zero. `Range` applies to overlay and standard modes. Normalized mode
ignores it and always uses the fixed percentage domain. Reference lines in that
mode use fractions (0.5 is 50%). The data readout uses original-value formatting.

Hovering/focusing a legend control emphasizes that series. Native pressed
controls show/hide it; hidden series leave the stack, its sum and denominator.
Area auto axes follow the visible composition. This local presentation never
changes the host's original snapshot. Series identity and colors survive
reordering, while the supplied series order determines stack order.

Plot inspection uses native focus and nearest-X lookup. Left and Right move
between points. Home and End reach the first and last points. A fresh pointer
press takes inspection back from the keyboard. Holding the pointer still or
moving the plot under it leaves keyboard inspection in place. Escape clears an
active inspection and is available to the host when there is no selected point.
When input changes the inspection, `OnInspect` receives the selected ID or
an empty string if the selection cleared. Click and Enter call `OnActivate`
with the original point ID. Holding Enter activates once. With no point under
inspection, Enter passes to the host. Space leaves the point as a readout.
The readout follows the selected point along the top of the plot. It starts
to the right of the cursor and keeps its side until it runs out of room.
On narrow plots it can move to the bottom to keep the selected marks visible.
Clearing inspection resets the side preference.

The horizontal axis runs left to right in every locale. Readout rows follow the host text direction.
Keyboard focus shows the navigation hint. The shared readout wraps rows on
narrow plots and scrolls vertically when needed. The plot’s accessible value
includes the full readings and, in stacked modes, the total.

## Missing, zero and signed data

- `math.NaN()` means missing. Overlays break that individual area. If any visible
  component is missing, all layers of a stack break at that position. Its sum
  and shares are unknown, even if some individual values are known.
- Hiding that missing component removes it from the visible composition; known
  remaining components may then form a complete stack.
- When the normalized total is positive, both signs of zero read as a `0.0%` share.
- A complete all-zero column totals zero. Its shares are undefined and read `—`.
- Hiding every series hides the readout, including the total.
- Normalized mode requires nonnegative visible values. At each complete point,
  the original total must fit within MaxFloat64/8. Invalid composition shows
  a local message while retaining legend controls, so the user can hide an
  offending series or the host can provide a corrected snapshot.
- Standard stacking supports signed values around zero; the line and selected
  dot follow each component's outside boundary, including negative layers.
  Each signed boundary, as well as the visible sum, must stay within the
  snapshot contract's MaxFloat64/8 headroom. Cancellation cannot make an
  unsupported positive or negative stack drawable.

Very small automatic domains keep their actual scale and use endpoint ticks
when native round-tick arithmetic cannot represent the step. Areas and
[bars](bar-chart.md#modes-and-reading) both divide boundaries and original
values directly by the total, so subnormal totals still yield finite shares.

An explicit `Range` shows the part of each band that intersects the Y axis
window. For example, a linear overlay from −2e307 to 1e307 crosses zero two
thirds of the way between the points, even with a window of −1 to 1. Steps
keep their chosen jump positions. Monotone curves keep the tangents set by
neighboring observations, including those outside the window. Inspection and
`Geometry(mode)` still report the original values and stack boundaries.
Line and Area use the same curve intersections. During reordering, monotone
curves flatten the tangent at any reversal in X. Area closes the band along
its lower boundary and keeps the visible part of the original gradient.
See the [shared clipping code](../../ui/chart/trend_clip.go),
[Area fill code](../../ui/chart/area_clip.go) and
[public Area rendering tests](../../tests/chart/area_clip_test.go).

Geometry derivation caches only the current data revision, mode and visibility.
`Geometry(mode)` returns a detached inspection snapshot; all returned slices and
rows can be changed without affecting the chart. Rendering reuses the internal
cache without copying these snapshots. `Replace` releases obsolete derived data.
Settled painting retains only the current native fill and boundary paths per
series. State rebinding and changes to data, domain, mode, visibility, plot
rectangle, device scale or curve invalidate the paths. Motion rebuilds them
through its final frame. Colors, gradient and inspection emphasis remain live.
The painter still flattens and draws the cached paths.
Line and Area share finite paint-only transitions and reduced-motion handling.
Loading and error messages leave accepted observations visible. To block
input during a refresh, chain `.Disabled(busy.Get)` on the returned `ui.Element`.
The host supplies new data. Area charts have no sampling timer.

`AreaChart` exposes no export or zoom controls. The shared trend axis samples
bottom X ticks using measured label widths and the available plot width.

## Complete application

This application retains one chart per window. **Update snapshot** adds five
to both Input values and publishes the snapshot on the UI thread. Hide Output
in the legend to inspect the updated Input series on its own. The chart
starts no host workers or subscriptions.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func main() {
	mygo.App.WhenReady(func() {
		var state chart.AreaChartState
		value := 10.0
		publish := func() {
			err := state.Replace(chart.AreaChartSnapshot{
				Points: []chart.AreaChartPoint{
					{ID: "today", Label: "Today", X: 0},
					{ID: "tomorrow", Label: "Tomorrow", X: 1},
				},
				Series: []chart.AreaChartSeries{
					{ID: "input", Label: "Input", Values: []float64{value, value + 5}},
					{ID: "output", Label: "Output", Values: []float64{5, 8}},
				},
			})
			if err != nil {
				panic(err)
			}
		}
		publish()
		view := func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				button.Button("Update snapshot", button.Options{}).OnClick(func() {
					value += 5
					publish()
				})
				chart.AreaChart(&state, chart.AreaChartOptions{
					LineChartOptions: chart.LineChartOptions{Label: prop.Str("Daily usage"), Height: 280},
					Mode:             chart.AreaStacked,
				})
			})
		}
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Area chart", Width: 720, Height: 480,
			Content: ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

The gallery’s **100% Stacked Area Chart** uses `chart.AreaNormalized`.

[Implementation](../../ui/chart/area.go)
