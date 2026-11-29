// Package compare provides horizontal before/after viewport comparison and
// automated curtain-wipe transitions for static media and live interactive UI.
//
// Compare renders two aligned full-size viewports clipped along a movable
// horizontal divider. Callers retain the normalized position (*float64 in
// [0, 1], where 0 reveals only after and 1 reveals only before) and key the
// control before calling when siblings can reorder or unmount. SurfaceDrag
// lets pointer presses anywhere on the viewport drag or click-glide the
// divider, while HandleOnly restricts dragging to the divider rail so
// interactive controls in both visible viewports remain clickable, scrollable
// and focusable.
//
// Wipe reuses the same dual-viewport clipping geometry for programmatic
// one-click transitions between Before and After panes without a drag handle.
// At rest, the inactive pane is marked invisible and the active pane is
// unobstructed and unclipped; switching panes sweeps a restrained hairline
// across the stationary viewports and reverses smoothly if toggled mid-flight.
package compare
