// Package reorderlist provides native priority-editing lists where users
// reorder host-owned items via a leading grip handle, optional whole-row
// surface, or keyboard arrows while inline row actions stay independent.
// Three container surfaces (SurfaceCards, SurfaceInset, SurfaceFlush), compact
// single-line density, selection, pre-drop CanMove validation, host-driven
// FLIP motion, and finite vertical Groups share these controls.
//
// Ordering, selection, collapse, persistence and domain policy belong to the
// host: List previews slot displacement locally during pointer drag and emits
// a Move or GroupMove intent once on valid release or keyboard step. Retain a
// dedicated State per mounted instance; a nil State normalizes safely to
// internal instance state.
package reorderlist
