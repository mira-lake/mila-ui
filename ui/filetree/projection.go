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

func describeNode(n *FileNode) filetreecore.Node[FileNode] {
	return filetreecore.Node[FileNode]{
		Name: n.Name, Path: n.Path, Children: n.Children, Expanded: &n.Expanded,
		Directory: n.Directory, Incomplete: !n.Loaded || n.Partial, Loading: n.Loading, Failed: n.Error != "",
		ReadOnly: n.ReadOnly, Ignored: n.Ignored, Linked: n.LinkTarget != "",
		Marked:            n.Status != "" || n.Modified || n.ContainsChanges,
		SingleSourceChild: len(n.Children) == 1 && n.Children[0] != nil && n.Ref == n.Children[0].Ref,
	}
}

func (s *State) rebuildIndex(m *fileTreeModel, previous Item) Item {
	s.reconcileReads()
	next := m.Reindex(s.Nodes, func(n *FileNode) {
		if n.ID == "" {
			panic("mila: FileTree needs a stable nonempty node ID")
		}
		if n.Loading && n.Request != 0 && s.reads[n.Request].Request == 0 {
			// A previously detached snapshot can carry an obsolete token.
			n.Request, n.Loading = 0, false
		}
	}, &m.Chosen, previous)
	clear(m.rootsInput)
	m.rootsInput = append(m.rootsInput[:0], s.Nodes...)
	if next != (Item{}) {
		return next
	}
	if previous != (Item{}) && s.Selected == m.selected && m.reveal == (Item{}) {
		// Prevent the native list from following the old numeric cursor.
		m.cursor = -1
		s.Selected, m.selected = "", ""
	}
	return previous
}

func (s *State) projectRows(m *fileTreeModel, query string, compact bool) {
	var match func(string) bool
	if query != "" {
		match = m.compiledQuery.MatchAll
	}
	m.Project(s.Nodes, filetreecore.Options{
		Compact: compact, SortByName: m.sort == FileTreeSortName,
		HideIgnored: m.hideIgnored, HideDotFiles: m.hideDotFiles,
	}, match, &m.Chosen, &m.Outline.Open)
	m.Outline.Generation++
	clear(m.dockedRoots)
	m.dockedRoots = m.dockedRoots[:0]
}

func (s *State) restoreSelection(m *fileTreeModel, previous Item) {
	if previous == (Item{}) || s.Selected != m.selected || m.reveal != (Item{}) {
		return
	}
	m.restore = m.Restore(previous, &m.Chosen, &m.Outline.Open)
	if m.restore != previous {
		s.Selected, m.selected = m.restore.ID, m.restore.ID
	}
	if m.restore == (Item{}) {
		// A filtered cursor can be outside the native multiple selection.
		m.cursor = -1
	}
}
