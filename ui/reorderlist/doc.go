// Package reorderlist provides native sortable vertical lists, grouped vertical
// lists, and virtualized sortable grids.
//
// List renders a finite vertical sequence with a leading grip, full non-action
// row surface (HandleRow), or dedicated header (HandleHeader), supporting
// SurfaceCards, SurfaceInset, and SurfaceFlush framing, compact single-line
// density, selection, pre-drop CanMove validation, and host-driven FLIP
// motion. Retain a dedicated State per mounted List instance; a nil State
// normalizes safely to internal instance state. On valid drop or keyboard step
// (Up/Down/Home/End on a focused grip), List emits one Move intent.
//
// Groups shares List's State, row framing, and keyed row machinery across
// named vertical sections that may collapse or reject incoming transfers. It
// emits one GroupMove intent per valid drop or keyboard step.
//
// Grid lays out equal-sized tiles in a bounded, virtualized viewport without
// requiring a List State. Users drag tiles across rows or press Alt with any
// arrow key to move the selected tile one slot in reading order, emitting one
// Move intent.
//
// Across all three entry points, ordering, selection, collapse, persistence,
// and domain policy remain host-owned. CanMove callbacks may run frequently
// during drag preview, keyboard navigation, and policy preparation, so hosts
// should keep them lightweight and side-effect free.
package reorderlist
