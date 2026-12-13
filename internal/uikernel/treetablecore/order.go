package treetablecore

import (
	"maps"
	"slices"
	"sort"
	"strings"
)

const maxPrepareOrderAttempts = 4

type nodeOrder map[*Node][]Key

func (order nodeOrder) children(key Key) []Key {
	if key.Notice {
		return nil
	}
	return order[key.Row]
}

// OrderDirty reports whether PrepareOrder needs to recompute sibling ordering
// for sortOrder against the current snapshot revision.
func (t *Tree) OrderDirty(sortOrder SortOrder) bool {
	if t == nil {
		return false
	}
	return t.order == nil || t.orderedRevision != t.revision || t.sorted != sortOrder
}

// RootOrder returns the currently published ordered root keys.
func (t *Tree) RootOrder() []Key {
	if t == nil {
		return nil
	}
	return t.rootOrder
}

// ChildrenOrder returns the published ordered child keys (including any load
// notice) for key, or nil for notices and leaves.
func (t *Tree) ChildrenOrder(key Key) []Key {
	if t == nil {
		return nil
	}
	return t.order.children(key)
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
				keys[i] = Key{Row: nodes[id]}
			}
			if useCompare && len(keys) > 1 {
				sort.SliceStable(keys, func(_i, _j int) bool {
					return func(a, b Key) int {
						if stale() {
							return 0
						}
						n := compare(activeSort.Column, a.Row.ID, b.Row.ID)
						if stale() {
							return 0
						}
						if activeSort.Descending {
							if n < 0 {
								return 1
							}
							if n > 0 {
								return -1
							}
						}
						return n
					}(keys[_i], keys[_j]) < 0
				},
				)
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
				keys = append(keys, Key{Row: n, Notice: true})
			}
			childOrder[n] = keys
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

func (t *Tree) publishOrder(rootOrder []Key, childOrder nodeOrder, sortOrder SortOrder, rev uint64) bool {
	changed := t.order != nil && (!slices.Equal(t.rootOrder, rootOrder) ||
		!maps.EqualFunc(t.order, childOrder, slices.Equal[[]Key]))
	if changed {
		t.generation = max(1, t.Generation()+1)
	} else if t.generation == 0 {
		t.generation = 1
	}
	t.rootOrder, t.order = rootOrder, childOrder
	t.sorted, t.orderedRevision = sortOrder, rev
	return changed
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

// VisibleKeys flattens the currently ordered tree using open into visible
// preorder keys.
func (t *Tree) VisibleKeys(open Set) []Key {
	if t == nil || len(t.rootOrder) == 0 {
		return nil
	}
	var out []Key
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

func sameOpenSet(open Set, known map[Key]struct{}) bool {
	if open == nil {
		return len(known) == 0
	}
	if len(known) != open.Len() {
		return false
	}
	for key := range known {
		if !open.Has(key) {
			return false
		}
	}
	return true
}

// FirstNewlyExpanded returns the shallowest/earliest enabled branch present in
// open that is absent from known, or the zero Key if none exists.
func (t *Tree) FirstNewlyExpanded(open Set, known map[Key]struct{}) Key {
	if t == nil || open == nil || sameOpenSet(open, known) {
		return Key{}
	}
	for key := range open.All() {
		if _, ok := known[key]; !ok && key.Row != nil && !key.Notice && !key.Row.Disabled {
			return t.findExpanded(t.rootOrder, open, known)
		}
	}
	return Key{}
}

func (t *Tree) findExpanded(keys []Key, open Set, known map[Key]struct{}) Key {
	for _, key := range keys {
		if key.Row == nil || key.Notice || key.Row.Disabled || !open.Has(key) {
			continue
		}
		if _, ok := known[key]; !ok {
			return key
		}
		if found := t.findExpanded(t.order.children(key), open, known); found.Row != nil {
			return found
		}
	}
	return Key{}
}

// SyncKnownOpen updates known to match open without unnecessary reallocations.
func SyncKnownOpen(open Set, known map[Key]struct{}) map[Key]struct{} {
	if sameOpenSet(open, known) {
		return known
	}
	if open == nil || open.Len() == 0 {
		if len(known) > 0 {
			clear(known)
		}
		return known
	}
	for key := range known {
		if !open.Has(key) {
			delete(known, key)
		}
	}
	if known == nil {
		known = make(map[Key]struct{}, open.Len())
	}
	for key := range open.All() {
		if _, ok := known[key]; !ok {
			known[key] = struct{}{}
		}
	}
	return known
}

// PruneOpen copies surviving branch disclosures from oldOpen into nextOpen,
// recording locked branches (all branches when lockAll is true, or disabled
// branches otherwise) into lockedOpen.
func (t *Tree) PruneOpen(oldOpen, nextOpen, lockedOpen Set, lockAll bool) {
	if t == nil || oldOpen == nil || nextOpen == nil {
		return
	}
	for key := range oldOpen.All() {
		if key.Row != nil && t.Branch(key.Row.ID) {
			nextOpen.Add(key)
			if lockedOpen != nil && (lockAll || key.Row.Disabled) {
				lockedOpen.Add(key)
			}
		}
	}
}

// Filter returns a detached Row projection containing nodes whose label or ID
// matches query case-insensitively, along with their ancestor branches. An
// empty or whitespace-only query returns a full snapshot of the tree.
func (t *Tree) Filter(query string) []Row {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return t.FilterFunc(nil)
	}
	return t.FilterFunc(func(n Node) bool {
		return strings.Contains(strings.ToLower(n.Label), q) ||
			strings.Contains(strings.ToLower(n.ID), q)
	})
}

// FilterFunc returns a detached Row projection keeping nodes where match
// returns true together with their ancestor chain. When match is nil, all
// indexed rows are returned in snapshot order.
func (t *Tree) FilterFunc(match func(Node) bool) []Row {
	if t == nil || len(t.roots) == 0 {
		return nil
	}
	var project func([]string) []Row
	project = func(ids []string) []Row {
		var out []Row
		for _, id := range ids {
			n := t.nodes[id]
			if n == nil {
				continue
			}
			selfMatch := match == nil || match(*n)
			var children []Row
			if len(n.Children) > 0 {
				children = project(n.Children)
			}
			if !selfMatch && len(children) == 0 {
				continue
			}
			row := Row{
				ID:          n.ID,
				Label:       n.Label,
				HasChildren: n.UnknownChildren || len(children) > 0 || (match == nil && n.ExplicitBranch),
				Disabled:    n.Disabled,
			}
			if len(children) > 0 {
				row.Children = children
			} else if !n.UnknownChildren && (len(n.Children) > 0 || n.KnownEmptyChildren) {
				row.Children = []Row{}
			}
			out = append(out, row)
		}
		return out
	}
	return project(t.roots)
}
