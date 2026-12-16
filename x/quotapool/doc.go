// Package quotapool provides experimental compact subscription quota pool
// indicators, scrollable workbench navigation rails, and anchored multi-window
// detail cards for MyGo applications.
//
// Experimental: packages under x/ are not covered by the stable ui/* v1
// compatibility commitment and may change as domain patterns evolve.
//
// Each pool visualizes the most immediate usable allowance as an interior
// liquid level and an optional secondary cycle allowance as an outer progress
// ring. Deeper windows and secondary provider buckets belong in the anchored
// detail card rather than crowding the compact icon footprint.
//
// Applications own quota polling, window calculations, bucket splitting policy,
// persistence, and refresh actions. Retain one [RailState] per mounted rail
// instance and call [RailState.Reset] when clearing or retiring a window or hidden host.
// Chain native [ui.Element.Disabled] on returned widgets to disable them, and
// wrap subtrees with [theme.WithReducedMotion] to scope reduced motion.
//
// # Host Local-Persistence Contract
//
// Compact rail indicators always visualize remaining quota, while [DetailCard]
// defaults to [DisplayUsed] and exposes an interactive header toggle whenever
// OnDisplayModeChange is provided. Hosts should persist the user's chosen
// [DisplayMode] locally once toggled (rather than resetting it each time the
// popover reopens or the application restarts) and feed it back through
// [DetailCardOptions.DisplayMode] or [RailOptions.DisplayMode]. Optional pool
// visibility and bucket-splitting toggles follow the same host-owned local
// persistence contract.
package quotapool
