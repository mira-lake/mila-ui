// Package diffviewercore implements pure, UI-independent diff viewer models,
// hunk and line indexing, separator fold and scope-context hint caching,
// sticky hunk action bar state transitions, gutter and split-pane layout,
// intraline tab expansion and word-span projection, change statistics
// formatting and aggregation, and turn-changes identity, path compaction, and
// disclosure state transitions.
//
// This package belongs to Layer 0 (internal/uikernel) and depends solely on
// the Go standard library and sibling uikernel packages so host applications
// and UI backends can reuse every algorithm without UI framework dependencies.
package diffviewercore
