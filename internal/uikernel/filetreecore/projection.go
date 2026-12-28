package filetreecore

import (
	"slices"
	"strings"
)

// Row describes a projected directory chain or file. Children is nil for a
// leaf, and non-nil for a branch, including a directory awaiting its contents.
type Row struct {
	Parent   string
	Depth    int
	Chain    []string
	Label    string
	Children []string
}

var emptyChildren = make([]string, 0)

type sortEntry struct {
	key, name string
	dir       bool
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
	filtered := match == nil && (o.HideIgnored || o.HideDotFiles)
	rowHint := len(t.Nodes)
	if match != nil {
		rowHint = len(matches)
	} else if filtered {
		rowHint = min(len(t.Nodes), max(rootCount, 16))
	}
	t.Rows = make(map[string]Row, rowHint)
	t.Aliases = make(map[string]string, rowHint)
	var chainSlab []string
	chainUsed := 0
	chainChunk := 32
	if !filtered && rowHint > 0 {
		chainSlab = make([]string, rowHint)
	}

	var project func(any, int, string, int) []string
	project = func(parentNode any, count int, parent string, depth int) []string {
		capacity := count
		if match != nil {
			capacity = min(capacity, len(matches))
		} else if filtered {
			capacity = min(capacity, 64)
		}
		out := make([]string, 0, capacity)
		var sortBuf []sortEntry
		if o.SortByName && capacity > 1 {
			sortBuf = make([]sortEntry, 0, capacity)
		}
		for idx := range count {
			var first any
			if parentNode == nil {
				first = rootAt(idx)
			} else {
				first = t.source.ChildAt(parentNode, idx)
			}
			info := t.source.Describe(first)
			if o.excluded(info.Name, info.Ignored) || (match != nil && !matches[first]) {
				continue
			}
			cur := first
			key := t.source.Key(first)
			label := info.Name
			var chain []string
			var labelBuf strings.Builder
			for o.Compact && match == nil && info.compactChild(t.source.ChildCount(cur)) {
				child := t.source.ChildAt(cur, 0)
				next := t.source.Describe(child)
				if !next.Directory || o.excluded(next.Name, next.Ignored) {
					break
				}
				if chain == nil {
					chain = []string{key}
					labelBuf.WriteString(label)
				}
				cur, key, info = child, t.source.Key(child), next
				chain = append(chain, key)
				labelBuf.WriteString(" / ")
				labelBuf.WriteString(info.Name)
			}
			if chain == nil {
				if t.Nodes[key] == nil {
					continue
				}
				if chainUsed == len(chainSlab) {
					n := min(chainChunk, 4096)
					chainSlab = make([]string, n)
					chainUsed = 0
					if chainChunk < 4096 {
						chainChunk *= 2
					}
				}
				chainSlab[chainUsed] = key
				chain = chainSlab[chainUsed : chainUsed+1 : chainUsed+1]
				chainUsed++
			} else {
				if t.Nodes[key] == nil || t.Nodes[chain[0]] == nil {
					continue
				}
				label = labelBuf.String()
			}
			row := Row{Parent: parent, Depth: depth, Chain: chain, Label: label}
			if info.Directory {
				childCount := t.source.ChildCount(cur)
				if childCount > 0 {
					row.Children = project(cur, childCount, key, depth+1)
				} else if info.Incomplete || info.Loading || info.Failed {
					row.Children = emptyChildren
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
			if sortBuf != nil {
				sortBuf = append(sortBuf, sortEntry{
					key:  key,
					name: t.positions[chain[0]].sortName,
					dir:  info.Directory,
				})
			}
		}
		if len(sortBuf) > 1 {
			slices.SortStableFunc(sortBuf, func(left, right sortEntry) int {
				if left.dir != right.dir {
					if left.dir {
						return -1
					}
					return 1
				}
				return NaturalCompare(left.name, right.name)
			})
			for i, entry := range sortBuf {
				out[i] = entry.key
			}
		}
		return out
	}
	if rootCount > 0 && rootAt != nil {
		t.Roots = project(nil, rootCount, "", 0)
	} else {
		t.Roots = emptyChildren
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
