package menucore

import (
	"strings"
	"testing"
)

func TestEmptyActionAncestorBlocksConfirmation(t *testing.T) {
	actions := testActionList{{children: testActionList{{id: "delete", hasConfirm: true, hasInvoke: true}}}}
	path := ActionPath{Root: ActionStep{Key: IdentityKey{Occurrence: 1}}, Deep: []ActionStep{{Key: IdentityKey{ID: "delete", Occurrence: 1}}}}
	if _, idx := ResolveActionPath(actions, path); idx >= 0 {
		t.Error("resolved path through disabled parent")
	}
}

func sharedMenu(depth int) searchTestGroupList {
	tree := searchTestGroupList{{items: []searchTestEntry{{meta: SearchEntryMeta{ID: "leaf", Label: "A"}}}}}
	for range depth {
		tree = searchTestGroupList{{items: []searchTestEntry{
			{meta: SearchEntryMeta{ID: "left", Label: "A", HasChildren: true}, children: tree},
			{meta: SearchEntryMeta{ID: "right", Label: "A", HasChildren: true}, children: tree},
		}}}
	}
	return tree
}

func sharedMenuWidth(tree searchTestGroupList) int {
	leaves := 0
	ControlSubmenuWidth(tree, true, false, 600,
		func(GroupList, int) float32 { return 0 },
		func(GroupList, int, int) (string, bool) { return "A", false },
		func(g GroupList, gi, ii int, _ bool) (float32, float32) {
			if g.EntryID(gi, ii) == "leaf" {
				leaves++
			}
			return 70, 0
		}, func(string) float32 { return 20 })
	return leaves
}

func TestSharedMenuTraversal(t *testing.T) {
	const depth = 10
	tree := sharedMenu(depth)
	var scratch SearchScratch
	matches, levels := filterSearchTestTree(&scratch, tree, "xyz")
	if len(matches) != 0 || len(levels) > 1+2*depth {
		t.Errorf("miss returned %d groups, visited %d levels", len(matches), len(levels))
	}
	scratch.Reset()
	if len(scratch.misses) != 0 {
		t.Error("reset retained missed levels")
	}
	if n := sharedMenuWidth(tree); n != 1 {
		t.Errorf("measured shared leaf %d times", n)
	}
}

func BenchmarkSharedMenuMiss(b *testing.B) {
	tree := sharedMenu(10)
	var scratch SearchScratch
	for b.Loop() {
		filterSearchTestTree(&scratch, tree, "xyz")
	}
}

func BenchmarkSharedMenuWidth(b *testing.B) {
	tree := sharedMenu(10)
	for b.Loop() {
		sharedMenuWidth(tree)
	}
}

func longMenuSearch() func() []FilteredGroup {
	var scratch SearchScratch
	text := strings.Repeat("A", 512)
	query := strings.Repeat("b", 257)
	return func() []FilteredGroup {
		return FilterGroups(&scratch, query, func(int) int { return 1 }, func(int, int) (string, int) { return "g", 1000 },
			func(int, int, int) SearchEntryMeta {
				return SearchEntryMeta{Label: text, Value: text, Description: text}
			}, nil, nil)
	}
}

func TestLongMenuSearchAllocations(t *testing.T) {
	search := longMenuSearch()
	if n := testing.AllocsPerRun(3, func() {
		if len(search()) != 0 {
			t.Fatal("unexpected match")
		}
	}); n > 10 {
		t.Fatalf("long query allocates %g times", n)
	}
}

func BenchmarkLongMenuSearch(b *testing.B) {
	search := longMenuSearch()
	for b.Loop() {
		search()
	}
}

// The first path through B stops at the back edge to A. A direct visit
// to B can still reach A's leaf, under a different category.
func TestSharedMenuBackEdge(t *testing.T) {
	a := searchTestGroupList{{items: []searchTestEntry{
		{meta: SearchEntryMeta{ID: "b", HasChildren: true}},
		{meta: SearchEntryMeta{ID: "leaf", Label: "match"}},
	}}}
	b := searchTestGroupList{{items: []searchTestEntry{{meta: SearchEntryMeta{ID: "a", HasChildren: true}, children: a}}}}
	a[0].items[0].children = b
	root := searchTestGroupList{{items: []searchTestEntry{
		{meta: SearchEntryMeta{ID: "first", Label: "A", HasChildren: true}, children: a},
		{meta: SearchEntryMeta{ID: "second", Label: "B", HasChildren: true}, children: b},
	}}}
	var scratch SearchScratch
	matches, _ := filterSearchTestTree(&scratch, root, "match")
	if len(matches) != 1 || matches[0].Count != 2 {
		t.Fatalf("lost match after back edge: %v", matches)
	}
	if n := sharedMenuWidth(root); n != 2 {
		t.Fatalf("measured %d leaves after back edge, want 2", n)
	}
}

func TestDynamicMenuSearchMiss(t *testing.T) {
	// Sibling providers share a slice but supply different grandchildren.
	var scratch SearchScratch
	groups := FilterGroups(&scratch, "hit",
		func(int) int { return 1 },
		func(level, _ int) (string, int) {
			if level == 0 {
				return "", 2
			}
			return "", 1
		},
		func(level, _, _ int) SearchEntryMeta {
			if level == 4 {
				return SearchEntryMeta{Label: "hit"}
			}
			return SearchEntryMeta{HasChildren: level < 3}
		},
		func(level int) (any, bool) {
			if level == 1 || level == 2 {
				return "shared", false
			}
			return level, level >= 3
		},
		func(level, _, row int, _ PathStep) (int, bool) {
			if level == 0 {
				return 1 + row, true
			}
			return 2 + level, true
		})
	if len(groups) != 1 || groups[0].Count != 1 || scratch.Items(groups[0])[0].OrigItem != 1 {
		t.Fatalf("dynamic hit lost: %v", groups)
	}
}

func TestSearchReleasesMissesOnReturn(t *testing.T) {
	var scratch SearchScratch
	for _, n := range []int{1, maxSearchScratchCap + 1} {
		items := make([]searchTestEntry, n)
		for i := range items {
			items[i] = searchTestEntry{meta: SearchEntryMeta{ID: "branch", HasChildren: true}, children: sharedMenu(0)}
		}
		filterSearchTestTree(&scratch, searchTestGroupList{{items: items}}, "absent")
		if len(scratch.misses) > 0 || n > maxSearchScratchCap && scratch.misses != nil {
			t.Errorf("retained miss table for %d branches", n)
		}
	}
}

func TestWidthScanOnlyPadsMeasuredCommands(t *testing.T) {
	scan := widthScan{rowWidth: func(GroupList, int, int, bool) (float32, float32) { return 10, 250 }}
	scan.measure(nil, 0, 0, true, 0)
	if got := scan.width(); got != 260 {
		t.Fatalf("command already included leading slot, got %g", got)
	}
	scan.measure(nil, 0, 0, false, 0)
	if got := scan.width(); got != 260+iconDefaultSize+ItemGap {
		t.Fatalf("missing slot, got %g", got)
	}
}

func TestSharedMenuExpansionLimit(t *testing.T) {
	const depth = 14
	tree := sharedMenu(depth)
	var scratch SearchScratch
	matches, _ := filterSearchTestTree(&scratch, tree, "a")
	if len(matches) != 1 || matches[0].Count <= 100 || matches[0].Count > expansionBudget {
		t.Errorf("unexpected shared matches: %v", matches)
	}
	bottom := tree
	for range depth {
		bottom = bottom[0].items[0].children
	}
	bottom[0].items = append(bottom[0].items, searchTestEntry{meta: SearchEntryMeta{ID: "back", HasChildren: true}, children: tree})
	_, levels := filterSearchTestTree(&scratch, tree, "absent")
	if len(levels) > 1+expansionBudget {
		t.Errorf("visited %d levels on a miss", len(levels))
	}
	if n := sharedMenuWidth(tree); n < 1 || n > expansionBudget {
		t.Errorf("measured shared leaf %d times", n)
	}
}

func TestSearchBudgetTruncationPreservesRootMatchesAndStopsCleanly(t *testing.T) {
	// Build a uniform 4-level tree (2 groups x 3 items per level) whose 6 root
	// branches consume 6 * 301 = 1806 descendant budget units (> expansionBudget),
	// followed by a trailing root leaf that must still match after budget runs out.
	var build func(depth int) []searchTestGroup
	build = func(depth int) []searchTestGroup {
		gs := make([]searchTestGroup, 2)
		for gi := range gs {
			items := make([]searchTestEntry, 3)
			for ii := range items {
				var ch []searchTestGroup
				if depth < 3 {
					ch = build(depth + 1)
				}
				items[ii] = searchTestEntry{
					meta: SearchEntryMeta{
						ID:          "ed",
						Label:       "Ask",
						HasChildren: len(ch) > 0,
					},
					children: ch,
				}
			}
			gs[gi] = searchTestGroup{id: "gd", items: items}
		}
		return gs
	}
	root := build(0)
	root = append(root, searchTestGroup{
		id:    "tail-root",
		items: []searchTestEntry{{meta: SearchEntryMeta{ID: "root-tail", Label: "Ask"}}},
	})

	var scratch SearchScratch
	fg, _ := filterSearchTestTree(&scratch, root, "A")
	if len(fg) != 3 {
		t.Fatalf("filtered group count = %d, want 3", len(fg))
	}
	// First 5 root branches yield 1 + 216 = 217 hits each; 6th yields 1 + 210 = 211 hits
	// (6 leaves truncated by expansionBudget = 1800); trailing root leaf still matches.
	total := 0
	for _, g := range fg {
		total += len(scratch.Items(g))
	}
	if want := 5*217 + 211 + 1; total != want {
		t.Fatalf("total matches = %d, want %d", total, want)
	}
	tailItems := scratch.Items(fg[2])
	if len(tailItems) != 1 || tailItems[0].Promoted || tailItems[0].Path.Root.Entry.ID != "root-tail" {
		t.Fatalf("trailing root match lost after budget exhaustion: %+v", tailItems)
	}

	// Verify every promoted entry still resolves to a valid leaf in the tree.
	for _, g := range fg {
		for _, fe := range scratch.Items(g) {
			gl, gi, ii, _ := ResolveEntryPath(searchTestGroupList(root), CloneEntryPath(fe.Path))
			if gl == nil {
				t.Fatalf("ResolveEntryPath failed for %+v", fe.Path)
			}
			if fe.Promoted && len(gl.(searchTestGroupList)[gi].items[ii].children) != 0 {
				t.Fatalf("promoted path resolved to non-leaf: %+v", fe.Path)
			}
		}
	}

	// Reusing scratch resets the budget identically.
	fg2, _ := filterSearchTestTree(&scratch, root, "A")
	total2 := 0
	for _, g := range fg2 {
		total2 += len(scratch.Items(g))
	}
	if total2 != total {
		t.Fatalf("reused scratch total = %d, want %d", total2, total)
	}
}
