package filetree

// maxFileTreeDepth is the maximum snapshot nesting depth (roots at depth 1)
// traversed, indexed, projected, and retained by FileTree. Nodes at depth 256
// remain visible and addressable; any deeper children are pruned to guarantee
// bounded stack usage across recursive kernel and SDK passes.
const maxFileTreeDepth = 256

// Walk in preorder, reserving whole sibling groups before descending. The
// projection needs the pruned slices; other callers may stop at any node.
func walkFileNodes(roots []*FileNode, children func(*FileNode) []*FileNode, visit func(*FileNode) bool) (safeRoots []*FileNode, pruned map[*FileNode][]*FileNode) {
	seen := make(map[*FileNode]struct{}, len(roots))
	safeRoots = uniqueSiblings(roots, seen)
	type frame struct {
		node  *FileNode
		depth int
	}
	stack := make([]frame, 0, len(safeRoots))
	for i := len(safeRoots) - 1; i >= 0; i-- {
		stack = append(stack, frame{safeRoots[i], 1})
	}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		n := cur.node
		if visit != nil && !visit(n) {
			break
		}
		kids := children(n)
		if len(kids) == 0 {
			continue
		}
		var filtered []*FileNode
		if cur.depth < maxFileTreeDepth {
			filtered = uniqueSiblings(kids, seen)
		}
		if visit == nil && len(filtered) != len(kids) {
			if pruned == nil {
				pruned = make(map[*FileNode][]*FileNode)
			}
			pruned[n] = filtered
		}
		for i := len(filtered) - 1; i >= 0; i-- {
			stack = append(stack, frame{filtered[i], cur.depth + 1})
		}
	}
	return safeRoots, pruned
}

// Reserve a sibling group before descending, copying only at the first
// invalid entry so the caller's snapshot is never mutated.
func uniqueSiblings(nodes []*FileNode, seen map[*FileNode]struct{}) []*FileNode {
	var out []*FileNode
	for i, n := range nodes {
		if _, dup := seen[n]; dup || n == nil {
			if out == nil {
				out = make([]*FileNode, i, len(nodes)-1)
				copy(out, nodes)
			}
			continue
		}
		seen[n] = struct{}{}
		if out != nil {
			out = append(out, n)
		}
	}
	if out == nil {
		return nodes
	}
	return out
}

func buildCycleGuard(roots []*FileNode) ([]*FileNode, map[*FileNode][]*FileNode) {
	return walkFileNodes(roots, fileChildren, nil)
}

// retainFileNodes iteratively merges disclosure and read state from old into
// next up to maxFileTreeDepth while breaking cycles and skipping nil nodes.
func retainFileNodes(old, next []*FileNode, source FileRef) {
	if len(old) == 0 || len(next) == 0 {
		return
	}
	type pair struct {
		old, next []*FileNode
		depth     int
	}
	visitedNext := make(map[*FileNode]struct{}, len(next))
	stack := []pair{{old: old, next: next, depth: 1}}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if len(cur.old) == 0 || len(cur.next) == 0 {
			continue
		}
		previous := make(map[Item]*FileNode, len(cur.old))
		for _, n := range cur.old {
			if n == nil {
				continue
			}
			k := fileNodeItem(n, source)
			if _, exists := previous[k]; !exists {
				previous[k] = n
			}
		}
		for i := len(cur.next) - 1; i >= 0; i-- {
			n := cur.next[i]
			if n == nil {
				continue
			}
			if _, seen := visitedNext[n]; seen {
				continue
			}
			visitedNext[n] = struct{}{}
			p := previous[fileNodeItem(n, source)]
			if p == nil || p.Directory != n.Directory {
				continue
			}
			n.Expanded = p.Expanded
			if !n.Loaded || n.Partial {
				n.Request, n.Loading = p.Request, p.Loading
			} else {
				n.Request, n.Loading = 0, false
			}
			recurse := n.Loaded
			if !n.Loaded {
				n.Children, n.Loaded, n.Partial = p.Children, p.Loaded, p.Partial
			}
			if recurse && cur.depth < maxFileTreeDepth && len(p.Children) > 0 && len(n.Children) > 0 {
				stack = append(stack, pair{old: p.Children, next: n.Children, depth: cur.depth + 1})
			}
		}
	}
}

func packTreeSync(rev uint64, readOnly, allowExt, reduced, winHidden, effDisabled bool) uint64 {
	var flags uint64
	if readOnly {
		flags |= 1 << 0
	}
	if allowExt {
		flags |= 1 << 1
	}
	if reduced {
		flags |= 1 << 2
	}
	if winHidden {
		flags |= 1 << 3
	}
	if effDisabled {
		flags |= 1 << 4
	}
	return (rev << 5) | flags
}
