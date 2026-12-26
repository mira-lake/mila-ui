package filetree

// Invalidate has no changed-item argument. Compare the inputs to indexing and
// projection in preorder, so file decoration updates only repaint mounted rows.
// Keep uncommon explicit origins out of the default-source record.
type nodeStructure struct {
	node           *FileNode
	id, name, path string
	ref            *FileRef
	children       int
	request        uint64

	directory, expanded, ignored bool
	incomplete, loading, failed  bool
	readOnly, linked, marked     bool
}

func structureOf(n *FileNode, ref *FileRef) nodeStructure {
	v := nodeStructure{node: n, id: n.ID, name: n.Name, path: n.Path, ref: ref, children: len(n.Children),
		directory: n.Directory, expanded: n.Expanded, ignored: n.Ignored, request: n.Request, loading: n.Loading}
	if n.Directory {
		v.incomplete = !n.Loaded || n.Partial
		v.failed = n.Error != ""
		v.readOnly = n.ReadOnly
		v.linked = n.LinkTarget != ""
		v.marked = n.Status != "" || n.Modified || n.ContainsChanges
	}
	return v
}

// Only retain an exact snapshot for unpruned inputs. A malformed or deeply
// nested tree always goes back through the cycle guard on invalidation.
func (m *fileTreeModel) captureStructure(roots []*FileNode) {
	m.structure = nil
	if m.prunedChildren != nil {
		return
	}
	out := make([]nodeStructure, 0, len(m.Nodes))
	var add func([]*FileNode) bool
	add = func(nodes []*FileNode) bool {
		for _, n := range nodes {
			if n == nil || len(out) >= cap(out) {
				return false
			}
			var ref *FileRef
			if n.Ref != (FileRef{}) {
				r := n.Ref
				ref = &r
			}
			out = append(out, structureOf(n, ref))
			if len(n.Children) != 0 && !add(n.Children) {
				return false
			}
		}
		return true
	}
	if add(roots) {
		m.structure = out
	}
}

func (m *fileTreeModel) sameStructure(roots []*FileNode) bool {
	if m.dirty || m.structure == nil {
		return false
	}
	rest := m.structure
	var check func([]*FileNode) bool
	check = func(nodes []*FileNode) bool {
		for _, n := range nodes {
			if len(rest) == 0 || rest[0].node != n {
				return false
			}
			prev := rest[0]
			rest = rest[1:]
			var ref FileRef
			if prev.ref != nil {
				ref = *prev.ref
			}
			if n.Ref != ref || structureOf(n, prev.ref) != prev {
				return false
			}
			if len(n.Children) != 0 && !check(n.Children) {
				return false
			}
		}
		return true
	}
	return check(roots) && len(rest) == 0
}
