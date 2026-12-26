// Package recordercore implements pure, UI-independent voice recorder geometry,
// waveform history and bar normalization, cadence-tracked scroll and morph
// interpolation, duration formatting cached by whole second, sliding placement and
// clamping, anchor and in-place equalizer visual sampling, tooltip/focus/phase
// state machines, and live deferred-action eligibility checks.
//
// Its only dependencies are kernelbase and the Go standard library.
package recordercore
