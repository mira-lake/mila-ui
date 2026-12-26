package filetreecore

import (
	"sort"
	"strings"
)

// Row describes a projected directory chain or file. Children is nil for a
// leaf, and non-nil for a branch, including a directory awaiting its contents.
type Row struct {
	Parent    string
	Depth     int
	Chain     []string
	Label     string
	Children  []string
	sortName  string
	directory bool
}

// Options controls which rows are included and their order among siblings.
type Options struct {
	Compact, SortByName, HideIgnored, HideDotFiles bool
}

func (o Options) excluded(name string, ignored bool) bool {
	return o.HideIgnored && ignored || o.HideDotFiles && strings.HasPrefix(name, ".")
}

func (n Node) compactChild(childCount int) bool {
	return n.Directory && !n.Incomplete && !n.Loading && !n.Failed && !n.Marked &&
		!n.ReadOnly && !n.Linked && !n.Ignored && n.SingleSourceChild && childCount == 1
}

// Project rebuilds rows and their aliases. A non-nil matcher includes a node
// when its name, literal path or an eligible descendant matches. Search opens
// the projection without changing expansion in the source tree.
func (t *Tree) Project(rootCount int, rootAt func(int) any, o Options, match func(string) bool, chosen, open Set) {
	t.options = o
	t.Rows, t.Aliases = make(map[string]Row), make(map[string]string)
	var matches map[any]bool
	if match != nil {
		matches = make(map[any]bool)
		var visit func(any) bool
		visit = func(n any) bool {
			info := t.source.Describe(n)
			if o.excluded(info.Name, info.Ignored) {
				return false
			}
			found := match(info.Name) || match(info.Path)
			for ci := range t.source.ChildCount(n) {
				found = visit(t.source.ChildAt(n, ci)) || found
			}
			if found {
				matches[n] = true
			}
			return found
		}
		if rootAt != nil {
			for i := range rootCount {
				visit(rootAt(i))
			}
		}
	}
	var project func(int, func(int) any, string, int) []string
	project = func(count int, at func(int) any, parent string, depth int) []string {
		capacity := count
		if match != nil {
			capacity = min(capacity, len(matches))
		}
		out := make([]string, 0, capacity)
		for idx := range count {
			first := at(idx)
			info := t.source.Describe(first)
			if o.excluded(info.Name, info.Ignored) || (match != nil && !matches[first]) {
				continue
			}
			cur := first
			key := t.source.Key(first)
			chain, names := []string{key}, []string{info.Name}
			for o.Compact && match == nil && info.compactChild(t.source.ChildCount(cur)) {
				child := t.source.ChildAt(cur, 0)
				next := t.source.Describe(child)
				if !next.Directory || o.excluded(next.Name, next.Ignored) {
					break
				}
				cur, key, info = child, t.source.Key(child), next
				chain, names = append(chain, key), append(names, info.Name)
			}
			if t.Nodes[key] == nil || t.Nodes[chain[0]] == nil {
				continue
			}
			row := Row{Parent: parent, Depth: depth, Chain: chain, Label: strings.Join(names, " / ")}
			if o.SortByName {
				row.sortName = t.positions[chain[0]].sortName
				row.directory = t.source.Describe(t.Nodes[key]).Directory
			}
			if info.Directory {
				childCount := t.source.ChildCount(cur)
				if childCount > 0 {
					nodeCur := cur
					row.Children = project(childCount, func(ci int) any { return t.source.ChildAt(nodeCur, ci) }, key, depth+1)
				} else {
					row.Children = make([]string, 0)
				}
				if len(row.Children) == 0 && !info.Incomplete && !info.Loading && !info.Failed {
					row.Children = nil
				}
			}
			t.Rows[key] = row
			for _, member := range chain {
				t.Aliases[member] = key
			}
			out = append(out, key)
		}
		if o.SortByName {
			sort.SliceStable(out, func(i, j int) bool {
				left, right := t.Rows[out[i]], t.Rows[out[j]]
				if left.directory != right.directory {
					return left.directory
				}
				return NaturalCompare(left.sortName, right.sortName) < 0
			})
		}
		return out
	}
	if rootCount > 0 && rootAt != nil {
		t.Roots = project(rootCount, rootAt, "", 0)
	} else {
		t.Roots = make([]string, 0)
	}
	if chosen != nil && chosen.Len() > 0 {
		var remapped [][2]string
		chosen.ForEach(func(key string) bool {
			if alias, ok := t.Aliases[key]; ok && key != alias {
				remapped = append(remapped, [2]string{key, alias})
			}
			return true
		})
		for _, pair := range remapped {
			chosen.Remove(pair[0])
			chosen.Add(pair[1])
		}
	}
	open.Clear()
	for key, row := range t.Rows {
		if match != nil && row.Children == nil {
			continue
		}
		if match != nil || *t.source.Describe(t.Nodes[row.Chain[0]]).Expanded {
			open.Add(key)
		}
	}
	t.expansionDirty = true
	clear(t.syncedOpen)
}

// VisibleAncestor returns the outermost closed ancestor of a projected row,
// the row itself if visible, or "" if it was filtered out.
func (t *Tree) VisibleAncestor(key string, open Set) string {
	row, ok := t.Rows[key]
	if !ok {
		return ""
	}
	for p := row.Parent; p != ""; p = t.Rows[p].Parent {
		if !open.Has(p) {
			key = p
		}
	}
	return key
}
