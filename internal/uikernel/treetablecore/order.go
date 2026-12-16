package treetablecore

import (
	"sort"
	"strings"
)

const maxPrepareOrderAttempts = 4

type nodeOrder map[string][]Key

func (order nodeOrder) children(key Key) []Key {
	if IsNoticeKey(key) {
		return nil
	}
	if id := KeyRowID(key); id != "" {
		return order[id]
	}
	return nil
}

// OrderDirty reports whether PrepareOrder needs to recompute sibling ordering
// for sortOrder against the current snapshot revision.
func (t *Tree) OrderDirty(sortOrder SortOrder) bool {
	if t == nil {
		return false
	}
	return t.order == nil || t.orderedRevision != t.revision || t.sorted != sortOrder
}

// ChildrenOrder returns the published ordered child keys (including any load
// notice) for key, or nil for notices and leaves.
func (t *Tree) ChildrenOrder(key Key) []Key {
	if t == nil {
		return nil
	}
	return t.order.children(key)
}

// SiblingPlace returns the 1-based position and sibling count for key in the
// currently published order, or (0, 0) when key is absent or unpublished.
func (t *Tree) SiblingPlace(key Key) (pos, size int) {
	id := KeyRowID(key)
	if t == nil || t.order == nil || id == "" {
		return 0, 0
	}
	n := t.nodes[id]
	if n == nil {
		return 0, 0
	}
	if IsNoticeKey(key) {
		siblings := t.order[id]
		if count := len(siblings); count > 0 && siblings[count-1] == key {
			return count, count
		}
		return 0, 0
	}
	siblings := t.rootOrder
	if n.Parent != "" {
		siblings = t.order[n.Parent]
	}
	if pos := n.siblingPos; pos > 0 && pos <= len(siblings) && siblings[pos-1] == key {
		return pos, len(siblings)
	}
	// A same-batch delete+readd before PrepareOrder creates a fresh Node with
	// siblingPos == 0 while key still lives in the previously published slice.
	if t.orderedRevision != t.revision {
		for i, sib := range siblings {
			if sib == key {
				return i + 1, len(siblings)
			}
		}
	}
	return 0, 0
}

// PrepareOrder computes sibling ordering for sortOrder and publishes it onto t.
// It returns true when the published root or child key sequences differ from
// the previous order (incrementing Generation). When currentSort is non-nil,
// reentrant sort mutations invalidate the in-flight pass just like snapshot
// replacements; after bounded retries, an unsorted order from the latest
// snapshot is published so keys remain consistent.
func (t *Tree) PrepareOrder(sortOrder SortOrder, currentSort func() SortOrder, compare func(column, a, b string) int) bool {
	if t == nil {
		return false
	}
	readSort := func() SortOrder {
		if currentSort != nil {
			return currentSort()
		}
		return sortOrder
	}
	buildOrder := func(allowCompare bool) (bool, []Key, nodeOrder, SortOrder, uint64) {
		rev := t.revision
		activeSort := readSort()
		roots := t.roots
		nodes := t.nodes
		stale := func() bool {
			return t.revision != rev || readSort() != activeSort || t.closed
		}
		useCompare := allowCompare && compare != nil && activeSort.Column != "" && !t.closed
		order := func(ids []string) ([]Key, bool) {
			keys := make([]Key, len(ids))
			for i, id := range ids {
				keys[i] = RowKey(id)
			}
			if useCompare && len(keys) > 1 {
				sort.SliceStable(keys, func(i, j int) bool {
					if stale() {
						return false
					}
					n := compare(activeSort.Column, KeyRowID(keys[i]), KeyRowID(keys[j]))
					if stale() {
						return false
					}
					if activeSort.Descending {
						return n > 0
					}
					return n < 0
				})
			}
			return keys, !allowCompare || !stale()
		}
		rootOrder, ok := order(roots)
		if !ok {
			return false, nil, nil, SortOrder{}, 0
		}
		childOrder := make(nodeOrder)
		for _, n := range nodes {
			if allowCompare && stale() {
				return false, nil, nil, SortOrder{}, 0
			}
			if len(n.Children) == 0 && n.Status == LoadReady {
				continue
			}
			keys, ok := order(n.Children)
			if !ok {
				return false, nil, nil, SortOrder{}, 0
			}
			if n.Status != LoadReady {
				keys = append(keys, NoticeKey(n.ID))
			}
			// Clone n.ID so removed branches cannot pin caller string backing
			// storage in t.order before the next PrepareOrder.
			childOrder[strings.Clone(n.ID)] = keys
		}
		if allowCompare && stale() {
			return false, nil, nil, SortOrder{}, 0
		}
		return true, rootOrder, childOrder, activeSort, rev
	}

	for range maxPrepareOrderAttempts {
		if ok, rootOrder, childOrder, activeSort, rev := buildOrder(true); ok {
			return t.publishOrder(rootOrder, childOrder, activeSort, rev)
		}
	}
	// A comparator that mutates the tree on every pass cannot settle a sorted
	// order. Publish an unsorted order from the latest snapshot so keys and
	// nodes remain consistent without unbounded reentrancy.
	_, rootOrder, childOrder, activeSort, rev := buildOrder(false)
	return t.publishOrder(rootOrder, childOrder, activeSort, rev)
}

func keysEqual(a, b []Key) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func nodeOrderEqual(a, b nodeOrder) bool {
	if len(a) != len(b) {
		return false
	}
	for k, av := range a {
		bv, ok := b[k]
		if !ok || !keysEqual(av, bv) {
			return false
		}
	}
	return true
}

func (t *Tree) publishOrder(rootOrder []Key, childOrder nodeOrder, sortOrder SortOrder, rev uint64) bool {
	changed := t.order != nil && (!keysEqual(t.rootOrder, rootOrder) || !nodeOrderEqual(t.order, childOrder))
	if changed {
		t.generation = max(1, t.Generation()+1)
	} else if t.generation == 0 {
		t.generation = 1
	}
	t.rootOrder, t.order = rootOrder, childOrder
	t.sorted, t.orderedRevision = sortOrder, rev
	t.indexSiblingPositions(rootOrder)
	for _, keys := range childOrder {
		t.indexSiblingPositions(keys)
	}
	return changed
}

func (t *Tree) indexSiblingPositions(keys []Key) {
	for i, key := range keys {
		if IsNoticeKey(key) {
			continue
		}
		if n := t.nodes[KeyRowID(key)]; n != nil {
			n.siblingPos = i + 1
		}
	}
}

// VisibleIndex returns the zero-based visible preorder index of target given
// the active disclosure set, or -1 if target is hidden or absent.
func (t *Tree) VisibleIndex(target Key, open Set) int {
	if t == nil {
		return -1
	}
	index := 0
	var find func([]Key) bool
	find = func(keys []Key) bool {
		for _, key := range keys {
			if key == target {
				return true
			}
			index++
			if open != nil && open.Has(key) && find(t.order.children(key)) {
				return true
			}
		}
		return false
	}
	if find(t.rootOrder) {
		return index
	}
	return -1
}

// visibleKeys flattens the currently ordered tree using open into visible
// preorder keys.
func (t *Tree) visibleKeys(open Set) []Key {
	return t.AppendVisibleKeys(nil, open)
}

// AppendVisibleKeys appends the flattened visible preorder keys into dst so
// callers can reuse backing storage across expand/collapse toggles.
func (t *Tree) AppendVisibleKeys(dst []Key, open Set) []Key {
	if t == nil || len(t.rootOrder) == 0 {
		return dst[:0]
	}
	out := dst
	var walk func([]Key)
	walk = func(keys []Key) {
		for _, key := range keys {
			out = append(out, key)
			if open != nil && open.Has(key) {
				walk(t.order.children(key))
			}
		}
	}
	walk(t.rootOrder)
	return out
}

// PruneOpen copies surviving branch disclosures from oldOpen into nextOpen,
// recording locked branches (all branches when lockAll is true, or disabled
// branches otherwise) into lockedOpen.
func (t *Tree) PruneOpen(oldOpen, nextOpen, lockedOpen Set, lockAll bool) {
	if t == nil || oldOpen == nil || nextOpen == nil {
		return
	}
	for key := range oldOpen.All() {
		if IsNoticeKey(key) {
			continue
		}
		id := KeyRowID(key)
		if n := t.nodes[id]; n != nil && t.Branch(id) {
			nextOpen.Add(key)
			if lockedOpen != nil && (lockAll || n.Disabled) {
				lockedOpen.Add(key)
			}
		}
	}
}
