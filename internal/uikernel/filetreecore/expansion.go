package filetreecore

// Revealable reports whether an indexed node and all its ancestors are eligible.
func (t *Tree) Revealable(key string) bool {
	if key == "" || t.Nodes[key] == nil {
		return false
	}
	for ; key != ""; key = t.Parent(key) {
		n := t.source.Describe(t.Nodes[key])
		if t.options.excluded(n.Name, n.Ignored) {
			return false
		}
	}
	return true
}

// ExpandAncestors opens the item's source parents and reports any change.
func (t *Tree) ExpandAncestors(key string) bool {
	changed := false
	for p := t.Parent(key); p != ""; p = t.Parent(p) {
		expanded := t.source.Describe(t.Nodes[p]).Expanded
		if !*expanded {
			*expanded = true
			changed = true
		}
	}
	return changed
}

// CollapseAll closes the source tree and returns the root of the cursor's path.
func (t *Tree) CollapseAll(cursor string) string {
	if cursor == "" || t.Nodes[cursor] == nil {
		cursor = ""
	} else {
		for p := t.Parent(cursor); p != ""; p = t.Parent(p) {
			cursor = p
		}
	}
	for _, n := range t.Nodes {
		*t.source.Describe(n).Expanded = false
	}
	return cursor
}

// ApplyOpen writes a projected row's disclosure state to its whole chain.
// It reports when opening the terminal directory should start a read.
func (t *Tree) ApplyOpen(key string, open bool) bool {
	row := t.Rows[key]
	if len(row.Chain) == 0 || t.Nodes[key] == nil || t.Nodes[row.Chain[0]] == nil {
		return false
	}
	terminal := t.source.Describe(t.Nodes[key])
	wasOpen := *t.source.Describe(t.Nodes[row.Chain[0]]).Expanded && *terminal.Expanded
	for _, member := range row.Chain {
		// A host can replace an intermediate folder before publishing the
		// new index. Only indexed members participate in disclosure.
		if child := t.Nodes[member]; child != nil {
			*t.source.Describe(child).Expanded = open
		}
	}
	return open && !wasOpen && terminal.Directory && terminal.Incomplete && !terminal.Loading
}

// ExpansionChanged detects whether the flattened rows need to be synchronized
// with the source snapshot after a projection or disclosure change.
func (t *Tree) ExpansionChanged(open Set) bool {
	if t.expansionDirty || open.Len() != len(t.syncedOpen) {
		return true
	}
	changed := false
	open.ForEach(func(key string) bool {
		if _, ok := t.syncedOpen[key]; !ok {
			changed = true
			return false
		}
		return true
	})
	return changed
}

// RememberOpen records the disclosure set for the current projection.
func (t *Tree) RememberOpen(open Set) {
	t.expansionDirty = false
	clear(t.syncedOpen)
	if open.Len() > 0 && t.syncedOpen == nil {
		t.syncedOpen = make(map[string]struct{}, open.Len())
	}
	open.ForEach(func(key string) bool {
		t.syncedOpen[key] = struct{}{}
		return true
	})
}
