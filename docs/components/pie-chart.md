# Pie and donut charts

`PieChart` compares a small number of nonnegative categories using native MyGo
sector paths, legend toggles and a keyboard-readable plot.
`PieChart-01..04` expose a pie, a donut, a donut with a central total, and a host
composition linking category activation to a detail list.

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
var state chart.PieChartState
if err := state.Replace(chart.PieChartSnapshot{Items: []chart.PieChartItem{
	{ID: "input", Label: "Input", Value: 42},
	{ID: "output", Label: "Output", Value: 28},
	{ID: "cache", Label: "Cache", Value: 30},
}}); err != nil {
	return err
}

view := func() {
	chart.PieChart(&state, chart.PieChartOptions{
		Label: prop.Str("Usage composition"), Unit: prop.Str("kToken"), Height: 260,
		Donut: true, ShowTotal: true, CenterLabel: prop.Str("Visible total"),
	})
}
```

## Snapshot and identity

`Replace` validates the entire update before adoption and detaches item data.
IDs must be nonempty and unique. Values are nonnegative finite numbers or NaN
for missing data. The known sum must fit the supported numeric range
(`math.MaxFloat64 / 8`); invalid snapshots preserve the last accepted data.
An empty snapshot clears categories and inspection. Host-supplied order controls
clockwise order from twelve o'clock. IDs preserve colors, visibility and
inspection through reordering; removed IDs release their retained data.

`SetItemVisible` and `ItemVisible` change only local presentation. `Inspect` and
`InspectedID` read a visible original category. They do not set a business filter.
An empty inspection ID clears reading; zero and missing values remain readable.

## Composition facts

The denominator is the total of current visible categories. Hiding a category
excludes it from that denominator and the central total. Raw values and shares
appear together in the readout. A known zero has no sector and can report 0%
when the total is positive. An all-zero total has no defined share and reads —.

If a visible value is unknown, the composition and central total are unknown.
The plot uses a neutral placeholder and reports the missing category instead of
silently treating it as zero or making the known subset look complete. Hiding
the missing category allows the remaining known composition to be displayed.
All-hidden, all-zero, missing, empty, loading and failed refresh are distinct;
failed refresh leaves accepted data readable.

`Donut` uses an inner radius of 63% of the outer radius. `ShowTotal` adds a
central readout only to a donut. At rest, `CenterLabel`, `FormatValue` and
`Unit` describe the visible total; when a visible category is inspected or
selected, the donut center switches to that category's label, formatted value,
unit and share, and returns to the visible total once selection and inspection
clear or the category is hidden. Keep supplied formatting short enough for the
center. `HideLegend` and `HideReadout` support compact uses. The intended
workload is a small set of categories; use Bar for dense or accurately ranked
comparisons.

## Reading and host selection

The plot is one native Tab stop. Left/Right or Up/Down inspect visible items.
Home/End choose the first/last and Escape clears. A supplied `Description`
appears below the plot and provides its native accessibility description. Zero
and unknown categories can be read without an artificial wedge. Pointer
inspection and clicks follow the most recently painted sector fills,
including any lifted outer edges and excluding donut holes and padded gaps.
A stationary pointer does not override keyboard reading when a loading/error
message moves the plot.

`OnInspect` reports local reading. Clicking a sector emits `OnActivate` with
its original item ID. With the plot focused, Enter activates the visible
category highlighted in the legend, or the inspected category if there is
no legend highlight. Holding Enter activates once. With neither target,
Enter passes to the host.

`SelectedID` (`prop.Text`) is a separate,
host-owned choice, shown with a sector outline. For a live selection, set
`SelectedID` to a string signal's `Get` method and update that signal in
`OnActivate`.
The donut center and readout strip prioritize the visible legend highlight,
then the inspected category, then the visible `SelectedID`.
At rest the center shows the visible total when known, and the strip shows the
status when present or the total otherwise. The native plot sets its accessible
`Value` to a category reading only when enabled and a visible category is
highlighted, inspected or selected by a valid visible `SelectedID`; otherwise
`Value` may still report a composition status notice (such as all series hidden
or unknown composition). Read `InspectedID()` to test whether a category is
currently inspected. When another visible category has an unknown value so shares
are undefined, inspecting or selecting a known category still reports its
formatted value alongside `—` for the share. The linked example holds
`SelectedID` and filters its own detail list, toggling the same ID or clearing
it to show all categories. The library performs no I/O or filtering on the
host's behalf. Disabled charts do not accept pointer, keyboard or legend input.

Value updates use a finite paint-only angle transition and rapid replacements
resume from current angles. Changes in category order or visibility snap the
new topology, preserving identity and avoiding crossing wedges. First mount
fades the complete geometry in; resizing does not replay it. `theme.WithReducedMotion` or
the system preference places current geometry immediately. Animation timers
stop at rest. The host supplies all data.

[Implementation](../../ui/chart/pie.go)
