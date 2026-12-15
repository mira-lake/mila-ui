// Package taskmonitor provides experimental background task monitoring popovers
// and collapsible panels for MyGo.
//
// Experimental: packages under x/ are not covered by the stable ui/* v1
// compatibility commitment and may change as domain patterns evolve.
//
// Hosts own task execution, status transitions, elapsed formatting, log
// navigation, cancellation, and cleanup. The package supplies two native
// presentation surfaces over the same data model and row layout:
//
//   - Popover renders a compact ghost trigger with live status indicators and a
//     floating panel that prefers opening above composer toolbars and status bars.
//   - Panel renders a three-stage collapsible section (collapsed, compact bounded
//     scroll, and full-height expansion) in framed card or flat sidebar appearance.
package taskmonitor
