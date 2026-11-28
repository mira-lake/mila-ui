package filetree

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

// Item freezes a host ID and its original source/path, independently of
// translated names and compact folder labels. IDs must be stable within a source.
type Item struct {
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
	Target  Item
	Items   []Item
	Name    string
}

type fileTreeRow struct {
	parent   Item
	depth    int
	chain    []Item
	Label    string
	sortName string
	children []Item
}

type fileTreeStableItem struct {
	ref FileRef
	id  string
}

func fileTreeStableKey(item Item) fileTreeStableItem {
	return fileTreeStableItem{fileTreeSource(item.Ref), item.ID}
}

func fileTreeSource(ref FileRef) FileRef {
	ref.Path = ""
	return ref
}

// Both positions refer to the source preorder. A root has parent -1.
type fileTreePosition struct {
	index  int
	parent int
}

type fileTreeModel struct {
	ref                     FileRef
	rootsInput              []*FileNode
	dirty                   bool
	index                   map[Item]*FileNode
	positions               map[Item]fileTreePosition
	order                   []Item
	folded                  map[Item]string
	searchText              map[*FileNode]string
	unique                  map[fileTreeStableItem]Item
	Rows                    map[Item]fileTreeRow
	aliases                 map[Item]Item
	Roots                   []Item
	dockedRoots             []Item
	query                   string
	compact                 bool
	sort                    FileTreeSort
	hideIgnored             bool
	hideDotFiles            bool
	projectionDirty         bool
	Outline                 *ui.OutlineState[Item]
	Chosen                  ui.Selection[Item]
	cursor                  int
	selected                string
	reveal                  Item
	restore                 Item
	lastActive              Item
	followPending           Item
	autoReveal              bool
	activeDir               Item
	hover                   Item
	hoverDue                time.Time
	Edit                    Item
	editAction              FileTreeAction
	Name                    string
	errorText               string
	focusEdit               bool
	pending                 *FileTreeActionRequest
	available               bool
	pool                    *handlepool.Pool
	resumeTop               Item
	editGen                 uint64
	visibleDraft            uint64
	scrolledDraft           uint64
	expansionDirty          bool
	syncedOpen              map[Item]struct{}
	drag                    *rowDragSource
	afterLayout, readyInput []func(*treeView)
}

// Item returns a node's original source, stable ID and literal path. A zero node
// Ref inherits the tree source; no filesystem normalization is performed.
func (s *State) Item(n *FileNode) Item {
	return fileNodeItem(n, s.observeRef())
}

func fileNodeItem(n *FileNode, source FileRef) Item {
	ref := n.Ref
	if ref == (FileRef{}) {
		ref = source
	}
	ref.Path = n.Path
	return Item{Ref: ref, ID: n.ID}
}

func (s *State) model() *fileTreeModel {
	ref := s.observeRef()
	if s.view == nil || s.view.ref != ref {
		if s.view != nil && s.Selected == s.view.selected && fileTreeSource(ref) != fileTreeSource(s.view.ref) {
			s.Selected = ""
		}
		s.view = &fileTreeModel{ref: ref, dirty: true, cursor: -1, Outline: &ui.OutlineState[Item]{}}
	}
	return s.view
}

func (s *State) invalidateView() {
	if s.view != nil {
		s.model().dirty = true
	}
}

func (s *State) prepare(compact bool) *fileTreeModel {
	m := s.model()
	changed := m.dirty || !slices.Equal(m.rootsInput, s.Nodes)
	query := strings.ToLower(strings.TrimSpace(s.Query))
	if !changed && !m.projectionDirty && m.query == query && m.compact == compact {
		return m
	}
	if m.drag != nil {
		// A pending native press refers to row positions in the old projection.
		m.drag.pressed = false
	}
	// Selection and other state queries can prepare several projections
	// before the native outline rebuilds with the remapped cursor.
	previous := m.projectedCursor()
	if changed {
		s.reconcileReads()
		oldUnique := m.unique
		m.index, m.positions = map[Item]*FileNode{}, map[Item]fileTreePosition{}
		m.folded, m.searchText = map[Item]string{}, map[*FileNode]string{}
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
				m.searchText[n] = strings.ToLower(n.Name + " " + n.Path)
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
	}
	m.query, m.compact, m.dirty, m.projectionDirty = query, compact, false, false
	m.Rows, m.aliases = map[Item]fileTreeRow{}, map[Item]Item{}
	matches := m.matches(s.Nodes, query)
	var project func([]*FileNode, Item, int) []Item
	project = func(nodes []*FileNode, parent Item, depth int) []Item {
		out := make([]Item, 0, len(nodes))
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
	return m
}

// Reveal opens loaded ancestors and scrolls to the original item on the next
// build. It does not search or fetch an unloaded filesystem. The host can load
// the missing chain and call Reveal again.
func (s *State) Reveal(item Item) bool {
	m := s.prepare(s.model().compact)
	if !m.revealable(item) {
		return false
	}
	for p := m.parent(item); p != (Item{}); p = m.parent(p) {
		m.index[p].Expanded = true
	}
	s.Query, s.Selected = "", item.ID
	m.reveal = item
	m.projectionDirty = true
	return true
}

func (m *fileTreeModel) revealable(item Item) bool {
	if m.index[item] == nil {
		return false
	}
	for key := item; key != (Item{}); key = m.parent(key) {
		if m.excluded(m.index[key]) {
			return false
		}
	}
	return true
}

// Selection returns a detached, source-ordered choice. Hidden filtered items
// remain selected, but permanently removed snapshot items are forgotten.
// An empty selection returns nil.
func (s *State) Selection() []Item {
	m := s.prepare(s.model().compact)
	count := m.Chosen.Len()
	if count == 0 {
		return nil
	}
	items := make([]Item, 0, count)
	if count > len(m.order)/2 {
		// With most items chosen, a single source-order pass avoids sorting.
		for _, key := range m.order {
			if m.Chosen.Has(key) {
				items = append(items, key)
			}
		}
	} else {
		indices := make([]int, 0, count)
		for key := range m.Chosen.All() {
			if pos, ok := m.positions[key]; ok {
				indices = append(indices, pos.index)
			}
		}
		slices.Sort(indices)
		for _, index := range indices {
			items = append(items, m.order[index])
		}
	}
	if len(items) == 0 {
		return nil
	}
	return items
}

// Edit starts a retained name draft for rename or creation. It does not modify
// host nodes. Selection changes never retarget this draft.
func (s *State) Edit(item Item, action FileTreeAction) bool {
	m := s.prepare(s.model().compact)
	n := m.index[item]
	if m.pending != nil || n == nil || n.ReadOnly || (action != FileTreeRename && action != FileTreeNewFile && action != FileTreeNewDirectory) || (action != FileTreeRename && !n.Directory) {
		return false
	}
	m.editGen++
	m.Edit, m.editAction, m.Name, m.errorText, m.focusEdit = item, action, "", "", true
	if action == FileTreeRename {
		m.Name = n.Name
	}
	return true
}

// CancelEdit leaves a pending operation intact; only an authoritative outcome
// can finish it. Otherwise it drops only this local name draft.
func (s *State) CancelEdit() {
	m := s.model()
	if m.pending == nil {
		m.clearEdit()
		m.errorText = ""
	}
}

func (m *fileTreeModel) clearEdit() {
	m.Edit, m.editAction, m.Name, m.focusEdit = Item{}, "", "", false
}

// Request freezes an operation for an indexed writable target and items. It
// rejects concurrent pending writes and returns detached item slices. It does
// not execute I/O; ResolveAction accepts only a matching authoritative receipt.
// Call after the tree has rendered its current snapshot on the owning UI thread.
func (s *State) Request(action FileTreeAction, target Item, items []Item, name string) (FileTreeActionRequest, bool) {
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
func (s *State) ResolveAction(q FileTreeActionRequest, detail string) bool {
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
func (s *State) CanMove(items []Item, target Item) bool {
	m := s.model()
	n := m.index[target]
	if n == nil || !n.Directory || n.ReadOnly || n.LinkTarget != "" || len(items) == 0 || m.pending != nil {
		return false
	}
	for _, item := range items {
		n := m.index[item]
		if n == nil || n.ReadOnly || fileTreeSource(item.Ref) != fileTreeSource(target.Ref) || m.parent(item) == target {
			return false
		}
		for key := target; key != (Item{}); key = m.parent(key) {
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
func (s *State) CollapseAll() {
	m := s.prepare(s.model().compact)
	key := m.projectedCursor()
	for p := m.parent(key); p != (Item{}); p = m.parent(p) {
		key = p
	}
	for _, n := range m.index {
		n.Expanded = false
	}
	m.Outline.Open.Clear()
	m.Chosen.Clear()
	if key != (Item{}) {
		m.Chosen.Add(key)
		s.Selected = key.ID
		m.reveal = key
	}
	m.selected = ""
	s.Query = ""
	m.projectionDirty = true
}

func (m *fileTreeModel) projectedCursor() Item {
	if m.restore != (Item{}) {
		return m.restore
	}
	return m.current()
}

func (m *fileTreeModel) parent(key Item) Item {
	pos, ok := m.positions[key]
	if !ok || pos.parent < 0 {
		return Item{}
	}
	return m.order[pos.parent]
}

func (m *fileTreeModel) directory(key Item) Item {
	if n := m.index[key]; n != nil && n.Directory {
		return key
	}
	return m.parent(key)
}

func (m *fileTreeModel) inlineEdit() bool {
	if m.editAction != FileTreeRename {
		return false
	}
	row, exists := m.Rows[m.Edit]
	if !exists {
		return false
	}
	for p := row.parent; p != (Item{}); p = m.Rows[p].parent {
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

func (m *fileTreeModel) topItems(items []Item) []Item {
	set := map[Item]bool{}
	for _, key := range items {
		set[key] = true
	}
	var out []Item
	for _, key := range items {
		covered := false
		for p := m.parent(key); p != (Item{}); p = m.parent(p) {
			if set[p] {
				covered = true
				break
			}
		}
		if !covered {
			out = append(out, key)
		}
	}
	return out
}
