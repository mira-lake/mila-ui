package menucore

import (
	"strconv"
	"testing"
)

type testMenuEntry struct {
	id       string
	disabled bool
	children testMenuGroups
}

type testMenuGroup struct {
	id    string
	items []testMenuEntry
}

type testMenuGroups []testMenuGroup

func (g testMenuGroups) GroupCount() int               { return len(g) }
func (g testMenuGroups) GroupID(gi int) string         { return g[gi].id }
func (g testMenuGroups) EntryCount(gi int) int         { return len(g[gi].items) }
func (g testMenuGroups) EntryID(gi, ii int) string     { return g[gi].items[ii].id }
func (g testMenuGroups) EntryDisabled(gi, ii int) bool { return g[gi].items[ii].disabled }
func (g testMenuGroups) EntryChildren(gi, ii int) GroupList {
	if len(g[gi].items[ii].children) == 0 {
		return nil
	}
	return g[gi].items[ii].children
}
func (g testMenuGroups) SliceKey() any {
	if len(g) == 0 {
		return nil
	}
	return &g[0]
}

type testActionNode struct {
	id         string
	section    int
	disabled   bool
	hasConfirm bool
	hasHold    bool
	hasInvoke  bool
	hasIcon    bool
	hasReason  bool
	children   testActionList
	onVisit    func(*testActionNode)
}

type testActionList []testActionNode

func (l testActionList) Len() int { return len(l) }
func (l testActionList) SliceKey() any {
	if len(l) == 0 {
		return nil
	}
	return &l[0]
}
func (l testActionList) ActionMetaAt(i int) ActionItemMeta {
	a := &l[i]
	if a.onVisit != nil {
		a.onVisit(a)
	}
	return ActionItemMeta{
		ID:          a.id,
		Section:     a.section,
		Disabled:    a.disabled,
		HasChildren: len(a.children) > 0,
		HasConfirm:  a.hasConfirm,
		HasHold:     a.hasHold,
		HasOnInvoke: a.hasInvoke,
	}
}
func (l testActionList) ActionChildrenAt(i int) ActionList {
	ch := l[i].children
	if len(ch) == 0 {
		return nil
	}
	return ch
}

func TestIdentityKeyAndOccurrenceTracker(t *testing.T) {
	if (IdentityKey{}).Valid() {
		t.Fatal("zero IdentityKey must not be valid")
	}
	if (IdentityKey{ID: "x", Occurrence: 0}).Valid() || (IdentityKey{ID: "x", Occurrence: -1}).Valid() {
		t.Fatal("non-positive occurrence must not be valid")
	}
	if !(IdentityKey{ID: "", Occurrence: 1}).Valid() {
		t.Fatal("empty ID with occurrence 1 must be valid")
	}

	var tr OccurrenceTracker
	for i := range 16 {
		id := "item-" + strconv.Itoa(i)
		if k := tr.Next(id); k != (IdentityKey{ID: id, Occurrence: 1}) {
			t.Fatalf("inline Next(%q) = %+v", id, k)
		}
	}
	if k := tr.Next("item-0"); k != (IdentityKey{ID: "item-0", Occurrence: 2}) {
		t.Fatalf("duplicate inline Next = %+v, want occ 2", k)
	}
	if k := tr.Next("item-overflow"); k != (IdentityKey{ID: "item-overflow", Occurrence: 1}) {
		t.Fatalf("overflow trigger Next = %+v", k)
	}
	if k := tr.Next("item-0"); k != (IdentityKey{ID: "item-0", Occurrence: 3}) {
		t.Fatalf("post-promotion count lost: got %+v, want occ 3", k)
	}
	tr.Reset()
	if k := tr.Next("item-0"); k != (IdentityKey{ID: "item-0", Occurrence: 1}) {
		t.Fatalf("after Reset Next = %+v, want occ 1", k)
	}
	for i := range 270 {
		tr.Next("big-" + strconv.Itoa(i))
	}
	tr.Reset()
	if k := tr.Next("big-0"); k != (IdentityKey{ID: "big-0", Occurrence: 1}) {
		t.Fatalf("after oversized Reset Next = %+v, want occ 1", k)
	}
}

func TestFindOccurrenceAndPathResolution(t *testing.T) {
	ids := []string{"", "dup", "alpha", "dup", ""}
	idAt := func(i int) string { return ids[i] }

	if got := FindOccurrenceIndex(len(ids), IdentityKey{ID: "", Occurrence: 2}, idAt); got != 4 {
		t.Fatalf("empty occ 2 = %d, want 4", got)
	}
	if got := FindOccurrenceIndex(len(ids), IdentityKey{ID: "dup", Occurrence: 2}, idAt); got != 3 {
		t.Fatalf("dup occ 2 = %d, want 3", got)
	}
	if got := FindOccurrenceIndex(len(ids), IdentityKey{ID: "dup", Occurrence: 3}, idAt); got != -1 {
		t.Fatalf("missing occ 3 = %d, want -1", got)
	}
	if got := FindOccurrenceIndex(0, IdentityKey{ID: "a", Occurrence: 1}, idAt); got != -1 {
		t.Fatalf("empty count = %d, want -1", got)
	}
	if got := FindOccurrenceIndex(len(ids), IdentityKey{ID: "a", Occurrence: 0}, idAt); got != -1 {
		t.Fatalf("zero occ = %d, want -1", got)
	}
	if got := FindOccurrenceIndex(len(ids), IdentityKey{ID: "a", Occurrence: 1}, nil); got != -1 {
		t.Fatalf("nil idAt = %d, want -1", got)
	}

	tree := testMenuGroups{
		{
			id: "g1",
			items: []testMenuEntry{
				{id: "leaf", disabled: false},
				{
					id: "parent", disabled: true,
					children: testMenuGroups{{
						id: "cg",
						items: []testMenuEntry{
							{id: "child-a"},
							{id: "child-b"},
						},
					}},
				},
			},
		},
	}

	// Nil GroupList fails safely.
	if gl, gi, ii, _ := ResolveEntryPath(nil, EntryPath{}); gl != nil || gi != -1 || ii != -1 {
		t.Fatal("nil GroupList must return nil")
	}

	// Direct entry resolution.
	directPath := EntryPath{Root: PathStep{Group: IdentityKey{ID: "g1", Occurrence: 1}, Entry: IdentityKey{ID: "leaf", Occurrence: 1}}}
	gl, gi, ii, ancDis := ResolveEntryPath(tree, directPath)
	if gl == nil || gl.(testMenuGroups)[gi].items[ii].id != "leaf" || ancDis {
		t.Fatalf("direct resolve = (%v, %d, %d, %v), want leaf false", gl, gi, ii, ancDis)
	}

	// PrependEntryPath keeps empty ancestors allocation-free and prepends ancestor hops in order.
	if same := PrependEntryPath(nil, directPath); same.Root != directPath.Root || len(same.Deep) != 0 {
		t.Fatalf("PrependEntryPath(nil) = %+v", same)
	}
	parentStep := PathStep{Group: IdentityKey{ID: "g1", Occurrence: 1}, Entry: IdentityKey{ID: "parent", Occurrence: 1}}
	childStep := PathStep{Group: IdentityKey{ID: "cg", Occurrence: 1}, Entry: IdentityKey{ID: "child-b", Occurrence: 1}}
	prepended := PrependEntryPath([]PathStep{parentStep}, EntryPath{Root: childStep})
	if prepended.Root != parentStep || len(prepended.Deep) != 1 || prepended.Deep[0] != childStep {
		t.Fatalf("PrependEntryPath(parent, child) = %+v", prepended)
	}

	// Deep promoted entry inherits disabled ancestor.
	gl, gi, ii, ancDis = ResolveEntryPath(tree, prepended)
	if gl == nil || gl.(testMenuGroups)[gi].items[ii].id != "child-b" || !ancDis {
		t.Fatalf("deep resolve = (%v, %d, %d, %v), want child-b true", gl, gi, ii, ancDis)
	}

	// ResolveGroupPath validates every ancestor hop from menu root.
	if g, gIdx := ResolveGroupPath(tree, nil, IdentityKey{ID: "g1", Occurrence: 1}); g == nil || &g.(testMenuGroups)[gIdx] != &tree[0] {
		t.Fatalf("root ResolveGroupPath = (%v, %d), want &tree[0]", g, gIdx)
	}
	// Disabled ancestor blocks nested group resolution.
	if g, _ := ResolveGroupPath(tree, []PathStep{parentStep}, IdentityKey{ID: "cg", Occurrence: 1}); g != nil {
		t.Fatal("disabled ancestor must block ResolveGroupPath")
	}
	tree[0].items[1].disabled = false
	if g, gIdx := ResolveGroupPath(tree, []PathStep{parentStep}, IdentityKey{ID: "cg", Occurrence: 1}); g == nil || &g.(testMenuGroups)[gIdx] != &tree[0].items[1].children[0] {
		t.Fatalf("enabled nested ResolveGroupPath = (%v, %d)", g, gIdx)
	}
	// Leaf ancestor (empty Children), missing hop, missing group, and nil list fail cleanly.
	if g, _ := ResolveGroupPath(tree, []PathStep{directPath.Root}, IdentityKey{ID: "cg", Occurrence: 1}); g != nil {
		t.Fatal("leaf ancestor must block ResolveGroupPath")
	}
	if g, _ := ResolveGroupPath(tree, []PathStep{{Group: IdentityKey{ID: "missing", Occurrence: 1}, Entry: parentStep.Entry}}, IdentityKey{ID: "cg", Occurrence: 1}); g != nil {
		t.Fatal("missing ancestor group must block ResolveGroupPath")
	}
	if g, _ := ResolveGroupPath(tree, []PathStep{{Group: parentStep.Group, Entry: IdentityKey{ID: "missing", Occurrence: 1}}}, IdentityKey{ID: "cg", Occurrence: 1}); g != nil {
		t.Fatal("missing ancestor entry must block ResolveGroupPath")
	}
	if g, _ := ResolveGroupPath(tree, []PathStep{parentStep}, IdentityKey{ID: "missing", Occurrence: 1}); g != nil {
		t.Fatal("missing target group must return nil")
	}
	if g, _ := ResolveGroupPath(nil, nil, IdentityKey{ID: "g1", Occurrence: 1}); g != nil {
		t.Fatal("nil GroupList must return nil")
	}
	tree[0].items[1].disabled = true

	// Deep path missing child fails cleanly.
	badDeep := prepended
	badDeep.Deep = []PathStep{{Group: IdentityKey{ID: "cg", Occurrence: 1}, Entry: IdentityKey{ID: "missing", Occurrence: 1}}}
	if gl, _, _, _ := ResolveEntryPath(tree, badDeep); gl != nil {
		t.Fatal("missing deep entry must return nil")
	}
	// Leaf cannot traverse deeper.
	leafDeep := directPath
	leafDeep.Deep = []PathStep{{Group: IdentityKey{ID: "cg", Occurrence: 1}, Entry: IdentityKey{ID: "x", Occurrence: 1}}}
	if gl, _, _, _ := ResolveEntryPath(tree, leafDeep); gl != nil {
		t.Fatal("leaf with deep hop must return nil")
	}
	// Missing root group or entry.
	missingRoot := EntryPath{Root: PathStep{Group: IdentityKey{ID: "nope", Occurrence: 1}, Entry: IdentityKey{ID: "leaf", Occurrence: 1}}}
	if gl, _, _, _ := ResolveEntryPath(tree, missingRoot); gl != nil {
		t.Fatal("missing root group must return nil")
	}
}

func TestActionPathSummarizeAndDispatchEligibility(t *testing.T) {
	actions := testActionList{
		{id: "ignored-neg", section: -1, hasIcon: true, hasReason: true, hasConfirm: true, hasInvoke: true},
		{id: "dup", section: 0, hasInvoke: true, hasIcon: true},
		{id: "dup", section: 0, hasInvoke: true, hasConfirm: true, hasReason: true},
		{
			id: "tools", section: 1,
			children: testActionList{
				{id: "sub-confirm", section: 0, hasConfirm: true, hasInvoke: true},
				{id: "sub-hold", section: 2, hasHold: true, hasInvoke: true},
			},
		},
		{id: "ignored-high", section: ActionSectionCount, hasConfirm: true, hasInvoke: true},
	}

	// SummarizeActions ignores out-of-range sections.
	sum := SummarizeActions(len(actions), func(i int) (int, bool, bool, bool) {
		a := &actions[i]
		return a.section, len(a.children) > 0, a.hasIcon, a.hasReason
	})
	if !sum.HasNested || !sum.LeadingSlot || sum.SectionMask != 0b0011 || sum.ItemCount != 3 || sum.ReasonCount != 1 {
		t.Fatalf("SummarizeActions = %+v", sum)
	}
	if emptySum := SummarizeActions(len(actions), nil); emptySum != (ActionSummary{}) {
		t.Fatalf("nil inspect SummarizeActions = %+v", emptySum)
	}

	// AppendActionPath & ResolveActionPath.
	rootPath := AppendActionPath(nil, ActionStep{Section: 0, Key: IdentityKey{ID: "dup", Occurrence: 2}})
	if len(rootPath.Deep) != 0 {
		t.Fatalf("root AppendActionPath should not allocate Deep: %+v", rootPath)
	}
	list, idx := ResolveActionPath(actions, rootPath)
	if idx < 0 || !list.(testActionList)[idx].hasConfirm {
		t.Fatalf("ResolveActionPath(dup occ 2) = (%v, %d)", list, idx)
	}
	subPath := AppendActionPath(
		[]ActionStep{{Section: 1, Key: IdentityKey{ID: "tools", Occurrence: 1}}},
		ActionStep{Section: 2, Key: IdentityKey{ID: "sub-hold", Occurrence: 1}},
	)
	list, idx = ResolveActionPath(actions, subPath)
	if idx < 0 || list.(testActionList)[idx].id != "sub-hold" {
		t.Fatalf("ResolveActionPath(sub-hold) = (%v, %d)", list, idx)
	}
	// Disabled ancestor blocks resolution.
	actions[3].disabled = true
	if _, idx := ResolveActionPath(actions, subPath); idx >= 0 {
		t.Fatal("disabled ancestor should block ResolveActionPath")
	}
	actions[3].disabled = false
	// Nil list / invalid section / missing entry.
	if _, idx := ResolveActionPath(nil, rootPath); idx >= 0 {
		t.Fatal("nil ActionList must return -1")
	}
	if _, idx := ResolveActionPath(actions, ActionPath{Root: ActionStep{Section: 9, Key: IdentityKey{ID: "dup", Occurrence: 1}}}); idx >= 0 {
		t.Fatal("out-of-range section must return -1")
	}
	if _, idx := ResolveActionPath(actions, ActionPath{Root: ActionStep{Section: 1, Key: IdentityKey{ID: "tools", Occurrence: 1}}, Deep: []ActionStep{{Section: 0, Key: IdentityKey{ID: "missing", Occurrence: 1}}}}); idx >= 0 {
		t.Fatal("missing nested action must return -1")
	}

	// HasConfirmableAction finds nested confirmable items, skips out-of-range and hold items.
	if !HasConfirmableAction(actions, "sub-confirm") {
		t.Fatal("expected sub-confirm to be confirmable")
	}
	if HasConfirmableAction(actions, "sub-hold") {
		t.Fatal("hold action must not be treated as click-confirmable")
	}
	if HasConfirmableAction(actions, "ignored-neg") || HasConfirmableAction(actions, "ignored-high") {
		t.Fatal("out-of-range sections must not be confirmable")
	}
	if HasConfirmableAction(actions, "") || HasConfirmableAction(nil, "dup") {
		t.Fatal("empty id or nil list must return false")
	}

	// Entry classification, eligibility, icon-badge placement, and action flags.
	if ClassifyEntry(true, true, true) != KindSubmenu {
		t.Fatal("Children must take precedence")
	}
	if ClassifyEntry(false, true, true) != KindCheck {
		t.Fatal("Checked must take precedence over Selected")
	}
	if ClassifyEntry(false, false, true) != KindRadio {
		t.Fatal("Selected without Checked must be KindRadio")
	}
	if ClassifyEntry(false, false, false) != KindAction {
		t.Fatal("plain leaf must be KindAction")
	}
	if !EntryDisabled(false, false, false, false) || EntryDisabled(false, false, true, false) || EntryDisabled(false, true, false, false) {
		t.Fatal("EntryDisabled mismatch")
	}
	if !EntryKeepOpen(false, true, ControlSwitch) || EntryKeepOpen(false, true, ControlDefault) || !EntryKeepOpen(true, false, ControlDefault) {
		t.Fatal("EntryKeepOpen mismatch")
	}
	if !EntryHasLeadingSlot(false, false, true, ControlCheckbox) || EntryHasLeadingSlot(false, false, true, ControlSwitch) {
		t.Fatal("EntryHasLeadingSlot mismatch")
	}
	if ResolveIconBadgePlacement(false, true, true, true, true, true) != IconBadgeNone {
		t.Fatal("no IconBadge must be IconBadgeNone")
	}
	if ResolveIconBadgePlacement(true, false, false, false, true, true) != IconBadgeLeading {
		t.Fatal("checked iconless row must place IconBadge on leading check")
	}
	if ResolveIconBadgePlacement(true, false, false, false, true, false) != IconBadgeFallback {
		t.Fatal("unchecked iconless row must fall back inline")
	}
	if tog, inv := CanDispatchEntry(true, false, false, true, true); tog || inv {
		t.Fatal("disabled ancestor must block entry dispatch")
	}
	if tog, inv := CanDispatchEntry(false, false, true, true, true); tog || inv {
		t.Fatal("submenu entry must not dispatch as leaf")
	}
	if tog, inv := CanDispatchEntry(false, false, false, true, false); !tog || inv {
		t.Fatalf("check-only entry dispatch = (%v, %v), want (true, false)", tog, inv)
	}
	if !CanDispatchGroupAction(true, true) || CanDispatchGroupAction(false, true) || CanDispatchGroupAction(true, false) {
		t.Fatal("CanDispatchGroupAction mismatch")
	}
	if !CanDispatchFooterAction(false, true) || CanDispatchFooterAction(true, true) || CanDispatchFooterAction(false, false) {
		t.Fatal("CanDispatchFooterAction mismatch")
	}

	m := ActionItemMeta{ID: "del", Section: 2, HasConfirm: true, HasOnInvoke: true}
	if ActionItemDisabled(m, "") || !ActionItemDisabled(m, "del") || !ActionItemKeepOpen(m) || !ActionItemIsConfirmable(m) {
		t.Fatal("ActionItemDisabled/KeepOpen/IsConfirmable mismatch")
	}
	if !ActionItemCanClick(m, "") || ActionItemCanClick(m, "del") || ActionItemCanHold(m, "") {
		t.Fatal("ActionItemCanClick/Hold mismatch for confirm item")
	}
	mHold := ActionItemMeta{ID: "hold", Section: 2, HasHold: true, HasOnInvoke: true}
	if !ActionItemCanHold(mHold, "") || ActionItemCanHold(mHold, "hold") || ActionItemCanClick(mHold, "") || ActionItemIsConfirmable(mHold) {
		t.Fatal("ActionItemCanHold/Click mismatch for hold item")
	}
}

func TestHasConfirmableActionDeepTreesDAGAndCycles(t *testing.T) {
	// Finite acyclic chains at depths 31, 32, and 33 must all resolve and remain confirmable.
	for _, depth := range []int{31, 32, 33} {
		t.Run("depth-"+strconv.Itoa(depth), func(t *testing.T) {
			leaf := testActionList{{id: "target", section: 2, hasConfirm: true, hasInvoke: true}}
			cur := leaf
			for lvl := depth - 1; lvl >= 0; lvl-- {
				cur = testActionList{{id: "node-" + strconv.Itoa(lvl), section: 1, children: cur}}
			}
			steps := make([]ActionStep, 0, depth)
			for lvl := range depth {
				steps = append(steps, ActionStep{Section: 1, Key: IdentityKey{ID: "node-" + strconv.Itoa(lvl), Occurrence: 1}})
			}
			path := AppendActionPath(steps, ActionStep{Section: 2, Key: IdentityKey{ID: "target", Occurrence: 1}})
			if !HasConfirmableAction(cur, "target") {
				t.Fatalf("depth %d: HasConfirmableAction returned false for valid acyclic tree", depth)
			}
			list, idx := ResolveActionPath(cur, path)
			if idx < 0 || &list.(testActionList)[idx] != &leaf[0] {
				t.Fatalf("depth %d: ResolveActionPath = (%v, %d), want &leaf[0]", depth, list, idx)
			}
			// Disabling a mid-chain ancestor must block both path resolution and confirmation lookup.
			cur[0].children[0].disabled = true
			if HasConfirmableAction(cur, "target") {
				t.Fatalf("depth %d: disabled ancestor did not block HasConfirmableAction", depth)
			}
			if _, idx := ResolveActionPath(cur, path); idx >= 0 {
				t.Fatalf("depth %d: disabled ancestor did not block ResolveActionPath", depth)
			}
		})
	}

	// Shared DAG subtrees must NOT trigger false-positive cycle rejection.
	t.Run("shared-dag-subtree", func(t *testing.T) {
		sharedVisits := 0
		shared := testActionList{{
			id: "leaf", section: 0, hasConfirm: true, hasInvoke: true,
			onVisit: func(*testActionNode) { sharedVisits++ },
		}}
		root := testActionList{
			{id: "branch-a", section: 0, children: shared},
			{id: "branch-b", section: 0, children: shared},
		}
		if HasConfirmableAction(root, "absent") {
			t.Fatal("absent ID unexpectedly returned true")
		}
		if sharedVisits > 1 {
			t.Fatalf("shared subtree visited %d times, want at most one", sharedVisits)
		}
		// Disabling the first branch still allows the second branch to reach the shared leaf.
		root[0].disabled = true
		if !HasConfirmableAction(root, "leaf") {
			t.Fatal("shared DAG subtree unreachable through second enabled branch")
		}
	})

	// True cycles (1-node, 2-node, and deep cycle)
	// must terminate cleanly without hiding non-cyclic sibling actions.
	t.Run("true-cycles", func(t *testing.T) {
		self := testActionList{{id: "self", section: 0}}
		self[0].children = self
		if HasConfirmableAction(self, "target") {
			t.Fatal("self-cycle returned true for missing target")
		}

		a := testActionList{{id: "a", section: 0}}
		b := testActionList{{id: "b", section: 0}}
		a[0].children = b
		b[0].children = a
		if HasConfirmableAction(a, "target") {
			t.Fatal("2-node cycle returned true for missing target")
		}

		// Build a 22-level chain whose tail loops back to level 4, plus a sibling confirmable leaf.
		chain := make([]testActionList, 22)
		for i := range chain {
			chain[i] = testActionList{{id: "c-" + strconv.Itoa(i), section: 0}}
		}
		for i := range len(chain) - 1 {
			chain[i][0].children = chain[i+1]
		}
		chain[len(chain)-1][0].children = chain[4]
		withSibling := testActionList{
			chain[0][0],
			{id: "reachable", section: 2, hasConfirm: true, hasInvoke: true},
		}
		if !HasConfirmableAction(withSibling, "reachable") {
			t.Fatal("deep cycle prevented reaching sibling confirmable leaf")
		}
		if HasConfirmableAction(withSibling, "missing") {
			t.Fatal("deep cycle returned true for missing target")
		}
	})
}

func TestHotIdentityAndDispatchZeroAllocs(t *testing.T) {
	var inlineTracker OccurrenceTracker
	if allocs := testing.AllocsPerRun(200, func() {
		inlineTracker.Reset()
		for range 8 {
			_ = inlineTracker.Next("item")
		}
	}); allocs != 0 {
		t.Fatalf("OccurrenceTracker inline steady-state allocs = %v, want 0", allocs)
	}

	var overflowTracker OccurrenceTracker
	for i := range 20 {
		overflowTracker.Next("id-" + strconv.Itoa(i))
	}
	ids := make([]string, 20)
	for i := range ids {
		ids[i] = "id-" + strconv.Itoa(i)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		overflowTracker.Reset()
		for _, id := range ids {
			_ = overflowTracker.Next(id)
		}
	}); allocs != 0 {
		t.Fatalf("OccurrenceTracker overflow steady-state allocs = %v, want 0", allocs)
	}

	if allocs := testing.AllocsPerRun(200, func() {
		_ = FindOccurrenceIndex(len(ids), IdentityKey{ID: "id-15", Occurrence: 1}, func(i int) string { return ids[i] })
		_, _ = CanDispatchEntry(false, false, false, true, true)
	}); allocs != 0 {
		t.Fatalf("FindOccurrenceIndex + CanDispatchEntry allocs = %v, want 0", allocs)
	}
}

func TestActionSliceViews(t *testing.T) {
	items := testActionList{{id: "parent"}, {id: "target", hasInvoke: true, hasConfirm: true}}
	items[0].children = items
	if !HasConfirmableAction(items[:1], "target") {
		t.Fatal("longer child view lost its last action")
	}
}

func BenchmarkSharedActions(b *testing.B) {
	items := testActionList{{id: "leaf", hasInvoke: true, hasConfirm: true}}
	for range 20 {
		items = testActionList{{id: "left", children: items}, {id: "right", children: items}}
	}
	for b.Loop() {
		HasConfirmableAction(items, "missing")
	}
}

func TestActionConfirmationIdentity(t *testing.T) {
	var s ActionState
	meta := ActionItemMeta{HasOnInvoke: true, HasConfirm: true}
	if !ActionItemDisabled(meta, "other") || ActionItemCanClick(meta, "other") || ActionItemIsConfirmable(meta) {
		t.Error("empty ID bypassed confirmation guard")
	}
	if s.Activate("", ActionPath{}, true) == ActionInvoke {
		t.Error("empty ID invoked without arming")
	}
	meta.HasHold = true
	if ActionItemCanHold(meta, "other") {
		t.Error("empty ID allowed hold")
	}
	path := ActionPath{Deep: []ActionStep{{Section: 1}}}
	s.Activate("a", path, true)
	path.Deep[0].Section = 2
	if s.ArmedPath().Deep[0].Section != 1 {
		t.Error("armed path aliases input")
	}
	if s.Activate("a", path, true) == ActionInvoke {
		t.Error("distinct paths shared confirmation")
	}
	s.Close(nil, nil)
	for _, id := range []string{"a", "b"} {
		if s.Activate(id, path, true) != ActionArm || s.Activate(id, path, true) != ActionInvoke {
			t.Fatalf("could not confirm %q", id)
		}
	}
	for range 2 {
		if s.Activate("a", path, true) != ActionIgnored || !s.Dispatched("a") || !s.Dispatched("b") {
			t.Error("repeated dispatch within one opening")
		}
	}
	s.Close(nil, nil)
	if s.Activate("a", path, true) != ActionArm || s.Activate("a", path, true) != ActionInvoke {
		t.Error("reopen retained dispatch guard")
	}
}
