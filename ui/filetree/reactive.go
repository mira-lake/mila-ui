package filetree

// maxFileTreeDepth is the maximum snapshot nesting depth (roots at depth 1)
// traversed, indexed, projected, and retained by FileTree. Nodes at depth 256
// remain visible and addressable; any deeper children are pruned to guarantee
// bounded stack usage across recursive kernel and SDK passes.
const maxFileTreeDepth = 256

// walkFileNodes traverses roots iteratively in preorder up to maxFileTreeDepth
// while breaking pointer cycles and skipping nil entries. Returning false from
// visit stops traversal.
func walkFileNodes(roots []*FileNode, children func(*FileNode) []*FileNode, visit func(*FileNode) bool) {
	if len(roots) == 0 || visit == nil {
		return
	}
	type frame struct {
		node  *FileNode
		depth int
	}
	seen := make(map[*FileNode]struct{}, len(roots))
	stack := make([]frame, 0, len(roots))
	for i := len(roots) - 1; i >= 0; i-- {
		if roots[i] != nil {
			stack = append(stack, frame{node: roots[i], depth: 1})
		}
	}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		n := cur.node
		if n == nil {
			continue
		}
		if _, dup := seen[n]; dup {
			continue
		}
		seen[n] = struct{}{}
		if !visit(n) {
			return
		}
		if children == nil || cur.depth >= maxFileTreeDepth {
			continue
		}
		kids := children(n)
		nextDepth := cur.depth + 1
		for i := len(kids) - 1; i >= 0; i-- {
			if kids[i] != nil {
				stack = append(stack, frame{node: kids[i], depth: nextDepth})
			}
		}
	}
}

// buildCycleGuard iteratively scans roots up to maxFileTreeDepth to filter nil
// entries, break pointer cycles, and prune subtrees deeper than maxFileTreeDepth
// without mutating caller-owned FileNode slices. In the common acyclic shallow
// case, safeRoots aliases roots and pruned is nil.
func buildCycleGuard(roots []*FileNode) (safeRoots []*FileNode, pruned map[*FileNode][]*FileNode) {
	seen := make(map[*FileNode]struct{}, len(roots))
	hasBadRoot := false
	for _, r := range roots {
		if r == nil {
			hasBadRoot = true
			continue
		}
		if _, dup := seen[r]; dup {
			hasBadRoot = true
			continue
		}
		seen[r] = struct{}{}
	}
	if hasBadRoot {
		safeRoots = make([]*FileNode, 0, len(roots))
		clear(seen)
		for _, r := range roots {
			if r == nil {
				continue
			}
			if _, dup := seen[r]; dup {
				continue
			}
			seen[r] = struct{}{}
			safeRoots = append(safeRoots, r)
		}
	} else {
		safeRoots = roots
	}
	type frame struct {
		node  *FileNode
		depth int
	}
	stack := make([]frame, 0, len(safeRoots))
	for i := len(safeRoots) - 1; i >= 0; i-- {
		stack = append(stack, frame{node: safeRoots[i], depth: 1})
	}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		n := cur.node
		if len(n.Children) == 0 {
			continue
		}
		if cur.depth >= maxFileTreeDepth {
			if pruned == nil {
				pruned = make(map[*FileNode][]*FileNode)
			}
			pruned[n] = nil
			continue
		}
		bad := false
		for _, ch := range n.Children {
			if ch == nil {
				bad = true
				break
			}
			if _, dup := seen[ch]; dup {
				bad = true
				break
			}
		}
		if !bad {
			for i, ch := range n.Children {
				if _, dup := seen[ch]; dup {
					bad = true
					for j := 0; j < i; j++ {
						delete(seen, n.Children[j])
					}
					break
				}
				seen[ch] = struct{}{}
			}
		}
		nextDepth := cur.depth + 1
		if !bad {
			for i := len(n.Children) - 1; i >= 0; i-- {
				stack = append(stack, frame{node: n.Children[i], depth: nextDepth})
			}
			continue
		}
		filtered := make([]*FileNode, 0, len(n.Children))
		for _, ch := range n.Children {
			if ch == nil {
				continue
			}
			if _, dup := seen[ch]; dup {
				continue
			}
			seen[ch] = struct{}{}
			filtered = append(filtered, ch)
		}
		if pruned == nil {
			pruned = make(map[*FileNode][]*FileNode)
		}
		pruned[n] = filtered
		for i := len(filtered) - 1; i >= 0; i-- {
			stack = append(stack, frame{node: filtered[i], depth: nextDepth})
		}
	}
	return safeRoots, pruned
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
