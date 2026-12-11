// Package imagecore implements pure, toolkit-independent single-image viewer
// viewport math, progressive resolution-upgrade scale preservation, stage and
// caption-clearance layout geometry, opening and exit flight geometry and
// timing, pointer drag and backdrop-tap gesture transitions, toolbar layout
// overflow and availability logic, thumbnail trigger metrics, and keyboard and
// numpad command resolution.
//
// This package belongs to Layer 0 (internal/uikernel) and depends solely on
// the Go standard library so host applications and UI layers can reuse image
// viewer algorithms without UI runtime dependencies.
package imagecore
