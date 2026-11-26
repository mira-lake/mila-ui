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

// State retains one window's source, snapshot, selection and name draft.
// Mutate it on the owning UI thread; use Replace, Apply or Invalidate to publish
// snapshot changes before rendering FileTree again. Initial nodes take their
// default source from Ref on first use. To switch sources, set Ref and call
// Replace with that source's roots.
type State struct {
	Ref                  FileRef
	CWD, Query, Selected string
	Nodes                []*FileNode
	nodesSource          FileRef
	hasNodesSource       bool
	reads                map[uint64]FileTreeRead
	view                 *fileTreeModel
}

// An empty State has no nodes to bind yet. A populated one can have a zero Ref.
func (s *State) observeRef() FileRef {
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
	source := fileTreeSource(s.observeRef())
	// Even an explicitly sourced root can contain children that inherited
	// the previous default source.
	if s.hasNodesSource && s.nodesSource == source {
		retainFileNodes(s.Nodes, nodes, source)
	}
	s.Nodes = nodes
	s.nodesSource, s.hasNodesSource = source, len(nodes) != 0
	if s.view != nil {
		s.view.dragGen++
	}
	s.Invalidate()
}

func (s *State) retireMount() {
	if s != nil && s.view != nil {
		s.view.mounted = false
		s.view.dragGen++
	}
}

// Invalidate notifies the tree after a host changes names, status, permissions or
// children in place. Replace and Apply do this themselves. No per-frame deep
// content hashing or unbounded query cache is needed.
func (s *State) Invalidate() {
	s.observeRef()
	s.reconcileReads()
	s.invalidateView()
}

// Two independent trees can present the same source and literal paths.
// Attempt identifiers must distinguish their receipts as well as their retries.
var fileTreeAttempts atomic.Uint64

// Begin starts a directory read attempt and freezes its source, ID and path.
// Call on the owning UI thread; Apply rejects canceled or superseded attempts.
// A nil, detached or non-directory node returns a zero attempt.
func (s *State) Begin(n *FileNode) FileTreeRead {
	if n == nil || !n.Directory || findFileNode(s.Nodes, func(node *FileNode) bool { return node == n }) == nil {
		return FileTreeRead{}
	}
	return s.beginRead(n)
}

func (s *State) beginRead(n *FileNode) FileTreeRead {
	if s.reads == nil {
		s.reads = make(map[uint64]FileTreeRead)
	}
	delete(s.reads, n.Request)
	n.Request, n.Loading = fileTreeAttempts.Add(1), true
	read := FileTreeRead{Ref: s.Ref, Node: n.ID, Request: n.Request, Item: s.Item(n)}
	s.reads[read.Request] = read
	s.invalidateView()
	return read
}

func findFileNode(nodes []*FileNode, match func(*FileNode) bool) *FileNode {
	for _, n := range nodes {
		if match(n) {
			return n
		}
		if child := findFileNode(n.Children, match); child != nil {
			return child
		}
	}
	return nil
}

// Apply accepts only the original source, node, literal path and read attempt.
// A failed refresh retains its loaded children. Call on the owning UI thread.
func (s *State) Apply(t FileTreeRead, children []*FileNode, detail string) bool {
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
	q := FileSubscription{Ref: s.observeRef(), Active: visible && connected && !paused}
	if !q.Active {
		s.CancelReads()
	}
	if q.Active {
		q.CurrentPath = current
		var visit func([]*FileNode)
		visit = func(ns []*FileNode) {
			for _, n := range ns {
				if n.Directory && n.Expanded {
					q.Directories = append(q.Directories, n.Path)
					visit(n.Children)
				}
			}
		}
		visit(s.Nodes)
	}
	return q
}

// RetainFileNodes retains expansion and loaded subtrees by original source, ID
// and literal path. Complete next children (Loaded and not Partial) supersede
// that directory's pending read; unloaded or partial nodes retain it. Unloaded
// descendants keep their own reads. It updates next, not a distinct old snapshot.
func RetainFileNodes(old, next []*FileNode) {
	retainFileNodes(old, next, FileRef{})
}

func retainFileNodes(old, next []*FileNode, source FileRef) {
	previous := make(map[Item]*FileNode, len(old))
	for _, n := range old {
		key := fileNodeItem(n, source)
		if _, exists := previous[key]; !exists {
			previous[key] = n
		}
	}
	for _, n := range next {
		if p := previous[fileNodeItem(n, source)]; p != nil && p.Directory == n.Directory {
			n.Expanded = p.Expanded
			if !n.Loaded || n.Partial {
				n.Request, n.Loading = p.Request, p.Loading
			} else {
				// Complete host children supersede any earlier read of this
				// directory. Unread descendants retain their own attempts below.
				n.Request, n.Loading = 0, false
			}
			if !n.Loaded {
				n.Children = p.Children
				n.Loaded = p.Loaded
				n.Partial = p.Partial
			} else {
				retainFileNodes(p.Children, n.Children, source)
			}
		}
	}
}

func (s *State) reconcileReads() {
	if len(s.reads) == 0 {
		return
	}
	live := make(map[uint64]FileTreeRead, len(s.reads))
	var visit func([]*FileNode)
	visit = func(nodes []*FileNode) {
		for _, n := range nodes {
			if read, ok := s.reads[n.Request]; ok && n.Loading {
				if n.Directory && read.Ref == s.Ref && read.Item == s.Item(n) {
					live[n.Request] = read
				} else {
					n.Request, n.Loading = 0, false
				}
			}
			visit(n.Children)
		}
	}
	visit(s.Nodes)
	s.reads = live
}

// CancelReads rejects pending directory results but preserves loaded rows/expansion.
func (s *State) CancelReads() {
	var visit func([]*FileNode)
	visit = func(ns []*FileNode) {
		for _, n := range ns {
			n.Loading = false
			n.Request = 0
			visit(n.Children)
		}
	}
	visit(s.Nodes)
	clear(s.reads)
	s.Invalidate()
}
