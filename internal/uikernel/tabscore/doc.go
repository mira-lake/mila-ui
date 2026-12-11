// Package tabscore implements pure, UI-independent state transitions and
// geometry math for horizontal tab strips: tab indexing, selection and fallback
// resolution, overflow and uniform width compression, plucked elastic underline
// physics and Bezier geometry, horizontal drag-reorder slot and commit state
// machines, Unicode tab search filtering and submission, keyboard navigation,
// and close-focus recovery.
//
// This package belongs to Layer 0 (internal/uikernel) and depends solely on
// the Go standard library so host applications and UI backends can compile and
// reuse every algorithm without UI toolkit dependencies.
package tabscore
