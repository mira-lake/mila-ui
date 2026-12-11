// Package menucore implements UI-independent item indexing, stable identity
// disambiguation, live dispatch eligibility, submenu filtering, popup placement
// and anchor geometry, layout measurement math, hover/action/search state
// transitions, and WCAG contrast color resolution for dropdown, context,
// control, and row-owned action menus.
//
// This package belongs to Layer 0 (internal/uikernel) and imports only the Go
// standard library so host applications and any UI renderer can share menu
// semantics without UI toolkit dependencies.
package menucore
