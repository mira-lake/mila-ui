package mila

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

// FileTreeItem freezes a host ID and its original source/path, independently of
// translated names and compact folder labels. IDs must be stable within a source.
type FileTreeItem struct {
	Ref FileRef
	ID  string
}

// FileTreeStatusTone is supplied by the host, independently of the status text.
type FileTreeStatusTone uint8

const (
	FileTreeStatusNormal FileTreeStatusTone = iota
	FileTreeStatusSuccess
	FileTreeStatusWarning
	FileTreeStatusDanger
)

type FileTreeAction string

const (
	FileTreeNewFile      FileTreeAction = "new-file"
	FileTreeNewDirectory FileTreeAction = "new-directory"
	FileTreeRename       FileTreeAction = "rename"
	FileTreeDelete       FileTreeAction = "delete"
	FileTreeMove         FileTreeAction = "move"
)

// FileTreeActionRequest is an intent, not a filesystem result. Target is the
// original object, or destination directory for creation/moving. Items are the
// original, top-level selected objects. The host publishes its authoritative
// nodes before resolving success; unknown outcomes remain pending.
type FileTreeActionRequest struct {
	Ref     FileRef
	Request uint64
	Action  FileTreeAction
	Target  FileTreeItem
	Items   []FileTreeItem
	Name    string
}

type fileTreeRow struct {
	item     FileTreeItem
	chain    []FileTreeItem
	label    string
	children []FileTreeItem
}

type fileTreeModel struct {
	ref        FileRef
	rootsInput []*FileNode
	dirty      bool
	index      map[FileTreeItem]*FileNode
	parent     map[FileTreeItem]FileTreeItem
	order      []FileTreeItem
	rows       map[FileTreeItem]fileTreeRow
	aliases    map[FileTreeItem]FileTreeItem
	roots      []FileTreeItem
	query      string
	compact    bool
	outline    ui.OutlineState[FileTreeItem]
	chosen     ui.Selection[FileTreeItem]
	cursor     int
	selected   string
	reveal     FileTreeItem
	restore    FileTreeItem
	menu       FileTreeItem
	menuOpen   bool
	edit       FileTreeItem
	editAction FileTreeAction
	name       string
	errorText  string
	focusEdit  bool
	pending    *FileTreeActionRequest
}

func (s *FileTreeState) item(n *FileNode) FileTreeItem {
	ref := n.Ref
	if ref == (FileRef{}) {
		ref = s.Ref
	}
	ref.Path = n.Path
	return FileTreeItem{Ref: ref, ID: n.ID}
}

func (s *FileTreeState) model() *fileTreeModel {
	if s.view == nil || s.view.ref != s.Ref {
		s.view = &fileTreeModel{ref: s.Ref, dirty: true, cursor: -1}
	}
	return s.view
}

// Invalidate notifies the tree after a host changes names, status, permissions or
// children in place. Replace and Apply do this themselves. No per-frame deep
// content hashing or unbounded query cache is needed.
func (s *FileTreeState) Invalidate() { s.model().dirty = true }

// Replace publishes a host snapshot, retaining expansion and loaded subtrees
// for the same ID and literal path. It does not complete any write operation.
func (s *FileTreeState) Replace(nodes []*FileNode) {
	fileRetainNodes(s.Nodes, nodes)
	s.Nodes = nodes
	s.Invalidate()
}

func (s *FileTreeState) prepare(compact bool) *fileTreeModel {
	m := s.model()
	changed := m.dirty || !slices.Equal(m.rootsInput, s.Nodes)
	query := strings.ToLower(strings.TrimSpace(s.Query))
	if !changed && m.query == query && m.compact == compact {
		return m
	}
	previous := m.current()
	if changed {
		m.index, m.parent = map[FileTreeItem]*FileNode{}, map[FileTreeItem]FileTreeItem{}
		m.order = m.order[:0]
		var visit func([]*FileNode, FileTreeItem)
		visit = func(nodes []*FileNode, parent FileTreeItem) {
			for _, n := range nodes {
				if n == nil {
					panic("mila: FileTree contains a nil node")
				}
				key := s.item(n)
				if n.ID == "" {
					panic("mila: FileTree needs a stable nonempty node ID")
				}
				if _, exists := m.index[key]; exists {
					panic("mila: FileTree contains a duplicate source, ID and path")
				}
				m.index[key], m.parent[key] = n, parent
				m.order = append(m.order, key)
				visit(n.Children, key)
			}
		}
		visit(s.Nodes, FileTreeItem{})
		m.rootsInput = append(m.rootsInput[:0], s.Nodes...)
		for key := range m.chosen.All() {
			if m.index[key] == nil {
				m.chosen.Remove(key)
			}
		}
	}
	m.query, m.compact, m.dirty = query, compact, false
	m.rows, m.aliases = map[FileTreeItem]fileTreeRow{}, map[FileTreeItem]FileTreeItem{}
	matches := fileTreeMatches(s.Nodes, query)
	var project func([]*FileNode) []FileTreeItem
	project = func(nodes []*FileNode) []FileTreeItem {
		out := make([]FileTreeItem, 0, len(nodes))
		for _, first := range nodes {
			if query != "" && !matches[first] {
				continue
			}
			n := first
			chain, names := []FileTreeItem{s.item(n)}, []string{n.Name}
			for compact && query == "" && n.Directory && n.Loaded && !n.Partial && !n.Loading && n.Error == "" && n.Status == "" && !n.ReadOnly && len(n.Children) == 1 && n.Children[0].Directory && n.Ref == n.Children[0].Ref {
				n = n.Children[0]
				chain, names = append(chain, s.item(n)), append(names, n.Name)
			}
			key := s.item(n)
			row := fileTreeRow{item: key, chain: chain, label: strings.Join(names, " / ")}
			if n.Directory {
				row.children = project(n.Children)
				if row.children == nil {
					row.children = []FileTreeItem{}
				}
			}
			m.rows[key] = row
			for _, member := range chain {
				m.aliases[member] = key
			}
			out = append(out, key)
		}
		return out
	}
	m.roots = project(s.Nodes)
	for key := range m.chosen.All() {
		if alias, ok := m.aliases[key]; ok && alias != key {
			m.chosen.Remove(key)
			m.chosen.Add(alias)
		}
	}
	if alias, ok := m.aliases[previous]; ok && alias != previous && s.Selected == m.selected && m.reveal == (FileTreeItem{}) {
		m.restore = alias
		s.Selected, m.selected = alias.ID, alias.ID
	}
	m.outline.Open.Clear()
	for key, row := range m.rows {
		if query != "" || m.index[row.chain[0]].Expanded {
			m.outline.Open.Add(key)
		}
	}
	return m
}

// Reveal opens loaded ancestors and scrolls to the original item on the next
// build. It does not search or fetch an unloaded filesystem. The host can load
// the missing chain and call Reveal again.
func (s *FileTreeState) Reveal(item FileTreeItem) bool {
	m := s.prepare(false)
	if m.index[item] == nil {
		return false
	}
	for p := m.parent[item]; p != (FileTreeItem{}); p = m.parent[p] {
		m.index[p].Expanded = true
	}
	s.Query, s.Selected = "", item.ID
	m.reveal = item
	m.dirty = true
	return true
}

// Selection returns a detached, source-ordered choice. Hidden filtered items
// remain selected, but permanently removed snapshot items are forgotten.
func (s *FileTreeState) Selection() []FileTreeItem {
	m := s.model()
	var items []FileTreeItem
	for _, key := range m.order {
		if m.chosen.Has(key) {
			items = append(items, key)
		}
	}
	return items
}

// Edit starts a retained name draft for rename or creation. It does not modify
// host nodes. Selection changes never retarget this draft.
func (s *FileTreeState) Edit(item FileTreeItem, action FileTreeAction) bool {
	m := s.model()
	n := m.index[item]
	if m.pending != nil || n == nil || n.ReadOnly || (action != FileTreeRename && action != FileTreeNewFile && action != FileTreeNewDirectory) || (action != FileTreeRename && !n.Directory) {
		return false
	}
	m.edit, m.editAction, m.name, m.errorText, m.focusEdit = item, action, "", "", true
	if action == FileTreeRename {
		m.name = n.Name
	}
	return true
}

// CancelEdit leaves a pending operation intact; only an authoritative outcome
// can finish it. Otherwise it drops only this local name draft.
func (s *FileTreeState) CancelEdit() {
	m := s.model()
	if m.pending == nil {
		m.edit, m.name, m.errorText = FileTreeItem{}, "", ""
	}
}

func (s *FileTreeState) request(action FileTreeAction, target FileTreeItem, items []FileTreeItem, name string) (FileTreeActionRequest, bool) {
	m := s.model()
	n := m.index[target]
	if m.pending != nil || n == nil || n.ReadOnly {
		return FileTreeActionRequest{}, false
	}
	for _, item := range items {
		if node := m.index[item]; node == nil || node.ReadOnly {
			return FileTreeActionRequest{}, false
		}
	}
	s.serial++
	q := FileTreeActionRequest{Ref: s.Ref, Request: s.serial, Action: action, Target: target, Items: slices.Clone(items), Name: name}
	retained := q
	retained.Items = slices.Clone(q.Items)
	m.pending, m.errorText = &retained, ""
	return q, true
}

// ResolveAction consumes a confirmed host result. An empty detail means the
// authoritative snapshot has been published; failure retains the name draft.
// For an unknown result leave it pending and reconcile the same request.
func (s *FileTreeState) ResolveAction(q FileTreeActionRequest, detail string) bool {
	m := s.model()
	p := m.pending
	if p == nil || q.Ref != s.Ref || q.Request != p.Request || q.Action != p.Action || q.Target != p.Target || q.Name != p.Name || !slices.Equal(q.Items, p.Items) {
		return false
	}
	m.pending, m.errorText = nil, detail
	if detail == "" {
		m.edit, m.name = FileTreeItem{}, ""
	}
	return true
}

func (s *FileTreeState) canMove(items []FileTreeItem, target FileTreeItem) bool {
	m := s.model()
	n := m.index[target]
	if n == nil || !n.Directory || n.ReadOnly || len(items) == 0 || m.pending != nil {
		return false
	}
	for _, item := range items {
		n := m.index[item]
		from, to := item.Ref, target.Ref
		from.Path, to.Path = "", ""
		if n == nil || n.ReadOnly || from != to || m.parent[item] == target {
			return false
		}
		for key := target; key != (FileTreeItem{}); key = m.parent[key] {
			if key == item {
				return false
			}
		}
	}
	return true
}

func (m *fileTreeModel) topItems(items []FileTreeItem) []FileTreeItem {
	set := map[FileTreeItem]bool{}
	for _, key := range items {
		set[key] = true
	}
	var out []FileTreeItem
	for _, key := range items {
		covered := false
		for p := m.parent[key]; p != (FileTreeItem{}); p = m.parent[p] {
			covered = covered || set[p]
		}
		if !covered {
			out = append(out, key)
		}
	}
	return out
}
