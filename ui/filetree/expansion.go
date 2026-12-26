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

func (rt *treeRuntime) toggleDirectory(s *State, m *fileTreeModel, key string) {
	rt.setDirectoryOpen(s, m, key, !m.open.Has(key), false)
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
			if !ok || cn == nil || !cn.Directory || cr.Children == nil {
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
		for _, k := range targets {
			if read := rt.applyDirectoryOpen(s, m, k, open); read.Request != 0 {
				reads = append(reads, read)
			}
		}
		rt.dispatchReads(s, m, reads)
	}
	s.bumpRev()
}

// An initially expanded compact head can expose an unopened lazy terminal.
// Only handle this on first visibility. Locate must never initiate a read.
func (rt *treeRuntime) readCompactTerminals(s *State, m *fileTreeModel) {
	if !m.compact || m.query != "" || rt.o.Read == nil || !rt.canActFor(s, m) {
		return
	}
	var reads []FileTreeRead
	m.Visible(&m.open, func(key string) bool {
		if m.open.Has(key) && len(m.Rows[key].Chain) > 1 {
			if r := rt.applyDirectoryOpen(s, m, key, true); r.Request != 0 {
				reads = append(reads, r)
			}
		}
		return true
	})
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
