// Package reordercore implements pure, UI-independent reorderable-list state
// transitions, identity indexing, group membership and move rules, drag
// geometry, edge auto-scroll math, row pose displacement and FLIP settling,
// keyboard step reordering, and commit/cancel transaction reconciliation.
//
// This package belongs to Layer 0 (internal/uikernel) and depends solely on
// the Go standard library so host applications and UI backends can compile and
// reuse every state machine and algorithm without UI toolkit dependencies.
package reordercore
