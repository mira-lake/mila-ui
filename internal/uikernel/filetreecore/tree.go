// Package filetreecore indexes caller-owned file trees and projects navigation rows.
package filetreecore

import (
	"iter"
	"strings"
)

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
type Node[N any] struct {
	Name, Path                             string
	Children                               []*N
	Expanded                               *bool
	Directory, Incomplete, Loading, Failed bool
	ReadOnly, Ignored, Marked, Linked      bool
	SingleSourceChild                      bool
}

// Set is the selection or disclosure set maintained by the outline.
type Set[K comparable] interface {
	Has(K) bool
	Len() int
	All() iter.Seq[K]
	Add(K)
	Remove(K)
	Clear()
}

type position struct {
	index, parent int
	sortName      string
}

// Tree indexes the host's original nodes; keys in Rows can represent several
// source nodes when a directory chain is compacted. The zero key is reserved.
type Tree[K comparable, N any] struct {
	Nodes   map[K]*N
	Rows    map[K]Row[K]
	Aliases map[K]K
	Roots   []K

	key            func(*N) K
	stable         func(K) K
	describe       func(*N) Node[N]
	order          []K
	positions      map[K]position
	unique         map[K]K
	options        Options
	syncedOpen     map[K]struct{}
	expansionDirty bool
}

// New binds the full key, path-independent key and navigation facts of a node.
func New[K comparable, N any](key func(*N) K, stable func(K) K, describe func(*N) Node[N]) Tree[K, N] {
	return Tree[K, N]{key: key, stable: stable, describe: describe}
}

// Reindex records source preorder, prunes removed choices and follows renames
// only when the stable identity was unique in both snapshots. It returns the
// new cursor key or zero if the cursor disappeared.
func (t *Tree[K, N]) Reindex(roots []*N, visit func(*N), chosen Set[K], cursor K) K {
	var zero K
	oldUnique := t.unique
	t.Nodes, t.positions, t.unique = make(map[K]*N), make(map[K]position), make(map[K]K)
	clear(t.order)
	t.order = t.order[:0]
	var walk func([]*N, int)
	walk = func(nodes []*N, parent int) {
		for _, n := range nodes {
			if n == nil {
				panic("mila: FileTree contains a nil node")
			}
			if visit != nil {
				visit(n)
			}
			key := t.key(n)
			if key == zero {
				panic("mila: FileTree needs a stable nonempty node ID")
			}
			if _, exists := t.Nodes[key]; exists {
				panic("mila: FileTree contains a duplicate source, ID and path")
			}
			info := t.describe(n)
			i := len(t.order)
			t.Nodes[key] = n
			t.positions[key] = position{index: i, parent: parent, sortName: strings.ToLower(info.Name)}
			stable := t.stable(key)
			if _, exists := t.unique[stable]; exists {
				t.unique[stable] = zero
			} else {
				t.unique[stable] = key
			}
			t.order = append(t.order, key)
			walk(info.Children, i)
		}
	}
	walk(roots, -1)
	follow := func(key K) K {
		if t.Nodes[key] != nil {
			return key
		}
		stable := t.stable(key)
		if key == zero || oldUnique[stable] != key {
			return zero
		}
		return t.unique[stable]
	}
	for key := range chosen.All() {
		if t.Nodes[key] == nil {
			chosen.Remove(key)
			if next := follow(key); next != zero {
				chosen.Add(next)
			}
		}
	}
	return follow(cursor)
}

// Parent returns the source parent, or zero for a root or missing key.
func (t *Tree[K, N]) Parent(key K) K {
	if p, ok := t.positions[key]; ok && p.parent >= 0 {
		return t.order[p.parent]
	}
	var zero K
	return zero
}

// Directory returns the item itself for directories and its parent for files.
func (t *Tree[K, N]) Directory(key K) K {
	if n := t.Nodes[key]; n != nil && t.describe(n).Directory {
		return key
	}
	return t.Parent(key)
}
