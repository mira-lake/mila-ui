// Package reorderlist provides native priority-editing lists where users
// reorder host-owned items via a dedicated leading grip handle or keyboard
// arrows while body text remains selectable and inline row actions stay
// independent. Compact rows and finite vertical Groups share these controls.
//
// Ordering, persistence and domain policy belong to the host: List previews
// slot displacement locally during pointer drag and emits a Move intent once
// on valid release or keyboard step. Retain a dedicated State per mounted
// instance and never retain returned UI elements across builds.
package reorderlist
