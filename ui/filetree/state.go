package filetree

import (
	"cmp"
	"slices"
	"strings"
	"time"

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

// FileTreeAction names an intended host filesystem operation. The host owns
// execution and publishes authoritative nodes before acknowledging success.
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
	parent   FileTreeItem
	depth    int
	chain    []FileTreeItem
	Label    string
	sortName string
	children []FileTreeItem
}

type fileTreeStableItem struct {
	ref FileRef
	id  string
}

func fileTreeStableKey(item FileTreeItem) fileTreeStableItem {
	return fileTreeStableItem{fileTreeSource(item.Ref), item.ID}
}

func fileTreeSource(ref FileRef) FileRef {
	ref.Path = ""
	return ref
}

type fileTreeModel struct {
	ref             FileRef
	rootsInput      []*FileNode
	dirty           bool
	index           map[FileTreeItem]*FileNode
	parent          map[FileTreeItem]FileTreeItem
	order           []FileTreeItem
	folded          map[FileTreeItem]string
	searchText      map[*FileNode]string
	unique          map[fileTreeStableItem]FileTreeItem
	Rows            map[FileTreeItem]fileTreeRow
	aliases         map[FileTreeItem]FileTreeItem
	Roots           []FileTreeItem
	dockedRoots     []FileTreeItem
	query           string
	compact         bool
	sort            FileTreeSort
	hideIgnored     bool
	hideDotFiles    bool
	projectionDirty bool
	Outline         ui.OutlineState[FileTreeItem]
	Chosen          ui.Selection[FileTreeItem]
	cursor          int
	selected        string
	reveal          FileTreeItem
	restore         FileTreeItem
	lastActive      FileTreeItem
	followPending   FileTreeItem
	autoReveal      bool
	activeDir       FileTreeItem
	hover           FileTreeItem
	hoverDue        time.Time
	Edit            FileTreeItem
	editAction      FileTreeAction
	Name            string
	errorText       string
	focusEdit       bool
	pending         *FileTreeActionRequest
}

// Item returns a node's original source, stable ID and literal path. A zero node
// Ref inherits the tree source; no filesystem normalization is performed.
func (s *FileTreeState) Item(n *FileNode) FileTreeItem {
	return fileNodeItem(n, s.Ref)
}

func fileNodeItem(n *FileNode, source FileRef) FileTreeItem {
	ref := n.Ref
	if ref == (FileRef{}) {
		ref = source
	}
	ref.Path = n.Path
	return FileTreeItem{Ref: ref, ID: n.ID}
}

func (s *FileTreeState) model() *fileTreeModel {
	if s.view == nil || s.view.ref != s.Ref {
		if s.view != nil && s.Selected == s.view.selected && fileTreeSource(s.Ref) != fileTreeSource(s.view.ref) {
			s.Selected = ""
		}
		s.view = &fileTreeModel{ref: s.Ref, dirty: true, cursor: -1}
	}
	return s.view
}

// Invalidate notifies the tree after a host changes names, status, permissions or
// children in place. Replace and Apply do this themselves. No per-frame deep
// content hashing or unbounded query cache is needed.
func (s *FileTreeState) Invalidate() {
	s.reconcileReads()
	s.model().dirty = true
}

// Replace publishes a host snapshot, retaining expansion and loaded subtrees
// for the same source, ID and literal path. A complete directory supersedes its
// pending read; unloaded/partial nodes retain pending attempts. This does not
// complete any write operation.
func (s *FileTreeState) Replace(nodes []*FileNode) {
	// A reused explicit root can have cached descendants that inherited
	// the previous tree source. Start with the new snapshot on a switch.
	if s.view == nil || fileTreeSource(s.view.ref) == fileTreeSource(s.Ref) {
		retainFileNodes(s.Nodes, nodes, s.Ref)
	}
	s.Nodes = nodes
	s.Invalidate()
}

func (s *FileTreeState) prepare(compact bool) *fileTreeModel {
	m := s.model()
	changed := m.dirty || !slices.Equal(m.rootsInput, s.Nodes)
	query := strings.ToLower(strings.TrimSpace(s.Query))
	if !changed && !m.projectionDirty && m.query == query && m.compact == compact {
		return m
	}
	previous := m.current()
	if changed {
		s.reconcileReads()
		oldUnique := m.unique
		m.index, m.parent = map[FileTreeItem]*FileNode{}, map[FileTreeItem]FileTreeItem{}
		m.folded, m.searchText = map[FileTreeItem]string{}, map[*FileNode]string{}
		m.unique = map[fileTreeStableItem]FileTreeItem{}
		clear(m.order)
		m.order = m.order[:0]
		var visit func([]*FileNode, FileTreeItem)
		visit = func(nodes []*FileNode, parent FileTreeItem) {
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
				m.index[key], m.parent[key] = n, parent
				stable := fileTreeStableKey(key)
				if _, exists := m.unique[stable]; exists {
					m.unique[stable] = FileTreeItem{}
				} else {
					m.unique[stable] = key
				}
				m.folded[key] = strings.ToLower(n.Name)
				m.searchText[n] = strings.ToLower(n.Name + " " + n.Path)
				m.order = append(m.order, key)
				visit(n.Children, key)
			}
		}
		visit(s.Nodes, FileTreeItem{})
		clear(m.rootsInput)
		m.rootsInput = append(m.rootsInput[:0], s.Nodes...)
		follow := func(key FileTreeItem) FileTreeItem {
			if m.index[key] != nil {
				return key
			}
			stable := fileTreeStableKey(key)
			if oldUnique[stable] != key {
				return FileTreeItem{}
			}
			return m.unique[stable]
		}
		for key := range m.Chosen.All() {
			if m.index[key] == nil {
				m.Chosen.Remove(key)
				if next := follow(key); next != (FileTreeItem{}) {
					m.Chosen.Add(next)
				}
			}
		}
		if previous != (FileTreeItem{}) {
			if next := follow(previous); next != (FileTreeItem{}) {
				previous = next
			} else if s.Selected == m.selected && m.reveal == (FileTreeItem{}) {
				// Pruning Chosen before Outline builds prevents the native
				// list from following its removed key in multiple mode.
				// Do not leave its numeric cursor on an unrelated row.
				m.cursor = -1
				s.Selected, m.selected = "", ""
			}
		}
	}
	m.query, m.compact, m.dirty, m.projectionDirty = query, compact, false, false
	m.Rows, m.aliases = map[FileTreeItem]fileTreeRow{}, map[FileTreeItem]FileTreeItem{}
	matches := m.matches(s.Nodes, query)
	var project func([]*FileNode, FileTreeItem, int) []FileTreeItem
	project = func(nodes []*FileNode, parent FileTreeItem, depth int) []FileTreeItem {
		out := make([]FileTreeItem, 0, len(nodes))
		for _, first := range nodes {
			if m.excluded(first) {
				continue
			}
			if query != "" && !matches[first] {
				continue
			}
			n := first
			chain, names := []FileTreeItem{s.Item(n)}, []string{n.Name}
			for compact && query == "" && n.Directory && n.Loaded && !n.Partial && !n.Loading && n.Error == "" && n.Status == "" && !n.ReadOnly && !n.Modified && !n.ContainsChanges && !n.Ignored && n.LinkTarget == "" && len(n.Children) == 1 && n.Children[0].Directory && !m.excluded(n.Children[0]) && n.Ref == n.Children[0].Ref {
				n = n.Children[0]
				chain, names = append(chain, s.Item(n)), append(names, n.Name)
			}
			key := s.Item(n)
			row := fileTreeRow{parent: parent, depth: depth, chain: chain, Label: strings.Join(names, " / "), sortName: m.folded[s.Item(first)]}
			if n.Directory {
				row.children = project(n.Children, key, depth+1)
				if len(row.children) == 0 {
					if !n.Loaded || n.Partial || n.Loading || n.Error != "" {
						row.children = []FileTreeItem{}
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
			slices.SortStableFunc(out, func(a, b FileTreeItem) int {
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
	m.Roots = project(s.Nodes, FileTreeItem{}, 0)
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
	if previous != (FileTreeItem{}) && s.Selected == m.selected && m.reveal == (FileTreeItem{}) {
		if alias, ok := m.aliases[previous]; ok {
			visible := alias
			for p := m.Rows[alias].parent; p != (FileTreeItem{}); p = m.Rows[p].parent {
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
			m.cursor, m.restore = -1, FileTreeItem{}
			s.Selected, m.selected = "", ""
		}
	}
	return m
}

// Reveal opens loaded ancestors and scrolls to the original item on the next
// build. It does not search or fetch an unloaded filesystem. The host can load
// the missing chain and call Reveal again.
func (s *FileTreeState) Reveal(item FileTreeItem) bool {
	m := s.prepare(s.model().compact)
	if !m.revealable(item) {
		return false
	}
	for p := m.parent[item]; p != (FileTreeItem{}); p = m.parent[p] {
		m.index[p].Expanded = true
	}
	s.Query, s.Selected = "", item.ID
	m.reveal = item
	m.projectionDirty = true
	return true
}

func (m *fileTreeModel) revealable(item FileTreeItem) bool {
	if m.index[item] == nil {
		return false
	}
	for key := item; key != (FileTreeItem{}); key = m.parent[key] {
		if m.excluded(m.index[key]) {
			return false
		}
	}
	return true
}

// Selection returns a detached, source-ordered choice. Hidden filtered items
// remain selected, but permanently removed snapshot items are forgotten.
func (s *FileTreeState) Selection() []FileTreeItem {
	m := s.prepare(s.model().compact)
	var items []FileTreeItem
	for _, key := range m.order {
		if m.Chosen.Has(key) {
			items = append(items, key)
		}
	}
	return items
}

// Edit starts a retained name draft for rename or creation. It does not modify
// host nodes. Selection changes never retarget this draft.
func (s *FileTreeState) Edit(item FileTreeItem, action FileTreeAction) bool {
	m := s.prepare(s.model().compact)
	n := m.index[item]
	if m.pending != nil || n == nil || n.ReadOnly || (action != FileTreeRename && action != FileTreeNewFile && action != FileTreeNewDirectory) || (action != FileTreeRename && !n.Directory) {
		return false
	}
	m.Edit, m.editAction, m.Name, m.errorText, m.focusEdit = item, action, "", "", true
	if action == FileTreeRename {
		m.Name = n.Name
	}
	return true
}

// CancelEdit leaves a pending operation intact; only an authoritative outcome
// can finish it. Otherwise it drops only this local name draft.
func (s *FileTreeState) CancelEdit() {
	m := s.model()
	if m.pending == nil {
		m.clearEdit()
		m.errorText = ""
	}
}

func (m *fileTreeModel) clearEdit() {
	m.Edit, m.editAction, m.Name, m.focusEdit = FileTreeItem{}, "", "", false
}

// Request freezes an operation for an indexed writable target and items. It
// rejects concurrent pending writes and returns detached item slices. It does
// not execute I/O; ResolveAction accepts only a matching authoritative receipt.
// Call after the tree has rendered its current snapshot on the owning UI thread.
func (s *FileTreeState) Request(action FileTreeAction, target FileTreeItem, items []FileTreeItem, name string) (FileTreeActionRequest, bool) {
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
	q := FileTreeActionRequest{Ref: s.Ref, Request: fileTreeAttempts.Add(1), Action: action, Target: target, Items: slices.Clone(items), Name: name}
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
	if detail == "" && p.Target == m.Edit && p.Action == m.editAction {
		m.clearEdit()
	}
	return true
}

// CanMove checks current source identity, target permissions, cycles and no-op
// destinations. It does not replace host authorization or execute the move.
// Call after rendering the current snapshot on the owning UI thread.
func (s *FileTreeState) CanMove(items []FileTreeItem, target FileTreeItem) bool {
	m := s.model()
	n := m.index[target]
	if n == nil || !n.Directory || n.ReadOnly || n.LinkTarget != "" || len(items) == 0 || m.pending != nil {
		return false
	}
	for _, item := range items {
		n := m.index[item]
		if n == nil || n.ReadOnly || fileTreeSource(item.Ref) != fileTreeSource(target.Ref) || m.parent[item] == target {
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

func (m *fileTreeModel) excluded(n *FileNode) bool {
	return m.hideIgnored && n.Ignored || m.hideDotFiles && strings.HasPrefix(n.Name, ".")
}

func (m *fileTreeModel) matches(nodes []*FileNode, query string) map[*FileNode]bool {
	if query == "" {
		return nil
	}
	matches := make(map[*FileNode]bool)
	var visit func(*FileNode) bool
	visit = func(n *FileNode) bool {
		if m.excluded(n) {
			return false
		}
		match := strings.Contains(m.searchText[n], query)
		for _, child := range n.Children {
			match = visit(child) || match
		}
		matches[n] = match
		return match
	}
	for _, n := range nodes {
		visit(n)
	}
	return matches
}

// CollapseAll closes loaded directories and returns the cursor to its root.
// The host's active document and unsent name draft remain unchanged.
func (s *FileTreeState) CollapseAll() {
	m := s.prepare(s.model().compact)
	key := m.current()
	for p := m.parent[key]; p != (FileTreeItem{}); p = m.parent[key] {
		key = p
	}
	for _, n := range m.index {
		n.Expanded = false
	}
	m.Outline.Open.Clear()
	m.Chosen.Clear()
	if key != (FileTreeItem{}) {
		m.Chosen.Add(key)
		s.Selected = key.ID
		m.reveal = key
	}
	m.selected = ""
	s.Query = ""
	m.projectionDirty = true
}

func (m *fileTreeModel) directory(key FileTreeItem) FileTreeItem {
	if n := m.index[key]; n != nil && n.Directory {
		return key
	}
	return m.parent[key]
}

func (m *fileTreeModel) inlineEdit() bool {
	if m.editAction != FileTreeRename {
		return false
	}
	row, exists := m.Rows[m.Edit]
	if !exists {
		return false
	}
	for p := row.parent; p != (FileTreeItem{}); p = m.Rows[p].parent {
		if !m.Outline.Open.Has(p) {
			return false
		}
	}
	return true
}

// NaturalCompareFiles compares names by digit-run magnitude without integer
// overflow. Non-digit bytes retain lexical order; equal runs keep stable order.
func NaturalCompareFiles(a, b string) int {
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] >= '0' && a[i] <= '9' && b[j] >= '0' && b[j] <= '9' {
			x, y := i, j
			for i < len(a) && a[i] >= '0' && a[i] <= '9' {
				i++
			}
			for j < len(b) && b[j] >= '0' && b[j] <= '9' {
				j++
			}
			left, right := strings.TrimLeft(a[x:i], "0"), strings.TrimLeft(b[y:j], "0")
			if n := cmp.Compare(len(left), len(right)); n != 0 {
				return n
			}
			if n := strings.Compare(left, right); n != 0 {
				return n
			}
			continue
		}
		if n := cmp.Compare(a[i], b[j]); n != 0 {
			return n
		}
		i++
		j++
		if i == len(a) || j == len(b) {
			return cmp.Compare(len(a)-i, len(b)-j)
		}
	}
	return cmp.Compare(len(a)-i, len(b)-j)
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
