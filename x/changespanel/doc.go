// Package changespanel provides a caller-owned continuous multi-file diff
// review panel and a standalone single-file diff tab view.
//
// Packages under x/* are experimental and are not covered by the stable ui/*
// compatibility commitment.
//
// Callers retain one zero-value State or DiffViewState per mounted view and
// window, supply immutable snapshots via *ui.Signal[*Data] or
// *ui.Signal[*File], and execute Git staging, revert, and review-note
// persistence through explicit callbacks. Call Refresh on the UI thread after
// mutating retained state fields directly.
package changespanel
