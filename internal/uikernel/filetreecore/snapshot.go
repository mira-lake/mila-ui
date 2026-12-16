package filetreecore

// Preorder visits roots and their descendants in preorder, preserving sibling
// order. The children callback can prune a branch by returning nil. Returning
// false from visit stops traversal immediately.
func Preorder(roots []string, children func(string) []string, visit func(string) bool) {
	if visit == nil {
		return
	}
	var walk func([]string) bool
	walk = func(nodes []string) bool {
		for _, n := range nodes {
			if !visit(n) {
				return false
			}
			if children != nil && !walk(children(n)) {
				return false
			}
		}
		return true
	}
	walk(roots)
}

// Visible visits the flat navigation order, descending through open rows only.
// It uses the current projection without retaining a second flattened list.
func (t *Tree) Visible(open Set, visit func(string) bool) {
	Preorder(t.Roots, func(key string) []string {
		if open.Has(key) {
			return t.Rows[key].Children
		}
		return nil
	}, visit)
}

// snapshot carries a node's local disclosure and directory read state.
type snapshot struct {
	Directory, Expanded, Loaded, Partial, Loading bool
	Request                                       uint64
	Children                                      []any
}

// retain merges disclosure and read state into replacement nodes with the
// same parent, full key and kind. Complete children supersede pending reads;
// an unloaded directory borrows its previous subtree.
func retain(old, next []any, key func(any) string, read func(any) snapshot, write func(any, snapshot)) {
	previous := make(map[string]any, len(old))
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
			retain(from.Children, to.Children, key, read, write)
		}
	}
}
