package filetree

import (
	"slices"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filetreecore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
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

type fileTreeRow = filetreecore.Row[Item]

func fileTreeStableKey(item Item) Item {
	item.Ref = fileTreeSource(item.Ref)
	return item
}

func fileTreeSource(ref FileRef) FileRef {
	return FileRef(filetreecore.Ref(ref).Origin())
}

type dirClickCandidate struct {
	key      Item
	mods     ui.Modifiers
	armed    bool
	released bool
	dragged  bool
}

type fileTreeModel struct {
	instanceID uint64
	ref        FileRef
	rootsInput []*FileNode
	dirty      bool
	filetreecore.Tree[Item, FileNode]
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
	return keyutil.HashKey(prefix+"-", item.ID, item.Ref.Server, item.Ref.Session, item.Ref.Window, item.Ref.Root, item.Ref.Source, item.Ref.Path)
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
	n := m.Nodes[item]
	return n != nil && n.Directory
}

// Item returns a node's original source, stable ID and literal path. A zero node
// Ref inherits the tree source; no filesystem normalization is performed.
func (s *State) Item(n *FileNode) Item {
	return fileNodeItem(n, s.observeRef())
}

func fileNodeItem(n *FileNode, source FileRef) Item {
	ref := filetreecore.Ref(n.Ref).At(filetreecore.Ref(source), n.Path)
	return Item{Ref: FileRef(ref), ID: n.ID}
}

func (s *State) model() *fileTreeModel {
	ref := s.observeRef()
	if s.view == nil || s.view.ref != ref {
		if s.view != nil && s.Selected == s.view.selected && fileTreeSource(ref) != fileTreeSource(s.view.ref) {
			s.Selected = ""
		}
		s.view = &fileTreeModel{
			ref: ref, dirty: true, cursor: -1, Outline: &ui.OutlineState[Item]{},
			Tree: filetreecore.New(func(n *FileNode) Item { return fileNodeItem(n, ref) }, fileTreeStableKey, describeNode),
		}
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
	if !m.Revealable(item) {
		return false
	}
	m.ExpandAncestors(item)
	s.Query, s.Selected = "", item.ID
	m.reveal = item
	m.projectionDirty = true
	return true
}

// Selection returns a detached, source-ordered choice. Hidden filtered items
// remain selected, but permanently removed snapshot items are forgotten.
// An empty selection returns nil.
func (s *State) Selection() []Item {
	m := s.prepare(s.model().compact)
	return m.Tree.Selection(&m.Chosen)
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
		m.Name = m.Nodes[item].Name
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
	n := m.Nodes[target]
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
		if node := m.Nodes[item]; node == nil || node.ReadOnly {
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
	return m.pending == nil && m.Tree.CanMove(items, target, func(a, b Item) bool {
		return fileTreeSource(a.Ref) == fileTreeSource(b.Ref)
	})
}

// CollapseAll closes loaded directories and returns the cursor to its root.
// The host's active document and unsent name draft remain unchanged.
func (s *State) CollapseAll() {
	m := s.prepare(s.model().compact)
	key := m.Tree.CollapseAll(m.projectedCursor())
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

func (m *fileTreeModel) inlineEdit() bool {
	return m.editAction == FileTreeRename && m.Edit != (Item{}) && m.VisibleAncestor(m.Edit, &m.Outline.Open) == m.Edit
}

// NaturalCompareFiles compares names by digit-run magnitude without integer
// overflow. Non-digit bytes retain lexical order; equal runs keep stable order.
func NaturalCompareFiles(a, b string) int { return filetreecore.NaturalCompare(a, b) }
