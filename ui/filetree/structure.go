package filetree

// Compare indexing and projection inputs in preorder so decoration-only
// updates repaint mounted rows without rebuilding the projection.
type nodeStructure struct {
	node           *FileNode
	id, name, path string
	ref            *FileRef
	children       int
	request        uint64
	flags          uint16
}

func structureFlags(n *FileNode) uint16 {
	const (
		directory uint16 = 1 << iota
		expanded
		ignored
		loading
		incomplete
		failed
		readOnly
		linked
		marked
	)
	var flags uint16
	if n.Expanded {
		flags |= expanded
	}
	if n.Ignored {
		flags |= ignored
	}
	if n.Loading {
		flags |= loading
	}
	if n.Directory {
		flags |= directory
		if !n.Loaded || n.Partial {
			flags |= incomplete
		}
		if n.Error != "" {
			flags |= failed
		}
		if n.ReadOnly {
			flags |= readOnly
		}
		if n.LinkTarget != "" {
			flags |= linked
		}
		if n.Status != "" || n.Modified || n.ContainsChanges {
			flags |= marked
		}
	}
	return flags
}

// Capture only unpruned trees so the snapshot bounds the depth of subsequent
// comparisons, even if the host introduces a cycle before invalidation.
func (m *fileTreeModel) captureStructure(roots []*FileNode, rootCount int) {
	m.structure = nil
	if m.prunedChildren == nil && len(roots) == rootCount {
		m.structure = make([]nodeStructure, len(m.Nodes))
		m.structure.scan(roots, true)
	}
}

func (m *fileTreeModel) sameStructure(roots []*FileNode) bool {
	return !m.dirty && m.structure != nil && m.structure.scan(roots, false) == len(m.structure)
}

type structureSnapshot []nodeStructure

func (snapshot structureSnapshot) scan(nodes []*FileNode, capture bool) int {
	i := 0
	for _, n := range nodes {
		if i >= len(snapshot) {
			return -1
		}
		v := &snapshot[i]
		if capture {
			v.node, v.id, v.name, v.path = n, n.ID, n.Name, n.Path
			v.children, v.request, v.flags = len(n.Children), n.Request, structureFlags(n)
			if n.Ref != (FileRef{}) {
				ref := n.Ref
				v.ref = &ref
			}
		} else {
			if n != v.node || v.id != n.ID || v.name != n.Name || v.path != n.Path || v.children != len(n.Children) || v.request != n.Request || v.flags != structureFlags(n) {
				return -1
			}
			if v.ref == nil && n.Ref != (FileRef{}) || v.ref != nil && n.Ref != *v.ref {
				return -1
			}
		}
		i++
		if len(n.Children) != 0 {
			count := snapshot[i:].scan(n.Children, capture)
			if count < 0 {
				return -1
			}
			i += count
		}
	}
	return i
}
