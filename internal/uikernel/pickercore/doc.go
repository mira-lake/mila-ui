// Package pickercore implements pure, UI-independent state machines and
// algorithms for flat option pickers, searchable comboboxes, popup-hosted
// search pickers, and hierarchical single- and multi-select trees.
//
// This package belongs to Layer 0 (internal/uikernel) and depends solely on
// the Go standard library so host applications and any UI backend can reuse
// option indexing, Unicode query matching and ranking, keyboard navigation,
// combobox submit resolution, and tri-state tree rollup without UI couplings.
package pickercore
