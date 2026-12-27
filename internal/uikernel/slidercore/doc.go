// Package slidercore implements pure, UI-independent scalar math, step
// quantization, dual-thumb range clamping and collision resolution, floating
// bubble layout and velocity-driven tilt inertia, elastic slider bar density
// and wake physics, and discrete reasoning slider indexing, label fitting, and
// effect field simulation.
//
// This package belongs to Layer 0 (internal/uikernel) and depends on kernelbase
// and the Go standard library so host applications and UI backends can reuse every
// algorithm without UI runtime dependencies.
package slidercore
