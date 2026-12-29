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

// A valid previous snapshot has one location per item. Once an explicit
// placement is found in a cached subtree, no other branch can contain it.
func retainedChildren(nodes []*FileNode, source FileRef, moved map[Item]bool, seen map[*FileNode]bool, depth int) ([]*FileNode, bool) {
	if depth > maxFileTreeDepth {
		return nodes, false
	}
	// For one candidate, skip unrelated leaves without hashing
	// their full source and path.
	var singleID string
	if len(moved) == 1 {
		for item := range moved {
			singleID = item.ID
		}
	}
	var out []*FileNode
	for i, n := range nodes {
		if len(moved) == 0 {
			if out != nil {
				out = append(out, nodes[i:]...)
			}
			break
		}
		if n == nil || (singleID != "" && n.ID != singleID && len(n.Children) == 0) {
			continue
		}
		id := fileNodeItem(n, source)
		if moved[id] {
			delete(moved, id)
			n = nil
		} else if len(n.Children) > 0 {
			if _, visited := seen[n]; !visited {
				seen[n] = false
				if children, changed := retainedChildren(n.Children, source, moved, seen, depth+1); changed {
					copyNode := *n
					copyNode.Children = children
					n = &copyNode
				}
			}
		}
		if n != nodes[i] && out == nil {
			out = make([]*FileNode, i, len(nodes))
			copy(out, nodes)
		}
		if out != nil && n != nil {
			out = append(out, n)
		}
	}
	return out, out != nil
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
	type inherited struct {
		node  *FileNode
		depth int
	}
	var cached []inherited
	var placements int
	visitedNext := make(map[*FileNode]bool, len(next))
	stack := []pair{{old: old, next: next, depth: 1}}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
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
			p := previous[fileNodeItem(n, source)]
			placed := p == nil || p.Directory != n.Directory
			visitedNext[n] = placed
			if placed {
				// Only newly placed items can conflict with an inherited
				// branch. Their children are explicit even in a partial read.
				placements++
				if cur.depth < maxFileTreeDepth && len(n.Children) > 0 {
					stack = append(stack, pair{next: n.Children, depth: cur.depth + 1})
				}
				continue
			}
			n.Expanded = p.Expanded
			if !n.Loaded || n.Partial {
				n.Request, n.Loading = p.Request, p.Loading
			} else {
				n.Request, n.Loading = 0, false
			}
			if !n.Loaded {
				n.Children, n.Loaded, n.Partial = p.Children, p.Loaded, p.Partial
				if len(n.Children) > 0 && cur.depth < maxFileTreeDepth {
					if cached == nil {
						cached = make([]inherited, 0, len(next))
					}
					cached = append(cached, inherited{n, cur.depth + 1})
				}
			} else if cur.depth < maxFileTreeDepth && len(n.Children) > 0 {
				stack = append(stack, pair{old: p.Children, next: n.Children, depth: cur.depth + 1})
			}
		}
	}
	if placements == 0 || len(cached) == 0 {
		return
	}
	moved := make(map[Item]bool, placements)
	for n, placed := range visitedNext {
		if placed {
			moved[fileNodeItem(n, source)] = true
		}
	}
	for i := len(cached) - 1; i >= 0 && len(moved) > 0; i-- {
		c := cached[i]
		if children, changed := retainedChildren(c.node.Children, source, moved, visitedNext, c.depth); changed {
			c.node.Children = children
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
