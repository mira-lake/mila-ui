// Package messagenavcore implements pure, UI-independent state machines,
// Unicode search/filter projection, active-anchor inspection, wave-rail tick
// geometry, hover/keyboard preview arbitration, and navigator preference
// transitions for conversation turn and chapter navigators.
//
// This package belongs to Layer 0 (internal/uikernel) and depends solely on
// the Go standard library so host applications and any UI backend can reuse
// message navigation logic without UI couplings.
package messagenavcore
