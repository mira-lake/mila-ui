package filetreecore

import "iter"

// Preorder yields roots and their descendants, preserving sibling order.
// The children callback can prune a branch by returning nil.
func Preorder[K any](roots []K, children func(K) []K) iter.Seq[K] {
	return func(yield func(K) bool) {
		var walk func([]K) bool
		walk = func(nodes []K) bool {
			for _, n := range nodes {
				if !yield(n) || !walk(children(n)) {
					return false
				}
			}
			return true
		}
		walk(roots)
	}
}

// Visible yields the flat navigation order, descending through open rows only.
// It uses the current projection without retaining a second flattened list.
func (t *Tree[K, N]) Visible(open Set[K]) iter.Seq[K] {
	return Preorder(t.Roots, func(key K) []K {
		if open.Has(key) {
			return t.Rows[key].Children
		}
		return nil
	})
}

// Snapshot carries a node's local disclosure and directory read state.
type Snapshot[N any] struct {
	Directory, Expanded, Loaded, Partial, Loading bool
	Request                                       uint64
	Children                                      []*N
}

// Retain merges disclosure and read state into replacement nodes with the
// same parent, full key and kind. Complete children supersede pending reads;
// an unloaded directory borrows its previous subtree.
func Retain[K comparable, N any](old, next []*N, key func(*N) K, read func(*N) Snapshot[N], write func(*N, Snapshot[N])) {
	previous := make(map[K]*N, len(old))
	for _, n := range old {
		k := key(n)
		if _, exists := previous[k]; !exists {
			previous[k] = n
		}
	}
	for _, n := range next {
		p := previous[key(n)]
		if p == nil {
			continue
		}
		from, to := read(p), read(n)
		if from.Directory != to.Directory {
			continue
		}
		to.Expanded = from.Expanded
		if !to.Loaded || to.Partial {
			to.Request, to.Loading = from.Request, from.Loading
		} else {
			to.Request, to.Loading = 0, false
		}
		recurse := to.Loaded
		if !to.Loaded {
			to.Children, to.Loaded, to.Partial = from.Children, from.Loaded, from.Partial
		}
		write(n, to)
		if recurse {
			Retain(from.Children, to.Children, key, read, write)
		}
	}
}
