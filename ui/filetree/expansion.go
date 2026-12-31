package filetree

func (rt *treeRuntime) applyDirectoryOpen(s *State, m *fileTreeModel, key string, open bool) FileTreeRead {
	if m == nil || s == nil {
		return FileTreeRead{}
	}
	m.structure = nil
	if m.ApplyOpen(key, open) && rt.o.Read != nil {
		return s.beginRead(m.node(key))
	}
	return FileTreeRead{}
}

func (rt *treeRuntime) syncExpansion(s *State, m *fileTreeModel) {
	if s == nil || m == nil || !rt.canActFor(s, m) {
		return
	}
	var reads []FileTreeRead
	m.Visible(&m.open, func(key string) bool {
		if read := rt.applyDirectoryOpen(s, m, key, m.open.Has(key)); read.Request != 0 {
			reads = append(reads, read)
		}
		return true
	})
	rt.dispatchReads(s, m, reads)
}

// A collapse at the bottom can move an unrelated row under the pointer.
// Only protect a completed pointer collapse, never a keyboard toggle.
func (rt *treeRuntime) clickDirectory(st *State, m *fileTreeModel, key string, all bool) {
	open := !m.open.Has(key)
	rt.setDirectoryOpen(st, m, key, open, all)
	if !open && !m.open.Has(key) {
		rt.collapsedRow = key
	}
}

func (rt *treeRuntime) setDirectoryOpen(s *State, m *fileTreeModel, key string, open, all bool) {
	if !rt.canActFor(s, m) {
		return
	}
	s.prepare()
	row, ok := m.Rows[key]
	n := m.node(key)
	if !ok || n == nil || !n.Directory || row.Children == nil {
		return
	}
	if m.editAction == FileTreeRename && m.editKey() == key {
		return
	}
	targets := []string{key}
	if all {
		// Iteratively collect all expandable descendants in preorder within the projected rows.
		stack := make([]string, 0, len(row.Children))
		for i := len(row.Children) - 1; i >= 0; i-- {
			stack = append(stack, row.Children[i])
		}
		for len(stack) > 0 {
			cur := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			cr, ok := m.Rows[cur]
			cn := m.node(cur)
			if !ok || cn == nil || !cn.Directory {
				continue
			}
			if cr.Children == nil {
				if open && m.compact && m.open.Has(cur) && len(cr.Chain) > 1 {
					targets = append(targets, cur)
				}
				continue
			}
			targets = append(targets, cur)
			for i := len(cr.Children) - 1; i >= 0; i-- {
				stack = append(stack, cr.Children[i])
			}
		}
	}
	for _, k := range targets {
		if open {
			m.open.Add(k)
		} else {
			m.open.Remove(k)
		}
	}
	if m.query == "" {
		m.RememberOpen(&m.open)
		var reads []FileTreeRead
		if open {
			for _, k := range targets {
				if read := rt.applyDirectoryOpen(s, m, k, true); read.Request != 0 {
					reads = append(reads, read)
				}
			}
			if m.compact && !all {
				reads = rt.applyExpandedCompactDescendants(s, m, key, reads)
			}
		} else {
			for _, k := range targets {
				rt.applyDirectoryOpen(s, m, k, false)
			}
		}
		rt.dispatchReads(s, m, reads)
	}
	s.bumpRev()
}

// applyExpandedCompactDescendants commits lazy reads for already-open compact
// terminal descendants revealed beneath root without walking closed or leaf entries.
func (rt *treeRuntime) applyExpandedCompactDescendants(s *State, m *fileTreeModel, root string, reads []FileTreeRead) []FileTreeRead {
	row, ok := m.Rows[root]
	if !ok || !m.open.Has(root) || m.open.Len() <= 1 {
		return reads
	}
	var stack []string
	for i := len(row.Children) - 1; i >= 0; i-- {
		child := row.Children[i]
		if m.open.Has(child) {
			stack = append(stack, child)
		}
	}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		cr, ok := m.Rows[cur]
		if !ok {
			continue
		}
		if len(cr.Chain) > 1 {
			if read := rt.applyDirectoryOpen(s, m, cur, true); read.Request != 0 {
				reads = append(reads, read)
			}
		}
		for i := len(cr.Children) - 1; i >= 0; i-- {
			child := cr.Children[i]
			if m.open.Has(child) {
				stack = append(stack, child)
			}
		}
	}
	return reads
}

// The first available reader consumes the shared projection's initial opens.
func (rt *treeRuntime) readCompactTerminals(s *State, m *fileTreeModel) {
	if len(m.initialCompact) == 0 || rt.o.Read == nil || !rt.canActFor(s, m) {
		return
	}
	var reads []FileTreeRead
	for _, key := range m.initialCompact {
		if m.open.Has(key) && len(m.Rows[key].Chain) > 1 && m.VisibleAncestor(key, &m.open) == key {
			if r := rt.applyDirectoryOpen(s, m, key, true); r.Request != 0 {
				reads = append(reads, r)
			}
		}
	}
	m.initialCompact = nil
	rt.dispatchReads(s, m, reads)
}

func (rt *treeRuntime) dispatchReads(s *State, m *fileTreeModel, reads []FileTreeRead) {
	for _, r := range reads {
		pending := s.reads[r.Request]
		if pending.FileTreeRead != r {
			continue
		}
		if rt.canActFor(s, m) {
			rt.o.Read(r)
			continue
		}
		// A previous callback revoked this view before delivery.
		delete(s.reads, r.Request)
		if n := pending.node; n.Request == r.Request {
			n.Loading, n.Request = false, 0
			s.invalidateView()
			s.bumpRev()
		}
	}
}
