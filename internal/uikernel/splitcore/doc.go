// Package splitcore implements pure, UI-independent layout geometry,
// bounds/ratio clamping, workbench compression, panel reveal interpolation,
// native divider drag/keyboard state machines, application shell skeleton
// planning, and cross-platform title bar chrome geometry for split layouts.
//
// This package belongs to Layer 0 (internal/uikernel) and depends solely on
// the Go standard library so host applications and UI backends can compile and
// reuse every algorithm without UI runtime dependencies.
package splitcore
