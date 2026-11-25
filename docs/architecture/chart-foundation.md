# Chart data and rendering

The [chart package](../../ui/chart) renders line, area, bar, pie and sparkline charts from caller-supplied values. Each chart keeps the retained state required for its own geometry, animation and interaction.

- [Line charts](../components/line-chart.md) project series into the plot and use the inspected position to show a value. [Axis code](../../ui/chart/axis.go) calculates the scale and tick labels.
- [Area charts](../components/area-chart.md) clip their filled shapes to the plot. [Area input handling](../../ui/chart/area_input.go) maps pointer and keyboard actions to the inspected value.
- [Bar charts](../components/bar-chart.md) maintain the input snapshot in [bar state](../../ui/chart/bar_state.go). [Bar readouts](../../ui/chart/bar_readout.go) format the selected category and series.
- [Pie charts](../components/pie-chart.md) use [pie state](../../ui/chart/pie_state.go) for their slices and selection. [Sparklines](../components/sparkline.md) render compact series with their own [retained state](../../ui/chart/sparkline_state.go).

For a host that replaces an input series, follow the state and update operations of the selected chart. [Public chart tests](../../tests/chart) cover data replacement, invalid values, layout and interaction.
