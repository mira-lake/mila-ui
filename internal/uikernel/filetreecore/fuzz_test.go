package filetreecore

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func buildFuzzEntries(data []byte, maxNodes int) ([]*entry, []*entry) {
	if len(data) == 0 {
		return nil, nil
	}
	n := int(data[0]) % (maxNodes + 1)
	if n == 0 {
		return nil, nil
	}
	names := []string{
		"src", "pkg", "cmd", ".hidden", ".git", "part2", "part10", "part02",
		"README", "file1", "file01", "a", "B", "dir",
	}
	all := make([]*entry, 0, n)
	var roots []*entry
	var dirs []*entry
	for i := range n {
		b1 := data[(i*3+1)%len(data)]
		b2 := data[(i*3+2)%len(data)]
		b3 := data[(i*3+3)%len(data)]

		stable := "s" + strconv.Itoa(int(b1%12))
		key := stable + ":n" + strconv.Itoa(i)
		name := names[int(b1)%len(names)]
		e := &entry{
			key:  key,
			open: b2&1 != 0,
		}
		e.Name = name
		e.Path = "/p/" + stable + "/" + name + "/" + strconv.Itoa(i)
		e.Expanded = &e.open
		isDir := b2&2 != 0
		e.Directory = isDir
		e.Ignored = b2&4 != 0
		e.ReadOnly = b2&8 != 0
		e.Linked = b2&16 != 0
		if isDir {
			e.Incomplete = b2&32 != 0
			e.Loading = b2&64 != 0
			e.Failed = b2&128 != 0
			e.Marked = b3&1 != 0
			e.SingleSourceChild = b3&2 != 0
		}
		all = append(all, e)
		if len(dirs) == 0 || b3%4 == 0 {
			roots = append(roots, e)
		} else {
			parent := dirs[int(b3>>2)%len(dirs)]
			parent.children = append(parent.children, e)
		}
		if isDir {
			dirs = append(dirs, e)
		}
	}
	return roots, all
}

func preorderKeys(roots []*entry) []string {
	var out []string
	var walk func([]*entry)
	walk = func(list []*entry) {
		for _, e := range list {
			out = append(out, e.key)
			walk(e.children)
		}
	}
	walk(roots)
	return out
}

func FuzzNaturalCompareOrder(f *testing.F) {
	f.Add("part2", "part10", "part02")
	f.Add("a0009", "a10", "a010")
	f.Add("", "0", "00")
	f.Add("file999999999999999999999", "file1000000000000000000000", "file999999999999999999998")
	f.Add("a1b2", "a01b2", "a1b02")

	f.Fuzz(func(t *testing.T, a, b, c string) {
		if NaturalCompare(a, a) != 0 {
			t.Fatalf("NaturalCompare(%q, %q) != 0", a, a)
		}
		ab := NaturalCompare(a, b)
		ba := NaturalCompare(b, a)
		if ab != -ba {
			t.Fatalf("antisymmetry violated: cmp(%q,%q)=%d cmp(%q,%q)=%d", a, b, ab, b, a, ba)
		}
		bc := NaturalCompare(b, c)
		ac := NaturalCompare(a, c)
		if ab <= 0 && bc <= 0 && ac > 0 {
			t.Fatalf("transitivity violated: %q <= %q <= %q but cmp(a,c)=%d", a, b, c, ac)
		}
		if ab < 0 && bc <= 0 && ac >= 0 {
			t.Fatalf("strict transitivity violated: %q < %q <= %q but cmp(a,c)=%d", a, b, c, ac)
		}
		if ab == 0 && bc == 0 && ac != 0 {
			t.Fatalf("equivalence transitivity violated: %q == %q == %q but cmp(a,c)=%d", a, b, c, ac)
		}
	})
}

func FuzzTreeProjectionAndExpansion(f *testing.F) {
	f.Add([]byte{10, 0, 2, 2, 1, 3, 2, 2, 6, 4, 3, 1, 1, 4, 34, 2, 5, 0, 8, 6, 2, 6, 7, 10, 2, 8, 2, 12, 9, 0, 3}, uint8(0b11111), "part")
	f.Add([]byte{6, 3, 2, 2, 0, 2, 2, 1, 2, 2, 2, 0, 0, 4, 1, 1, 5, 2, 3}, uint8(0b00101), "")
	f.Add([]byte{0}, uint8(0), "")
	f.Add([]byte{8, 1, 3, 2, 2, 3, 6, 3, 3, 10, 4, 2, 14, 5, 0, 2, 6, 4, 6, 7, 8, 10, 8, 32, 14}, uint8(0b01011), "src")

	f.Fuzz(func(t *testing.T, data []byte, optFlags uint8, query string) {
		roots, all := buildFuzzEntries(data, 48)
		tree := New(entrySource{})
		chosen := choice{}
		for i, e := range all {
			if i%3 == 0 {
				chosen.Add(e.key)
			}
		}
		cursor := ""
		if len(all) > 0 {
			cursor = all[len(all)/2].key
		}
		gotCursor := tree.Reindex(len(roots), entryAt(roots), nil, chosen, cursor)
		if gotCursor != cursor {
			t.Fatalf("initial Reindex cursor=%q want %q", gotCursor, cursor)
		}

		opts := Options{
			Compact:      optFlags&1 != 0,
			SortByName:   optFlags&2 != 0,
			HideIgnored:  optFlags&4 != 0,
			HideDotFiles: optFlags&8 != 0,
		}
		useSearch := optFlags&16 != 0 && query != ""
		var match func(string) bool
		if useSearch {
			q := query
			if len(q) > 8 {
				q = q[:8]
			}
			match = func(s string) bool { return strings.Contains(s, q) }
		}

		// Record original host expansion states to verify search does not mutate them.
		origExpanded := make(map[string]bool, len(all))
		for _, e := range all {
			origExpanded[e.key] = e.open
		}

		open := choice{}
		tree.Project(len(roots), entryAt(roots), opts, match, chosen, open)

		// Independent reference oracle for Project.
		excluded := func(e *entry) bool {
			return (opts.HideIgnored && e.Ignored) || (opts.HideDotFiles && strings.HasPrefix(e.Name, "."))
		}
		oracleMatches := make(map[*entry]bool)
		if match != nil {
			var scan func(*entry) bool
			scan = func(e *entry) bool {
				if excluded(e) {
					return false
				}
				hit := match(e.Name) || match(e.Path)
				for _, c := range e.children {
					if scan(c) {
						hit = true
					}
				}
				if hit {
					oracleMatches[e] = true
				}
				return hit
			}
			for _, r := range roots {
				scan(r)
			}
		}

		oracleRows := make(map[string]Row)
		oracleAliases := make(map[string]string)
		var oracleProject func([]*entry, string, int) []string
		oracleProject = func(list []*entry, parent string, depth int) []string {
			type item struct {
				key      string
				sortName string
				dir      bool
			}
			var items []item
			for _, first := range list {
				if excluded(first) || (match != nil && !oracleMatches[first]) {
					continue
				}
				cur := first
				chain := []string{first.key}
				label := first.Name
				for opts.Compact && match == nil && cur.Directory && !cur.Incomplete && !cur.Loading &&
					!cur.Failed && !cur.Marked && !cur.ReadOnly && !cur.Linked && !cur.Ignored &&
					cur.SingleSourceChild && len(cur.children) == 1 {
					next := cur.children[0]
					if !next.Directory || excluded(next) {
						break
					}
					cur = next
					chain = append(chain, cur.key)
					label += " / " + cur.Name
				}
				row := Row{Parent: parent, Depth: depth, Chain: chain, Label: label}
				if cur.Directory {
					if len(cur.children) > 0 {
						row.Children = oracleProject(cur.children, cur.key, depth+1)
					}
					if len(row.Children) == 0 {
						if cur.Incomplete || cur.Loading || cur.Failed {
							row.Children = []string{}
						} else {
							row.Children = nil
						}
					}
				}
				oracleRows[cur.key] = row
				for _, m := range chain {
					oracleAliases[m] = cur.key
				}
				items = append(items, item{
					key:      cur.key,
					sortName: strings.ToLower(first.Name),
					dir:      cur.Directory,
				})
			}
			if opts.SortByName && len(items) > 1 {
				slices.SortStableFunc(items, func(a, b item) int {
					if a.dir != b.dir {
						if a.dir {
							return -1
						}
						return 1
					}
					return NaturalCompare(a.sortName, b.sortName)
				})
			}
			out := make([]string, len(items))
			for i, it := range items {
				out[i] = it.key
			}
			return out
		}
		oracleRoots := oracleProject(roots, "", 0)

		if !slices.Equal(tree.Roots, oracleRoots) {
			t.Fatalf("Roots mismatch: got %v want %v", tree.Roots, oracleRoots)
		}
		if len(tree.Rows) != len(oracleRows) {
			t.Fatalf("len(Rows)=%d want %d", len(tree.Rows), len(oracleRows))
		}
		for k, wantRow := range oracleRows {
			gotRow, ok := tree.Rows[k]
			if !ok {
				t.Fatalf("missing row %q", k)
			}
			if gotRow.Parent != wantRow.Parent || gotRow.Depth != wantRow.Depth || gotRow.Label != wantRow.Label ||
				!slices.Equal(gotRow.Chain, wantRow.Chain) || !slices.Equal(gotRow.Children, wantRow.Children) ||
				(gotRow.Children == nil) != (wantRow.Children == nil) {
				t.Fatalf("row %q mismatch:\n got=%+v (nilChildren=%v)\nwant=%+v (nilChildren=%v)",
					k, gotRow, gotRow.Children == nil, wantRow, wantRow.Children == nil)
			}
		}
		if len(tree.Aliases) != len(oracleAliases) {
			t.Fatalf("len(Aliases)=%d want %d", len(tree.Aliases), len(oracleAliases))
		}
		for m, wantTarget := range oracleAliases {
			if tree.Aliases[m] != wantTarget {
				t.Fatalf("Alias[%q]=%q want %q", m, tree.Aliases[m], wantTarget)
			}
		}

		// Search projection must not alter persisted host expansion state.
		for _, e := range all {
			if e.open != origExpanded[e.key] {
				t.Fatalf("Project mutated host expansion for %q: %v -> %v", e.key, origExpanded[e.key], e.open)
			}
		}

		// Derive expected open set and visible preorder independently from
		// oracleRoots, oracleRows, and original host expansion values.
		wantOpen := make(map[string]bool)
		for k, row := range oracleRows {
			if match != nil {
				if row.Children != nil {
					wantOpen[k] = true
				}
			} else if origExpanded[row.Chain[0]] {
				wantOpen[k] = true
			}
		}
		if open.Len() != len(wantOpen) {
			t.Fatalf("open set len=%d want %d", open.Len(), len(wantOpen))
		}
		for k := range wantOpen {
			if !open.Has(k) {
				t.Fatalf("open set missing expected key %q", k)
			}
		}
		var wantVis []string
		var walkOracleVis func([]string)
		walkOracleVis = func(keys []string) {
			for _, k := range keys {
				wantVis = append(wantVis, k)
				if wantOpen[k] {
					walkOracleVis(oracleRows[k].Children)
				}
			}
		}
		walkOracleVis(oracleRoots)

		var vis []string
		tree.Visible(open, func(k string) bool {
			vis = append(vis, k)
			return true
		})
		if !slices.Equal(vis, wantVis) {
			t.Fatalf("Visible mismatch:\n got=%v\nwant=%v", vis, wantVis)
		}
		for _, k := range vis {
			if gotAnc := tree.VisibleAncestor(k, open); gotAnc != k {
				t.Fatalf("VisibleAncestor(%q) = %q, want self for visible row", k, gotAnc)
			}
		}

		// Verify Revealable against independent ancestor walk.
		for _, e := range all {
			wantRev := true
			for k := e.key; k != ""; k = tree.Parent(k) {
				node := tree.Nodes[k].(*entry)
				if excluded(node) {
					wantRev = false
					break
				}
			}
			if got := tree.Revealable(e.key); got != wantRev {
				t.Fatalf("Revealable(%q) = %v want %v", e.key, got, wantRev)
			}
		}
		if tree.Revealable("") || tree.Revealable("nonexistent") {
			t.Fatal("Revealable returned true for empty/missing key")
		}

		// Verify RememberOpen / ExpansionChanged and deterministic ApplyOpen / ExpandAncestors / CollapseAll.
		if !tree.ExpansionChanged(open) {
			t.Fatal("fresh projection must report ExpansionChanged=true")
		}
		tree.RememberOpen(open)
		if tree.ExpansionChanged(open) {
			t.Fatal("immediately after RememberOpen, ExpansionChanged must be false")
		}
		// ApplyOpen in deterministic sorted row-key order across all projected rows.
		rowKeys := make([]string, 0, len(oracleRows))
		for k := range oracleRows {
			rowKeys = append(rowKeys, k)
		}
		slices.Sort(rowKeys)
		for _, k := range rowKeys {
			row := oracleRows[k]
			_ = tree.ApplyOpen(k, true)
			for _, m := range row.Chain {
				if !*tree.source.Describe(tree.Nodes[m]).Expanded {
					t.Fatalf("ApplyOpen(%q, true) left member %q closed", k, m)
				}
			}
		}
		if len(all) > 0 {
			target := all[len(all)-1].key
			tree.CollapseAll(target)
			for _, e := range all {
				if e.open {
					t.Fatalf("CollapseAll left %q open", e.key)
				}
			}
			tree.ExpandAncestors(target)
			for p := tree.Parent(target); p != ""; p = tree.Parent(p) {
				if !tree.Nodes[p].(*entry).open {
					t.Fatalf("ExpandAncestors(%q) left ancestor %q closed", target, p)
				}
			}
			if tree.Nodes[target].(*entry).open {
				t.Fatalf("ExpandAncestors(%q) opened the target itself", target)
			}
		}
	})
}

func FuzzTreeSelectionReindexAndMove(f *testing.F) {
	f.Add([]byte{12, 0, 2, 1, 1, 2, 2, 2, 0, 3, 3, 10, 4, 4, 0, 5, 5, 2, 6, 0, 1, 7, 2, 8},
		[]byte{10, 0, 2, 0, 1, 2, 4, 2, 0, 6, 8, 2, 8, 9, 0, 2},
		[]byte{0, 1, 2, 3, 4, 5, 6, 7})
	f.Add([]byte{4, 1, 2, 0, 1, 0, 4, 2, 2, 0, 3, 8, 4},
		[]byte{4, 1, 2, 0, 1, 0, 4, 2, 2, 0, 3, 8, 4},
		[]byte{5, 0, 2, 1})

	f.Fuzz(func(t *testing.T, snap1, snap2, ops []byte) {
		roots1, all1 := buildFuzzEntries(snap1, 32)
		tree := New(entrySource{})
		chosen := choice{}
		for i, e := range all1 {
			if i < len(ops) && ops[i]&1 != 0 {
				chosen.Add(e.key)
			}
		}
		cursor := ""
		if len(all1) > 0 && len(ops) > 0 {
			cursor = all1[int(ops[0])%len(all1)].key
		}
		tree.Reindex(len(roots1), entryAt(roots1), nil, chosen, cursor)

		// Snapshot 1 unique stable-key table for rename oracle.
		oldByStable := make(map[string]string)
		for _, e := range all1 {
			st := entrySource{}.StableKey(e.key)
			if _, dup := oldByStable[st]; dup {
				oldByStable[st] = ""
			} else {
				oldByStable[st] = e.key
			}
		}
		prevChosen := make(map[string]bool, chosen.Len())
		chosen.ForEach(func(k string) bool {
			prevChosen[k] = true
			return true
		})

		// Reindex into snapshot 2 with slightly shifted keys to exercise renames.
		roots2, all2 := buildFuzzEntries(snap2, 32)
		for i, e := range all2 {
			if i < len(ops) && ops[i]&2 != 0 {
				e.key += "_renamed"
			}
		}
		newNodes := make(map[string]*entry, len(all2))
		newByStable := make(map[string]string)
		for _, e := range all2 {
			newNodes[e.key] = e
			st := entrySource{}.StableKey(e.key)
			if _, dup := newByStable[st]; dup {
				newByStable[st] = ""
			} else {
				newByStable[st] = e.key
			}
		}
		oracleFollow := func(k string) string {
			if newNodes[k] != nil {
				return k
			}
			if k == "" {
				return ""
			}
			st := entrySource{}.StableKey(k)
			if oldByStable[st] != k {
				return ""
			}
			return newByStable[st]
		}
		wantCursor := oracleFollow(cursor)
		wantChosen := make(map[string]bool)
		for k := range prevChosen {
			if next := oracleFollow(k); next != "" {
				wantChosen[next] = true
			}
		}

		gotCursor := tree.Reindex(len(roots2), entryAt(roots2), nil, chosen, cursor)
		if gotCursor != wantCursor {
			t.Fatalf("Reindex cursor=%q want %q", gotCursor, wantCursor)
		}
		if chosen.Len() != len(wantChosen) {
			t.Fatalf("Reindex chosen len=%d want %d", chosen.Len(), len(wantChosen))
		}
		for k := range wantChosen {
			if !chosen.Has(k) {
				t.Fatalf("Reindex lost expected chosen key %q", k)
			}
		}

		// Independent selection preorder derived directly from roots2 (not tree.order).
		snap2Order := preorderKeys(roots2)
		var wantSel []string
		for _, k := range snap2Order {
			if wantChosen[k] {
				wantSel = append(wantSel, k)
			}
		}
		gotSel := tree.Selection(chosen)
		if !slices.Equal(gotSel, wantSel) {
			t.Fatalf("Selection=%v want %v", gotSel, wantSel)
		}
		if len(wantSel) == 0 && gotSel != nil {
			t.Fatalf("empty Selection must be nil, got %v", gotSel)
		}
		if len(gotSel) > 0 {
			gotSel[0] = "tampered"
			if again := tree.Selection(chosen); !slices.Equal(again, wantSel) {
				t.Fatalf("Selection aliased internal slice: %v != %v", again, wantSel)
			}
		}

		// Project & test Restore.
		open := choice{}
		tree.Project(len(roots2), entryAt(roots2), Options{Compact: len(ops) > 0 && ops[0]&4 != 0}, nil, chosen, open)
		if len(all2) > 0 {
			prev := all2[len(all2)-1].key
			restored := tree.Restore(prev, chosen, open)
			if restored != "" {
				if _, ok := tree.Rows[restored]; !ok {
					t.Fatalf("Restore(%q) returned non-projected row %q", prev, restored)
				}
				if gotAnc := tree.VisibleAncestor(restored, open); gotAnc != restored {
					t.Fatalf("Restore(%q) returned hidden row %q (visible ancestor %q)", prev, restored, gotAnc)
				}
			}
		}

		// TopItems oracle.
		if len(all2) > 0 {
			cand := make([]string, 0, min(len(ops), 16))
			for i := 0; i < len(ops) && i < 16; i++ {
				cand = append(cand, all2[int(ops[i])%len(all2)].key)
			}
			inCand := make(map[string]bool, len(cand))
			for _, k := range cand {
				inCand[k] = true
			}
			var wantTop []string
			for _, k := range cand {
				covered := false
				for p := tree.Parent(k); p != ""; p = tree.Parent(p) {
					if inCand[p] {
						covered = true
						break
					}
				}
				if !covered {
					wantTop = append(wantTop, k)
				}
			}
			gotTop := tree.TopItems(cand)
			if !slices.Equal(gotTop, wantTop) {
				t.Fatalf("TopItems(%v) = %v want %v", cand, gotTop, wantTop)
			}

			// DragItems & CanMove oracle.
			flat := make(outline, 0, len(snap2Order)+1)
			flat = append(flat, "docked-editor")
			flat = append(flat, snap2Order...)
			idxs := make([]int, 0, min(len(ops), 8))
			allValid := true
			var dragKeys []string
			for i := 0; i < len(ops) && i < 8; i++ {
				idx := int(ops[i])%(len(flat)+2) - 1
				idxs = append(idxs, idx)
				key := ItemAt(flat, idx)
				if tree.Nodes[key] == nil {
					allValid = false
				} else {
					dragKeys = append(dragKeys, key)
				}
			}
			gotDrag := tree.DragItems(flat, idxs)
			if !allValid {
				if gotDrag != nil {
					t.Fatalf("DragItems with stale index returned %v want nil", gotDrag)
				}
			} else if !slices.Equal(gotDrag, tree.TopItems(dragKeys)) {
				t.Fatalf("DragItems=%v want %v", gotDrag, tree.TopItems(dragKeys))
			}

			// CanMove oracle.
			target := all2[len(all2)/2].key
			sameSource := func(a, b string) bool {
				return entrySource{}.StableKey(a) != "s0" && entrySource{}.StableKey(b) != "s0"
			}
			oracleCanMove := func(items []string, tgt string) bool {
				tNode := newNodes[tgt]
				if tNode == nil || len(items) == 0 || !tNode.Directory || tNode.ReadOnly || tNode.Linked {
					return false
				}
				for _, it := range items {
					iNode := newNodes[it]
					if iNode == nil || iNode.ReadOnly || !sameSource(it, tgt) || tree.Parent(it) == tgt {
						return false
					}
					for p := tgt; p != ""; p = tree.Parent(p) {
						if p == it {
							return false
						}
					}
				}
				return true
			}
			if got, want := tree.CanMove(cand, target, sameSource), oracleCanMove(cand, target); got != want {
				t.Fatalf("CanMove(%v, %q) = %v want %v", cand, target, got, want)
			}
		}
	})
}
