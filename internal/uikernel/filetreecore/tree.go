// Package filetreecore indexes caller-owned file trees and projects navigation rows.
package filetreecore

import "strings"

// Ref identifies a literal path within one source.
type Ref struct{ Server, Session, Root, Source, Window, Path string }

// Origin returns the identity shared by paths from the same source.
func (r Ref) Origin() Ref {
	r.Path = ""
	return r
}

// At resolves a node's optional source and attaches its literal path.
func (r Ref) At(fallback Ref, path string) Ref {
	if r == (Ref{}) {
		r = fallback
	}
	r.Path = path
	return r
}

// Node borrows the facts used for navigation from the current host snapshot.
// Expanded points into that snapshot so directory gestures update the host's
// expansion state, including every member of a compact folder chain.
type Node struct {
	Name, Path                             string
	Expanded                               *bool
	Directory, Incomplete, Loading, Failed bool
	ReadOnly, Ignored, Marked, Linked      bool
	SingleSourceChild                      bool
}

// Source reads caller-owned nodes without generic parameters or intermediate copies.
// Nodes must be non-nil and comparable, with stable identity throughout both
// search passes. Describe must supply a non-nil, writable Expanded pointer.
type Source interface {
	Key(node any) string
	StableKey(key string) string
	Describe(node any) Node
	ChildCount(node any) int
	ChildAt(node any, i int) any
}

// Set is the selection or disclosure set maintained by the outline.
type Set interface {
	Has(string) bool
	Len() int
	ForEach(func(string) bool)
	Add(string)
	Remove(string)
	Clear()
}

type position struct {
	index, parent int
	sortName      string
}

// Tree indexes the host's original nodes; keys in Rows can represent several
// source nodes when a directory chain is compacted. The empty key is reserved.
type Tree struct {
	Nodes   map[string]any
	Rows    map[string]Row
	Aliases map[string]string
	Roots   []string

	source         Source
	order          []string
	positions      map[string]position
	unique         map[string]string
	options        Options
	syncedOpen     map[string]struct{}
	expansionDirty bool
}

// New binds the source reader used for keys, stable identities, and navigation facts.
func New(src Source) Tree {
	return Tree{source: src}
}

// Reindex records source preorder, prunes removed choices and follows renames
// only when the stable identity was unique in both snapshots. It returns the
// new cursor key or "" if the cursor disappeared.
func (t *Tree) Reindex(rootCount int, rootAt func(int) any, visit func(any), chosen Set, cursor string) string {
	oldUnique := t.unique
	hint := max(rootCount, len(t.Nodes))
	t.Nodes = make(map[string]any, hint)
	t.positions = make(map[string]position, hint)
	t.unique = make(map[string]string, hint)
	clear(t.order)
	if cap(t.order) < hint {
		t.order = make([]string, 0, hint)
	} else {
		t.order = t.order[:0]
	}
	var walkNode func(any, int)
	walkNode = func(n any, parent int) {
		if n == nil {
			panic("filetreecore: contains a nil node")
		}
		if visit != nil {
			visit(n)
		}
		key := t.source.Key(n)
		if key == "" {
			panic("filetreecore: needs a stable nonempty node ID")
		}
		if _, exists := t.Nodes[key]; exists {
			panic("filetreecore: contains a duplicate source, ID and path")
		}
		info := t.source.Describe(n)
		i := len(t.order)
		t.Nodes[key] = n
		t.positions[key] = position{index: i, parent: parent, sortName: strings.ToLower(info.Name)}
		stable := t.source.StableKey(key)
		if _, exists := t.unique[stable]; exists {
			t.unique[stable] = ""
		} else {
			t.unique[stable] = key
		}
		t.order = append(t.order, key)
		if childCount := t.source.ChildCount(n); childCount > 0 {
			for ci := range childCount {
				walkNode(t.source.ChildAt(n, ci), i)
			}
		}
	}
	if rootCount > 0 && rootAt != nil {
		for idx := range rootCount {
			walkNode(rootAt(idx), -1)
		}
	}
	follow := func(key string) string {
		if t.Nodes[key] != nil {
			return key
		}
		if key == "" {
			return ""
		}
		stable := t.source.StableKey(key)
		if oldUnique[stable] != key {
			return ""
		}
		return t.unique[stable]
	}
	if chosen != nil && chosen.Len() > 0 {
		var removed []string
		chosen.ForEach(func(key string) bool {
			if t.Nodes[key] == nil {
				removed = append(removed, key)
			}
			return true
		})
		for _, key := range removed {
			chosen.Remove(key)
			if next := follow(key); next != "" {
				chosen.Add(next)
			}
		}
	}
	return follow(cursor)
}

// Parent returns the source parent, or "" for a root or missing key.
func (t *Tree) Parent(key string) string {
	if p, ok := t.positions[key]; ok && p.parent >= 0 {
		return t.order[p.parent]
	}
	return ""
}

// Directory returns the item itself for directories and its parent for files.
func (t *Tree) Directory(key string) string {
	if n := t.Nodes[key]; n != nil && t.source.Describe(n).Directory {
		return key
	}
	return t.Parent(key)
}
