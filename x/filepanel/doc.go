// Package filepanel provides experimental responsive workspace file browser and
// editor panels (Panel) and standalone promoted document workspace views (View)
// composed from Mila UI controls.
//
// Experimental: packages under x/ are not covered by the stable ui/* v1
// compatibility commitment and may change as domain patterns evolve.
//
// Every panel and view is caller-owned and performs no filesystem or network
// I/O. Hosts supply snapshots and handle intents via callbacks. Both Panel
// and View wait for the host to complete each SaveRequest on the UI thread.
// A successful write advances the saved baseline to the submitted snapshot.
// Later edits remain dirty. The host owns error reporting and write ordering.
package filepanel
