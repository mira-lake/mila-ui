// Package quotapool provides compact subscription quota pool indicators,
// scrollable workbench navigation rails, and anchored multi-window detail cards
// for MyGo applications.
//
// Each pool visualizes the most immediate usable allowance as an interior
// liquid level and an optional secondary cycle allowance as an outer progress
// ring. Deeper windows and secondary provider buckets belong in the anchored
// detail card rather than crowding the compact icon footprint.
//
// Applications own quota polling, window calculations, bucket splitting policy,
// persistence, and refresh actions. Retain one [RailState] per mounted rail
// instance and call [RailState.Close] when disposing a window or hidden host.
package quotapool
