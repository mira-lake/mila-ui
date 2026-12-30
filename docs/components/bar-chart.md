# Bar charts

`BarChart` compares categories with a MyGo `Plot`, category bands and rectangular marks.
Discover nine forms, `BarChart-01..09`: vertical, horizontal ranking, grouped,
stacked, normalized, signed changes, per-category target comparison, vertical
segmented stacked breakdown, and horizontal segmented stacked breakdown.

Example imports for this page:

```go
import (
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

In a setup function that returns an error, prepare one state per chart and
window. Pass `view` to the window or call it inside a container's `Children`
callback. Call `Replace` on the same state on the UI thread for later updates.

```go
var state chart.BarChartState
if err := state.Replace(chart.BarChartSnapshot{
	Categories: []chart.BarChartCategory{
		{ID: "a", Label: "Project A"},
		{ID: "b", Label: "Project B"},
	},
	Series: []chart.BarChartSeries{
		{ID: "usage", Label: "Usage", Values: []float64{42, 58}},
	},
	Targets: []chart.BarChartTarget{
		{CategoryID: "a", Label: "Target", Value: 50},
		{CategoryID: "b", Label: "Target", Value: 60},
	},
}); err != nil {
	return err
}

view := func() {
	chart.BarChart(&state, chart.BarChartOptions{
		Label: prop.Str("Project usage"), Unit: prop.Str("kToken"), Height: 250,
		Mode: chart.BarGrouped,
	})
}
```

## Snapshot and identity

Categories have unique nonempty IDs. Their supplied order is their display
order, including ranking; the host sorts categories and all corresponding value
slices together. Series follow the detached [Line snapshot](line-chart.md)
contract: stable IDs, exactly one value per category, NaN for missing and finite
supported numeric magnitudes. `Replace` copies the data and validates the entire
snapshot before adoption. Invalid values, duplicate or absent target category
IDs and invalid target values keep all previous observations and targets.

Each target belongs to an original category ID, independently of display rank.
Omit unknown targets. Reordering preserves the selected category and visibility
by original ID; removed IDs release their retained data. `Inspect`, `InspectedID`,
`SetSeriesVisible` and `SeriesVisible` express only local presentation.

## Modes and reading

| Mode | Appearance | Semantics |
| --- | --- | --- |
| `BarGrouped` (default) | Visible series side by side in each band | One value per bar; a single series is an ordinary bar chart |
| `BarStacked` | Native positive/negative stacks around zero | Original values and signed sum of visible components |
| `BarNormalized` | Fixed 0..100% stack | Original values, shares and original visible total |

`Horizontal` places the first category at the top. Both orientations use native
focus/shortcuts and nearest-position lookup: pointer/Left/Right for vertical
plots, pointer/Up/Down for horizontal plots. Home
and End choose the first/last category. Escape clears an active inspection and
leaves the host's Escape command available when there is no selection. The
shared readout shows all visible series at the inspected category. When the
plot is too narrow to leave that category clear, the readout appears below the
plot. `OnInspect`
reports local inspection. A click activates the category under the pointer.
Enter activates the inspected category once per keypress. Both pass its
original ID to `OnActivate`. With no category under inspection, Enter passes
to the host.

The horizontal axis runs left to right in every locale. Readout rows follow the host text direction.

Legend controls share Line/Area's native pressed toggles, color identity and
highlight behavior. Hiding a series closes its grouped slot and excludes it
from stacks, sums and percentage denominators. Bar axes follow visible data and
known targets, including zero. `Range` can supply an explicit domain for grouped
and stacked bars. Normalized mode uses a fixed percentage axis, ignores
`Range`, requires nonnegative visible values and rejects original-unit targets.
Normalized bars use the same stack boundaries and original totals as
[normalized areas](area-chart.md#modes), including when the total is
subnormal.
Standard numeric ticks use `FormatValue` when supplied and otherwise use compact
notation for extreme magnitudes where needed. Normalized ticks stay percentages.

NaN leaves a gap; grouped bars keep that series' slot rather than moving another
series into it. A missing visible component breaks a whole stack, keeping its
sum/share unknown. Complete zero values have a baseline hairline, without an
invented positive bar height; a zero normalized total has no defined share and
reads `—`. All-hidden does not report a measured zero total. All-hidden,
all-missing, loading, empty and failed refresh retain their distinct meanings.
Failed refresh keeps accepted observations. A complete stack's original total
and each signed boundary must stay within MaxFloat64/8 in magnitude, even when
positive and negative values cancel. Unsupported compositions have no marks.

## Targets, signed values and motion

Targets draw a narrow reference mark across each category; their known value
joins the same readout. When the legend is enabled with chart data and
`Targets` is non-empty (`Mode != BarNormalized`), the top legend also renders a
target threshold legend item. A reference does not claim that an actual value reached
it. Standard/grouped charts support signed values around zero. `NegativeColor`
can deliberately distinguish negative bars from the series' ordinary color.

The chart animates changes in bar values and positions by original ID.
`theme.WithReducedMotion` or the system preference snaps geometry to its current target.
Bind `Loading` and `Error` to signal getters for refresh status, and disable via
`.Disabled(...)` on the returned `ui.Element`.
Status changes preserve the mounted plot and its keyboard focus.
A resting pointer does not override a keyboard choice merely because the plot
moved or its host changed scale. A fresh primary press takes inspection back
before click activation. Bind `Range` to a getter to change the domain in place,
and wrap static layout switches (`Horizontal`, `Mode`) in `ui.DynamicOn`. A newly mounted chart
uses its own state's inspection. No animation timer runs at rest, and the
host owns data collection.

Both orientations sample the bottom axis labels to fit the plot width. These
are numeric ticks for horizontal bars and category labels for vertical bars.
Horizontal bars also cap the width of the category labels on the left.

## Segmented blocks, compact chrome and breakdown readouts

`BarChartOptions` also supports compact, card-friendly composition without
affecting the default forms above:

- `Segmented` draws `BarStacked` and `BarNormalized` categories as individual
  rounded blocks targeting a 2 DIP gap along the value axis and a 3 DIP minimum
  visible floor for tiny nonzero segments (when available space is too tight,
  gaps shrink first and then segment lengths shrink below 3 DIP so the stack
  fits) while preserving total stack proportions when space permits, and renders
  a single neutral baseline slot for complete all-zero categories (never for
  missing `NaN` or all-hidden stacks). Both vertical and horizontal
  (`Horizontal: true`) orientations use the same domain-clipped layout.
  A narrow `Range` preserves the visible length of small stacked contributions
  even when their cumulative endpoints round to the same value. A block
  spanning both limits fills the displayed range even for very large values.
- `HideLabel` omits the visible title and unit header while preserving `Label`
  and `Unit` for assistive readings; `HideValueAxis` omits numeric value ticks,
  gridlines and baseline rules while retaining category labels (using tight
  auto-range headroom when `Range` is nil); `HideHelp` omits the visible footer
  hint while keeping keyboard instructions in the plot's accessible description.
- `ShowShares` appends compact percentage shares to complete nonnegative
  `BarStacked` readouts (`<0.1%` for tiny positive shares; `BarNormalized`
  keeps fixed one-decimal percentages). `SortReadoutByValue` orders visible
  series descending by value and omits zero-value series on complete categories
  while keeping missing (`NaN`) entries and totals. Visual readouts,
  the plot's accessible value and keyboard announcements share one readout
  model. Moving the pointer directly over a bar mark emphasizes that series
  row inside the floating readout.
- `Height` defaults to `250` DIP when left `<= 0` or non-finite.
- `HighlightSeriesID` (`prop.Text`) accepts an external series highlight from a host-owned
  series list or legend; pass a signal getter for live changes.
  The external highlight yields to an active built-in legend hover or visible
  keyboard focus (`FocusVisible`) and ignores hidden series. `OnVisibilityChange`
  reports built-in legend visibility toggles after state commits, and
  `BarChartState.SeriesColor(tok, id)` returns a series' resolved base color under
  `*theme.Tokens` (or default Light tokens when `tok` is `nil`). Because
  `BarChartState.Replace` does not notify external controls, hosts using
  `HideLegend: true` with live snapshots should publish updates through one host
  entry and key external series rows with `ui.For`.

`BarChart-05` is 100% Stacked Bar Chart. Use `Mode: chart.BarNormalized` for that form.

[Implementation](../../ui/chart/bar.go)
