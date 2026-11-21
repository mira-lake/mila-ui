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
	// Request records a read attempt started by FileTreeState.Begin.
	Request uint64
}

// FileTreeRead captures the original directory and source; Apply retains on failure.
type FileTreeRead struct {
	Ref     FileRef
	Node    string
	Request uint64
	Item    FileTreeItem
}

// FileSubscription describes the original source and expanded directories a host
// should observe. It does not perform I/O or transfer ownership of host state.
type FileSubscription struct {
	Ref         FileRef
	Directories []string
	CurrentPath string
	Active      bool
}

// FileTreeState retains one window's source, snapshot, selection and name draft.
// Mutate it on the owning UI thread; use Replace, Apply or Invalidate to publish
// snapshot changes before rendering FileTree again.
type FileTreeState struct {
	Ref                  FileRef
	CWD, Query, Selected string
	Nodes                []*FileNode
	reads                map[uint64]FileTreeRead
	view                 *fileTreeModel
}

// Two independent trees can present the same source and literal paths.
// Attempt identifiers must distinguish their receipts as well as their retries.
var fileTreeAttempts atomic.Uint64

// Begin starts a directory read attempt and freezes its source, ID and path.
// Call on the owning UI thread; Apply rejects canceled or superseded attempts.
// A nil, detached or non-directory node returns a zero attempt.
func (s *FileTreeState) Begin(n *FileNode) FileTreeRead {
	if n == nil || !n.Directory || findFileNode(s.Nodes, func(node *FileNode) bool { return node == n }) == nil {
		return FileTreeRead{}
	}
	return s.beginRead(n)
}

func (s *FileTreeState) beginRead(n *FileNode) FileTreeRead {
	if s.reads == nil {
		s.reads = make(map[uint64]FileTreeRead)
	}
	delete(s.reads, n.Request)
	n.Request, n.Loading = fileTreeAttempts.Add(1), true
	read := FileTreeRead{Ref: s.Ref, Node: n.ID, Request: n.Request, Item: s.Item(n)}
	s.reads[read.Request] = read
	s.model().dirty = true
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
func (s *FileTreeState) Apply(t FileTreeRead, children []*FileNode, detail string) bool {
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
func (s *FileTreeState) Subscription(visible, connected, paused bool, current string) FileSubscription {
	q := FileSubscription{Ref: s.Ref, Active: visible && connected && !paused}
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
	previous := make(map[FileTreeItem]*FileNode, len(old))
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

func (s *FileTreeState) reconcileReads() {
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
func (s *FileTreeState) CancelReads() {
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
