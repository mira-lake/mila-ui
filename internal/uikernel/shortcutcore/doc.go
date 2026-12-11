// Package shortcutcore implements pure, toolkit-independent keyboard shortcut
// models, key lookup tables, canonical chord parsing and platform formatting,
// scope-aware conflict detection and indexing, physical modifier tracking, and
// capture/confirmation state machines.
//
// This package belongs to Layer 0 (internal/uikernel) and depends solely on
// the Go standard library so callers and UI layers can reuse shortcut logic
// across native and browser targets without UI runtime dependencies.
package shortcutcore
