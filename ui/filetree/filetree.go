package filetree

import (
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filetreecore"
)

// FileNode is a caller-owned file or directory snapshot. IDs are stable within
// a source; paths and status facts are supplied literally by the caller.
type FileNode struct {
	// ID uniquely identifies this node within its originating FileRef source.
	ID string
	// Name is the displayed file or directory name.
	Name string
	// Path is the literal host-supplied path for this node.
	Path string
	// Directory reports whether this node represents a folder rather than a file.
	Directory bool
	// Expanded records whether a directory node starts expanded.
	Expanded bool
	// Loaded reports that a directory's Children snapshot has been fetched.
	Loaded bool
	// Loading reports that a directory read is currently in flight.
	Loading bool
	// Error carries an inline failure message for a failed directory load.
	Error string
	// Children holds the directory's child nodes when Loaded is true.
	Children []*FileNode
	// Ref optionally identifies a different source; Path remains literal host data.
	Ref FileRef
	// Partial distinguishes an incomplete directory from a complete empty one.
	Partial bool
	// ReadOnly marks the node immutable so structural commands refuse mutations.
	ReadOnly bool
	// Status is optional short status text (for example a VCS letter or tag) shown on the row.
	Status string
	// StatusLabel provides the accessible description for Status.
	StatusLabel string
	// StatusTone selects the semantic emphasis tone for Status.
	StatusTone FileTreeStatusTone
	// Icon optionally overrides the default file or directory glyph.
	Icon *ui.SVG
	// Ignored marks a host-supplied ignored entry (not inferred from filesystem or Git).
	Ignored bool
	// Modified marks unsaved edits in a file.
	Modified bool
	// ContainsChanges marks a changed file or a directory with changed descendants.
	// For a saved file with pending changes, use Status to describe the change.
	ContainsChanges bool
	// LinkTarget optionally supplies the symbolic link target path for display.
	LinkTarget string
	// Request records a read attempt started by State.Begin.
	Request uint64
}

// FileTreeRead captures the original directory and source; Apply retains on failure.
type FileTreeRead struct {
	// Ref is State.Ref, identifying the originating tree source; the target directory path is in Item.Ref.Path.
	Ref FileRef
	// Node is the stable FileNode.ID of the directory being read.
	Node string
	// Request is the monotonic read attempt token matched by State.Apply.
	Request uint64
	// Item freezes the target directory's source Ref and stable ID.
	Item Item
}

// FileSubscription describes the original source and expanded directories a host
// should observe. It does not perform I/O or transfer ownership of host state.
type FileSubscription struct {
	// Ref identifies the subscribed file source origin.
	Ref FileRef
	// Directories lists the literal paths of currently expanded directories to watch.
	Directories []string
	// CurrentPath is the literal path of the active or focused directory context.
	CurrentPath string
	// Active reports whether the host is visible, connected, and not paused.
	Active bool
}

// State retains one window's source, snapshot, selection, runtime view flags,
// and name draft. Mutate it on the owning UI thread; use Replace, Apply,
// Invalidate, SetQuery, SetSelected, and the view-state setters to publish
// changes to mounted FileTree views. Initial nodes take their default source
// from Ref on first use. To switch sources, set Ref and call Replace with that
// source's roots. All methods are nil-safe and window-free safe. Snapshot
// nesting beyond 256 levels is pruned at depth 256.
type State struct {
	resultTarget
	// Ref is the default file source applied to root nodes without an explicit FileNode.Ref.
	Ref FileRef
	// CWD is the host-supplied current working directory path.
	CWD string
	// Query is the current search filter string; update mounted views with SetQuery.
	Query string
	// Selected is the cursor node ID. Use Selection for the chosen items in a multi-select tree.
	Selected string
	// Nodes holds the current root snapshot; publish replacements with Replace.
	Nodes []*FileNode

	active            Item
	autoReveal        bool
	pendingAutoReveal Item
	locateSeq         uint64
	locateTarget      Item
	locateHighlight   bool
	sort              FileTreeSort
	compact           bool
	hideIgnored       bool
	hideDotFiles      bool
	refreshing        bool

	nodesSource    FileRef
	hasNodesSource bool
	reads          map[uint64]pendingRead
	view           *fileTreeModel
	rev            *ui.Signal[uint64]
	nextModelID    uint64
}

func (s *State) ensureRev() *ui.Signal[uint64] {
	if s == nil {
		return nil
	}
	if s.rev == nil {
		s.rev = ui.NewSignal[uint64](0).OwnedWrite()
	}
	return s.rev
}

func (s *State) trackRev() {
	if r := s.ensureRev(); r != nil {
		_ = r.Get()
	}
}

func (s *State) bumpRev() {
	if r := s.ensureRev(); r != nil {
		r.Set(r.Peek() + 1)
	}
}

// QueryValue returns the current search query and subscribes reactive readers
// to State updates. A nil receiver returns "".
func (s *State) QueryValue() string {
	if s == nil {
		return ""
	}
	s.trackRev()
	return s.Query
}

// SetQuery updates Query and notifies mounted FileTree views when it changes.
func (s *State) SetQuery(q string) {
	if s == nil || s.Query == q {
		return
	}
	s.Query = q
	if s.view != nil {
		s.view.projectionDirty = true
	}
	s.bumpRev()
}

// SelectedValue returns the cursor node ID and subscribes reactive
// readers to State updates. A nil receiver returns "".
func (s *State) SelectedValue() string {
	if s == nil {
		return ""
	}
	s.trackRev()
	return s.Selected
}

// SetSelected selects the first visible match in display order. Use Reveal
// to disambiguate items with the same ID across sources.
func (s *State) SetSelected(id string) {
	if s == nil {
		return
	}
	m := s.model()
	m.hiddenSelection = ""
	if s.Selected == id && m.reveal == (Item{}) {
		if m.pendingSelect || (id == "" && m.chosen.Len() == 0 && m.projectedCursor() == "") {
			return
		}
		if id != "" && m.chosen.Len() == 1 {
			if key, _ := m.resolveSelection(id); key == m.projectedCursor() && m.chosen.Has(key) {
				return
			}
		}
	}
	s.Selected = id
	m.pendingSelect = true
	m.reveal = Item{}
	s.bumpRev()
}

// Active returns the host-indicated active document item and subscribes
// reactive readers to State updates. A nil receiver returns the zero Item.
func (s *State) Active() Item {
	if s == nil {
		return Item{}
	}
	s.trackRev()
	return s.active
}

// SetActive updates the host-indicated active document item. When AutoReveal
// is enabled and item is non-zero, it calls Locate(item, false) to expand
// loaded ancestors and scroll item into view while preserving Query and
// multi-selection.
func (s *State) SetActive(item Item) {
	if s == nil || s.active == item {
		return
	}
	s.active = item
	if m := s.view; m != nil && m.hiddenSelection != item.ID {
		m.hiddenSelection = ""
	}
	if s.autoReveal && item != (Item{}) {
		s.pendingAutoReveal = item
		s.locate(item, false)
		return
	}
	s.pendingAutoReveal = Item{}
	s.bumpRev()
}

// AutoReveal reports whether SetActive automatically locates newly activated
// items, subscribing reactive readers to State updates.
func (s *State) AutoReveal() bool {
	if s == nil {
		return false
	}
	s.trackRev()
	return s.autoReveal
}

// SetAutoReveal enables or disables automatic locate on SetActive. Turning it
// on while Active is non-zero locates the current active item immediately.
func (s *State) SetAutoReveal(on bool) {
	if s == nil || s.autoReveal == on {
		return
	}
	s.autoReveal = on
	if on && s.active != (Item{}) {
		s.pendingAutoReveal = s.active
		s.locate(s.active, false)
		return
	}
	s.pendingAutoReveal = Item{}
	s.bumpRev()
}

// Locate expands loaded collapsed ancestors and scrolls item into view on
// mounted FileTree views without clearing Query, changing multi-selection, or
// triggering remote directory reads. When highlight is true, mounted views play
// a one-shot soft reveal sweep over the located row unless suppressed by
// reduced motion, disabled state, or a hidden window.
func (s *State) Locate(item Item, highlight bool) {
	if s == nil {
		return
	}
	s.pendingAutoReveal = Item{}
	s.locate(item, highlight)
}

func (s *State) locate(item Item, highlight bool) {
	s.locateSeq++
	s.locateTarget = item
	s.locateHighlight = highlight && item != (Item{})
	s.bumpRev()
}

// LocateActive is shorthand for s.Locate(s.Active(), highlight).
func (s *State) LocateActive(highlight bool) {
	if s == nil {
		return
	}
	s.Locate(s.active, highlight)
}

// Sort returns the active projection sort order and subscribes reactive readers.
func (s *State) Sort() FileTreeSort {
	if s == nil {
		return FileTreeSortHost
	}
	s.trackRev()
	return s.sort
}

// SetSort updates the displayed projection sort order without mutating host
// node slices.
func (s *State) SetSort(order FileTreeSort) {
	if s == nil || s.sort == order {
		return
	}
	s.sort = order
	if s.view != nil {
		s.view.projectionDirty = true
	}
	s.bumpRev()
}

// Compact reports whether single-child directory chains are compacted into one
// displayed row, subscribing reactive readers.
func (s *State) Compact() bool {
	if s == nil {
		return false
	}
	s.trackRev()
	return s.compact
}

// SetCompact toggles compact single-child directory chain projection.
func (s *State) SetCompact(on bool) {
	if s == nil || s.compact == on {
		return
	}
	s.compact = on
	if s.view != nil {
		s.view.projectionDirty = true
	}
	s.bumpRev()
}

// HideIgnored reports whether ignored nodes are hidden from projection,
// subscribing reactive readers.
func (s *State) HideIgnored() bool {
	if s == nil {
		return false
	}
	s.trackRev()
	return s.hideIgnored
}

// SetHideIgnored toggles hiding nodes marked Ignored from projection.
func (s *State) SetHideIgnored(on bool) {
	if s == nil || s.hideIgnored == on {
		return
	}
	s.hideIgnored = on
	if s.view != nil {
		s.view.projectionDirty = true
	}
	s.bumpRev()
}

// HideDotFiles reports whether dot-prefixed entries are hidden from projection,
// subscribing reactive readers.
func (s *State) HideDotFiles() bool {
	if s == nil {
		return false
	}
	s.trackRev()
	return s.hideDotFiles
}

// SetHideDotFiles toggles hiding dot-prefixed entries from projection.
func (s *State) SetHideDotFiles(on bool) {
	if s == nil || s.hideDotFiles == on {
		return
	}
	s.hideDotFiles = on
	if s.view != nil {
		s.view.projectionDirty = true
	}
	s.bumpRev()
}

// Refreshing reports whether the host refresh action is currently busy,
// subscribing reactive readers.
func (s *State) Refreshing() bool {
	if s == nil {
		return false
	}
	s.trackRev()
	return s.refreshing
}

// SetRefreshing updates the refresh busy indicator on mounted FileTree headers.
func (s *State) SetRefreshing(on bool) {
	if s == nil || s.refreshing == on {
		return
	}
	s.refreshing = on
	s.bumpRev()
}

// An empty State has no nodes to bind yet. A populated one can have a zero Ref.
func (s *State) observeRef() FileRef {
	if s == nil {
		return FileRef{}
	}
	if !s.hasNodesSource && len(s.Nodes) != 0 {
		s.nodesSource = fileTreeSource(s.Ref)
		s.hasNodesSource = true
	}
	return s.Ref
}

// Replace publishes a host snapshot, retaining expansion and loaded subtrees
// for the same source, ID and literal path. A complete directory supersedes its
// pending read; unloaded/partial nodes retain pending attempts. This does not
// complete any write operation.
func (s *State) Replace(nodes []*FileNode) {
	if s == nil {
		return
	}
	source := fileTreeSource(s.observeRef())
	// Even an explicitly sourced root can contain children that inherited
	// the previous default source.
	if s.hasNodesSource && s.nodesSource == source {
		retainFileNodes(s.Nodes, nodes, source)
	}
	s.Nodes = nodes
	s.nodesSource, s.hasNodesSource = source, len(nodes) != 0
	if s.view != nil {
		s.view.clearDrag()
		s.view.clearPointerInput()
		s.view.clearHover()
	}
	s.Invalidate()
}

// Invalidate notifies the tree after a host changes names, status, permissions or
// children in place. Replace and Apply do this themselves. No per-frame deep
// content hashing or unbounded query cache is needed.
func (s *State) Invalidate() {
	if s == nil {
		return
	}
	s.observeRef()
	s.reconcileReads()
	if m := s.view; m != nil && (m.ref != s.Ref || !m.sameStructure(s.Nodes)) {
		s.invalidateView()
	}
	s.bumpRev()
}

// Two independent trees can present the same source and literal paths.
// Attempt identifiers must stay strictly monotonic across instances as well as retries.
var fileTreeAttempts atomic.Uint64

// Begin starts a directory read attempt and freezes its source, ID and path.
// Call on the owning UI thread; Apply rejects canceled or superseded attempts.
// A nil, detached or non-directory node returns a zero attempt.
func (s *State) Begin(n *FileNode) FileTreeRead {
	if s == nil || n == nil || !n.Directory || findFileNode(s.Nodes, func(node *FileNode) bool { return node == n }) == nil {
		return FileTreeRead{}
	}
	return s.beginRead(n)
}

type pendingRead struct {
	FileTreeRead
	node *FileNode
}

func (s *State) beginRead(n *FileNode) FileTreeRead {
	if s == nil || n == nil {
		return FileTreeRead{}
	}
	if s.reads == nil {
		s.reads = make(map[uint64]pendingRead)
	}
	delete(s.reads, n.Request)
	n.Request, n.Loading = fileTreeAttempts.Add(1), true
	read := FileTreeRead{Ref: s.Ref, Node: n.ID, Request: n.Request, Item: s.Item(n)}
	s.reads[read.Request] = pendingRead{read, n}
	s.invalidateView()
	s.bumpRev()
	return read
}

func fileChildren(n *FileNode) []*FileNode {
	if n == nil {
		return nil
	}
	return n.Children
}

func findFileNode(nodes []*FileNode, match func(*FileNode) bool) *FileNode {
	var found *FileNode
	walkFileNodes(nodes, fileChildren, func(n *FileNode) bool {
		if match(n) {
			found = n
			return false
		}
		return true
	})
	return found
}

// Apply accepts only the original source, node, literal path and read attempt.
// A failed refresh retains its loaded children. Call on the owning UI thread.
func (s *State) Apply(t FileTreeRead, children []*FileNode, detail string) bool {
	if s == nil {
		return false
	}
	original, ok := s.reads[t.Request]
	if !ok || original.FileTreeRead != t || t.Ref != s.Ref {
		return false
	}
	found := original.node
	if !found.Directory || found.Request != t.Request || !found.Loading || s.Item(found) != t.Item {
		return false
	}
	delete(s.reads, t.Request)
	found.Loading, found.Error = false, detail
	if detail == "" {
		retainFileNodes(found.Children, children, s.Ref)
		replaced := len(found.Children) > 0
		found.Children, found.Loaded, found.Partial = children, true, false
		// Rebind outstanding descendant reads when replacing existing children.
		if replaced {
			s.reconcileReads()
		}
	}
	s.invalidateView()
	s.bumpRev()
	return true
}

// Subscription cancels reads if the host is hidden, disconnected or paused.
// Call it on visibility, connection or expansion changes, outside rendering.
// Pending actions and drafts are untouched.
func (s *State) Subscription(visible, connected, paused bool, current string) FileSubscription {
	if s == nil {
		return FileSubscription{}
	}
	q := FileSubscription{Ref: s.observeRef(), Active: visible && connected && !paused}
	if !q.Active {
		s.CancelReads()
	}
	if q.Active {
		q.CurrentPath = current
		walkFileNodes(s.Nodes, func(n *FileNode) []*FileNode {
			if n.Directory && n.Expanded {
				return n.Children
			}
			return nil
		}, func(n *FileNode) bool {
			if n.Directory && n.Expanded {
				q.Directories = append(q.Directories, n.Path)
			}
			return true
		})
	}
	return q
}

// RetainFileNodes retains expansion and loaded subtrees by original source, ID
// and literal path. Complete next children (Loaded and not Partial) supersede
// that directory's pending read; unloaded or partial nodes retain it. Unloaded
// descendants keep their own reads. It updates next, not a distinct old snapshot,
// and bounds traversal to 256 nesting levels.
func RetainFileNodes(old, next []*FileNode) {
	retainFileNodes(old, next, FileRef{})
}

func (s *State) reconcileReads() {
	if s == nil || len(s.reads) == 0 {
		return
	}
	live := make(map[uint64]pendingRead, len(s.reads))
	walkFileNodes(s.Nodes, fileChildren, func(n *FileNode) bool {
		if read, ok := s.reads[n.Request]; ok && n.Loading {
			if n.Directory && read.Ref == s.Ref && read.Item == s.Item(n) {
				live[n.Request] = pendingRead{read.FileTreeRead, n}
			} else {
				n.Request, n.Loading = 0, false
			}
		}
		return true
	})
	s.reads = live
}

// CancelReads rejects pending directory results but preserves loaded rows/expansion.
func (s *State) CancelReads() {
	if s == nil {
		return
	}
	s.observeRef()
	// Snapshots can carry loading flags even without a local read attempt.
	changed := len(s.reads) != 0
	walkFileNodes(s.Nodes, fileChildren, func(n *FileNode) bool {
		if n.Loading || n.Request != 0 {
			n.Loading, n.Request = false, 0
			changed = true
		}
		return true
	})
	if changed {
		clear(s.reads)
		s.Invalidate()
	}
}

type resultTarget = filetreecore.SearchTarget
