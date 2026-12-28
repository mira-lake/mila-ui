package pickercore

import (
	"slices"
	"strconv"
	"testing"
)

type testTreeNode struct {
	ID          string
	Label       string
	Description string
	IconTag     string
	Selectable  bool
	Disabled    bool
	Children    []testTreeNode
}

func inspectTestTree(n *testTreeNode) (TreeNodeMeta, []testTreeNode) {
	return TreeNodeMeta{
		ID:          n.ID,
		Label:       n.Label,
		Description: n.Description,
		Selectable:  n.Selectable,
		Disabled:    n.Disabled,
	}, n.Children
}

func sampleTree() []testTreeNode {
	return []testTreeNode{
		{
			ID: "group", Label: "Category",
			Children: []testTreeNode{
				{ID: "a", Label: "Alpha", Description: "First leaf", Selectable: true},
				{
					ID: "nested", Label: "Branch", Selectable: true,
					Children: []testTreeNode{
						{ID: "b", Label: "Beta", Selectable: true},
					},
				},
				{ID: "locked", Label: "Locked", Selectable: true, Disabled: true},
				{ID: "c", Label: "Gamma", Selectable: true},
			},
		},
		{ID: "last", Label: "Last", Selectable: true},
	}
}

func TestTreeIndexDedupCyclesDepthAndLabels(t *testing.T) {
	BuildTreeIndex[testTreeNode](nil, sampleTree(), nil, nil)

	// Empty IDs, duplicate branches (and hidden children inside duplicates), and parent whose children all drop.
	nodes := append(sampleTree(),
		testTreeNode{ID: "", Label: "Empty Root", Children: []testTreeNode{{ID: "orphan", Label: "Orphan"}}},
		testTreeNode{ID: "group", Label: "Dup Category", Children: []testTreeNode{{ID: "hidden-dup", Label: "Hidden"}}},
		testTreeNode{ID: "empty-parent", Label: "Only Bad Children", Selectable: true, Children: []testTreeNode{
			{ID: "", Label: "Bad"},
			{ID: "a", Label: "Dup Alpha"},
		}},
	)
	var idx TreeIndex
	BuildTreeIndex(&idx, nodes, inspectTestTree, nil)
	if _, ok := idx.ByID["hidden-dup"]; ok {
		t.Fatal("descendant of duplicate branch leaked into index")
	}
	if _, ok := idx.ByID["orphan"]; ok {
		t.Fatal("descendant of empty-ID branch leaked into index")
	}
	epIdx, ok := idx.ByID["empty-parent"]
	if !ok || idx.Nodes[epIdx].HasChildren {
		t.Fatalf("empty-parent should become leaf after children drop: ok=%v hasChildren=%v", ok, idx.Nodes[epIdx].HasChildren)
	}

	// Label lookup.
	missing := map[string]string{"gone": "Archived"}
	if lbl, fi := idx.FindLabel("b", missing); lbl != "Beta" || fi < 0 {
		t.Fatalf("FindLabel(b) = %q %d", lbl, fi)
	}
	if lbl, fi := idx.FindLabel("hidden-dup", missing); lbl != "hidden-dup" || fi != -1 {
		t.Fatalf("FindLabel(hidden-dup) = %q %d", lbl, fi)
	}
	if lbl, fi := idx.FindLabel("gone", missing); lbl != "Archived" || fi != -1 {
		t.Fatalf("FindLabel(gone) = %q %d", lbl, fi)
	}

	// Cyclic slice references terminate cleanly without stack overflow.
	cyclic := []testTreeNode{{ID: "root", Label: "Root"}}
	cyclic[0].Children = cyclic
	BuildTreeIndex(&idx, cyclic, inspectTestTree, nil)
	if len(idx.Nodes) != 1 || idx.Nodes[0].HasChildren {
		t.Fatalf("cyclic tree produced %+v", idx.Nodes)
	}

	// Deep chain (1500 levels) handled iteratively with zero recursion.
	deep := []testTreeNode{{ID: "leaf", Label: "Deep Leaf", Selectable: true}}
	for i := 1499; i >= 0; i-- {
		deep = []testTreeNode{{ID: "d-" + strconv.Itoa(i), Label: "Level " + strconv.Itoa(i), Children: deep}}
	}
	BuildTreeIndex(&idx, deep, inspectTestTree, nil)
	if len(idx.Nodes) != 1501 || idx.Nodes[1500].Depth != 1500 {
		t.Fatalf("deep chain len=%d depth=%d", len(idx.Nodes), idx.Nodes[len(idx.Nodes)-1].Depth)
	}
}

func TestFindRawTreeLabelPhysicalCycleGuardAndDeepEmptyIDChain(t *testing.T) {
	missing := map[string]string{"absent": "Archived"}

	// 2-node empty-ID cycle must terminate in bounded physical visits (exact 2 calls).
	nodeA := []testTreeNode{{ID: "", Label: "A"}}
	nodeB := []testTreeNode{{ID: "", Label: "B"}}
	nodeA[0].Children = nodeB
	nodeB[0].Children = nodeA
	visits := 0
	countingInspect := func(n *testTreeNode) (TreeNodeMeta, []testTreeNode) {
		visits++
		return inspectTestTree(n)
	}
	lbl, found := FindRawTreeLabel(nodeA, "absent", missing, countingInspect)
	if lbl != "Archived" || found != nil {
		t.Fatalf("2-node empty-ID cycle = %q %v, want Archived nil", lbl, found)
	}
	if visits != 2 {
		t.Fatalf("2-node empty-ID cycle visited %d nodes, want 2", visits)
	}

	// Acyclic empty-ID chain deeper than 64 (depth 120) must still find the target label and icon.
	chain := []testTreeNode{{ID: "deep-target", Label: "Deep Target", IconTag: "star", Selectable: true}}
	for range 120 {
		chain = []testTreeNode{{ID: "", Label: "Wrapper", Children: chain}}
	}
	lbl, found = FindRawTreeLabel(chain, "deep-target", missing, inspectTestTree)
	if lbl != "Deep Target" || found == nil || found.IconTag != "star" {
		t.Fatalf("deep empty-ID chain = %q %+v, want Deep Target with icon", lbl, found)
	}

	// Non-empty empty-id / nil guards.
	if l, f := FindRawTreeLabel(sampleTree(), "", missing, inspectTestTree); l != "" || f != nil {
		t.Fatalf("empty ID lookup = %q %v", l, f)
	}
	if l, f := FindRawTreeLabel(sampleTree(), "b", missing, inspectTestTree); l != "Beta" || f == nil {
		t.Fatalf("normal lookup = %q %v", l, f)
	}
}

func TestTreeFocusCountsAndLiveLookupToggle(t *testing.T) {
	nodes := sampleTree()
	var idx TreeIndex
	BuildTreeIndex(&idx, nodes, inspectTestTree, nil)
	expanded := map[string]bool{"group": true, "nested": true}
	isExpanded := func(id string) bool { return expanded[id] }

	// Focus resolution: active visible -> folded ancestor -> visible selected -> first visible.
	if target, vis := idx.ResolveFocus(isExpanded, "b", "a"); target != "b" || !vis {
		t.Fatalf("visible active = %q %v", target, vis)
	}
	expanded["group"] = false
	if target, vis := idx.ResolveFocus(isExpanded, "b", "a"); target != "group" || vis {
		t.Fatalf("folded active = %q %v, want group false", target, vis)
	}
	if target, vis := idx.ResolveFocus(isExpanded, "locked", "last"); target != "last" || vis {
		t.Fatalf("disabled active fallback to selected = %q %v, want last false", target, vis)
	}
	if target, vis := idx.ResolveFocus(isExpanded, "absent", "b"); target != "group" || vis {
		t.Fatalf("hidden selected fallback to first = %q %v, want group false", target, vis)
	}
	if target, vis := (*TreeIndex)(nil).ResolveFocus(isExpanded, "a", "a"); target != "" || vis {
		t.Fatalf("nil index focus = %q %v", target, vis)
	}

	// Counts & tri-state rollup (cascade vs independent) + disabled retained selection.
	counts := idx.ComputeCounts([]string{"a", "b", "locked"}, true)
	groupIdx := idx.ByID["group"]
	nestedIdx := idx.ByID["nested"]
	lockedIdx := idx.ByID["locked"]
	if counts[groupIdx].State() != CheckMixed || counts[groupIdx].Total != 3 || counts[groupIdx].Checked != 2 || counts[groupIdx].DescSelected != 3 {
		t.Fatalf("cascade group counts = %+v", counts[groupIdx])
	}
	if counts[nestedIdx].State() != CheckOn || counts[nestedIdx].DescSelected != 1 {
		t.Fatalf("cascade nested counts = %+v", counts[nestedIdx])
	}
	if counts[lockedIdx].EffectiveState(true) != CheckOn || counts[lockedIdx].State() != CheckOff {
		t.Fatalf("disabled selected state = %v / %v", counts[lockedIdx].EffectiveState(true), counts[lockedIdx].State())
	}
	if !idx.HasBranchCheckbox(counts) {
		t.Fatal("cascade tree should have branch checkbox")
	}

	// Independent mode: branch "nested" is selectable on its own, "group" is not.
	indCounts := idx.ComputeCounts([]string{"nested", "b"}, false)
	if indCounts[groupIdx].Total != 0 || indCounts[groupIdx].DescSelected != 2 {
		t.Fatalf("independent group counts = %+v", indCounts[groupIdx])
	}
	if indCounts[nestedIdx].Total != 1 || indCounts[nestedIdx].Checked != 1 || indCounts[nestedIdx].DescSelected != 1 {
		t.Fatalf("independent nested counts = %+v", indCounts[nestedIdx])
	}

	// Large selection (>8 and >256) exercises map-backed ComputeCounts.
	largeSel := make([]string, 0, 260)
	largeSel = append(largeSel, "a", "b", "c")
	for len(largeSel) < 260 {
		largeSel = append(largeSel, "ext-"+strconv.Itoa(len(largeSel)))
	}
	for _, sel := range [][]string{largeSel[:12], largeSel} {
		c := idx.ComputeCounts(sel, true)
		if c[groupIdx].State() != CheckOn || c[groupIdx].Checked != 3 {
			t.Fatalf("len=%d cascade group = %+v", len(sel), c[groupIdx])
		}
	}

	// LookupLiveTreeNode validates live node availability, inherited disabled, and kept children.
	if info := LookupLiveTreeNode(nodes, "nested", inspectTestTree); !info.Found || info.Blocked || !info.Selectable || !info.HasChildren {
		t.Fatalf("LookupLiveTreeNode(nested) = %+v", info)
	}
	if info := LookupLiveTreeNode(nodes, "locked", inspectTestTree); !info.Found || !info.Blocked {
		t.Fatalf("LookupLiveTreeNode(locked) = %+v", info)
	}
	if info := LookupLiveTreeNode(nodes, "absent", inspectTestTree); info.Found {
		t.Fatalf("LookupLiveTreeNode(absent) = %+v", info)
	}
	if info := LookupLiveTreeNode[testTreeNode](nil, "a", inspectTestTree); info.Found {
		t.Fatalf("LookupLiveTreeNode(nil) = %+v", info)
	}

	// ToggleLiveTree: cascade partial -> full -> empty, preserving unknown & disabled IDs.
	sel := []string{"unknown", "locked", "a"}
	var changed bool
	sel, changed = ToggleLiveTree(nodes, sel, "group", true, inspectTestTree)
	if !changed || !slices.Equal(sel, []string{"unknown", "locked", "a", "b", "c"}) {
		t.Fatalf("cascade select-rest = %v %v", sel, changed)
	}
	sel, changed = ToggleLiveTree(nodes, sel, "group", true, inspectTestTree)
	if !changed || !slices.Equal(sel, []string{"unknown", "locked"}) {
		t.Fatalf("cascade deselect-all = %v %v", sel, changed)
	}
	if _, ch := ToggleLiveTree(nodes, sel, "locked", true, inspectTestTree); ch {
		t.Fatal("disabled node toggled")
	}
	if _, ch := ToggleLiveTree(nodes, sel, "missing", true, inspectTestTree); ch {
		t.Fatal("unknown node toggled")
	}
	if _, ch := ToggleLiveTree(nodes, sel, "group", false, inspectTestTree); ch {
		t.Fatal("non-selectable category toggled in independent mode")
	}
	if _, ch := ToggleLiveTree[testTreeNode](nil, sel, "a", false, inspectTestTree); ch {
		t.Fatal("nil tree toggled")
	}
	// Independent selectable branch toggle.
	sel, changed = ToggleLiveTree(nodes, sel, "nested", false, inspectTestTree)
	if !changed || !slices.Equal(sel, []string{"unknown", "locked", "nested"}) {
		t.Fatalf("independent branch toggle = %v %v", sel, changed)
	}
	// Cascade toggle on a node whose only children are empty/duplicate (effectively a leaf).
	badChildTree := []testTreeNode{
		{ID: "first", Label: "First", Selectable: true},
		{ID: "eff-leaf", Label: "Effective Leaf", Selectable: true, Children: []testTreeNode{
			{ID: "", Label: "Bad"},
			{ID: "first", Label: "Dup"},
		}},
		{ID: "disabled-branch", Label: "Disabled Branch", Disabled: true, Children: []testTreeNode{
			{ID: "shadow", Label: "Shadow", Selectable: true},
		}},
		{ID: "enabled-branch", Label: "Enabled Branch", Children: []testTreeNode{
			{ID: "shadow", Label: "Later Shadow", Selectable: true},
		}},
	}
	if next, ch := ToggleLiveTree(badChildTree, nil, "eff-leaf", true, inspectTestTree); !ch || !slices.Equal(next, []string{"eff-leaf"}) {
		t.Fatalf("effective leaf cascade toggle = %v %v", next, ch)
	}
	// Duplicate ID already consumed by an earlier disabled branch must not become selectable in a later branch.
	if _, ch := ToggleLiveTree(badChildTree, nil, "enabled-branch", true, inspectTestTree); ch {
		t.Fatal("duplicate ID from earlier disabled branch should not toggle in later branch")
	}
	if got := ToggleTargets([]string{"a"}, nil); !slices.Equal(got, []string{"a"}) {
		t.Fatalf("empty targets mutated selection: %v", got)
	}
	if (*TreeIndex)(nil).ComputeCounts(nil, true) != nil || (*TreeIndex)(nil).HasBranchCheckbox(nil) {
		t.Fatal("nil index counts/branchCheckbox mismatch")
	}

	// Steady-state zero allocations for ComputeCounts and ResolveFocus.
	_ = idx.ComputeCounts([]string{"a", "b"}, true)
	_, _ = idx.ResolveFocus(isExpanded, "b", "a")
	if allocs := testing.AllocsPerRun(100, func() { _ = idx.ComputeCounts([]string{"a", "b"}, true) }); allocs != 0 {
		t.Errorf("ComputeCounts allocated %.2f", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() { _, _ = idx.ResolveFocus(isExpanded, "b", "a") }); allocs != 0 {
		t.Errorf("ResolveFocus allocated %.2f", allocs)
	}
}

func TestTreeFormatting(t *testing.T) {
	if acc, badge := TreeSummaryLabel("Alpha", 1); acc != "Alpha" || badge != "" {
		t.Fatalf("single summary = %q %q", acc, badge)
	}
	if acc, badge := TreeSummaryLabel("Alpha", 4); acc != "Alpha +3" || badge != "+3" {
		t.Fatalf("multi summary = %q %q", acc, badge)
	}
	if TreeRowIndent(-2, 12, 16, 64) != 12 || TreeRowIndent(2, 12, 16, 64) != 44 || TreeRowIndent(10, 12, 16, 64) != 76 {
		t.Fatal("TreeRowIndent mismatch")
	}
}

func TestToggleTargetsAndLiveTreePreserveCallerBackingArray(t *testing.T) {
	// Removal branch of ToggleTargets must preserve caller slice.
	orig := []string{"a", "b", "keep"}
	removed := ToggleTargets(orig, []string{"a", "b"})
	if !slices.Equal(removed, []string{"keep"}) {
		t.Fatalf("ToggleTargets remove = %q, want [keep]", removed)
	}
	if !slices.Equal(orig, []string{"a", "b", "keep"}) {
		t.Fatalf("ToggleTargets remove mutated caller slice in place: got %q", orig)
	}

	// Addition branch of ToggleTargets must not overwrite spare capacity.
	backing := []string{"keep", "sentinel1", "sentinel2"}
	prefix := backing[:1]
	added := ToggleTargets(prefix, []string{"a", "b"})
	if !slices.Equal(added, []string{"keep", "a", "b"}) {
		t.Fatalf("ToggleTargets add = %q, want [keep a b]", added)
	}
	if backing[1] != "sentinel1" || backing[2] != "sentinel2" {
		t.Fatalf("ToggleTargets add overwrote spare capacity: backing=%q", backing)
	}

	// Cascade ToggleLiveTree must not mutate caller snapshot.
	nodes := []testTreeNode{
		{ID: "grp", Label: "Group", Children: []testTreeNode{
			{ID: "a", Label: "A", Selectable: true},
			{ID: "b", Label: "B", Selectable: true},
		}},
		{ID: "keep", Label: "Keep", Selectable: true},
	}
	liveOrig := []string{"a", "b", "keep"}
	next, changed := ToggleLiveTree(nodes, liveOrig, "grp", true, inspectTestTree)
	if !changed || !slices.Equal(next, []string{"keep"}) {
		t.Fatalf("ToggleLiveTree cascade remove = (%q, %v)", next, changed)
	}
	if !slices.Equal(liveOrig, []string{"a", "b", "keep"}) {
		t.Fatalf("ToggleLiveTree mutated caller slice in place: got %q", liveOrig)
	}
}

func TestTreeFocusStopsAtActive(t *testing.T) {
	var idx TreeIndex
	BuildTreeIndex(&idx, sampleTree(), inspectTestTree, nil)
	target, visible := idx.ResolveFocus(func(id string) bool {
		t.Fatalf("queried expansion of %q after finding active root", id)
		return true
	}, "group", "")
	if target != "group" || !visible {
		t.Fatalf("focus = %q, %t", target, visible)
	}
}

func wideRoots(n int) []testTreeNode {
	roots := make([]testTreeNode, n)
	for i := range roots {
		roots[i] = testTreeNode{ID: strconv.Itoa(i), Selectable: true}
	}
	return roots
}

func TestLiveTreeFirstMatchAllocations(t *testing.T) {
	roots := wideRoots(10000)
	allocs := func(nodes []testTreeNode) float64 {
		return testing.AllocsPerRun(10, func() { LookupLiveTreeNode(nodes, "0", inspectTestTree) })
	}
	if small, large := allocs(roots[:1]), allocs(roots); large > small {
		t.Errorf("first match allocations grew from %g to %g", small, large)
	}
}

func BenchmarkLiveTree(b *testing.B) {
	roots := wideRoots(10000)
	for _, id := range []string{"0", "9999", "missing"} {
		b.Run(id, func(b *testing.B) {
			for b.Loop() {
				ToggleLiveTree(roots, nil, id, true, inspectTestTree)
			}
		})
	}
}

func BenchmarkTreeFocus(b *testing.B) {
	var idx TreeIndex
	BuildTreeIndex(&idx, wideRoots(10000), inspectTestTree, nil)
	for b.Loop() {
		idx.ResolveFocus(nil, "0", "")
	}
}

func TestTreeSummaryLabelEmptyFirstLabelHasNoLeadingSpace(t *testing.T) {
	acc, badge := TreeSummaryLabel("", 2)
	if acc != "+1" || badge != "+1" {
		t.Fatalf("TreeSummaryLabel(\"\", 2) = (%q, %q), want (\"+1\", \"+1\")", acc, badge)
	}
	acc, badge = TreeSummaryLabel("Alpha", 3)
	if acc != "Alpha +2" || badge != "+2" {
		t.Fatalf("TreeSummaryLabel(\"Alpha\", 3) = (%q, %q), want (\"Alpha +2\", \"+2\")", acc, badge)
	}
}

func TestTreeResolveFocusCollapsedSubtreesBehavior(t *testing.T) {
	hidden := make([]testTreeNode, 1000)
	for i := range hidden {
		hidden[i] = testTreeNode{ID: "h" + strconv.Itoa(i), Selectable: true}
	}
	roots := []testTreeNode{
		{ID: "g1", Children: hidden},
		{ID: "g2", Children: []testTreeNode{{ID: "c2", Selectable: true}}},
		{ID: "disabled-g", Disabled: true, Children: []testTreeNode{{ID: "dc", Selectable: true}}},
		{ID: "tail", Selectable: true},
	}
	var idx TreeIndex
	BuildTreeIndex(&idx, roots, inspectTestTree, nil)

	// Active inside collapsed g1 must fall back to g1 with visible=false.
	if target, vis := idx.ResolveFocus(func(string) bool { return false }, "h999", "tail"); target != "g1" || vis {
		t.Fatalf("hidden active inside g1 = (%q, %t), want (\"g1\", false)", target, vis)
	}
	// Active inside disabled collapsed branch falls back to visible selected "tail".
	if target, vis := idx.ResolveFocus(func(string) bool { return false }, "dc", "tail"); target != "tail" || vis {
		t.Fatalf("blocked active fallback = (%q, %t), want (\"tail\", false)", target, vis)
	}
	// Visible tail active returns ("tail", true) without expanding g1 or g2.
	if target, vis := idx.ResolveFocus(func(string) bool { return false }, "tail", ""); target != "tail" || !vis {
		t.Fatalf("visible tail = (%q, %t), want (\"tail\", true)", target, vis)
	}
}

func BenchmarkTreeResolveFocusCollapsedSubtrees(b *testing.B) {
	roots := make([]testTreeNode, 10)
	for g := range roots {
		kids := make([]testTreeNode, 1000)
		for i := range kids {
			kids[i] = testTreeNode{ID: strconv.Itoa(g*1000 + i), Selectable: true}
		}
		roots[g] = testTreeNode{ID: "g" + strconv.Itoa(g), Children: kids}
	}
	roots = append(roots, testTreeNode{ID: "tail", Selectable: true})
	var idx TreeIndex
	BuildTreeIndex(&idx, roots, inspectTestTree, nil)
	collapsed := func(string) bool { return false }
	b.ResetTimer()
	for b.Loop() {
		target, vis := idx.ResolveFocus(collapsed, "", "tail")
		if target != "tail" || vis {
			b.Fatalf("unexpected (%q, %t)", target, vis)
		}
	}
}
