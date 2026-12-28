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
	return t.order == nil || t.orderAllDirty || t.orderedRevision != t.revision || t.sorted != sortOrder
}

// ChildrenOrder returns the published ordered child keys (including any load
// notice) for key, or nil for notices and leaves. The returned slice is
// borrowed and read-only; do not mutate or retain it across subsequent
// PrepareOrder calls.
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

func sortSiblingKeys(
	ids []string,
	activeSort SortOrder,
	allowCompare bool,
	useCompare bool,
	compare func(column, a, b string) int,
	stale func() bool,
) ([]Key, bool) {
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

type incOrderResult struct {
	singleID        string
	singleKeys      []Key
	singlePresent   bool
	multi           map[string][]Key
	hasRoot         bool
	rootKeys        []Key
	ancestorResults map[string][]Key
	directResort    map[string]struct{}
	activeSort      SortOrder
	rev             uint64
}

func (t *Tree) isDirectDirty(pid string) bool {
	if len(t.dirtyParents) > 0 {
		_, ok := t.dirtyParents[pid]
		return ok
	}
	return pid == t.dirtyParent
}

func (t *Tree) publishOrderParent(pid string, keys []Key, present, indexPos bool) bool {
	prev, hadPrev := t.order[pid]
	if !present {
		if hadPrev {
			delete(t.order, pid)
			return true
		}
		return false
	}
	parentChanged := !hadPrev || !keysEqual(prev, keys)
	if parentChanged {
		t.order[strings.Clone(pid)] = keys
	}
	if indexPos || !hadPrev {
		t.indexSiblingPositions(keys)
	}
	return parentChanged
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
	initSort := sortOrder
	if currentSort != nil {
		initSort = currentSort()
	}
	if t.dirtyNoticeContentOnly && t.order != nil && !t.orderAllDirty &&
		t.dirtyParent == "" && len(t.dirtyParents) == 0 &&
		t.sorted == initSort && (initSort.Column == "" || compare == nil) {
		if t.generation == 0 {
			t.generation = 1
		}
		t.orderedRevision = t.revision
		t.clearDirtyOrder()
		t.lastOrderIncremental = true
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
		epoch := t.orderEpoch
		activeSort := readSort()
		roots := t.roots
		nodes := t.nodes
		stale := func() bool {
			return t.revision != rev || readSort() != activeSort || t.orderEpoch != epoch || t.closed
		}
		useCompare := allowCompare && compare != nil && activeSort.Column != "" && !t.closed
		rootOrder, ok := sortSiblingKeys(roots, activeSort, allowCompare, useCompare, compare, stale)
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
			keys, ok := sortSiblingKeys(n.Children, activeSort, allowCompare, useCompare, compare, stale)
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

	buildIncremental := func(allowCompare bool) (ok bool, attempted bool, res incOrderResult) {
		rev := t.revision
		epoch := t.orderEpoch
		activeSort := readSort()
		if t.order == nil || t.orderAllDirty || t.sorted != activeSort {
			return false, false, incOrderResult{}
		}
		attempted = true
		useCompare := allowCompare && compare != nil && activeSort.Column != "" && !t.closed
		if !useCompare && t.dirtyNoticeContentOnly && t.dirtyParent == "" && len(t.dirtyParents) == 0 {
			return true, true, incOrderResult{activeSort: activeSort, rev: rev}
		}
		stale := func() bool {
			return t.revision != rev || readSort() != activeSort || t.orderEpoch != epoch || t.closed
		}
		buildForParent := func(pid string, honorNoticeOnly bool) ([]Key, bool, bool) {
			n := t.nodes[pid]
			if n == nil || (len(n.Children) == 0 && n.Status == LoadReady) {
				return nil, false, true
			}
			// Notice-only status update: preserve existing child order and only
			// append or remove the trailing load notice when needed.
			if honorNoticeOnly && t.dirtyNoticeOnly {
				if existing, has := t.order[pid]; has {
					notice := NoticeKey(n.ID)
					hasNotice := len(existing) > 0 && existing[len(existing)-1] == notice
					if n.Status != LoadReady {
						if hasNotice {
							return existing, true, true
						}
						next := make([]Key, len(existing)+1)
						copy(next, existing)
						next[len(existing)] = notice
						return next, true, true
					}
					if hasNotice {
						next := make([]Key, len(existing)-1)
						copy(next, existing[:len(existing)-1])
						return next, true, true
					}
					return existing, true, true
				}
			}
			keys, valid := sortSiblingKeys(n.Children, activeSort, allowCompare, useCompare, compare, stale)
			if !valid {
				return nil, false, false
			}
			if n.Status != LoadReady {
				keys = append(keys, NoticeKey(n.ID))
			}
			return keys, true, true
		}

		res.activeSort = activeSort
		res.rev = rev

		// Discover dirty ancestors before sorting direct-dirty parents. Walking
		// stops at direct-dirty or already-visited ancestors (O(N) in deep
		// chains) and flags direct-dirty parents whose descendants changed so
		// they re-sort rather than reusing old sibling order.
		var recheckRoot bool
		var ancestorDirs map[string]struct{}
		if useCompare {
			addAncestors := func(id string) {
				n := t.nodes[id]
				if n == nil {
					return
				}
				for p := n.Parent; ; {
					if p == "" {
						recheckRoot = true
						return
					}
					if t.isDirectDirty(p) {
						if res.directResort == nil {
							res.directResort = make(map[string]struct{}, 4)
						}
						res.directResort[p] = struct{}{}
						return
					}
					if ancestorDirs == nil {
						ancestorDirs = make(map[string]struct{}, 4)
					}
					if _, seen := ancestorDirs[p]; seen {
						return
					}
					ancestorDirs[p] = struct{}{}
					pn := t.nodes[p]
					if pn == nil {
						return
					}
					p = pn.Parent
				}
			}
			if len(t.dirtyParents) > 0 {
				for pid := range t.dirtyParents {
					addAncestors(pid)
				}
			} else if t.dirtyParent != "" {
				addAncestors(t.dirtyParent)
			}
			if len(t.dirtyNoticeTargets) > 0 {
				for nid := range t.dirtyNoticeTargets {
					addAncestors(nid)
				}
			} else if t.dirtyNoticeTarget != "" {
				addAncestors(t.dirtyNoticeTarget)
			}
		}

		if len(t.dirtyParents) == 0 {
			if pid := t.dirtyParent; pid != "" {
				_, resorted := res.directResort[pid]
				keys, present, valid := buildForParent(pid, !resorted)
				if !valid || (allowCompare && stale()) {
					return false, true, incOrderResult{}
				}
				res.singleID = pid
				res.singleKeys = keys
				res.singlePresent = present
			}
		} else {
			res.multi = make(map[string][]Key, len(t.dirtyParents))
			for pid := range t.dirtyParents {
				if allowCompare && stale() {
					return false, true, incOrderResult{}
				}
				_, resorted := res.directResort[pid]
				keys, present, valid := buildForParent(pid, !resorted)
				if !valid {
					return false, true, incOrderResult{}
				}
				if present {
					res.multi[pid] = keys
				} else {
					res.multi[pid] = nil
				}
			}
		}

		if useCompare {
			if recheckRoot {
				rootKeys, valid := sortSiblingKeys(t.roots, activeSort, allowCompare, true, compare, stale)
				if !valid {
					return false, true, incOrderResult{}
				}
				res.hasRoot = true
				res.rootKeys = rootKeys
			}
			if len(ancestorDirs) > 0 {
				res.ancestorResults = make(map[string][]Key, len(ancestorDirs))
				for anc := range ancestorDirs {
					if allowCompare && stale() {
						return false, true, incOrderResult{}
					}
					keys, present, valid := buildForParent(anc, false)
					if !valid {
						return false, true, incOrderResult{}
					}
					if present {
						res.ancestorResults[anc] = keys
					} else {
						res.ancestorResults[anc] = nil
					}
				}
			}
		}

		if allowCompare && stale() {
			return false, true, incOrderResult{}
		}
		return true, true, res
	}

	publishIncremental := func(res incOrderResult) bool {
		changed := false
		ancestorChanged := false
		noticeOnly := t.dirtyNoticeOnly
		if res.hasRoot && !keysEqual(t.rootOrder, res.rootKeys) {
			t.rootOrder = res.rootKeys
			t.indexSiblingPositions(res.rootKeys)
			changed = true
			ancestorChanged = true
		}
		for anc, keys := range res.ancestorResults {
			if t.publishOrderParent(anc, keys, keys != nil, true) {
				changed = true
				ancestorChanged = true
			}
		}
		if res.multi != nil {
			for pid, keys := range res.multi {
				_, resorted := res.directResort[pid]
				if t.publishOrderParent(pid, keys, keys != nil, !noticeOnly || resorted) {
					changed = true
					if resorted {
						ancestorChanged = true
					}
				}
			}
		} else if res.singleID != "" {
			_, resorted := res.directResort[res.singleID]
			if t.publishOrderParent(res.singleID, res.singleKeys, res.singlePresent, !noticeOnly || resorted) {
				changed = true
				if resorted {
					ancestorChanged = true
				}
			}
		}
		if changed {
			t.generation = max(1, t.Generation()+1)
		} else if t.generation == 0 {
			t.generation = 1
		}
		t.sorted, t.orderedRevision = res.activeSort, res.rev
		t.clearDirtyOrder()
		t.lastOrderIncremental = !ancestorChanged
		return changed
	}

	for range maxPrepareOrderAttempts {
		if ok, attempted, res := buildIncremental(true); ok {
			return publishIncremental(res)
		} else if attempted {
			continue
		}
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
	t.clearDirtyOrder()
	t.lastOrderIncremental = false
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
