package filetree

import (
	"sync/atomic"

	"github.com/egoist/mygo/ui"
)

// FileNode is a caller-owned file or directory snapshot. IDs are stable within
// a source; paths and status facts are supplied literally by the caller.
type FileNode struct {
	ID, Name, Path                       string
	Directory, Expanded, Loaded, Loading bool
	Error                                string
	Children                             []*FileNode
	// Ref optionally identifies a different source; Path remains literal host data.
	Ref FileRef
	// Partial distinguishes an incomplete directory from a complete empty one.
	Partial, ReadOnly   bool
	Status, StatusLabel string
	StatusTone          FileTreeStatusTone
	Icon                *ui.SVG
	// These are host facts, not inferred filesystem or Git results.
	Ignored, Modified, ContainsChanges bool
	LinkTarget                         string
	// Request records a read attempt started by State.Begin.
	Request uint64
}

// FileTreeRead captures the original directory and source; Apply retains on failure.
type FileTreeRead struct {
	Ref     FileRef
	Node    string
	Request uint64
	Item    Item
}

// FileSubscription describes the original source and expanded directories a host
// should observe. It does not perform I/O or transfer ownership of host state.
type FileSubscription struct {
	Ref         FileRef
	Directories []string
	CurrentPath string
	Active      bool
}

// State retains one window's source, snapshot, selection, runtime view flags,
// and name draft. Mutate it on the owning UI thread; use Replace, Apply,
// Invalidate, SetQuery, SetSelected, and the view-state setters to publish
// changes to mounted FileTree views. Initial nodes take their default source
// from Ref on first use. To switch sources, set Ref and call Replace with that
// source's roots. All methods are nil-safe and window-free safe. Snapshot
// nesting beyond 256 levels is pruned at depth 256.
type State struct {
	Ref                  FileRef
	CWD, Query, Selected string
	Nodes                []*FileNode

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
	reads          map[uint64]FileTreeRead
	view           *fileTreeModel
	rev            *ui.Signal[uint64]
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

// SelectedValue returns the current selected node ID and subscribes reactive
// readers to State updates. A nil receiver returns "".
func (s *State) SelectedValue() string {
	if s == nil {
		return ""
	}
	s.trackRev()
	return s.Selected
}

// SetSelected updates Selected and notifies mounted FileTree views when it changes.
func (s *State) SetSelected(id string) {
	if s == nil || s.Selected == id {
		return
	}
	s.Selected = id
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
	if s.autoReveal && item != (Item{}) {
		s.pendingAutoReveal = item
		s.Locate(item, false)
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
		s.Locate(s.active, false)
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
		s.view.drag = nil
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
	s.invalidateView()
	s.bumpRev()
}

// Two independent trees can present the same source and literal paths.
// Attempt identifiers must distinguish their receipts as well as their retries.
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

func (s *State) beginRead(n *FileNode) FileTreeRead {
	if s == nil || n == nil {
		return FileTreeRead{}
	}
	if s.reads == nil {
		s.reads = make(map[uint64]FileTreeRead)
	}
	delete(s.reads, n.Request)
	n.Request, n.Loading = fileTreeAttempts.Add(1), true
	read := FileTreeRead{Ref: s.Ref, Node: n.ID, Request: n.Request, Item: s.Item(n)}
	s.reads[read.Request] = read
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
	if original, ok := s.reads[t.Request]; !ok || original != t || t.Ref != s.Ref {
		return false
	}
	found := findFileNode(s.Nodes, func(n *FileNode) bool {
		return n.Directory && n.Request == t.Request && n.Loading && s.Item(n) == t.Item
	})
	if found == nil {
		return false
	}
	delete(s.reads, t.Request)
	found.Loading, found.Error = false, detail
	if detail == "" {
		retainFileNodes(found.Children, children, s.Ref)
		found.Children, found.Loaded, found.Partial = children, true, false
	}
	s.Invalidate()
	return true
}

// Subscription is invoked by host visibility/connection/expansion actions, never
// by rendering. False cancels reads only; execution and file drafts are untouched.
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
	live := make(map[uint64]FileTreeRead, len(s.reads))
	walkFileNodes(s.Nodes, fileChildren, func(n *FileNode) bool {
		if read, ok := s.reads[n.Request]; ok && n.Loading {
			if n.Directory && read.Ref == s.Ref && read.Item == s.Item(n) {
				live[n.Request] = read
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
