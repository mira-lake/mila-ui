package toolbarcore

import (
	"math"
	"strconv"
	"testing"
)

type testMenuGroup struct {
	id          string
	actionLabel string
	onAction    func()
	items       []testMenuEntry
}

type testMenuEntry struct {
	id       string
	disabled bool
	checked  *bool
	children []testMenuGroup
}

var testAdapter = SubmenuAdapter[testMenuGroup, testMenuEntry]{
	GroupID:          func(g *testMenuGroup) string { return g.id },
	GroupItems:       func(g *testMenuGroup) []testMenuEntry { return g.items },
	SetGroupItems:    func(g *testMenuGroup, items []testMenuEntry) { g.items = items },
	GroupActionLabel: func(g *testMenuGroup) string { return g.actionLabel },
	GroupOnAction:    func(g *testMenuGroup) func() { return g.onAction },
	SetGroupOnAction: func(g *testMenuGroup, fn func()) { g.onAction = fn },
	EntryID:          func(e *testMenuEntry) string { return e.id },
	SetEntryID:       func(e *testMenuEntry, id string) { e.id = id },
	EntryDisabled:    func(e *testMenuEntry) bool { return e.disabled },
	SetDisabled:      func(e *testMenuEntry, d bool) { e.disabled = d },
	EntryChecked:     func(e *testMenuEntry) *bool { return e.checked },
	SetChecked:       func(e *testMenuEntry, b *bool) { e.checked = b },
	EntryChildren:    func(e *testMenuEntry) []testMenuGroup { return e.children },
}

func TestItemKeysAndScopedKeyInjectivity(t *testing.T) {
	if got := (ItemKey{ID: "save"}).ElementKey(); got != "item:save" {
		t.Fatalf("ElementKey = %q", got)
	}
	if got := (ItemKey{HostGen: 2, ID: "save"}).ElementKey(); got != "itemg:2:save" {
		t.Fatalf("ElementKey hostGen = %q", got)
	}
	if got := (ItemKey{ID: "dup", Slot: 3, Label: "Dup"}).ElementKey(); got != "items:0:3:3:dup:Dup" {
		t.Fatalf("ElementKey slot = %q", got)
	}
	if got := (ItemKey{HostGen: 2, ID: "dup", Slot: 3, Label: "Dup"}).ElementKey(); got != "items:2:3:3:dup:Dup" {
		t.Fatalf("ElementKey hostGen+slot = %q", got)
	}
	// Regression: explicit ID "#2:x" must never collide with unnamed item labeled "x" at slot 2.
	kExplicit := InlineItemKey(0, "#2:x", "First", 0, 1).ElementKey()
	kUnnamed := InlineItemKey(0, "", "x", 1, 0).ElementKey()
	if kExplicit == kUnnamed {
		t.Fatalf("explicit ID #2:x collided with unnamed slot-2 label x: %q", kExplicit)
	}
	// Cross-HostGen prefix separation.
	if (ItemKey{HostGen: 0, ID: "2:foo"}).ElementKey() == (ItemKey{HostGen: 2, ID: "foo"}).ElementKey() {
		t.Fatal("HostGen=0 ID='2:foo' collided with HostGen=2 ID='foo'")
	}
	if got := InlineItemKey(1, "save", "Save", 0, 1); got != (ItemKey{HostGen: 1, ID: "save"}) {
		t.Fatalf("InlineItemKey unique = %+v", got)
	}
	if got := InlineItemKey(1, "dup", "Second", 2, 1); got != (ItemKey{HostGen: 1, ID: "dup", Slot: 3, Label: "Second"}) {
		t.Fatalf("InlineItemKey dup = %+v", got)
	}
	if MoreElementKey(0) != "more" || MoreElementKey(4) != "more:4" {
		t.Fatal("MoreElementKey mismatch")
	}
	if ScopedKey("sep", "edit", 2) != "sep:edit#2" {
		t.Fatal("ScopedKey mismatch")
	}

	// OccurrenceTracker promotion, Reset, and oversized cap drop.
	var tr OccurrenceTracker
	seen := map[string]bool{}
	for i := range 300 {
		id := "id-" + strconv.Itoa(i)
		if i%10 == 0 {
			id = "ovf-item:1:dup"
		}
		k := tr.Next(id)
		ek := EncodeScopedKey("ovf-item", k)
		if seen[ek] {
			t.Fatalf("EncodeScopedKey collision at %d: %q", i, ek)
		}
		seen[ek] = true
	}
	tr.Reset()
	if tr.overflow != nil {
		t.Fatal("OccurrenceTracker.Reset did not drop oversized map (>256)")
	}
	if k := tr.Next("a"); k != (IdentityKey{ID: "a", Occurrence: 1}) {
		t.Fatalf("post-reset Next = %+v", k)
	}
	if k := tr.Next("a"); k != (IdentityKey{ID: "a", Occurrence: 2}) {
		t.Fatalf("duplicate Next = %+v", k)
	}
	tr.Reset()
	if tr.smallLen != 0 || tr.small[0].id != "" {
		t.Fatal("OccurrenceTracker.Reset retained inline string")
	}
}

func TestAncestorChainCycleAndSharedDAG(t *testing.T) {
	shared := []testMenuGroup{{id: "shared", items: []testMenuEntry{{id: "leaf"}}}}
	branchA := []testMenuGroup{{id: "a", items: []testMenuEntry{{id: "to-shared", children: shared}}}}
	branchB := []testMenuGroup{{id: "b", items: []testMenuEntry{{id: "to-shared", children: shared}}}}
	root := []testMenuGroup{{id: "root", items: []testMenuEntry{{id: "a", children: branchA}, {id: "b", children: branchB}}}}

	var empty []testMenuGroup
	if PushAncestor(nil, empty) != nil || HasAncestor(nil, empty) {
		t.Fatal("empty slice should be a no-op for AncestorChain")
	}
	ancRoot := PushAncestor(nil, root)
	if !HasAncestor(ancRoot, root) {
		t.Fatal("root must be detected as active ancestor")
	}
	ancA := PushAncestor(ancRoot, branchA)
	if HasAncestor(ancA, shared) {
		t.Fatal("shared acyclic child falsely flagged as cycle under branchA")
	}
	ancAShared := PushAncestor(ancA, shared)
	if !HasAncestor(ancAShared, root) || !HasAncestor(ancAShared, branchA) || !HasAncestor(ancAShared, shared) {
		t.Fatal("active cycle back-edges not detected")
	}
	// Sibling branchB builds off untouched ancRoot, preserving shared DAG entry.
	ancB := PushAncestor(ancRoot, branchB)
	if HasAncestor(ancB, shared) || HasAncestor(ancB, branchA) {
		t.Fatal("sibling branch inherited unwound branchA ancestors")
	}
}

func TestBranchStepTableSequentialAndRandomLookup(t *testing.T) {
	const wideN = 256
	items := make([]testMenuEntry, wideN)
	leaf := []testMenuGroup{{id: "leaf-g", items: []testMenuEntry{{id: "l"}}}}
	for i := range wideN {
		items[i] = testMenuEntry{id: "sub-" + strconv.Itoa(i%16), children: leaf}
	}
	root := []testMenuGroup{{id: "wide", items: items}}
	var proj SubmenuActionProjection
	_, branches, _ := ProjectSubmenuLevel(&proj, root, root, MenuPath{}, false, true, nil, &testAdapter)
	if branches.Empty() {
		t.Fatal("expected populated BranchStepTable")
	}
	// Sequential lookup hits O(1) cursor.
	for i := range wideN {
		step, ok := branches.Lookup(0, i)
		wantOcc := i/16 + 1
		if !ok || step.Entry.ID != "sub-"+strconv.Itoa(i%16) || step.Entry.Occurrence != wantOcc {
			t.Fatalf("sequential lookup(%d) = (%+v, %v), want occ %d", i, step, ok, wantOcc)
		}
	}
	// Reverse / random lookup hits binary search.
	for i := wideN - 1; i >= 0; i -= 17 {
		step, ok := branches.Lookup(0, i)
		if !ok || step.Entry.Occurrence != i/16+1 {
			t.Fatalf("random lookup(%d) = (%+v, %v)", i, step, ok)
		}
	}
	if _, ok := branches.Lookup(1, 0); ok {
		t.Fatal("missing coordinate should return false")
	}
	var empty BranchStepTable
	if !empty.Empty() {
		t.Fatal("zero BranchStepTable should be empty")
	}
	if _, ok := empty.Lookup(0, 0); ok {
		t.Fatal("empty lookup should return false")
	}
}

func TestSlotIndexFoldingStabilityAndCap(t *testing.T) {
	var l Layout
	ids := []string{"files", "files"}
	l.Begin(1, 2)
	l.BeginGroup(2)
	l.AddItem(ItemFitInput{Width: 100, Pinned: false}) // folded
	l.AddItem(ItemFitInput{Width: 40, Pinned: true})   // kept
	l.Partition(90, 36, nil)

	var idx SlotIndex
	idx.IndexInlineSlots(&l, "", func(gi, ii int) string { return ids[ii] })
	if got := idx.FirstSlot("files"); got != 1 {
		t.Fatalf("FirstSlot(files) = %d, want 1", got)
	}
	k := InlineItemKey(0, "files", "Import", 1, idx.FirstSlot("files"))
	if k.Slot != 2 {
		t.Fatalf("kept duplicate lost disambiguated slot: %+v", k)
	}

	// Promotion past smallTrackLimit (16) and drop past maxRetainedTrackEntries (256).
	l.Begin(1, 300)
	l.BeginGroup(300)
	for range 300 {
		l.AddItem(ItemFitInput{Width: 1})
	}
	l.Partition(10000, 36, nil)
	idx.IndexInlineSlots(&l, "", func(gi, ii int) string { return "k" + strconv.Itoa(ii) })
	if idx.FirstSlot("k299") != 300 || idx.overflow == nil {
		t.Fatalf("promoted SlotIndex failed: slot=%d overflow=%v", idx.FirstSlot("k299"), idx.overflow != nil)
	}
	idx.Reset()
	if idx.overflow != nil {
		t.Fatal("SlotIndex.Reset did not drop oversized map (>256)")
	}
	idx.IndexInlineSlots(nil, "", nil)
	if idx.FirstSlot("missing") != 0 {
		t.Fatal("expected 0 for missing ID")
	}
}

func TestSubmenuProjectionSiblingClearingAndGroupHeaderValidation(t *testing.T) {
	var flagA, flagB, nestedFlag bool
	headerCalls := 0
	nestedHeaderCalls := 0
	avail := true
	available := func() bool { return avail }

	root := []testMenuGroup{
		{
			id:          "root",
			actionLabel: "Reset",
			onAction:    func() { headerCalls++ },
			items: []testMenuEntry{
				{id: "plain", disabled: false},
				{id: "\x00c0:plain", disabled: false},
				{id: "dup", checked: &flagA},
				{id: "dup", checked: &flagB},
				{
					id: "sub",
					children: []testMenuGroup{{
						id:          "child",
						actionLabel: "Sub Reset",
						onAction:    func() { nestedHeaderCalls++ },
						items: []testMenuEntry{
							{id: "nested-plain"},
							{id: "dup", checked: &nestedFlag},
						},
					}},
				},
			},
		},
		{
			id:    "sibling",
			items: []testMenuEntry{{id: "sib-cmd"}},
		},
	}

	var proj SubmenuActionProjection
	// Fast path with no checkables / NUL IDs / group header actions / unbound leaves: zero clones!
	fastRoot := []testMenuGroup{{id: "g", items: []testMenuEntry{{id: "a"}, {id: "b"}}}}
	fastProj, fastBranches, fastCloned := ProjectSubmenuLevel(&proj, fastRoot, fastRoot, MenuPath{}, false, true, available, &testAdapter)
	if &fastProj[0] != &fastRoot[0] || !fastBranches.Empty() || fastCloned {
		t.Fatal("fast path unexpectedly cloned unmodified groups")
	}
	if id, tog, ptr, inv := ResolveProjectedAction(&proj, fastRoot, "a", true, &testAdapter); id != "a" || tog || ptr != nil || !inv {
		t.Fatalf("fast path resolve = (%q, %v, %v, %v)", id, tog, ptr, inv)
	}

	// Projected path with checkables, sibling plain group, group header actions, and nested submenu.
	level0, branches0, cloned0 := ProjectSubmenuLevel(&proj, root, root, MenuPath{}, false, true, available, &testAdapter)
	if branches0.Empty() || !cloned0 {
		t.Fatalf("expected cloned nested level0")
	}
	if level0[0].items[2].checked == &flagA || level0[0].items[3].checked == &flagB {
		t.Fatal("checkable projection aliased host bool pointer")
	}

	// Group header action checks available(), live ActionLabel, and live OnAction.
	level0[0].onAction()
	if headerCalls != 1 {
		t.Fatalf("headerCalls = %d, want 1", headerCalls)
	}
	avail = false
	level0[0].onAction()
	if headerCalls != 1 {
		t.Fatal("unavailable guard failed to block group header OnAction")
	}
	avail = true
	replaced := 0
	root[0].onAction = func() { replaced++ }
	level0[0].onAction()
	if replaced != 1 || headerCalls != 1 {
		t.Fatalf("group header did not invoke live replaced callback: replaced=%d old=%d", replaced, headerCalls)
	}
	root[0].onAction = nil
	level0[0].onAction()
	if replaced != 1 {
		t.Fatal("cleared group header OnAction still fired")
	}

	// Sibling group plain leaf is projected so clearing root[1].items rejects stale dispatch.
	sibKey := level0[1].items[0].id
	if id, _, _, inv := ResolveProjectedAction(&proj, root, sibKey, true, &testAdapter); id != "sib-cmd" || !inv {
		t.Fatalf("live sibling resolve = (%q, %v)", id, inv)
	}
	root[1].items = nil
	if _, tog, _, inv := ResolveProjectedAction(&proj, root, sibKey, true, &testAdapter); tog || inv {
		t.Fatal("clearing sibling group Items failed to block leaf dispatch")
	}

	// Project child level via precomputed branch step.
	subStep, ok := branches0.Lookup(0, 4)
	if !ok {
		t.Fatal("missing branch step for sub")
	}
	childPrefix := AppendMenuPath(MenuPath{}, subStep)
	level1, _, _ := ProjectSubmenuLevel(&proj, root, root[0].items[4].children, childPrefix, true, true, available, &testAdapter)

	// Nested group header action runs while ancestor is enabled, blocks when ancestor disabled.
	level1[0].onAction()
	if nestedHeaderCalls != 1 {
		t.Fatalf("nestedHeaderCalls = %d, want 1", nestedHeaderCalls)
	}
	root[0].items[4].disabled = true
	level1[0].onAction()
	if nestedHeaderCalls != 1 {
		t.Fatal("disabled ancestor failed to block nested group header action")
	}

	// Literal NUL-prefixed plain leaf resolves verbatim.
	litKey := level0[0].items[1].id
	if id, tog, _, inv := ResolveProjectedAction(&proj, root, litKey, true, &testAdapter); id != "\x00c0:plain" || tog || !inv {
		t.Fatalf("literal NUL leaf = (%q, %v, %v)", id, tog, inv)
	}
	// Second duplicate checkable hits live &flagB only.
	dupBKey := level0[0].items[3].id
	if id, tog, ptr, inv := ResolveProjectedAction(&proj, root, dupBKey, true, &testAdapter); id != "dup" || !tog || ptr != &flagB || !inv {
		t.Fatalf("dupB resolve = (%q, %v, %v, %v)", id, tog, ptr == &flagB, inv)
	}
	// Disabled ancestor blocks both nested leaves.
	nestedPlainKey := level1[0].items[0].id
	nestedCheckKey := level1[0].items[1].id
	if _, tog, _, inv := ResolveProjectedAction(&proj, root, nestedPlainKey, true, &testAdapter); tog || inv {
		t.Fatal("disabled ancestor failed to block nested plain leaf")
	}
	if _, tog, _, inv := ResolveProjectedAction(&proj, root, nestedCheckKey, true, &testAdapter); tog || inv {
		t.Fatal("disabled ancestor failed to block nested checkable leaf")
	}
	// Re-enable ancestor, clear Checked on checkable leaf -> blocked.
	root[0].items[4].disabled = false
	root[0].items[4].children[0].items[1].checked = nil
	if _, tog, _, inv := ResolveProjectedAction(&proj, root, nestedCheckKey, true, &testAdapter); tog || inv {
		t.Fatal("cleared Checked pointer was not rejected on projected checkable leaf")
	}
	// Clear ancestor children -> blocked for both leaves and group header.
	root[0].items[4].children = nil
	if _, tog, _, inv := ResolveProjectedAction(&proj, root, nestedPlainKey, true, &testAdapter); tog || inv {
		t.Fatal("cleared ancestor children did not block nested leaf")
	}
	level1[0].onAction()
	if nestedHeaderCalls != 1 {
		t.Fatal("cleared ancestor children did not block nested group header")
	}

	// Deep path (>16 hops) exercises heap fallback in ResolveMenuPath cleanly.
	deepLeaf := []testMenuGroup{{id: "g", items: []testMenuEntry{{id: "target"}}}}
	cur := deepLeaf
	var deepPath MenuPath
	step := MenuPathStep{Group: IdentityKey{ID: "g", Occurrence: 1}, Entry: IdentityKey{ID: "hop", Occurrence: 1}}
	for range 18 {
		cur = []testMenuGroup{{id: "g", items: []testMenuEntry{{id: "hop", children: cur}}}}
		deepPath = AppendMenuPath(deepPath, step)
	}
	deepPath = AppendMenuPath(deepPath, MenuPathStep{Group: IdentityKey{ID: "g", Occurrence: 1}, Entry: IdentityKey{ID: "target", Occurrence: 1}})
	if leaf, ancDis := ResolveMenuPath(cur, deepPath, &testAdapter); leaf == nil || leaf.id != "target" || ancDis {
		t.Fatalf("deep >16 hop ResolveMenuPath failed: leaf=%v ancDis=%v", leaf, ancDis)
	}

	// Invalid / nil guards and oversized Reset drop.
	if leaf, _ := ResolveMenuPath(root, MenuPath{}, &testAdapter); leaf != nil {
		t.Fatal("empty path should return nil")
	}
	if leaf, _ := ResolveMenuPath[testMenuGroup, testMenuEntry](root, childPrefix, nil); leaf != nil {
		t.Fatal("nil adapter should return nil")
	}
	if g, _, _ := ProjectSubmenuLevel(nil, root, root, MenuPath{}, false, true, available, &testAdapter); &g[0] != &root[0] {
		t.Fatal("nil proj should return input groups")
	}
	for i := range 300 {
		p := MenuPath{root: MenuPathStep{Group: IdentityKey{ID: "g", Occurrence: 1}, Entry: IdentityKey{ID: strconv.Itoa(i), Occurrence: 1}}}
		proj.encodeCheck("c"+strconv.Itoa(i), p)
		proj.encodePlain("p"+strconv.Itoa(i), p)
	}
	proj.Reset()
	if proj.bindings != nil || proj.checkOcc != nil || proj.plainOcc != nil {
		t.Fatal("SubmenuActionProjection.Reset did not drop oversized maps")
	}
}

func TestStateBudgetPopupsAndFocusRecovery(t *testing.T) {
	var st State
	if !st.CheckEpoch(0, 0, false, 0) {
		t.Fatal("initial epoch should match")
	}
	if (*State)(nil).CheckEpoch(0, 0, false, 0) {
		t.Fatal("nil state epoch must be false")
	}
	st.InlineKey = ItemKey{ID: "menu"}
	st.WasMoreOpen = true
	st.LocalMoreOpen = true
	st.FocusIndex = 2
	st.FocusKey = ItemKey{ID: "btn"}
	st.MoreFocused = true

	// Same host, closeGen bump -> clears popup state, preserves FocusIndex/FocusKey.
	st.SyncHost(false, true, true, 1)
	if st.CloseGen != 1 || st.InlineKey != (ItemKey{}) || st.WasMoreOpen || st.FocusIndex != 2 {
		t.Fatalf("closeGen sync mismatch: %+v", st)
	}
	if st.CheckEpoch(0, 0, true, 1) {
		t.Fatal("stale closeGen epoch must fail")
	}
	// Host replaced -> increments HostGen and clears focus & popup state.
	st.SyncHost(true, true, true, 5)
	if st.HostGen != 1 || st.CloseGen != 5 || st.FocusIndex != 0 || st.FocusKey != (ItemKey{}) || st.MoreFocused {
		t.Fatalf("host switch sync mismatch: %+v", st)
	}
	if st.CheckEpoch(0, 5, true, 5) {
		t.Fatal("stale HostGen epoch must fail")
	}
	st.SyncHost(true, true, false, 0)
	if st.HostGen != 2 || st.CloseGen != 0 {
		t.Fatalf("host-to-nil sync mismatch: %+v", st)
	}

	// LayoutHidden tracking.
	if st.UpdateLayoutHidden(0) {
		t.Fatal("never laid out should not be layoutHidden")
	}
	if st.UpdateLayoutHidden(36) {
		t.Fatal("positive height should not be layoutHidden")
	}
	if !st.UpdateLayoutHidden(0) {
		t.Fatal("collapsed height after layout must be layoutHidden")
	}
	if !st.UpdateLayoutHidden(float32(math.NaN())) {
		t.Fatal("NaN height after layout should sanitize to 0 and report layoutHidden")
	}

	// ResolveBudget: first mount implicit, bounds settled, window resize, Chrome collapse.
	res := st.ResolveBudget(BudgetInput{WindowW: 600, ControlHeight: 32})
	if res.AvailW != 600 || !res.NeedLayoutFrame || res.MoreW != 32 {
		t.Fatalf("first mount budget = %+v", res)
	}
	res = st.ResolveBudget(BudgetInput{BoundsW: 400, WindowW: 600, ControlHeight: 32})
	if res.AvailW != 400 || res.NeedLayoutFrame {
		t.Fatalf("settled bounds budget = %+v", res)
	}
	res = st.ResolveBudget(BudgetInput{BoundsW: 400, WindowW: 500, ControlHeight: 32})
	if !res.NeedLayoutFrame {
		t.Fatalf("window resize should request layout frame: %+v", res)
	}
	res = st.ResolveBudget(BudgetInput{ExplicitWidth: 6, ControlHeight: 32, Chrome: true})
	if !res.CollapseChrome || res.Budget != 6 || res.MoreW != 6 {
		t.Fatalf("tight chrome collapse = %+v", res)
	}
	res = st.ResolveBudget(BudgetInput{ExplicitWidth: 100, ControlHeight: 32, Chrome: true})
	if res.CollapseChrome || res.Budget != 92 || res.MoreW != 32 {
		t.Fatalf("normal chrome budget = %+v", res)
	}

	// Popup arbitration & inline submenu selection.
	kA := ItemKey{ID: "a"}
	kB := ItemKey{ID: "b"}
	if was, init := InlineSubmenuStep(kA, kA, false, false); !was || !init {
		t.Fatal("InlineSubmenuStep open mismatch")
	}
	if take, clearPrev := SelectActiveInline(false, true); !take || clearPrev {
		t.Fatal("first active inline should take without clearing")
	}
	if take, clearPrev := SelectActiveInline(true, false); !take || !clearPrev {
		t.Fatal("newly opened inline should supersede previous")
	}
	if take, clearPrev := SelectActiveInline(true, true); take || clearPrev {
		t.Fatal("previously open inline should yield to newly opened")
	}
	d := ArbitratePopups(kA, false, true, kA, true, true)
	if d.Mode != PopupMore || !d.ClearActiveInline || !d.MoreOpen || !d.FocusMoreTrigger {
		t.Fatalf("More takeover decision = %+v", d)
	}
	d = ArbitratePopups(ItemKey{}, true, true, kB, true, true)
	if d.Mode != PopupInline || d.MoreOpen || !d.FocusInlineTrigger {
		t.Fatalf("inline takeover decision = %+v", d)
	}
	d = ArbitratePopups(ItemKey{}, false, false, ItemKey{}, false, false)
	if d.Mode != PopupNone {
		t.Fatalf("idle decision = %+v", d)
	}

	// Focus recovery paths.
	st.FocusIndex = 1
	st.FocusKey = kB
	fp := st.BeginFocusPass(ItemKey{})
	fp.ObserveInline(0, kA, false, false, &st)
	fp.ObserveFolded(kB, false)
	rec := fp.ResolveRecovery(false, false, false, true, false, false, true, ItemKey{}, false)
	if rec.Kind != FocusMore {
		t.Fatalf("folded focus should recover to More, got %+v", rec)
	}
	// Disappearing More returns focus to last inline item.
	fp2 := st.BeginFocusPass(ItemKey{})
	_, last0 := fp2.ObserveInline(0, kA, false, false, &st)
	_, last2 := fp2.ObserveInline(2, kB, false, false, &st)
	rec = fp2.ResolveRecovery(false, false, false, false, true, false, false, ItemKey{}, false)
	if !last0 || !last2 || rec.Kind != FocusInline || !rec.UseLast {
		t.Fatalf("disappearing More recovery = %+v", rec)
	}
	// Disabled/removed inline item recovers to nearest surviving neighbor.
	st.FocusIndex = 1
	fp3 := st.BeginFocusPass(ItemKey{})
	near0, _ := fp3.ObserveInline(0, kA, false, false, &st)
	near3, _ := fp3.ObserveInline(3, kB, false, false, &st)
	rec = fp3.ResolveRecovery(false, false, false, true, false, false, true, ItemKey{}, false)
	if !near0 || near3 || rec.Kind != FocusInline || rec.UseLast {
		t.Fatalf("nearest neighbor recovery = %+v (near0=%v near3=%v)", rec, near0, near3)
	}
	// Live child focus prevents recovery.
	fp3.ObserveMore(true, &st)
	if !st.MoreFocused {
		t.Fatal("ObserveMore did not update MoreFocused")
	}
	rec = fp3.ResolveRecovery(false, false, false, true, false, false, true, ItemKey{}, false)
	if rec.Kind != FocusNone {
		t.Fatalf("focused child should not recover: %+v", rec)
	}
}

func TestFaceResolutionAndFilterGeometry(t *testing.T) {
	type col struct {
		id uint8
		a  uint8
	}
	ops := ColorOps[col]{
		Transparent:   col{0, 0},
		Alpha:         func(c col) uint8 { return c.a },
		Composite:     func(fg, bg col) col { return col{fg.id ^ bg.id, 255} },
		ContrastInk:   func(bg, light, dark col) col { return dark },
		ContrastRatio: func(fg, bg col) float64 { return 2.0 },
		OnFillFor:     func(seed col) col { return col{99, 255} },
	}
	pal := InlineFacePalette[col]{
		SurfaceCanvas: col{1, 255}, SurfaceBase: col{2, 255}, SurfaceRaised: col{3, 255},
		SurfaceHover: col{4, 255}, SurfacePressed: col{5, 255}, BorderSubtle: col{6, 255},
		TextPrimary: col{7, 255}, DisabledSurface: col{8, 255}, DisabledBorder: col{9, 255},
		DisabledText: col{10, 255}, DangerText: col{11, 255}, DangerSurfaceHover: col{12, 255},
		DangerSurfacePressed: col{13, 255}, SelectionSurface: col{14, 255}, SelectionSurfaceHover: col{15, 255},
		SelectionSurfacePressed: col{16, 255}, SelectionBorder: col{17, 255}, SelectionMark: col{18, 255},
		SelectionText: col{19, 255}, Primary: col{20, 255}, PrimaryHover: col{21, 255}, PrimaryPressed: col{22, 255},
	}

	if r := ResolveInlineFace(ops, pal, InlineFaceInput{Variant: VariantFilter}); !r.IsFilter {
		t.Fatal("filter face not flagged")
	}
	if r := ResolveInlineFace(ops, pal, InlineFaceInput{Disabled: true, Toggled: true}); !r.ApplyBg || r.Background != pal.DisabledSurface {
		t.Fatal("disabled toggled face mismatch")
	}
	if r := ResolveInlineFace(ops, pal, InlineFaceInput{Disabled: true, ButtonVariant: ButtonQuiet}); r.Cutout != pal.SurfaceCanvas {
		t.Fatal("disabled quiet face mismatch")
	}
	if r := ResolveInlineFace(ops, pal, InlineFaceInput{Disabled: true, ButtonVariant: ButtonPrimary}); r.Cutout != ops.Composite(pal.DisabledSurface, pal.SurfaceCanvas) {
		t.Fatal("disabled primary cutout mismatch")
	}
	if r := ResolveInlineFace(ops, pal, InlineFaceInput{Variant: VariantSubtle, Chrome: true, DarkMode: true}); r.Background != pal.SurfaceRaised {
		t.Fatal("dark chrome subtle face mismatch")
	}
	if r := ResolveInlineFace(ops, pal, InlineFaceInput{Variant: VariantSubtle, Chrome: true, Hovered: true}); r.Background != pal.SurfaceHover {
		t.Fatal("hovered subtle face mismatch")
	}
	if r := ResolveInlineFace(ops, pal, InlineFaceInput{Variant: VariantSubtle, Pressed: true}); r.Background != pal.SurfacePressed {
		t.Fatal("pressed subtle face mismatch")
	}
	if r := ResolveInlineFace(ops, pal, InlineFaceInput{Danger: true, IconOnly: true, Hovered: true}); r.Background != pal.DangerSurfaceHover {
		t.Fatal("hovered danger icon face mismatch")
	}
	if r := ResolveInlineFace(ops, pal, InlineFaceInput{Danger: true, IconOnly: true, Open: true}); r.Background != pal.DangerSurfacePressed {
		t.Fatal("open danger icon face mismatch")
	}
	if r := ResolveInlineFace(ops, pal, InlineFaceInput{Toggled: true, StrokeElevation: true, Hovered: true}); r.Background != pal.SelectionSurfacePressed || r.Border != pal.SelectionMark {
		t.Fatal("OLED hovered toggled face mismatch")
	}
	if r := ResolveInlineFace(ops, pal, InlineFaceInput{Toggled: true, Unavailable: true}); r.Text != pal.DisabledText || r.Border != pal.DisabledBorder {
		t.Fatal("busy toggled face mismatch")
	}
	if r := ResolveInlineFace(ops, pal, InlineFaceInput{Open: true, ButtonVariant: ButtonPrimary}); r.Background != pal.PrimaryPressed {
		t.Fatal("open primary face mismatch")
	}
	if r := ResolveInlineFace(ops, pal, InlineFaceInput{ButtonVariant: ButtonPrimary, Hovered: true}); r.Cutout != pal.PrimaryHover {
		t.Fatal("hovered primary cutout mismatch")
	}
	if r := ResolveInlineFace(ops, pal, InlineFaceInput{ButtonVariant: ButtonPrimary, Pressed: true}); r.Cutout != pal.PrimaryPressed {
		t.Fatal("pressed primary cutout mismatch")
	}
	if r := ResolveInlineFace(ops, pal, InlineFaceInput{ButtonVariant: ButtonPrimary}); r.Cutout != pal.Primary {
		t.Fatal("resting primary cutout mismatch")
	}
	if r := ResolveInlineFace(ops, pal, InlineFaceInput{Hovered: true}); r.Cutout != ops.Composite(pal.SurfaceHover, pal.SurfaceCanvas) {
		t.Fatal("hovered default cutout mismatch")
	}
	if r := ResolveInlineFace(ops, pal, InlineFaceInput{Pressed: true}); r.Cutout != ops.Composite(pal.SurfacePressed, pal.SurfaceCanvas) {
		t.Fatal("pressed default cutout mismatch")
	}

	if r := ResolveSwitchFace(ops, pal, SwitchFaceInput{Subtle: true, Chrome: true, Pressed: true}); r.Background != pal.SurfacePressed || !r.ApplyBorder {
		t.Fatal("pressed subtle switch face mismatch")
	}
	if r := ResolveSwitchFace(ops, pal, SwitchFaceInput{Subtle: true, Unavailable: true}); r.Background != pal.DisabledSurface || r.Text != pal.DisabledText {
		t.Fatal("disabled subtle switch face mismatch")
	}

	ovfPal := OverflowFacePalette[col]{
		TextPrimary: col{1, 255}, TextMuted: col{2, 255}, SurfaceOverlay: col{3, 255},
		SurfaceCanvas: col{4, 255}, SurfaceHover: col{5, 255}, SurfacePressed: col{6, 255},
		SurfaceInset: col{7, 255}, DangerText: col{8, 255}, DangerFill: col{9, 255},
		OnDangerFill: col{10, 255}, DangerOnFill: col{11, 255}, SelectionMark: col{12, 255},
		DisabledText: col{13, 255}, DisabledIcon: col{14, 255},
	}
	r := ResolveOverflowFace(ops, ovfPal, OverflowFaceInput[col]{
		Highlighted: true, HasHighlight: true, HighlightBg: col{50, 200}, ContrastNormalText: 4.5,
	})
	if !r.ApplyBackground || r.Foreground != (col{99, 255}) || r.Mark != r.Foreground {
		t.Fatalf("custom highlight fallback mismatch: %+v", r)
	}
	r = ResolveOverflowFace(ops, ovfPal, OverflowFaceInput[col]{Danger: true, Highlighted: true, Pressed: true})
	if !r.ApplyBackground || r.Background != ovfPal.DangerFill || r.Foreground != ovfPal.OnDangerFill {
		t.Fatalf("danger highlighted mismatch: %+v", r)
	}
	r = ResolveOverflowFace(ops, ovfPal, OverflowFaceInput[col]{Disabled: true})
	if r.Foreground != ovfPal.DisabledText || r.Mark != ovfPal.DisabledIcon {
		t.Fatalf("disabled overflow face mismatch: %+v", r)
	}

	f := ResolveFilterFace(FilterFaceInput{Selected: true, StrokeElevation: true, FocusVisible: true, FocusOffset: 1, FocusWidth: 0, StrongBorderW: 2, ControlRadius: 6})
	if !f.ShowUnderline || !f.PaintOLEDFocus || f.OLEDFocusWidth != 2 || f.OLEDFocusExpand != 3 || f.OLEDFocusRadius != 9 {
		t.Fatalf("OLED filter focus geometry mismatch: %+v", f)
	}
	f = ResolveFilterFace(FilterFaceInput{Selected: true, Pressed: true})
	if f.Wash != FilterWashSelectionPressed {
		t.Fatalf("selected pressed wash = %v", f.Wash)
	}
	f = ResolveFilterFace(FilterFaceInput{Pressed: true})
	if f.Wash != FilterWashSurfacePressed {
		t.Fatalf("surface pressed wash = %v", f.Wash)
	}
	if _, _, _, _, _, ok := FilterUnderlineGeometry(0, 0, 8, 32); ok {
		t.Fatal("narrow filter should omit underline")
	}
	if _, _, _, _, _, ok := FilterUnderlineGeometry(float32(math.NaN()), 0, 40, 32); ok {
		t.Fatal("NaN filter rect should omit underline")
	}
	if ux, uy, uw, uh, ur, ok := FilterUnderlineGeometry(10, 20, 40, 32); !ok || ux != 18 || uy != 48 || uw != 24 || uh != 1.75 || ur != 0.875 {
		t.Fatalf("underline rect = (%g,%g,%g,%g,%g,%v)", ux, uy, uw, uh, ur, ok)
	}
}

func TestIdentityAndStateHotPathsZeroAllocs(t *testing.T) {
	var st State
	st.Layout.Begin(2, 12)
	st.Layout.BeginGroup(6)
	for range 6 {
		st.Layout.AddItem(ItemFitInput{Width: 40})
	}
	st.Layout.BeginGroup(6)
	for range 6 {
		st.Layout.AddItem(ItemFitInput{Width: 40})
	}
	st.Layout.Partition(300, 36, nil)
	ids := [2][6]string{
		{"a", "b", "c", "d", "e", "f"},
		{"g", "h", "i", "j", "k", "l"},
	}

	if allocs := testing.AllocsPerRun(200, func() {
		st.SlotIndex.IndexInlineSlots(&st.Layout, "c", func(gi, ii int) string { return ids[gi][ii] })
		_ = st.SlotIndex.FirstSlot("c")
		st.SlotIndex.Reset()
	}); allocs != 0 {
		t.Fatalf("SlotIndex (<=16) allocated %.2f allocs/op, want 0", allocs)
	}

	if allocs := testing.AllocsPerRun(200, func() {
		for _, id := range ids[0] {
			k := st.OverflowItems.Next(id)
			_ = EncodeScopedKey("ovf-item", k)
		}
		st.OverflowItems.Reset()
	}); allocs != 0 {
		t.Fatalf("OccurrenceTracker + EncodeScopedKey (<=16) allocated %.2f allocs/op, want 0", allocs)
	}

	plainGroups := []testMenuGroup{
		{id: "g1", items: []testMenuEntry{{id: "a"}, {id: "b"}, {id: "c"}}},
		{id: "g2", items: []testMenuEntry{{id: "d"}, {id: "e"}}},
	}
	var proj SubmenuActionProjection
	if allocs := testing.AllocsPerRun(200, func() {
		_, _, _ = ProjectSubmenuLevel(&proj, plainGroups, plainGroups, MenuPath{}, false, true, nil, &testAdapter)
	}); allocs != 0 {
		t.Fatalf("ProjectSubmenuLevel plain fast-path allocated %.2f allocs/op, want 0", allocs)
	}

	root := []testMenuGroup{{id: "g", items: []testMenuEntry{{id: "leaf"}}}}
	step := MenuPathStep{Group: IdentityKey{ID: "g", Occurrence: 1}, Entry: IdentityKey{ID: "leaf", Occurrence: 1}}
	if allocs := testing.AllocsPerRun(200, func() {
		p := AppendMenuPath(MenuPath{}, step)
		_, _ = ResolveMenuPath(root, p, &testAdapter)
	}); allocs != 0 {
		t.Fatalf("depth-1 AppendMenuPath + ResolveMenuPath allocated %.2f allocs/op, want 0", allocs)
	}

	_ = st.ResolveBudget(BudgetInput{BoundsW: 300, WindowW: 600, ControlHeight: 32})
	if allocs := testing.AllocsPerRun(200, func() {
		_ = st.ResolveBudget(BudgetInput{BoundsW: 300, WindowW: 600, ControlHeight: 32})
		fp := st.BeginFocusPass(ItemKey{})
		_, _ = fp.ObserveInline(0, ItemKey{ID: "a"}, false, true, &st)
		_ = fp.ResolveRecovery(false, false, false, true, false, false, false, ItemKey{}, false)
		_ = ArbitratePopups(ItemKey{}, false, false, ItemKey{}, false, false)
	}); allocs != 0 {
		t.Fatalf("State hot path allocated %.2f allocs/op, want 0", allocs)
	}
}
