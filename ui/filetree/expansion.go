package filetree

// Native keyboard, disclosure and drag-hover gestures all update Open. Only
// walk the flattened rows when that set or the host projection has changed.
func (m *fileTreeModel) expansionChanged() bool {
	if m.expansionDirty || m.Outline.Open.Len() != len(m.syncedOpen) {
		return true
	}
	for key := range m.Outline.Open.All() {
		if _, ok := m.syncedOpen[key]; !ok {
			return true
		}
	}
	return false
}

func (m *fileTreeModel) rememberOpen() {
	m.expansionDirty = false
	clear(m.syncedOpen)
	if m.Outline.Open.Len() > 0 && m.syncedOpen == nil {
		m.syncedOpen = make(map[Item]struct{}, m.Outline.Open.Len())
	}
	for key := range m.Outline.Open.All() {
		m.syncedOpen[key] = struct{}{}
	}
}

func (v *treeView) syncExpansion(docked bool) {
	m, s := v.m, v.s
	var reads []FileTreeRead
	for i := range m.Outline.Rows() {
		key := m.Outline.Item(i)
		if docked && key == m.Edit {
			continue
		}
		row, n := m.Rows[key], m.index[key]
		if n == nil || len(row.chain) == 0 {
			continue
		}
		first := m.index[row.chain[0]]
		if first == nil {
			continue
		}
		open := m.Outline.Open.Has(key)
		wasOpen := first.Expanded
		for _, member := range row.chain {
			if node := m.index[member]; node != nil {
				node.Expanded = open
			}
		}
		if open && !wasOpen && n.Directory && (!n.Loaded || n.Partial) && !n.Loading && v.o.Read != nil {
			reads = append(reads, s.beginRead(n))
		}
	}
	for _, read := range reads {
		if v.canAct() && s.reads[read.Request] == read {
			v.o.Read(read)
		}
	}
}
