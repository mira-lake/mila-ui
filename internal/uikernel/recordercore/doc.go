// Package recordercore implements pure, UI-independent voice recorder geometry,
// waveform ring-buffer and bar normalization, cadence-tracked scroll and morph
// interpolation, zero-allocation duration formatting, sliding placement and
// clamping, anchor and in-place equalizer visual sampling, tooltip/focus/phase
// state machines, and live deferred-action eligibility checks.
//
// This package belongs to Layer 0 (internal/uikernel) and depends solely on
// the Go standard library so host applications and any UI backend can reuse
// voice recorder rules without UI couplings.
package recordercore
