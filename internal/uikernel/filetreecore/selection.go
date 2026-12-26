package filetreecore

import "sort"

// Selection returns a detached selection in source order. Sparse choices
// avoid scanning every node of a large tree.
func (t *Tree) Selection(chosen Set) []string {
	count := chosen.Len()
	if count == 0 {
		return nil
	}
	items := make([]string, 0, count)
	if count > len(t.order)/2 {
		for _, key := range t.order {
			if chosen.Has(key) {
				items = append(items, key)
			}
		}
	} else {
		indices := make([]int, 0, count)
		chosen.ForEach(func(key string) bool {
			if pos, ok := t.positions[key]; ok {
				indices = append(indices, pos.index)
			}
			return true
		})
		sort.Ints(indices)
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
func (t *Tree) Restore(previous string, chosen, open Set) string {
	alias := t.Aliases[previous]
	visible := t.VisibleAncestor(alias, open)
	if visible != "" && visible != previous && chosen.Has(alias) {
		chosen.Remove(alias)
		chosen.Add(visible)
	}
	return visible
}

// TopItems keeps just the highest chosen items of each branch, in input order.
func (t *Tree) TopItems(items []string) []string {
	chosen := make(map[string]bool, len(items))
	for _, key := range items {
		chosen[key] = true
	}
	// A cached parent is either selected itself or has a known answer
	// for its entire path. Siblings therefore walk that path only once.
	var out, path []string
	for _, key := range items {
		path = path[:0]
		covered := false
		for p := t.Parent(key); p != ""; p = t.Parent(p) {
			if answer, ok := chosen[p]; ok {
				covered = answer
				break
			}
			path = append(path, p)
		}
		for _, p := range path {
			chosen[p] = covered
		}
		if !covered {
			out = append(out, key)
		}
	}
	return out
}

// CanMove rejects missing or read-only objects, cross-source moves, cycles,
// and moves back into an item's current parent.
func (t *Tree) CanMove(items []string, target string, sameSource func(string, string) bool) bool {
	if t.Nodes[target] == nil || len(items) == 0 {
		return false
	}
	dest := t.source.Describe(t.Nodes[target])
	if !dest.Directory || dest.ReadOnly || dest.Linked {
		return false
	}
	var sources map[string]struct{}
	if len(items) > 1 {
		sources = make(map[string]struct{}, len(items))
	}
	for _, item := range items {
		n := t.Nodes[item]
		if n == nil || t.source.Describe(n).ReadOnly || !sameSource(item, target) || t.Parent(item) == target {
			return false
		}
		if len(items) == 1 {
			for p := target; p != ""; p = t.Parent(p) {
				if p == item {
					return false
				}
			}
			return true
		}
		sources[item] = struct{}{}
	}
	for p := target; p != ""; p = t.Parent(p) {
		if _, ok := sources[p]; ok {
			return false
		}
	}
	return true
}

// Outline reads the committed flat row order. Its first row can be a docked
// editor, which is skipped when resolving a navigation or scroll target.
type Outline interface {
	Rows() int
	Item(int) string
}

// ItemAt resolves a keyboard cursor or drag index against the committed outline.
func ItemAt(rows Outline, i int) string {
	if i >= 0 && i < rows.Rows() {
		return rows.Item(i)
	}
	return ""
}

// DragItems resolves a gesture's original row indices to top-level source items.
// A single stale row invalidates the entire gesture.
func (t *Tree) DragItems(rows Outline, indices []int) []string {
	items := make([]string, 0, len(indices))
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
func FindRow(rows Outline, start int, match func(string) bool) int {
	for i := max(0, start); i < rows.Rows(); i++ {
		if match(rows.Item(i)) {
			return i
		}
	}
	return -1
}

// RowIndex returns the index of an exact visible item, or -1.
func RowIndex(rows Outline, start int, key string) int {
	return FindRow(rows, start, func(item string) bool { return item == key })
}
