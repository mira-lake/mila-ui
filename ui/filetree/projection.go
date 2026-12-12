package filetree

import (
	"slices"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/filetreecore"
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
	// before the native tree reconciles with the remapped cursor.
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

func (m *fileTreeModel) describeNode(n *FileNode) filetreecore.Node[FileNode] {
	kids := n.Children
	if m.prunedChildren != nil {
		if ch, ok := m.prunedChildren[n]; ok {
			kids = ch
		}
	}
	return filetreecore.Node[FileNode]{
		Name: n.Name, Path: n.Path, Children: kids, Expanded: &n.Expanded,
		Directory: n.Directory, Incomplete: !n.Loaded || n.Partial, Loading: n.Loading, Failed: n.Error != "",
		ReadOnly: n.ReadOnly, Ignored: n.Ignored, Linked: n.LinkTarget != "",
		Marked:            n.Status != "" || n.Modified || n.ContainsChanges,
		SingleSourceChild: len(kids) == 1 && kids[0] != nil && n.Ref == kids[0].Ref,
	}
}

func (s *State) rebuildIndex(m *fileTreeModel, previous Item) Item {
	s.reconcileReads()
	safeRoots, pruned := buildCycleGuard(s.Nodes)
	m.prunedChildren = pruned
	defer func() { m.prunedChildren = nil }()
	next := m.Reindex(safeRoots, func(n *FileNode) {
		if n.ID == "" {
			panic("mila: FileTree needs a stable nonempty node ID")
		}
		if n.Loading && n.Request != 0 && s.reads[n.Request].Request == 0 {
			// A previously detached snapshot can carry an obsolete token.
			n.Request, n.Loading = 0, false
		}
	}, &m.chosen, previous)
	clear(m.rootsInput)
	m.rootsInput = append(m.rootsInput[:0], s.Nodes...)
	if next != (Item{}) {
		return next
	}
	if previous != (Item{}) && s.Selected == m.selected && m.reveal == (Item{}) {
		m.cursor = Item{}
		s.Selected, m.selected = "", ""
	}
	return previous
}

func (s *State) projectRows(m *fileTreeModel, query string, compact bool) {
	safeRoots, pruned := buildCycleGuard(s.Nodes)
	m.prunedChildren = pruned
	defer func() { m.prunedChildren = nil }()
	var match func(string) bool
	if query != "" {
		match = m.compiledQuery.MatchAll
	}
	m.Project(safeRoots, filetreecore.Options{
		Compact: compact, SortByName: m.sort == FileTreeSortName,
		HideIgnored: m.hideIgnored, HideDotFiles: m.hideDotFiles,
	}, match, &m.chosen, &m.open)
}

func (s *State) restoreSelection(m *fileTreeModel, previous Item) {
	if previous == (Item{}) || s.Selected != m.selected || m.reveal != (Item{}) {
		return
	}
	m.restore = m.Restore(previous, &m.chosen, &m.open)
	if m.restore != previous {
		s.Selected, m.selected = m.restore.ID, m.restore.ID
	}
	if m.restore == (Item{}) {
		// A filtered cursor can be outside the native multiple selection.
		m.cursor = Item{}
	}
}

// flatItems returns the visible row sequence matching ui.TreeBase's flattened order.
func (m *fileTreeModel) flatItems() []Item {
	var out []Item
	for k := range m.Visible(&m.open) {
		out = append(out, k)
	}
	return out
}

// flatRowList implements filetreecore.RowList[Item] over a flattened slice.
type flatRowList []Item

// Rows returns the number of visible rows in the projection.
func (f flatRowList) Rows() int { return len(f) }

// Item returns the item at the requested row.
func (f flatRowList) Item(i int) Item { return f[i] }
