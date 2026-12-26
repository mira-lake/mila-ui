// Package threadcore implements pure, UI-independent state machines, indexing,
// filtering, sorting, preferences, path normalization, and viewport budget
// algorithms for thread inspector panels.
//
// This package belongs to Layer 0 (internal/uikernel) and depends on
// the Go standard library and kernelbase so host applications and future UI backends can
// compile and reuse every algorithm without UI dependencies.
package threadcore
