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

// Payload carries the dragged entries together with an opaque owner reference,
// optional owner-scoped cached items, and a live validation check so external
// drop targets verify that the originating source, items, and export permission
// remain authoritative on hover and release.
type Payload struct {
	Owner    any
	Internal any
	Ref      SourceRef
	// Items is a borrowed, read-only snapshot. Clone it before reordering or editing.
	Items []Entry
	Valid func() bool
}

// IsValid requires at least one item and, when Valid is provided, checks
// source authorization. It does not validate individual entries or compare
// them with the source snapshot.
func (p Payload) IsValid() bool {
	if len(p.Items) == 0 {
		return false
	}
	return p.Valid == nil || p.Valid()
}
