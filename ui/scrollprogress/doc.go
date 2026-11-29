// Package scrollprogress renders minimal monochrome scroll reading progress
// indicators in two native forms: an edge-attached hairline Bar and a compact
// hollow Ring.
//
// Both forms read progress either directly from a host *ui.ScrollState (clamped
// Y/MaxY) or from an explicit Progress fraction in [0, 1] for virtualized views.
// Critically damped spring smoothing is enabled by default and settles with
// zero idle frame scheduling. Reduced motion, instant frames, hidden or
// inactive windows, disabled ancestors, and non-scrollable containers snap
// directly to the current value.
package scrollprogress
