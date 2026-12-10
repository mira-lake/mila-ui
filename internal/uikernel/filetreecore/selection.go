package filetreecore

import "slices"

// Selection returns a detached selection in source order. Sparse choices
// avoid scanning every node of a large tree.
func (t *Tree[K, N]) Selection(chosen Set[K]) []K {
	count := chosen.Len()
	if count == 0 {
		return nil
	}
	items := make([]K, 0, count)
	if count > len(t.order)/2 {
		for _, key := range t.order {
			if chosen.Has(key) {
				items = append(items, key)
			}
		}
	} else {
		indices := make([]int, 0, count)
		for key := range chosen.All() {
			if pos, ok := t.positions[key]; ok {
				indices = append(indices, pos.index)
			}
		}
		slices.Sort(indices)
		for _, i := range indices {
			items = append(items, t.order[i])
		}
	}
	if len(items) == 0 {
		return nil
	}
	return items
}

// Restore remaps a cursor into a projected row, moving its choice to the
// nearest visible row when a compact or collapsed ancestor covers it.
func (t *Tree[K, N]) Restore(previous K, chosen, open Set[K]) K {
	alias := t.Aliases[previous]
	visible := t.VisibleAncestor(alias, open)
	var zero K
	if visible != zero && visible != previous && chosen.Has(alias) {
		chosen.Remove(alias)
		chosen.Add(visible)
	}
	return visible
}

// TopItems keeps just the highest chosen items of each branch, in input order.
func (t *Tree[K, N]) TopItems(items []K) []K {
	chosen := make(map[K]bool, len(items))
	for _, key := range items {
		chosen[key] = true
	}
	var zero K
	var out []K
	for _, key := range items {
		covered := false
		for p := t.Parent(key); p != zero; p = t.Parent(p) {
			if chosen[p] {
				covered = true
				break
			}
		}
		if !covered {
			out = append(out, key)
		}
	}
	return out
}

// CanMove rejects missing or read-only objects, cross-source moves, cycles,
// and moves back into an item's current parent.
func (t *Tree[K, N]) CanMove(items []K, target K, sameSource func(K, K) bool) bool {
	if t.Nodes[target] == nil || len(items) == 0 {
		return false
	}
	dest := t.describe(t.Nodes[target])
	if !dest.Directory || dest.ReadOnly || dest.Linked {
		return false
	}
	var zero K
	for _, item := range items {
		n := t.Nodes[item]
		if n == nil || t.describe(n).ReadOnly || !sameSource(item, target) || t.Parent(item) == target {
			return false
		}
		for p := target; p != zero; p = t.Parent(p) {
			if p == item {
				return false
			}
		}
	}
	return true
}

// Outline reads the committed flat row order. Its first row can be a docked
// editor, which is skipped when resolving a navigation or scroll target.
type Outline[K comparable] interface {
	Rows() int
	Item(int) K
}

// ItemAt resolves a keyboard cursor or drag index against the committed outline.
func ItemAt[K comparable](rows Outline[K], i int) K {
	if i >= 0 && i < rows.Rows() {
		return rows.Item(i)
	}
	var zero K
	return zero
}

// DragItems resolves a gesture's original row indices to top-level source items.
// A single stale row invalidates the entire gesture.
func (t *Tree[K, N]) DragItems(rows Outline[K], indices []int) []K {
	items := make([]K, 0, len(indices))
	for _, i := range indices {
		key := ItemAt(rows, i)
		if t.Nodes[key] == nil {
			return nil
		}
		items = append(items, key)
	}
	return t.TopItems(items)
}

// FindRow returns the first matching index at or after start, or -1.
func FindRow[K comparable](rows Outline[K], start int, match func(K) bool) int {
	for i := max(0, start); i < rows.Rows(); i++ {
		if match(rows.Item(i)) {
			return i
		}
	}
	return -1
}

// RowIndex returns the index of an exact visible item, or -1.
func RowIndex[K comparable](rows Outline[K], start int, key K) int {
	return FindRow(rows, start, func(item K) bool { return item == key })
}
