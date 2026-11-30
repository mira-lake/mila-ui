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

func (v *treeView) applyDirectoryOpen(row fileTreeRow, n *FileNode, open bool) FileTreeRead {
	if len(row.chain) == 0 {
		return FileTreeRead{}
	}
	first := v.m.index[row.chain[0]]
	if first == nil {
		return FileTreeRead{}
	}
	wasOpen := first.Expanded
	for _, member := range row.chain {
		if node := v.m.index[member]; node != nil {
			node.Expanded = open
		}
	}
	if open && !wasOpen && n.Directory && (!n.Loaded || n.Partial) && !n.Loading && v.o.Read != nil {
		return v.s.beginRead(n)
	}
	return FileTreeRead{}
}

func (v *treeView) syncExpansion(docked bool) {
	m := v.m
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
		if read := v.applyDirectoryOpen(row, n, m.Outline.Open.Has(key)); read.Request != 0 {
			reads = append(reads, read)
		}
	}
	for _, read := range reads {
		if v.canAct() && v.s.reads[read.Request] == read {
			v.o.Read(read)
		}
	}
}

func (v *treeView) toggleDirectory(key Item) {
	if !v.canAct() {
		return
	}
	m, s := v.m, v.s
	s.prepare(v.o.Compact)
	row, ok := m.Rows[key]
	n := m.index[key]
	if !ok || n == nil || !n.Directory || row.children == nil {
		return
	}
	if m.Edit == key && m.editAction == FileTreeRename {
		return
	}
	open := !m.Outline.Open.Has(key)
	if open {
		m.Outline.Open.Add(key)
	} else {
		m.Outline.Open.Remove(key)
	}
	if m.query == "" {
		m.rememberOpen()
		if read := v.applyDirectoryOpen(row, n, open); read.Request != 0 && v.canAct() && s.reads[read.Request] == read {
			v.o.Read(read)
		}
	}
}
