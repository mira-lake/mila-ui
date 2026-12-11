// Package floatingpanelcore implements pure, UI-independent geometry, viewport
// clamping, anchor availability tracking, focus-return candidate selection,
// trigger rebind gating, draft/source session synchronization, and deferred
// text-action state machines for anchored floating panels.
//
// This package belongs to Layer 0 (internal/uikernel) and depends solely on
// the Go standard library so host applications and any UI backend can reuse
// floating panel rules without UI couplings.
package floatingpanelcore
