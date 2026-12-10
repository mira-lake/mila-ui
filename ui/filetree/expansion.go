package filetree

func (v *treeView) applyDirectoryOpen(key Item, open bool) FileTreeRead {
	if v.m.ApplyOpen(key, open) && v.o.Read != nil {
		return v.s.beginRead(v.m.Nodes[key])
	}
	return FileTreeRead{}
}

func (v *treeView) syncExpansion(docked bool) {
	m := v.m
	var reads []FileTreeRead
	for key := range m.Visible(&m.Outline.Open) {
		if docked && key == m.Edit {
			continue
		}
		if read := v.applyDirectoryOpen(key, m.Outline.Open.Has(key)); read.Request != 0 {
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
	n := m.Nodes[key]
	if !ok || n == nil || !n.Directory || row.Children == nil {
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
		m.RememberOpen(&m.Outline.Open)
		if read := v.applyDirectoryOpen(key, open); read.Request != 0 && v.canAct() && s.reads[read.Request] == read {
			v.o.Read(read)
		}
	}
}
