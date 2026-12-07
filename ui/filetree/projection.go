package filetree

import (
	"slices"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
)

func (s *State) prepare(compact bool) *fileTreeModel {
	m := s.model()
	changed := m.dirty || !slices.Equal(m.rootsInput, s.Nodes)
	query := strings.TrimSpace(s.Query)
	if !changed && !m.projectionDirty && m.query == query && m.compact == compact {
		return m
	}
	if m.drag != nil {
		// A pending native press refers to row positions in the old projection.
		m.drag.pressed = false
		m.drag.active = false
	}
	// Selection and other state queries can prepare several projections
	// before the native outline rebuilds with the remapped cursor.
	previous := m.projectedCursor()
	if changed {
		previous = s.rebuildIndex(m, previous)
	}
	m.query, m.compact, m.dirty, m.projectionDirty = query, compact, false, false
	m.compiledQuery = searchmatch.Compile(query, searchmatch.ModeSubstring)
	s.projectRows(m, query, compact)
	s.restoreSelection(m, previous)
	return m
}

func (s *State) rebuildIndex(m *fileTreeModel, previous Item) Item {
	s.reconcileReads()
	oldUnique := m.unique
	m.index, m.positions = map[Item]*FileNode{}, map[Item]fileTreePosition{}
	m.folded = map[Item]string{}
	m.unique = map[fileTreeStableItem]Item{}
	clear(m.order)
	m.order = m.order[:0]
	var visit func([]*FileNode, int)
	visit = func(nodes []*FileNode, parent int) {
		for _, n := range nodes {
			if n == nil {
				panic("mila: FileTree contains a nil node")
			}
			key := s.Item(n)
			if n.ID == "" {
				panic("mila: FileTree needs a stable nonempty node ID")
			}
			if n.Loading && n.Request != 0 && s.reads[n.Request].Request == 0 {
				// A previously detached snapshot can carry an obsolete token.
				n.Request, n.Loading = 0, false
			}
			if _, exists := m.index[key]; exists {
				panic("mila: FileTree contains a duplicate source, ID and path")
			}
			index := len(m.order)
			m.index[key] = n
			m.positions[key] = fileTreePosition{index: index, parent: parent}
			stable := fileTreeStableKey(key)
			if _, exists := m.unique[stable]; exists {
				m.unique[stable] = Item{}
			} else {
				m.unique[stable] = key
			}
			m.folded[key] = strings.ToLower(n.Name)
			m.order = append(m.order, key)
			visit(n.Children, index)
		}
	}
	visit(s.Nodes, -1)
	clear(m.rootsInput)
	m.rootsInput = append(m.rootsInput[:0], s.Nodes...)
	follow := func(key Item) Item {
		if m.index[key] != nil {
			return key
		}
		stable := fileTreeStableKey(key)
		if oldUnique[stable] != key {
			return Item{}
		}
		return m.unique[stable]
	}
	for key := range m.Chosen.All() {
		if m.index[key] == nil {
			m.Chosen.Remove(key)
			if next := follow(key); next != (Item{}) {
				m.Chosen.Add(next)
			}
		}
	}
	if previous != (Item{}) {
		if next := follow(previous); next != (Item{}) {
			previous = next
		} else if s.Selected == m.selected && m.reveal == (Item{}) {
			// Pruning Chosen before Outline builds prevents the native
			// list from following its removed key in multiple mode.
			// Do not leave its numeric cursor on an unrelated row.
			m.cursor = -1
			s.Selected, m.selected = "", ""
		}
	}
	return previous
}

func (s *State) projectRows(m *fileTreeModel, query string, compact bool) {
	m.Rows, m.aliases = map[Item]fileTreeRow{}, map[Item]Item{}
	matches := m.matches(s.Nodes, m.compiledQuery)
	var project func([]*FileNode, Item, int) []Item
	project = func(nodes []*FileNode, parent Item, depth int) []Item {
		capacity := len(nodes)
		if query != "" {
			capacity = min(capacity, len(matches))
		}
		out := make([]Item, 0, capacity)
		for _, first := range nodes {
			if m.excluded(first) {
				continue
			}
			if query != "" && !matches[first] {
				continue
			}
			n := first
			chain, names := []Item{s.Item(n)}, []string{n.Name}
			for compact && query == "" && n.Directory && n.Loaded && !n.Partial && !n.Loading && n.Error == "" && n.Status == "" && !n.ReadOnly && !n.Modified && !n.ContainsChanges && !n.Ignored && n.LinkTarget == "" && len(n.Children) == 1 && n.Children[0].Directory && !m.excluded(n.Children[0]) && n.Ref == n.Children[0].Ref {
				n = n.Children[0]
				chain, names = append(chain, s.Item(n)), append(names, n.Name)
			}
			key := s.Item(n)
			if m.index[key] == nil || m.index[chain[0]] == nil {
				continue
			}
			row := fileTreeRow{parent: parent, depth: depth, chain: chain, Label: strings.Join(names, " / "), sortName: m.folded[s.Item(first)]}
			if n.Directory {
				row.children = project(n.Children, key, depth+1)
				if len(row.children) == 0 {
					if !n.Loaded || n.Partial || n.Loading || n.Error != "" {
						row.children = []Item{}
					} else {
						row.children = nil
					}
				}
			}
			m.Rows[key] = row
			for _, member := range chain {
				m.aliases[member] = key
			}
			out = append(out, key)
		}
		if m.sort == FileTreeSortName {
			slices.SortStableFunc(out, func(a, b Item) int {
				if m.index[a].Directory != m.index[b].Directory {
					if m.index[a].Directory {
						return -1
					}
					return 1
				}
				return NaturalCompareFiles(m.Rows[a].sortName, m.Rows[b].sortName)
			})
		}
		return out
	}
	m.Roots = project(s.Nodes, Item{}, 0)
	m.Outline.Generation++
	m.expansionDirty = true
	clear(m.syncedOpen)
	clear(m.dockedRoots)
	m.dockedRoots = m.dockedRoots[:0]
	for key := range m.Chosen.All() {
		if alias, ok := m.aliases[key]; ok && alias != key {
			m.Chosen.Remove(key)
			m.Chosen.Add(alias)
		}
	}
	m.Outline.Open.Clear()
	for key, row := range m.Rows {
		if query != "" || m.index[row.chain[0]].Expanded {
			m.Outline.Open.Add(key)
		}
	}
}

func (s *State) restoreSelection(m *fileTreeModel, previous Item) {
	if previous != (Item{}) && s.Selected == m.selected && m.reveal == (Item{}) {
		if alias, ok := m.aliases[previous]; ok {
			visible := alias
			for p := m.Rows[alias].parent; p != (Item{}); p = m.Rows[p].parent {
				if !m.Outline.Open.Has(p) {
					visible = p
				}
			}
			if visible != previous {
				if m.Chosen.Has(alias) {
					m.Chosen.Remove(alias)
					m.Chosen.Add(visible)
				}
				s.Selected, m.selected = visible.ID, visible.ID
			}
			// Native List searches a bounded range for a cursor's key.
			m.restore = visible
		} else {
			// A filtered cursor can be outside Chosen in multiple mode,
			// so native List may keep its number on an unrelated row.
			m.cursor, m.restore = -1, Item{}
			s.Selected, m.selected = "", ""
		}
	}
}
