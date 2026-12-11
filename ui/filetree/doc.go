// Package filetree provides a virtualized file explorer built on MyGo's native
// tree element with original-object identity, inline editing, keyboard and
// context-menu commands, drag-and-drop moves, and deferred directory loading.
//
// Snapshot traversal, indexing, projection, and retention enforce a maximum
// nesting depth of 256 levels (roots at depth 1). Subtrees deeper than 256
// levels are pruned at the depth-256 leaf boundary without mutating caller
// slices, guaranteeing bounded stack usage across cyclic or pathological inputs.
package filetree
