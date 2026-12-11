// Package metercore implements pure, UI-independent calculations, geometry
// projections, threshold classification, and state machines for capacity
// meters, context windows, and quota pools.
//
// This package belongs to Layer 0 (internal/uikernel) and depends solely on
// the Go standard library so host applications and UI backends can compile and
// reuse every algorithm without UI framework dependencies.
package metercore
