// Package filtercore implements pure, UI-independent state machines,
// validation, chip projection, and keyboard menu navigation for flat AND
// finite-choice filter toolbars.
//
// This package belongs to Layer 0 (internal/uikernel) and depends only on
// the Go standard library and kernelbase so host applications and any UI
// backend can reuse condition indexing, validation, mutation snapshots, focus
// recovery, and menu navigation without UI couplings.
package filtercore
