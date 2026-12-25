// Package filepanel provides experimental responsive workspace file browser and
// editor panels (Panel) and standalone promoted document workspace views (View)
// composed from Mila UI controls.
//
// Experimental: packages under x/ are not covered by the stable ui/* v1
// compatibility commitment and may change as domain patterns evolve.
//
// Every panel and view is caller-owned and performs no filesystem or network
// I/O; hosts supply snapshots and handle all intents via explicit callbacks.
package filepanel
