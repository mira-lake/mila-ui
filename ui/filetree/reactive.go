package filetree

import (
	"iter"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
)

// itemSet is a plain Go set implementing filetreecore.Set[Item] without
// touching reactive sets inside owned scopes or outside windows.
type itemSet struct {
	items map[Item]struct{}
}

// Has reports whether the set contains the item.
func (set *itemSet) Has(k Item) bool {
	if set == nil || len(set.items) == 0 {
		return false
	}
	_, ok := set.items[k]
	return ok
}

// Len returns the number of items in the set.
func (set *itemSet) Len() int {
	if set == nil {
		return 0
	}
	return len(set.items)
}

// All iterates over the items in the set.
func (set *itemSet) All() iter.Seq[Item] {
	return func(yield func(Item) bool) {
		if set == nil || len(set.items) == 0 {
			return
		}
		for k := range set.items {
			if !yield(k) {
				return
			}
		}
	}
}

// Add adds an item to the set.
func (set *itemSet) Add(k Item) {
	if set.items == nil {
		set.items = make(map[Item]struct{})
	}
	set.items[k] = struct{}{}
}

// Remove removes an item from the set.
func (set *itemSet) Remove(k Item) {
	if set != nil && set.items != nil {
		delete(set.items, k)
	}
}

// Clear removes every item from the set.
func (set *itemSet) Clear() {
	if set != nil && set.items != nil {
		clear(set.items)
	}
}

// Slice returns the set members as a slice.
func (set *itemSet) Slice() []Item {
	if set == nil || len(set.items) == 0 {
		return nil
	}
	out := make([]Item, 0, len(set.items))
	for k := range set.items {
		out = append(out, k)
	}
	return out
}

// EqualSet reports whether the reactive set has the same members.
func (set *itemSet) EqualSet(other *ui.Set[Item]) bool {
	if other == nil {
		return set.Len() == 0
	}
	if set.Len() != other.PeekLen() {
		return false
	}
	for k := range set.items {
		if !other.PeekHas(k) {
			return false
		}
	}
	return true
}

// CopyFromReactive replaces the selection with the current items from the reactive set.
func (set *itemSet) CopyFromReactive(src *ui.Set[Item]) {
	set.Clear()
	if src == nil || src.PeekLen() == 0 {
		return
	}
	if set.items == nil {
		set.items = make(map[Item]struct{}, src.PeekLen())
	}
	for _, k := range src.PeekKeys() {
		set.items[k] = struct{}{}
	}
}

func syncReactiveSet(dst *ui.Set[Item], src *itemSet) {
	if dst == nil {
		return
	}
	if src.EqualSet(dst) {
		return
	}
	if src == nil || src.Len() == 0 {
		dst.Clear()
		return
	}
	keys := make([]Item, 0, src.Len())
	for k := range src.items {
		keys = append(keys, k)
	}
	dst.Replace(keys...)
}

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

type trailingEntry struct {
	fn  func(Item)
	ver uint64
}

func optTrailing(static func(Item), fn func() func(Item)) func() *trailingEntry {
	if fn != nil {
		var seq atomic.Uint64
		m := ui.NewMemoFunc(func() *trailingEntry {
			cur := fn()
			return &trailingEntry{fn: cur, ver: seq.Add(1)}
		}, nil)
		return m.Get
	}
	entry := &trailingEntry{fn: static, ver: 1}
	return func() *trailingEntry { return entry }
}

type hoverTrailingEntry struct {
	fn  func(Item) bool
	ver uint64
}

func optHoverTrailing(static func(Item) bool, fn func() func(Item) bool) func() *hoverTrailingEntry {
	if fn != nil {
		var seq atomic.Uint64
		m := ui.NewMemoFunc(func() *hoverTrailingEntry {
			cur := fn()
			return &hoverTrailingEntry{fn: cur, ver: seq.Add(1)}
		}, nil)
		return m.Get
	}
	entry := &hoverTrailingEntry{fn: static, ver: 1}
	return func() *hoverTrailingEntry { return entry }
}
