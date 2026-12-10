// Package sidebarcore implements pure, UI-independent workspace tree state,
// preferences, filtering, sorting, sibling reorder verification, slot geometry,
// virtual viewport planning, keyboard navigation, archived session grouping,
// and row label assembly for sidebar components.
//
// This package belongs to Layer 0 (internal/uikernel) and depends solely on
// the Go standard library so host applications and future UI backends can
// compile and reuse every state machine and algorithm without UI dependencies.
package sidebarcore
