// Package scrollprogress renders minimal monochrome scroll reading progress
// indicators in two native forms—an edge-attached hairline Bar and a compact
// hollow Ring—plus a composable Scroll container wrapper.
//
// Bar attaches flush to any of the four container inner edges (Top, Bottom,
// Right, Left) and optionally supports Scrub for hover thickening and direct
// click-or-drag seeking without taking keyboard focus. Ring renders a compact
// hollow circular progress arc and optionally acts as a native focusable button
// when OnClick (or OnClickFunc) is set. Scroll wraps a clipped ui.ScrollView
// container with optional HideScrollbar so applications can hide MyGo's native
// vertical scrollbar when pairing with Bar or Ring.
//
// Both indicators read progress reactively either from a host *ui.ScrollState
// (created with ui.NewScrollState and clamped Y()/MaxY()) or from an explicit
// Progress / ProgressFunc fraction in [0, 1] for virtualized views. Critically
// damped spring smoothing is enabled by default, paints without layout passes,
// and settles with zero idle frame scheduling. Reduced motion, instant frames,
// hidden or inactive windows, disabled ancestors, and non-scrollable containers
// snap directly to the current value.
package scrollprogress
