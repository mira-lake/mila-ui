package filetreecore

import (
	"sort"
	"strings"
)

// Row describes a projected directory chain or file. Children is nil for a
// leaf, and non-nil for a branch, including a directory awaiting its contents.
type Row[K comparable] struct {
	Parent    K
	Depth     int
	Chain     []K
	Label     string
	Children  []K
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

func (n Node[N]) compactChild() bool {
	return n.Directory && !n.Incomplete && !n.Loading && !n.Failed && !n.Marked &&
		!n.ReadOnly && !n.Linked && !n.Ignored && n.SingleSourceChild && len(n.Children) == 1
}

// Project rebuilds rows and their aliases. A non-nil matcher includes a node
// when its name, literal path or an eligible descendant matches. Search opens
// the projection without changing expansion in the source tree.
func (t *Tree[K, N]) Project(roots []*N, o Options, match func(string) bool, chosen, open Set[K]) {
	t.options = o
	t.Rows, t.Aliases = make(map[K]Row[K]), make(map[K]K)
	var matches map[*N]bool
	if match != nil {
		matches = make(map[*N]bool)
		var visit func(*N) bool
		visit = func(n *N) bool {
			info := t.describe(n)
			if o.excluded(info.Name, info.Ignored) {
				return false
			}
			found := match(info.Name) || match(info.Path)
			for _, child := range info.Children {
				found = visit(child) || found
			}
			if found {
				matches[n] = true
			}
			return found
		}
		for _, root := range roots {
			visit(root)
		}
	}
	var project func([]*N, K, int) []K
	project = func(nodes []*N, parent K, depth int) []K {
		capacity := len(nodes)
		if match != nil {
			capacity = min(capacity, len(matches))
		}
		out := make([]K, 0, capacity)
		for _, first := range nodes {
			info := t.describe(first)
			if o.excluded(info.Name, info.Ignored) || (match != nil && !matches[first]) {
				continue
			}
			key := t.key(first)
			chain, names := []K{key}, []string{info.Name}
			for o.Compact && match == nil && info.compactChild() {
				child := info.Children[0]
				next := t.describe(child)
				if !next.Directory || o.excluded(next.Name, next.Ignored) {
					break
				}
				key, info = t.key(child), next
				chain, names = append(chain, key), append(names, info.Name)
			}
			if t.Nodes[key] == nil || t.Nodes[chain[0]] == nil {
				continue
			}
			row := Row[K]{Parent: parent, Depth: depth, Chain: chain, Label: strings.Join(names, " / ")}
			if o.SortByName {
				row.sortName = t.positions[chain[0]].sortName
				row.directory = t.describe(t.Nodes[key]).Directory
			}
			if info.Directory {
				row.Children = project(info.Children, key, depth+1)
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
			sort.SliceStable(out, func(_i, _j int) bool {
				return func(a, b K) int {
					left, right := t.Rows[a], t.Rows[b]
					if left.directory != right.directory {
						if left.directory {
							return -1
						}
						return 1
					}
					return NaturalCompare(left.sortName, right.sortName)
				}(out[_i], out[_j]) < 0
			},
			)
		}
		return out
	}
	var zero K
	t.Roots = project(roots, zero, 0)
	for key := range chosen.All() {
		if alias, ok := t.Aliases[key]; ok && key != alias {
			chosen.Remove(key)
			chosen.Add(alias)
		}
	}
	open.Clear()
	for key, row := range t.Rows {
		if match != nil || *t.describe(t.Nodes[row.Chain[0]]).Expanded {
			open.Add(key)
		}
	}
	t.expansionDirty = true
	clear(t.syncedOpen)
}

// VisibleAncestor returns the outermost closed ancestor of a projected row,
// the row itself if visible, or zero if it was filtered out.
func (t *Tree[K, N]) VisibleAncestor(key K, open Set[K]) K {
	var zero K
	row, ok := t.Rows[key]
	if !ok {
		return zero
	}
	for p := row.Parent; p != zero; p = t.Rows[p].Parent {
		if !open.Has(p) {
			key = p
		}
	}
	return key
}
