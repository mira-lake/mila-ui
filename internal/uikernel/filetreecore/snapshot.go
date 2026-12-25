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
