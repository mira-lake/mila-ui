package filetree

import (
	"slices"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/filetreecore"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
)

func (s *State) prepare() *fileTreeModel {
	m := s.model()
	changed := m.dirty || !slices.Equal(m.rootsInput, s.Nodes)
	query := strings.TrimSpace(s.Query)
	if !changed && !m.projectionDirty &&
		m.query == query &&
		m.compact == s.compact &&
		m.sort == s.sort &&
		m.hideIgnored == s.hideIgnored &&
		m.hideDotFiles == s.hideDotFiles {
		return m
	}
	if m.drag != nil {
		// A pending native press refers to row positions in the old projection.
		m.drag.pressed = false
		m.drag.active = false
	}
	// Selection and other state queries can prepare several projections
	// before the native tree reconciles with the remapped cursor.
	leavingSearch := m.query != "" && query == ""
	initialCompact := !m.compact || m.query != "" || len(m.Nodes) == 0
	previous := m.projectedCursor()
	safeRoots, pruned := buildCycleGuard(s.Nodes)
	m.prunedChildren = pruned
	defer func() { m.prunedChildren = nil }()
	if changed {
		previous = s.rebuildIndex(m, previous, safeRoots)
	}
	m.query = query
	m.compact = s.compact
	m.sort = s.sort
	m.hideIgnored = s.hideIgnored
	m.hideDotFiles = s.hideDotFiles
	m.dirty = false
	m.projectionDirty = false
	m.compiledQuery = searchmatch.Compile(query, searchmatch.ModeSubstring)
	s.projectRows(m, query, safeRoots)
	// Capture expanded heads before Locate can open their ancestors. Only
	// the first unfiltered compact projection of a populated tree qualifies.
	if !m.compact || query != "" || len(m.Nodes) == 0 || (leavingSearch && m.reveal != (Item{})) {
		m.initialCompact = nil
	} else if initialCompact && m.open.Len() != 0 {
		m.Visible(&m.open, func(key string) bool {
			if m.open.Has(key) && len(m.Rows[key].Chain) > 1 {
				m.initialCompact = append(m.initialCompact, key)
			}
			return true
		})
	}
	m.projectionRev++
	s.restoreSelection(m, previous)
	return m
}

// Key interns and returns the projection key for node.
func (m *fileTreeModel) Key(node any) string {
	n := node.(*FileNode)
	return m.keys.intern(fileNodeItem(n, m.ref))
}

// StableKey returns the rename-stable key corresponding to key.
func (m *fileTreeModel) StableKey(key string) string {
	return m.keys.stable(key)
}

// Describe projects node into its filetreecore descriptor.
func (m *fileTreeModel) Describe(node any) filetreecore.Node {
	n := node.(*FileNode)
	kids := m.childrenOf(n)
	return filetreecore.Node{
		Name: n.Name, Path: n.Path, Expanded: &n.Expanded,
		Directory: n.Directory, Incomplete: !n.Loaded || n.Partial, Loading: n.Loading, Failed: n.Error != "",
		ReadOnly: n.ReadOnly, Ignored: n.Ignored, Linked: n.LinkTarget != "",
		Marked:            n.Status != "" || n.Modified || n.ContainsChanges,
		SingleSourceChild: len(kids) == 1 && kids[0] != nil && fileTreeSource(fileNodeItem(n, m.ref).Ref) == fileTreeSource(fileNodeItem(kids[0], m.ref).Ref),
	}
}

func (m *fileTreeModel) childrenOf(n *FileNode) []*FileNode {
	if m.prunedChildren != nil {
		if ch, ok := m.prunedChildren[n]; ok {
			return ch
		}
	}
	return n.Children
}

// ChildCount returns the number of children under node after cycle pruning.
func (m *fileTreeModel) ChildCount(node any) int {
	return len(m.childrenOf(node.(*FileNode)))
}

// ChildAt returns the i-th child under node after cycle pruning.
func (m *fileTreeModel) ChildAt(node any, i int) any {
	ch := m.childrenOf(node.(*FileNode))[i]
	if ch == nil {
		return nil
	}
	return ch
}

func nodeSliceAt(nodes []*FileNode) func(int) any {
	return func(i int) any {
		if nodes[i] == nil {
			return nil
		}
		return nodes[i]
	}
}

func (s *State) rebuildIndex(m *fileTreeModel, previous string, safeRoots []*FileNode) string {
	next := m.Reindex(len(safeRoots), nodeSliceAt(safeRoots), func(raw any) {
		n := raw.(*FileNode)
		if n.ID == "" {
			panic("filetree: needs a stable nonempty node ID")
		}
		if n.Loading && n.Request != 0 && s.reads[n.Request].Request == 0 {
			// A previously detached snapshot can carry an obsolete token.
			n.Request, n.Loading = 0, false
		}
	}, &m.chosen, previous)
	m.captureStructure(s.Nodes, len(safeRoots))
	clear(m.rootsInput)
	m.rootsInput = append(m.rootsInput[:0], s.Nodes...)
	if len(m.keys.byKey) > 2*len(m.Nodes)+64 {
		editKey := m.editKey()
		m.keys.prune(func(k string) bool {
			return m.Nodes[k] != nil || m.chosen.Has(k) || m.open.Has(k) ||
				k == next || k == m.cursor || k == m.restoreKey ||
				k == m.scrollRevealKey || k == editKey || k == m.resumeTopKey
		})
	}
	if next != "" {
		return next
	}
	if previous != "" && !m.pendingSelect {
		m.cursor = ""
		s.Selected = ""
	}
	return previous
}

func (s *State) projectRows(m *fileTreeModel, query string, safeRoots []*FileNode) {
	var match func(string) bool
	if query != "" {
		q := m.compiledQuery
		match = func(text string) bool { return q.MatchAll(text) }
	}
	m.Project(len(safeRoots), nodeSliceAt(safeRoots), filetreecore.Options{
		Compact:      m.compact,
		SortByName:   m.sort == FileTreeSortName,
		HideIgnored:  m.hideIgnored,
		HideDotFiles: m.hideDotFiles,
	}, match, &m.chosen, &m.open)
}

func (s *State) restoreSelection(m *fileTreeModel, previous string) {
	if previous == "" || m.pendingSelect {
		return
	}
	m.restoreKey = m.Restore(previous, &m.chosen, &m.open)
	if m.restoreKey != previous {
		s.Selected = m.keys.item(m.restoreKey).ID
	}
	if m.restoreKey == "" {
		// A filtered cursor can be outside the native multiple selection.
		m.cursor = ""
	}
}

func (s *State) prepareView() (locatedKey string, didLocate bool, highlight bool) {
	m := s.prepare()

	locateItem := func(target Item) string {
		if target == (Item{}) {
			return ""
		}
		targetKey, ok := m.keys.lookup(target)
		if !ok || !m.Revealable(targetKey) {
			return ""
		}
		if m.query == "" && m.ExpandAncestors(targetKey) {
			m.structure = nil
			m.projectionDirty = true
			m = s.prepare()
		}
		if alias, visible := m.Aliases[targetKey]; visible {
			for p := m.Rows[alias].Parent; p != ""; p = m.Rows[p].Parent {
				m.open.Add(p)
			}
			m.scrollRevealKey = alias
			return alias
		}
		return ""
	}

	if s.locateSeq != 0 && s.locateSeq != m.lastLocateSeq {
		m.lastLocateSeq = s.locateSeq
		didLocate = true
		highlight = s.locateHighlight
		locatedKey = locateItem(s.locateTarget)
		if locatedKey != "" && s.pendingAutoReveal == s.locateTarget {
			s.pendingAutoReveal = Item{}
		}
		m.locateKey = locatedKey
		m.locateHighlight = highlight
		for _, v := range m.views {
			if v != nil {
				v.pendingLocateSeq = s.locateSeq
			}
		}
	} else if s.autoReveal && s.pendingAutoReveal != (Item{}) && s.pendingAutoReveal == s.active {
		if key := locateItem(s.pendingAutoReveal); key != "" {
			s.pendingAutoReveal = Item{}
			for _, v := range m.views {
				if v != nil {
					v.pendingScrollKey = key
				}
			}
		}
	}

	if activeKey, ok := m.keys.lookup(s.active); ok {
		dir := m.Directory(activeKey)
		if alias := m.Aliases[dir]; alias != "" {
			dir = alias
		}
		m.activeDir = dir
	} else {
		m.activeDir = ""
	}
	return locatedKey, didLocate, highlight
}

// Resolve without moving the native cursor until the view synchronizes.
func (m *fileTreeModel) resolveSelection(id string) (string, int) {
	if m.reveal == (Item{}) {
		return m.findVisible("", id)
	}
	key, ok := m.keys.lookup(m.reveal)
	if !ok {
		return "", -1
	}
	return m.findVisible(m.Aliases[key], "")
}

// findVisible stops at the first matching row without materializing the outline.
func (m *fileTreeModel) findVisible(key, id string) (string, int) {
	if key == "" && id == "" {
		return "", -1
	}
	var found string
	i := 0
	m.Visible(&m.open, func(k string) bool {
		if k == key || id != "" && m.keys.item(k).ID == id {
			found = k
			return false
		}
		i++
		return true
	})
	if found == "" {
		return "", -1
	}
	return found, i
}

// flatKeys returns the visible row key sequence matching ui.TreeBase's flattened order.
func (m *fileTreeModel) flatKeys() []string {
	var out []string
	m.Visible(&m.open, func(k string) bool {
		out = append(out, k)
		return true
	})
	return out
}

// flatRowList implements filetreecore.Outline over a flattened string key slice.
type flatRowList []string

// Rows returns the number of visible rows in the projection.
func (f flatRowList) Rows() int { return len(f) }

// Item returns the key at the requested row.
func (f flatRowList) Item(i int) string { return f[i] }
