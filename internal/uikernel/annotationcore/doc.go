// Package annotationcore implements pure, UI-independent document snapshotting,
// SHA-256 content anchoring, paragraph/rune range validation, highlight and
// draft run segmentation with overlap layering, review and location state
// transitions, revision paragraph alignment, and composition-safe comment input
// gating.
//
// This package belongs to Layer 0 (internal/uikernel) and depends solely on
// the Go standard library so host applications and any UI backend can reuse
// every annotation algorithm without UI runtime dependencies.
package annotationcore
