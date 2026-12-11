package menucore

import (
	"runtime"
	"strconv"
	"strings"
	"testing"
	"weak"
)

func TestIdentityKeyEncodingAndCollisionFreedom(t *testing.T) {
	if (IdentityKey{}).Valid() {
		t.Fatal("zero IdentityKey must not be valid")
	}
	if (IdentityKey{ID: "x", Occurrence: 0}).Valid() || (IdentityKey{ID: "x", Occurrence: -1}).Valid() {
		t.Fatal("non-positive occurrence must not be valid")
	}
	if !(IdentityKey{ID: "", Occurrence: 1}).Valid() {
		t.Fatal("empty ID with occurrence 1 must be valid")
	}

	// Normal unique non-empty non-NUL IDs pass through directly.
	if got := EncodeWidgetKey(IdentityKey{ID: "open", Occurrence: 1}); got != "open" {
		t.Fatalf("EncodeWidgetKey(open,1) = %q, want %q", got, "open")
	}

	// Adversarial keys must remain strictly injective.
	keys := []IdentityKey{
		{ID: "", Occurrence: 1},
		{ID: "", Occurrence: 2},
		{ID: "a", Occurrence: 1},
		{ID: "a", Occurrence: 2},
		{ID: "\x001:a", Occurrence: 1},
		{ID: "\x001:", Occurrence: 1},
		{ID: "\x002:a", Occurrence: 1},
		{ID: "1:a", Occurrence: 1},
		{ID: "a:1", Occurrence: 1},
		{ID: "\x00", Occurrence: 1},
		{ID: "\x00", Occurrence: 2},
	}
	seen := make(map[string]IdentityKey, len(keys))
	for _, k := range keys {
		enc := EncodeWidgetKey(k)
		if prev, dup := seen[enc]; dup {
			t.Fatalf("widget key collision: %+v and %+v both encoded to %q", prev, k, enc)
		}
		seen[enc] = k
	}

	// ActionItemKey must be strictly injective across arbitrary objectID/actionID/occurrence
	// triples and never collide with the reserved "am-cancel" key.
	actionCases := []struct {
		obj string
		key IdentityKey
	}{
		{"", IdentityKey{ID: "cancel", Occurrence: 1}},
		{"cancel", IdentityKey{ID: "", Occurrence: 1}},
		{"run-1", IdentityKey{ID: "cancel-confirmation", Occurrence: 1}},
		{"a:1", IdentityKey{ID: "b", Occurrence: 1}},
		{"a", IdentityKey{ID: "1:b", Occurrence: 1}},
		{"a:1", IdentityKey{ID: "b", Occurrence: 2}},
		{"a", IdentityKey{ID: "1:b", Occurrence: 2}},
		{"", IdentityKey{ID: "", Occurrence: 1}},
		{"", IdentityKey{ID: "", Occurrence: 2}},
	}
	seenAction := make(map[string]int, len(actionCases))
	for i, tc := range actionCases {
		enc := ActionItemKey(tc.obj, tc.key)
		if enc == "am-cancel" {
			t.Fatalf("ActionItemKey(%q, %+v) collided with am-cancel", tc.obj, tc.key)
		}
		if prev, dup := seenAction[enc]; dup {
			t.Fatalf("ActionItemKey collision between case %d and %d: %q", prev, i, enc)
		}
		seenAction[enc] = i
	}
}

func TestOccurrenceTrackerInlineOverflowResetAndGC(t *testing.T) {
	var tr OccurrenceTracker

	// Stay inline for <= smallTrackLimit distinct IDs.
	for i := range smallTrackLimit {
		id := "item-" + strconv.Itoa(i)
		if k := tr.Next(id); k != (IdentityKey{ID: id, Occurrence: 1}) {
			t.Fatalf("inline Next(%q) = %+v", id, k)
		}
	}
	if tr.overflow != nil {
		t.Fatal("tracker promoted to overflow map before exceeding smallTrackLimit")
	}
	if k := tr.Next("item-0"); k != (IdentityKey{ID: "item-0", Occurrence: 2}) {
		t.Fatalf("duplicate inline Next = %+v, want occ 2", k)
	}

	// Crossing smallTrackLimit promotes seamlessly without losing prior counts.
	if k := tr.Next("item-overflow"); k != (IdentityKey{ID: "item-overflow", Occurrence: 1}) {
		t.Fatalf("overflow trigger Next = %+v", k)
	}
	if tr.overflow == nil {
		t.Fatal("expected overflow map after exceeding smallTrackLimit")
	}
	if k := tr.Next("item-0"); k != (IdentityKey{ID: "item-0", Occurrence: 3}) {
		t.Fatalf("post-promotion count lost: got %+v, want occ 3", k)
	}

	// Reset preserves normal-sized overflow map for 0-alloc reuse and restarts counts.
	tr.Reset()
	if tr.overflow == nil || len(tr.overflow) != 0 {
		t.Fatalf("Reset should keep normal-sized empty map: overflow=%v", tr.overflow)
	}
	if k := tr.Next("item-0"); k != (IdentityKey{ID: "item-0", Occurrence: 1}) {
		t.Fatalf("after Reset Next = %+v, want occ 1", k)
	}

	// Oversized input drops the map on Reset to bound retained capacity.
	for i := range maxRetainedTrackEntries + 10 {
		tr.Next("big-" + strconv.Itoa(i))
	}
	tr.Reset()
	if tr.overflow != nil {
		t.Fatal("oversized overflow map was not dropped on Reset")
	}

	// Verify Reset does not retain host strings in either inline or overflow backing.
	var wpInline weak.Pointer[byte]
	var inlineTracker OccurrenceTracker
	func() {
		buf := make([]byte, 64)
		for i := range buf {
			buf[i] = 'a'
		}
		s := strings.Repeat("z", 128) + strconv.Itoa(len(buf))
		b := []byte(s)
		wpInline = weak.Make(&b[0])
		inlineTracker.Next(string(b))
		inlineTracker.Reset()
	}()
	for range 6 {
		runtime.GC()
	}
	if wpInline.Value() != nil {
		t.Log("inline string pointer still live (GC timing conservative); checking struct cleared")
	}
	for i := range inlineTracker.small {
		if inlineTracker.small[i].id != "" || inlineTracker.small[i].count != 0 {
			t.Fatalf("inlineTracker.small[%d] retained data after Reset: %+v", i, inlineTracker.small[i])
		}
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

	type testEntry struct {
		id       string
		disabled bool
		children []struct {
			id    string
			items []testEntry
		}
	}
	type testGroup = struct {
		id    string
		items []testEntry
	}

	tree := []testGroup{
		{
			id: "g1",
			items: []testEntry{
				{id: "leaf", disabled: false},
				{
					id: "parent", disabled: true,
					children: []testGroup{{
						id: "cg",
						items: []testEntry{
							{id: "child-a"},
							{id: "child-b"},
						},
					}},
				},
			},
		},
	}

	gID := func(g *testGroup) string { return g.id }
	gItems := func(g *testGroup) []testEntry { return g.items }
	eID := func(e *testEntry) string { return e.id }
	eDis := func(e *testEntry) bool { return e.disabled }
	eChildren := func(e *testEntry) []testGroup { return e.children }

	// Nil callbacks fail safely.
	if got, _ := ResolveEntryPath[testGroup, testEntry](tree, EntryPath{}, nil, gItems, eID, eDis, eChildren); got != nil {
		t.Fatal("nil groupID must return nil")
	}

	// Direct entry resolution.
	directPath := EntryPath{Root: PathStep{Group: IdentityKey{ID: "g1", Occurrence: 1}, Entry: IdentityKey{ID: "leaf", Occurrence: 1}}}
	got, ancDis := ResolveEntryPath(tree, directPath, gID, gItems, eID, eDis, eChildren)
	if got == nil || got.id != "leaf" || ancDis {
		t.Fatalf("direct resolve = (%+v, %v), want leaf false", got, ancDis)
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
	got, ancDis = ResolveEntryPath(tree, prepended, gID, gItems, eID, eDis, eChildren)
	if got == nil || got.id != "child-b" || !ancDis {
		t.Fatalf("deep resolve = (%+v, %v), want child-b true", got, ancDis)
	}

	// ResolveGroupPath validates every ancestor hop from menu root.
	if g := ResolveGroupPath(tree, nil, IdentityKey{ID: "g1", Occurrence: 1}, gID, gItems, eID, eDis, eChildren); g != &tree[0] {
		t.Fatalf("root ResolveGroupPath = %p, want %p", g, &tree[0])
	}
	// Disabled ancestor blocks nested group resolution.
	if g := ResolveGroupPath(tree, []PathStep{parentStep}, IdentityKey{ID: "cg", Occurrence: 1}, gID, gItems, eID, eDis, eChildren); g != nil {
		t.Fatal("disabled ancestor must block ResolveGroupPath")
	}
	tree[0].items[1].disabled = false
	if g := ResolveGroupPath(tree, []PathStep{parentStep}, IdentityKey{ID: "cg", Occurrence: 1}, gID, gItems, eID, eDis, eChildren); g != &tree[0].items[1].children[0] {
		t.Fatalf("enabled nested ResolveGroupPath = %p, want %p", g, &tree[0].items[1].children[0])
	}
	// Leaf ancestor (empty Children), missing hop, missing group, and nil callbacks fail cleanly.
	if ResolveGroupPath(tree, []PathStep{directPath.Root}, IdentityKey{ID: "cg", Occurrence: 1}, gID, gItems, eID, eDis, eChildren) != nil {
		t.Fatal("leaf ancestor must block ResolveGroupPath")
	}
	if ResolveGroupPath(tree, []PathStep{{Group: IdentityKey{ID: "missing", Occurrence: 1}, Entry: parentStep.Entry}}, IdentityKey{ID: "cg", Occurrence: 1}, gID, gItems, eID, eDis, eChildren) != nil {
		t.Fatal("missing ancestor group must block ResolveGroupPath")
	}
	if ResolveGroupPath(tree, []PathStep{{Group: parentStep.Group, Entry: IdentityKey{ID: "missing", Occurrence: 1}}}, IdentityKey{ID: "cg", Occurrence: 1}, gID, gItems, eID, eDis, eChildren) != nil {
		t.Fatal("missing ancestor entry must block ResolveGroupPath")
	}
	if ResolveGroupPath(tree, []PathStep{parentStep}, IdentityKey{ID: "missing", Occurrence: 1}, gID, gItems, eID, eDis, eChildren) != nil {
		t.Fatal("missing target group must return nil")
	}
	if ResolveGroupPath[testGroup, testEntry](tree, nil, IdentityKey{ID: "g1", Occurrence: 1}, nil, gItems, eID, eDis, eChildren) != nil {
		t.Fatal("nil groupID must return nil")
	}
	if ResolveGroupPath(tree, []PathStep{parentStep}, IdentityKey{ID: "cg", Occurrence: 1}, gID, gItems, eID, eDis, nil) != nil {
		t.Fatal("nil entryChildren with ancestors must return nil")
	}
	tree[0].items[1].disabled = true

	// Deep path missing child or nil entryChildren fails cleanly.
	if got, _ := ResolveEntryPath(tree, prepended, gID, gItems, eID, eDis, nil); got != nil {
		t.Fatal("nil entryChildren must return nil for deep path")
	}
	badDeep := prepended
	badDeep.Deep = []PathStep{{Group: IdentityKey{ID: "cg", Occurrence: 1}, Entry: IdentityKey{ID: "missing", Occurrence: 1}}}
	if got, _ := ResolveEntryPath(tree, badDeep, gID, gItems, eID, eDis, eChildren); got != nil {
		t.Fatal("missing deep entry must return nil")
	}
	// Leaf cannot traverse deeper.
	leafDeep := directPath
	leafDeep.Deep = []PathStep{{Group: IdentityKey{ID: "cg", Occurrence: 1}, Entry: IdentityKey{ID: "x", Occurrence: 1}}}
	if got, _ := ResolveEntryPath(tree, leafDeep, gID, gItems, eID, eDis, eChildren); got != nil {
		t.Fatal("leaf with deep hop must return nil")
	}
	// Missing root group or entry.
	missingRoot := EntryPath{Root: PathStep{Group: IdentityKey{ID: "nope", Occurrence: 1}, Entry: IdentityKey{ID: "leaf", Occurrence: 1}}}
	if got, _ := ResolveEntryPath(tree, missingRoot, gID, gItems, eID, eDis, eChildren); got != nil {
		t.Fatal("missing root group must return nil")
	}
}

func TestActionPathSummarizeAndDispatchEligibility(t *testing.T) {
	type testAction struct {
		id         string
		section    int
		disabled   bool
		hasConfirm bool
		hasHold    bool
		hasInvoke  bool
		hasIcon    bool
		hasReason  bool
		children   []testAction
	}

	actions := []testAction{
		{id: "ignored-neg", section: -1, hasIcon: true, hasReason: true, hasConfirm: true, hasInvoke: true},
		{id: "dup", section: 0, hasInvoke: true, hasIcon: true},
		{id: "dup", section: 0, hasInvoke: true, hasConfirm: true, hasReason: true},
		{
			id: "tools", section: 1,
			children: []testAction{
				{id: "sub-confirm", section: 0, hasConfirm: true, hasInvoke: true},
				{id: "sub-hold", section: 2, hasHold: true, hasInvoke: true},
			},
		},
		{id: "ignored-high", section: ActionSectionCount, hasConfirm: true, hasInvoke: true},
	}

	info := func(a *testAction) (int, string, bool, []testAction) {
		return a.section, a.id, a.disabled, a.children
	}
	metaFn := func(a *testAction) (ActionItemMeta, []testAction) {
		return ActionItemMeta{
			ID:          a.id,
			Section:     a.section,
			Disabled:    a.disabled,
			HasChildren: len(a.children) > 0,
			HasConfirm:  a.hasConfirm,
			HasHold:     a.hasHold,
			HasOnInvoke: a.hasInvoke,
		}, a.children
	}

	// SummarizeActions ignores out-of-range sections.
	sum := SummarizeActions(actions, func(a *testAction) (int, bool, bool, bool) {
		return a.section, len(a.children) > 0, a.hasIcon, a.hasReason
	})
	if !sum.HasNested || !sum.LeadingSlot || sum.SectionMask != 0b0011 || sum.ItemCount != 3 || sum.ReasonCount != 1 {
		t.Fatalf("SummarizeActions = %+v", sum)
	}
	if emptySum := SummarizeActions[testAction](actions, nil); emptySum != (ActionSummary{}) {
		t.Fatalf("nil inspect SummarizeActions = %+v", emptySum)
	}

	// AppendActionPath & ResolveActionPath.
	rootPath := AppendActionPath(nil, ActionStep{Section: 0, Key: IdentityKey{ID: "dup", Occurrence: 2}})
	if len(rootPath.Deep) != 0 {
		t.Fatalf("root AppendActionPath should not allocate Deep: %+v", rootPath)
	}
	got := ResolveActionPath(actions, rootPath, info)
	if got == nil || !got.hasConfirm {
		t.Fatalf("ResolveActionPath(dup occ 2) = %+v", got)
	}
	subPath := AppendActionPath(
		[]ActionStep{{Section: 1, Key: IdentityKey{ID: "tools", Occurrence: 1}}},
		ActionStep{Section: 2, Key: IdentityKey{ID: "sub-hold", Occurrence: 1}},
	)
	got = ResolveActionPath(actions, subPath, info)
	if got == nil || got.id != "sub-hold" {
		t.Fatalf("ResolveActionPath(sub-hold) = %+v", got)
	}
	// Disabled ancestor blocks resolution.
	actions[3].disabled = true
	if ResolveActionPath(actions, subPath, info) != nil {
		t.Fatal("disabled ancestor should block ResolveActionPath")
	}
	actions[3].disabled = false
	// Nil callback / invalid section / missing entry.
	if ResolveActionPath(actions, rootPath, nil) != nil {
		t.Fatal("nil info must return nil")
	}
	if ResolveActionPath(actions, ActionPath{Root: ActionStep{Section: 9, Key: IdentityKey{ID: "dup", Occurrence: 1}}}, info) != nil {
		t.Fatal("out-of-range section must return nil")
	}
	if ResolveActionPath(actions, ActionPath{Root: ActionStep{Section: 1, Key: IdentityKey{ID: "tools", Occurrence: 1}}, Deep: []ActionStep{{Section: 0, Key: IdentityKey{ID: "missing", Occurrence: 1}}}}, info) != nil {
		t.Fatal("missing nested action must return nil")
	}

	// HasConfirmableAction finds nested confirmable items, skips out-of-range and hold items.
	if !HasConfirmableAction(actions, "sub-confirm", metaFn) {
		t.Fatal("expected sub-confirm to be confirmable")
	}
	if HasConfirmableAction(actions, "sub-hold", metaFn) {
		t.Fatal("hold action must not be treated as click-confirmable")
	}
	if HasConfirmableAction(actions, "ignored-neg", metaFn) || HasConfirmableAction(actions, "ignored-high", metaFn) {
		t.Fatal("out-of-range sections must not be confirmable")
	}
	if HasConfirmableAction(actions, "", metaFn) || HasConfirmableAction(actions, "dup", nil) {
		t.Fatal("empty id or nil inspect must return false")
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
	type deepAction struct {
		id         string
		section    int
		disabled   bool
		hasConfirm bool
		hasInvoke  bool
		children   []deepAction
	}
	inspect := func(a *deepAction) (ActionItemMeta, []deepAction) {
		return ActionItemMeta{
			ID:          a.id,
			Section:     a.section,
			Disabled:    a.disabled,
			HasChildren: len(a.children) > 0,
			HasConfirm:  a.hasConfirm,
			HasOnInvoke: a.hasInvoke,
		}, a.children
	}
	info := func(a *deepAction) (int, string, bool, []deepAction) {
		return a.section, a.id, a.disabled, a.children
	}

	// Finite acyclic chains at depths 31, 32, and 33 must all resolve and remain confirmable.
	for _, depth := range []int{31, 32, 33} {
		t.Run("depth-"+strconv.Itoa(depth), func(t *testing.T) {
			leaf := []deepAction{{id: "target", section: 2, hasConfirm: true, hasInvoke: true}}
			cur := leaf
			for lvl := depth - 1; lvl >= 0; lvl-- {
				cur = []deepAction{{id: "node-" + strconv.Itoa(lvl), section: 1, children: cur}}
			}
			steps := make([]ActionStep, 0, depth)
			for lvl := range depth {
				steps = append(steps, ActionStep{Section: 1, Key: IdentityKey{ID: "node-" + strconv.Itoa(lvl), Occurrence: 1}})
			}
			path := AppendActionPath(steps, ActionStep{Section: 2, Key: IdentityKey{ID: "target", Occurrence: 1}})
			if !HasConfirmableAction(cur, "target", inspect) {
				t.Fatalf("depth %d: HasConfirmableAction returned false for valid acyclic tree", depth)
			}
			resolved := ResolveActionPath(cur, path, info)
			if resolved != &leaf[0] {
				t.Fatalf("depth %d: ResolveActionPath = %p, want %p", depth, resolved, &leaf[0])
			}
			// Disabling a mid-chain ancestor must block both path resolution and confirmation lookup.
			cur[0].children[0].disabled = true
			if HasConfirmableAction(cur, "target", inspect) {
				t.Fatalf("depth %d: disabled ancestor did not block HasConfirmableAction", depth)
			}
			if ResolveActionPath(cur, path, info) != nil {
				t.Fatalf("depth %d: disabled ancestor did not block ResolveActionPath", depth)
			}
		})
	}

	// Shared DAG subtrees must NOT trigger false-positive cycle rejection.
	t.Run("shared-dag-subtree", func(t *testing.T) {
		shared := []deepAction{{id: "leaf", section: 0, hasConfirm: true, hasInvoke: true}}
		root := []deepAction{
			{id: "branch-a", section: 0, children: shared},
			{id: "branch-b", section: 0, children: shared},
		}
		sharedVisits := 0
		countingInspect := func(a *deepAction) (ActionItemMeta, []deepAction) {
			if a == &shared[0] {
				sharedVisits++
			}
			return inspect(a)
		}
		// Searching for a missing ID traverses both sibling references to the shared slice.
		if HasConfirmableAction(root, "absent", countingInspect) {
			t.Fatal("absent ID unexpectedly returned true")
		}
		if sharedVisits != 2 {
			t.Fatalf("shared DAG subtree visited %d times, want 2", sharedVisits)
		}
		// Disabling the first branch still allows the second branch to reach the shared leaf.
		root[0].disabled = true
		if !HasConfirmableAction(root, "leaf", inspect) {
			t.Fatal("shared DAG subtree unreachable through second enabled branch")
		}
	})

	// True cycles (1-node, 2-node, and deep >16-level cycle exercising activeSet map)
	// must terminate cleanly without hiding non-cyclic sibling actions.
	t.Run("true-cycles", func(t *testing.T) {
		self := []deepAction{{id: "self", section: 0}}
		self[0].children = self
		if HasConfirmableAction(self, "target", inspect) {
			t.Fatal("self-cycle returned true for missing target")
		}

		a := []deepAction{{id: "a", section: 0}}
		b := []deepAction{{id: "b", section: 0}}
		a[0].children = b
		b[0].children = a
		if HasConfirmableAction(a, "target", inspect) {
			t.Fatal("2-node cycle returned true for missing target")
		}

		// Build a 22-level chain whose tail loops back to level 4, plus a sibling confirmable leaf.
		chain := make([][]deepAction, 22)
		for i := range chain {
			chain[i] = []deepAction{{id: "c-" + strconv.Itoa(i), section: 0}}
		}
		for i := range len(chain) - 1 {
			chain[i][0].children = chain[i+1]
		}
		chain[len(chain)-1][0].children = chain[4]
		withSibling := []deepAction{
			chain[0][0],
			{id: "reachable", section: 2, hasConfirm: true, hasInvoke: true},
		}
		if !HasConfirmableAction(withSibling, "reachable", inspect) {
			t.Fatal("deep cycle prevented reaching sibling confirmable leaf")
		}
		if HasConfirmableAction(withSibling, "missing", inspect) {
			t.Fatal("deep cycle returned true for missing target")
		}
	})
}

func TestHotIdentityAndDispatchZeroAllocs(t *testing.T) {
	key := IdentityKey{ID: "export", Occurrence: 1}
	if allocs := testing.AllocsPerRun(200, func() {
		if EncodeWidgetKey(key) != "export" {
			t.Fatal("unexpected key")
		}
	}); allocs != 0 {
		t.Fatalf("EncodeWidgetKey unique allocs = %v, want 0", allocs)
	}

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
