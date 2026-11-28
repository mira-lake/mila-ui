# Area charts

`AreaChart` adds zero-baseline fill, gradients and visible-series composition to
the native trend chart. Discover `AreaChart-01..05`: basic, gradient, overlay,
stacked and normalized. The gallery uses synthetic daily usage.

Example imports for this page (`mygochart` is the native SDK package, `chart` is
this library):

```go
import (
    "math"

    mygochart "github.com/egoist/mygo/ui/chart"
    "github.com/mira-lake/mila-ui/ui/chart"
)
```

```go
// Retain one AreaChartState on the original window model, outside View.
var state chart.AreaChartState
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
}); err != nil { return err }

// View
c.Key("usage-composition")
chart.AreaChart(c, &state, chart.AreaChartOptions{
    LineChartOptions: chart.LineChartOptions{
        Label: "Daily usage", Unit: "kToken", Height: 250,
        Curve: mygochart.CurveMonotone,
    },
    Mode: chart.AreaStacked,
})
```

`mygochart` supplies curve constants. Area point, series,
snapshot and state names are aliases of the [Line chart](line-chart.md) trend
API. They share the detached snapshot contract, original-ID inspection, native
legend, keyboard navigation and host callbacks. Each instance owns its state;
using the same data does not mean sharing window-local selection or visibility.

## Modes

| Mode | Geometry | Reading |
| --- | --- | --- |
| `AreaOverlay` (default) | Each series fills to zero; transparent overlap | Original values |
| `AreaStacked` | Native standard stacking; positives up and negatives down | Original parts and their signed sum |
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

Plot inspection uses native focus/shortcuts and nearest-X lookup. A fresh pointer
press takes inspection back from the keyboard. Holding the pointer still or
moving the plot under it leaves keyboard inspection in place. Escape clears an
active inspection and is available to the host when there is no selected point.
Click and Enter activate the original point. Space leaves it as a readout.
Keyboard focus shows the navigation hint. The shared readout wraps rows on
narrow plots and scrolls vertically when needed. The plot’s accessible value
includes the full readings and, in stacked modes, the total.

## Missing, zero and signed data

- `math.NaN()` means missing. Overlays break that individual area. If any visible
  component is missing, all layers of a stack break at that position: its sum
  and shares are unknown, even if some individual values are known.
- Hiding that missing component removes it from the visible composition; known
  remaining components may then form a complete stack.
- A complete all-zero column remains zero. Its share is undefined and shown as
  `—`, rather than fabricating a 100% allocation.
- With every series hidden, no visible total is known; the total reads missing,
  not a measured zero.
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
Line and Area use the same curve intersections. Area closes the band along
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
This avoids repeated geometry construction,
not native path flattening or drawing.
The component shares Line's finite
paint-only transitions and reduced-motion handling. Loading/failed refresh
preserve accepted observations. The host owns data collection and publication;
Area charts have no sampling timer.

MyGo v0.10.0 has no native chart export, zoom or label collision solver in this
API. The shared trend axis samples bottom X ticks using measured label widths
and the available plot width.

## Complete application

This application retains one chart per window. The button publishes a new
snapshot from a UI action. Closing the window releases its state; the chart
starts no host workers or subscriptions. This complete example is compiled as
an external module by both verification tracks.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
)

func main() {
	mygo.App.WhenReady(func() {
		var state chart.AreaChartState
		value := 10.0
		publish := func() {
			err := state.Replace(chart.AreaChartSnapshot{
				Points: []chart.AreaChartPoint{{ID: "today", Label: "Today", X: 0}, {ID: "tomorrow", Label: "Tomorrow", X: 1}},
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
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Area chart", Width: 720, Height: 480,
			Content: ui.View(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
					ui.Button(c, "Update snapshot").OnClick(func() { value += 5; publish() })
					chart.AreaChart(c.Key("usage"), &state, chart.AreaChartOptions{
						LineChartOptions: chart.LineChartOptions{Label: "Daily usage", Height: 280},
						Mode:             chart.AreaStacked,
					})
				})
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`AreaChart-05` is 100% Stacked Area Chart. This display name does not rename the `Normalized` API.

[Implementation](../../ui/chart/area.go)
