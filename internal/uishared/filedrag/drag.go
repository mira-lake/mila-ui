// Package filedrag defines typed drag-and-drop payloads shared between file
// tree sources and external drop targets without coupling peer UI packages.
package filedrag

// SourceRef identifies the source context and literal path of a dragged item.
type SourceRef struct {
	Server  string
	Session string
	Root    string
	Source  string
	Window  string
	Path    string
}

// Entry describes one dragged file or directory item with its stable host ID,
// display name, directory flag, and authoritative source reference.
type Entry struct {
	ID        string
	Name      string
	Directory bool
	Ref       SourceRef
}

// Payload carries the dragged entries together with an opaque owner reference
// so the originating tree can recognize intra-tree moves while external drop
// targets inspect Items independently.
type Payload struct {
	Owner any
	Ref   SourceRef
	Items []Entry
}
