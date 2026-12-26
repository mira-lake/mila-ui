// Package chart provides interactive line, area, bar, pie/donut, and compact sparkline charts.
//
// # Nil-State Conventions
//
// Keep one zero-valued state struct per mounted chart instance and update it on the UI thread.
// Constructors handle a nil state as follows:
//   - [LineChart], [AreaChart], and [PieChart] require a non-nil state and panic if given nil.
//   - [BarChart] returns an empty [ui.Element] when given a nil state.
//   - [Sparkline] renders in static, non-interactive mode when given a nil state.
//
// # Inspection State Queries
//
// [LineChartState.SelectedID], [BarChartState.SelectedID], and [SparklineState.SelectedID]
// return the original ID currently under inspection. [PieChartState.InspectedID] uses a
// distinct name because [PieChartOptions.SelectedID] represents independent host selection.
package chart
