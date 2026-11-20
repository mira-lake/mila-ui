// Package taskmonitor provides background task monitoring popovers and
// collapsible panels for MyGo.
//
// Hosts own task execution, status transitions, elapsed formatting, log
// navigation, cancellation, and cleanup. The package supplies two native
// presentation surfaces over the same data model and row layout:
//
//   - Popover renders a compact ghost trigger with live status indicators and an
//     upward anchored floating panel suited for composer toolbars and status bars.
//   - Panel renders a collapsible section via card.ExpandableCard (in either
//     framed card or flat sidebar appearance) suited for inspector sidebars.
package taskmonitor
