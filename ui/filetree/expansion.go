package filetree

import "github.com/egoist/mygo/ui"

func (rt *treeRuntime) applyDirectoryOpen(s *State, m *fileTreeModel, key Item, open bool) FileTreeRead {
	if m == nil || s == nil {
		return FileTreeRead{}
	}
	if m.ApplyOpen(key, open) && rt.o.Read != nil {
		return s.beginRead(m.Nodes[key])
	}
	return FileTreeRead{}
}

func (rt *treeRuntime) syncExpansion(s *State, m *fileTreeModel) {
	if s == nil || m == nil || !rt.canActFor(s, m) {
		return
	}
	var reads []FileTreeRead
	for key := range m.Visible(&m.open) {
		if read := rt.applyDirectoryOpen(s, m, key, m.open.Has(key)); read.Request != 0 {
			reads = append(reads, read)
		}
	}
	for _, read := range reads {
		if rt.canActFor(s, m) && s.reads[read.Request] == read {
			rt.o.Read(read)
		}
	}
}

func (rt *treeRuntime) toggleDirectory(s *State, m *fileTreeModel, key Item) {
	rt.setDirectoryOpen(s, m, key, !m.open.Has(key), false)
}

func (rt *treeRuntime) setDirectoryOpen(s *State, m *fileTreeModel, key Item, open, all bool) {
	if !rt.canActFor(s, m) {
		return
	}
	compact := ui.Untrack(rt.readCompact)
	s.prepare(compact)
	row, ok := m.Rows[key]
	n := m.Nodes[key]
	if !ok || n == nil || !n.Directory || row.Children == nil {
		return
	}
	if m.Edit == key && m.editAction == FileTreeRename {
		return
	}
	targets := []Item{key}
	if all {
		// Iteratively collect all expandable descendants in preorder within the projected rows.
		stack := make([]Item, 0, len(row.Children))
		for i := len(row.Children) - 1; i >= 0; i-- {
			stack = append(stack, row.Children[i])
		}
		for len(stack) > 0 {
			cur := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			cr, ok := m.Rows[cur]
			cn := m.Nodes[cur]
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
		for _, read := range reads {
			if rt.canActFor(s, m) && s.reads[read.Request] == read {
				rt.o.Read(read)
			}
		}
	}
	s.bumpRev()
}
