package filetree

import (
	"cmp"
	"fmt"
	"hash/fnv"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
)

var nextFileTreeModelID atomic.Uint64

// Item freezes a host ID and its original source/path, independently of
// translated names and compact folder labels. IDs must be stable within a source.
type Item struct {
	Ref FileRef
	ID  string
}

// String formats a compact, readable identifier for automation and diagnostics.
func (i Item) String() string {
	if i.ID != "" {
		return "ft:" + i.ID
	}
	if i.Ref.Root != "" {
		return "ft:" + i.Ref.Root + "/" + i.Ref.Path
	}
	return "ft:" + i.Ref.Path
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

type dirClickCandidate struct {
	key      Item
	mods     ui.Modifiers
	armed    bool
	released bool
	dragged  bool
}

type fileTreeModel struct {
	instanceID              uint64
	ref                     FileRef
	rootsInput              []*FileNode
	dirty                   bool
	index                   map[Item]*FileNode
	positions               map[Item]fileTreePosition
	order                   []Item
	folded                  map[Item]string
	unique                  map[fileTreeStableItem]Item
	Rows                    map[Item]fileTreeRow
	aliases                 map[Item]Item
	Roots                   []Item
	dockedRoots             []Item
	query                   string
	compiledQuery           searchmatch.Query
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
	scrollReveal            Item
	restore                 Item
	lastRevealSeq           uint64
	revealSweep             paintutil.RevealSweep
	revealSweepKey          Item
	revealSweepActive       Item
	lastActive              Item
	followPending           Item
	autoReveal              bool
	activeDir               Item
	hover                   Item
	hoverDue                time.Time
	hoverOverlayKey         Item
	hoverOverlayHovered     Item
	focusOverlayKey         Item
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
	enterSubmitted          bool
	dirPress                *dirClickCandidate
	dirRelease              *dirClickCandidate
	afterLayout, readyInput []func(*treeView)
}

func (m *fileTreeModel) modelID() string {
	if m.instanceID == 0 {
		m.instanceID = nextFileTreeModelID.Add(1)
	}
	return strconv.FormatUint(m.instanceID, 16)
}

func (m *fileTreeModel) partKey(part string) string {
	return "ft-" + m.modelID() + "-" + part
}

func fileTreeItemKey(prefix string, item Item) string {
	h := fnv.New64a()
	writeField := func(s string) {
		var buf [8]byte
		n := uint64(len(s))
		for i := range buf {
			buf[i] = byte(n >> (i * 8))
		}
		_, _ = h.Write(buf[:])
		_, _ = h.Write([]byte(s))
	}
	writeField(item.ID)
	writeField(item.Ref.Server)
	writeField(item.Ref.Session)
	writeField(item.Ref.Window)
	writeField(item.Ref.Root)
	writeField(item.Ref.Source)
	writeField(item.Ref.Path)
	return fmt.Sprintf("%s-%016x", prefix, h.Sum64())
}

func (m *fileTreeModel) clearPointerInput() {
	m.enterSubmitted = false
	m.dirPress = nil
	m.dirRelease = nil
}

func (m *fileTreeModel) clearRevealSweep() {
	m.revealSweep.Clear()
	m.revealSweepKey = Item{}
	m.revealSweepActive = Item{}
}

func (m *fileTreeModel) clearHoverTrailing() {
	m.hoverOverlayKey = Item{}
	m.hoverOverlayHovered = Item{}
	m.focusOverlayKey = Item{}
}

// IsDirectory reports whether item refers to a directory in the current
// snapshot. A nil receiver or unknown item returns false.
func (s *State) IsDirectory(item Item) bool {
	if s == nil || item == (Item{}) {
		return false
	}
	m := s.prepare(s.model().compact)
	n := m.index[item]
	return n != nil && n.Directory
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
	if action != FileTreeRename && action != FileTreeNewFile && action != FileTreeNewDirectory {
		return false
	}
	if !m.canRequest(action, item) {
		return false
	}
	m.editGen++
	m.Edit, m.editAction, m.Name, m.errorText, m.focusEdit = item, action, "", "", true
	if action == FileTreeRename {
		m.Name = m.index[item].Name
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

func (m *fileTreeModel) canRequest(action FileTreeAction, target Item) bool {
	n := m.index[target]
	if m.pending != nil || n == nil || n.ReadOnly {
		return false
	}
	return n.Directory || (action != FileTreeNewFile && action != FileTreeNewDirectory)
}

// Request freezes an operation for an indexed writable target and items. It
// rejects concurrent pending writes and returns detached item slices. It does
// not execute I/O; ResolveAction accepts only a matching authoritative receipt.
// Creation requires a directory target. Call on the owning UI thread.
func (s *State) Request(action FileTreeAction, target Item, items []Item, name string) (FileTreeActionRequest, bool) {
	m := s.prepare(s.model().compact)
	if !m.canRequest(action, target) {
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
// Call on the owning UI thread.
func (s *State) CanMove(items []Item, target Item) bool {
	m := s.prepare(s.model().compact)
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

func (m *fileTreeModel) matches(nodes []*FileNode, q searchmatch.Query) map[*FileNode]bool {
	if q.Empty() {
		return nil
	}
	matches := make(map[*FileNode]bool)
	var visit func(*FileNode) bool
	visit = func(n *FileNode) bool {
		if m.excluded(n) {
			return false
		}
		match := q.MatchAll(n.Name) || q.MatchAll(n.Path)
		for _, child := range n.Children {
			match = visit(child) || match
		}
		if match {
			matches[n] = true
		}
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
