package filetree

import (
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
	Request                            uint64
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
	serial               uint64
	subscription         FileSubscription
	view                 *fileTreeModel
}

// Begin starts a directory read attempt and freezes its source, ID and path.
// Call on the owning UI thread; Apply rejects canceled or superseded attempts.
func (s *FileTreeState) Begin(n *FileNode) FileTreeRead {
	s.serial++
	n.Request, n.Loading = s.serial, true
	s.Invalidate()
	return FileTreeRead{Ref: s.Ref, Node: n.ID, Request: s.serial, Item: s.Item(n)}
}

// Apply accepts only the original source, node, literal path and read attempt.
// A failed refresh retains its loaded children. Call on the owning UI thread.
func (s *FileTreeState) Apply(t FileTreeRead, children []*FileNode, detail string) bool {
	if t.Ref != s.Ref {
		return false
	}
	var found *FileNode
	var find func([]*FileNode)
	find = func(ns []*FileNode) {
		for _, n := range ns {
			if s.Item(n) == t.Item && n.ID == t.Node && n.Request == t.Request && n.Loading {
				found = n
				return
			}
			find(n.Children)
		}
	}
	find(s.Nodes)
	if found == nil {
		return false
	}
	found.Loading, found.Error = false, detail
	if detail == "" {
		RetainFileNodes(found.Children, children)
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
	s.subscription = q
	return q
}

// RetainFileNodes retains expansion and loaded subtrees by original source, ID
// and literal path. Complete next children (Loaded and not Partial) supersede
// that directory's pending read; unloaded or partial nodes retain it. Unloaded
// descendants keep their own reads. It updates next, not a distinct old snapshot.
func RetainFileNodes(old, next []*FileNode) {
	type identity struct {
		id, path string
		ref      FileRef
	}
	previous := make(map[identity]*FileNode, len(old))
	for _, n := range old {
		key := identity{n.ID, n.Path, n.Ref}
		if _, exists := previous[key]; !exists {
			previous[key] = n
		}
	}
	for _, n := range next {
		if p := previous[identity{n.ID, n.Path, n.Ref}]; p != nil {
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
				RetainFileNodes(p.Children, n.Children)
			}
		}
	}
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
	s.Invalidate()
}
