package filetreecore

// Revealable reports whether an indexed node and all its ancestors are eligible.
func (t *Tree[K, N]) Revealable(key K) bool {
	if t.Nodes[key] == nil {
		return false
	}
	var zero K
	for ; key != zero; key = t.Parent(key) {
		n := t.describe(t.Nodes[key])
		if t.options.excluded(n.Name, n.Ignored) {
			return false
		}
	}
	return true
}

// ExpandAncestors opens the item's source parents and reports any change.
func (t *Tree[K, N]) ExpandAncestors(key K) bool {
	var zero K
	changed := false
	for p := t.Parent(key); p != zero; p = t.Parent(p) {
		expanded := t.describe(t.Nodes[p]).Expanded
		if !*expanded {
			*expanded = true
			changed = true
		}
	}
	return changed
}

// CollapseAll closes the source tree and returns the root of the cursor's path.
func (t *Tree[K, N]) CollapseAll(cursor K) K {
	var zero K
	for p := t.Parent(cursor); p != zero; p = t.Parent(p) {
		cursor = p
	}
	for _, n := range t.Nodes {
		*t.describe(n).Expanded = false
	}
	return cursor
}

// ApplyOpen writes a projected row's disclosure state to its whole chain.
// It reports when opening the terminal directory should start a read.
func (t *Tree[K, N]) ApplyOpen(key K, open bool) bool {
	row := t.Rows[key]
	if len(row.Chain) == 0 || t.Nodes[key] == nil || t.Nodes[row.Chain[0]] == nil {
		return false
	}
	n := t.describe(t.Nodes[row.Chain[0]])
	wasOpen := *n.Expanded
	*n.Expanded = open
	for _, member := range row.Chain[1:] {
		// A host can replace an intermediate folder before publishing the
		// new index. Only indexed members participate in disclosure.
		if child := t.Nodes[member]; child != nil {
			n = t.describe(child)
			*n.Expanded = open
		}
	}
	return open && !wasOpen && n.Directory && n.Incomplete && !n.Loading
}

// ExpansionChanged detects whether the flattened rows need to be synchronized
// with the source snapshot after a projection or disclosure change.
func (t *Tree[K, N]) ExpansionChanged(open Set[K]) bool {
	if t.expansionDirty || open.Len() != len(t.syncedOpen) {
		return true
	}
	for key := range open.All() {
		if _, ok := t.syncedOpen[key]; !ok {
			return true
		}
	}
	return false
}

// RememberOpen records the disclosure set for the current projection.
func (t *Tree[K, N]) RememberOpen(open Set[K]) {
	t.expansionDirty = false
	clear(t.syncedOpen)
	if open.Len() > 0 && t.syncedOpen == nil {
		t.syncedOpen = make(map[K]struct{}, open.Len())
	}
	for key := range open.All() {
		t.syncedOpen[key] = struct{}{}
	}
}
