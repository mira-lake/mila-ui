package menucore

import (
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestHoverSessionLifecycle(t *testing.T) {
	var h HoverSession
	if h.SessionActive() {
		t.Fatal("zero HoverSession must not be active")
	}
	var nilHover *HoverSession
	if nilHover.SessionActive() || nilHover.ObserveKeyDown(KeyDown, false) {
		t.Fatal("nil HoverSession must be safe no-op")
	}

	// Normal entry -> check dwell -> open.
	if act := h.Before(true, true, false, false, false, false); act != HoverCheckDwell {
		t.Fatalf("fresh entry = %v, want HoverCheckDwell", act)
	}
	// Stationary pointer without active dwell stays idle.
	if act := h.Before(true, true, false, false, false, false); act != HoverIdle {
		t.Fatalf("stationary without dwell = %v, want HoverIdle", act)
	}
	// Outside focus appearing mid-dwell suppresses until pointer leaves.
	if act := h.Before(true, true, false, true, false, true); act != HoverResetDwell {
		t.Fatalf("outside focus mid-dwell = %v, want HoverResetDwell", act)
	}
	if over := h.ApplySuppression(true, true, true); over {
		t.Fatal("stationary pointer must stay suppressed")
	}
	if over := h.ApplySuppression(true, true, false); !over {
		t.Fatal("pointer leaving anchor must clear suppression")
	}

	// Open by hover, transfer ownership on keyboard nav/typeahead, ignore modifier combos & KeyOther.
	h.MarkOpened()
	if !h.SessionActive() {
		t.Fatal("expected active hover session")
	}
	if h.ObserveKeyDown(KeyDown, true) {
		t.Fatal("non-shift modifier must not yield hover session")
	}
	if h.ObserveKeyDown(KeyOther, false) {
		t.Fatal("KeyOther must not yield hover session")
	}
	if !h.ObserveKeyDown(KeyAlnum, false) || h.SessionActive() {
		t.Fatal("typeahead key must yield hover session")
	}

	// Leave-grace decisions.
	h.MarkOpened()
	if act := h.After(true, true, true); act != HoverAfterReset {
		t.Fatalf("inside = %v, want HoverAfterReset", act)
	}
	if act := h.After(true, true, false); act != HoverAfterHold {
		t.Fatalf("outside active session = %v, want HoverAfterHold", act)
	}
	h.ClearSession()
	if act := h.After(true, true, false); act != HoverAfterReset {
		t.Fatalf("outside after ClearSession = %v, want HoverAfterReset", act)
	}
	h.MarkOpened()
	if act := h.After(false, true, false); act != HoverAfterReset || h.SessionActive() {
		t.Fatalf("disabled After = (%v, active=%v)", act, h.SessionActive())
	}

	// Disabling while hovered sets suppressed.
	h.Before(true, true, false, false, false, false)
	if act := h.Before(false, true, false, false, false, false); act != HoverResetDwell {
		t.Fatalf("disabled Before = %v", act)
	}
	if over := h.ApplySuppression(true, true, true); over {
		t.Fatal("disable while over must suppress until pointer leaves")
	}
	// While open, Before resets dwell.
	if act := h.Before(true, true, true, false, false, true); act != HoverResetDwell {
		t.Fatalf("already open Before = %v, want HoverResetDwell", act)
	}
}

func TestActionStateAndConfirmRepeat(t *testing.T) {
	var nilState *ActionState
	if nilState.ArmedID() != "" || nilState.DispatchedID() != "" || nilState.ArmedPath().Root.Key.Valid() {
		t.Fatal("nil ActionState must return zero IDs and path")
	}

	var s ActionState
	var rep ConfirmRepeat
	open, ctxOpen := true, false
	delPath := ActionPath{Root: ActionStep{Section: 2, Key: IdentityKey{ID: "del", Occurrence: 1}}}
	pinPath := ActionPath{Root: ActionStep{Section: 0, Key: IdentityKey{ID: "pin", Occurrence: 1}}}

	// Production dispatch helper: check ConfirmRepeat before calling Activate.
	dispatch := func(id string, path ActionPath, needsConfirm bool) (suppressed bool, act ActionActivation) {
		released := rep.BeginBuild()
		if rep.ConsumeRepeat(released) {
			return true, ActionArm
		}
		return false, s.Activate(id, path, needsConfirm)
	}

	// First activation arms confirmation and records ArmedPath.
	if suppressed, act := dispatch("del", delPath, true); suppressed || act != ActionArm || s.ArmedID() != "del" || s.ArmedPath().Root != delPath.Root {
		t.Fatalf("first activate = (suppressed=%v, act=%v, armed=%q, path=%+v)", suppressed, act, s.ArmedID(), s.ArmedPath())
	}

	// OS pointer multi-click (Clicks > 1) while armed suppresses the immediately following click.
	rep.OnPointerUp(true, false, s.ArmedID() != "", 2)
	if suppressed, _ := dispatch("del", delPath, true); !suppressed || s.ArmedID() != "del" {
		t.Fatalf("pointer multi-click was not suppressed: suppressed=%v armed=%q", suppressed, s.ArmedID())
	}
	// Non-primary button does not trigger pointerRepeat.
	rep.OnPointerUp(false, false, true, 3)
	if rep.BeginBuild() {
		t.Fatal("non-primary button must not set pointerRepeat")
	}

	// Keyboard auto-repeat while highlighted suppresses activation once and resets.
	rep.OnPanelKeyDown(true, KeyEnter, true)
	if suppressed, _ := dispatch("del", delPath, true); !suppressed || s.ArmedID() != "del" {
		t.Fatalf("key auto-repeat was not suppressed: suppressed=%v armed=%q", suppressed, s.ArmedID())
	}

	// Distinct second activation invokes, clears ArmedID/ArmedPath, and records DispatchedID.
	if suppressed, act := dispatch("del", delPath, true); suppressed || act != ActionInvoke || s.ArmedID() != "" || s.ArmedPath().Root.Key.Valid() || s.DispatchedID() != "del" {
		t.Fatalf("second activate = (suppressed=%v, act=%v, armed=%q, disp=%q)", suppressed, act, s.ArmedID(), s.DispatchedID())
	}

	// Direct non-confirm activation invokes without setting DispatchedID.
	s.Close(&open, &ctxOpen)
	if suppressed, act := dispatch("pin", pinPath, false); suppressed || act != ActionInvoke || s.DispatchedID() != "" {
		t.Fatalf("non-confirm activate = (suppressed=%v, act=%v, disp=%q)", suppressed, act, s.DispatchedID())
	}

	// Entry switch: context opening replaces button opening and requests trigger focus.
	open, ctxOpen = true, false
	plan := ActionFramePlan{ShowTrigger: true, ContextEnabled: true, ButtonWasOpen: open, ContextWasOpen: ctxOpen}
	ctxOpen = true
	if focus := s.ReconcileOpen(&open, &ctxOpen, plan, false); !focus || open || !ctxOpen {
		t.Fatalf("context replace button = (focus=%v, open=%v, ctx=%v)", focus, open, ctxOpen)
	}

	// Entry switch: button opening replaces context opening and requests trigger focus.
	plan = ActionFramePlan{ShowTrigger: true, ContextEnabled: true, ButtonWasOpen: open, ContextWasOpen: ctxOpen}
	open = true
	if focus := s.ReconcileOpen(&open, &ctxOpen, plan, false); !focus || !open || ctxOpen {
		t.Fatalf("button replace context = (focus=%v, open=%v, ctx=%v)", focus, open, ctxOpen)
	}

	// Obsolete armed ID & path are cleared while menu remains open.
	s.Activate("del", delPath, true)
	plan = ActionFramePlan{ShowTrigger: true, ContextEnabled: true, ButtonWasOpen: open, ContextWasOpen: ctxOpen}
	s.ReconcileOpen(&open, &ctxOpen, plan, false)
	if s.ArmedID() != "" || s.ArmedPath().Root.Key.Valid() {
		t.Fatalf("obsolete armed state kept: id=%q path=%+v", s.ArmedID(), s.ArmedPath())
	}

	// CancelArmed and CompleteHold both clear ArmedID and ArmedPath.
	s.Activate("del", delPath, true)
	s.CancelArmed()
	if s.ArmedID() != "" || s.ArmedPath().Root.Key.Valid() {
		t.Fatal("CancelArmed did not clear armed state")
	}
	s.Activate("del", delPath, true)
	s.CompleteHold(&open, &ctxOpen, "purge")
	if open || ctxOpen || s.ArmedID() != "" || s.ArmedPath().Root.Key.Valid() || s.DispatchedID() != "purge" {
		t.Fatalf("CompleteHold = (open=%v, ctx=%v, armed=%q, disp=%q)", open, ctxOpen, s.ArmedID(), s.DispatchedID())
	}
}

type searchTestEntry struct {
	meta     SearchEntryMeta
	children []searchTestGroup
}

type searchTestGroup struct {
	id    string
	items []searchTestEntry
}

type searchTestGroupList []searchTestGroup

func (g searchTestGroupList) GroupCount() int               { return len(g) }
func (g searchTestGroupList) GroupID(gi int) string         { return g[gi].id }
func (g searchTestGroupList) EntryCount(gi int) int         { return len(g[gi].items) }
func (g searchTestGroupList) EntryID(gi, ii int) string     { return g[gi].items[ii].meta.ID }
func (g searchTestGroupList) EntryDisabled(gi, ii int) bool { return g[gi].items[ii].meta.Disabled }
func (g searchTestGroupList) EntryChildren(gi, ii int) GroupList {
	if len(g[gi].items[ii].children) == 0 {
		return nil
	}
	return searchTestGroupList(g[gi].items[ii].children)
}
func (g searchTestGroupList) SliceKey() any {
	if len(g) == 0 {
		return nil
	}
	return &g[0]
}

func filterSearchTestTree(scratch *SearchScratch, tree []searchTestGroup, query string) ([]FilteredGroup, [][]searchTestGroup) {
	levels := [][]searchTestGroup{tree}
	fg := FilterGroups(
		scratch, query,
		func(lvl int) int { return len(levels[lvl]) },
		func(lvl, gi int) (string, int) { return levels[lvl][gi].id, len(levels[lvl][gi].items) },
		func(lvl, gi, ii int) SearchEntryMeta { return levels[lvl][gi].items[ii].meta },
		func(lvl int) (any, bool) {
			gs := levels[lvl]
			if len(gs) == 0 {
				return nil, false
			}
			return &gs[0], true
		},
		func(lvl, gi, ii int, _ PathStep) (int, bool) {
			ch := levels[lvl][gi].items[ii].children
			if len(ch) == 0 {
				return 0, false
			}
			idx := len(levels)
			levels = append(levels, ch)
			return idx, true
		},
	)
	return fg, levels
}

func TestSubmenuSearchStateAndFilterGroups(t *testing.T) {
	var st SubmenuSearchState
	st.SyncAnchor(1)
	st.Query = "abc"
	// Switching anchor clears stale query and auto-focus flag.
	st.SyncAnchor(2)
	if st.Query != "" {
		t.Fatalf("SyncAnchor leaked query: %q", st.Query)
	}
	if !st.ShouldFocusInput(true, false, true, false, false) {
		t.Fatal("first open must auto-focus valid search input")
	}
	// Hover jiggle over anchor while input focused keeps input focus.
	if !st.ShouldFocusInput(true, true, true, true, false) {
		t.Fatal("hover jiggle should keep focus in search input")
	}
	st.OnPanelNavKey(KeyDown, true)
	if st.ShouldFocusInput(true, true, true, true, false) {
		t.Fatal("nav release to panel must stop reclaiming input focus")
	}
	st.OnInputPressed()
	if !st.ShouldFocusInput(true, true, true, true, false) {
		t.Fatal("input press must reclaim search focus ownership")
	}
	st.OnEscapeEmpty()
	if st.ShouldFocusInput(true, true, true, true, false) {
		t.Fatal("Escape on empty query must release to panel")
	}
	st.OnFocusShortcut()
	st.OnClear()
	st.OnPanelNavKey(KeyDown, false) // non-zero mods ignored
	if !st.ShouldFocusInput(true, true, true, true, false) {
		t.Fatal("shortcut/clear should keep search ownership")
	}

	tree := []searchTestGroup{
		{
			id: "facets",
			items: []searchTestEntry{
				{
					meta: SearchEntryMeta{ID: "ws", Label: "Workspace", Disabled: true, HasChildren: true},
					children: []searchTestGroup{{
						id: "ws-opts",
						items: []searchTestEntry{
							{meta: SearchEntryMeta{ID: "dup", Label: "Core SDK", Value: "v2"}},
							{meta: SearchEntryMeta{ID: "dup", Label: "Café Runner", Description: "Éclair pipeline"}},
						},
					}},
				},
				{
					meta: SearchEntryMeta{ID: "cloud", Label: "Cloud", HasChildren: true},
					children: []searchTestGroup{{
						id: "mid",
						items: []searchTestEntry{{
							// Empty intermediate label preserves parent category "Cloud".
							meta: SearchEntryMeta{ID: "anon", Label: "", HasChildren: true},
							children: []searchTestGroup{{
								id: "leafs",
								items: []searchTestEntry{
									{meta: SearchEntryMeta{ID: "eu", Label: "eu-central-1", Description: "Core region"}},
								},
							}},
						}},
					}},
				},
				{meta: SearchEntryMeta{ID: "direct", Label: "Direct Core"}},
			},
		},
	}

	var scratch SearchScratch
	// Empty query returns nil.
	if fg, _ := filterSearchTestTree(&scratch, tree, "   "); len(fg) != 0 {
		t.Fatalf("blank query returned %d groups", len(fg))
	}
	// Nil scratch works cleanly too.
	if fg, _ := filterSearchTestTree(nil, tree, "direct"); len(fg) != 1 {
		t.Fatalf("nil scratch returned %d groups, want 1", len(fg))
	}

	// Search "core": matches Core SDK (under disabled Workspace), eu-central-1 (inherited Cloud category), and Direct Core.
	fg, levels := filterSearchTestTree(&scratch, tree, "  CORE ")
	if len(fg) != 1 {
		t.Fatalf("expected 1 filtered group, got %d", len(fg))
	}
	items := scratch.Items(fg[0])
	if len(items) != 3 {
		t.Fatalf("expected 3 matches for 'core', got %d: %+v", len(items), items)
	}
	if !items[0].Promoted || !items[0].AncestorDisabled || items[0].Category != "Workspace" || len(items[0].Path.Deep) != 1 {
		t.Fatalf("item[0] = %+v", items[0])
	}
	if !items[1].Promoted || items[1].AncestorDisabled || items[1].Category != "Cloud" || len(items[1].Path.Deep) != 2 {
		t.Fatalf("item[1] = %+v", items[1])
	}
	if items[2].Promoted || items[2].Category != "" || len(items[2].Path.Deep) != 0 {
		t.Fatalf("item[2] = %+v", items[2])
	}
	if levels[items[0].LevelIdx][items[0].GroupIdx].items[items[0].ItemIdx].meta.Label != "Core SDK" {
		t.Fatal("level coordinates mismatch")
	}

	// CloneEntryPath detaches Deep from scratch.Reset().
	cloned := CloneEntryPath(items[1].Path)
	directCloned := CloneEntryPath(items[2].Path)
	if len(directCloned.Deep) != 0 {
		t.Fatal("direct path clone should keep nil Deep")
	}
	scratch.Reset()
	if len(cloned.Deep) != 2 || cloned.Deep[1].Entry.ID != "eu" {
		t.Fatalf("cloned path mutated by scratch.Reset: %+v", cloned)
	}

	// Unicode fold search.
	fg, _ = filterSearchTestTree(&scratch, tree, "éclair")
	if len(fg) != 1 || len(scratch.Items(fg[0])) != 1 || scratch.Items(fg[0])[0].Path.Deep[0].Entry.Occurrence != 2 {
		t.Fatalf("Unicode search failed: %+v", scratch.Items(fg[0]))
	}

	// Oversized scratch caps retained backing arrays on Reset, and nil/out-of-bounds Items return nil.
	scratch.groups = make([]FilteredGroup, maxSearchScratchCap+5)
	scratch.items = make([]FilteredEntry, maxSearchScratchCap+5)
	scratch.deepSteps = make([]PathStep, maxSearchScratchCap+5)
	scratch.pathStack = make([]PathStep, maxSearchScratchCap+5)
	scratch.activePath = make([]listKey, maxSearchScratchCap+5)
	scratch.activeSet = make(map[listKey]struct{}, 4)
	scratch.activePeak = maxSearchScratchCap + 5
	scratch.groupTrackers = make([]OccurrenceTracker, maxSearchScratchCap+5)
	scratch.itemTrackers = make([]OccurrenceTracker, maxSearchScratchCap+5)
	scratch.Reset()
	if scratch.groups != nil || scratch.items != nil || scratch.deepSteps != nil ||
		scratch.pathStack != nil || scratch.activePath != nil || scratch.activeSet != nil ||
		scratch.groupTrackers != nil || scratch.itemTrackers != nil {
		t.Fatal("oversized scratch buffers were not dropped on Reset")
	}
	if (*SearchScratch)(nil).Items(FilteredGroup{Count: 1}) != nil || scratch.Items(FilteredGroup{Start: -1, Count: 1}) != nil {
		t.Fatal("invalid Items bounds must return nil")
	}
	(*SearchScratch)(nil).Reset()

	// Empty/nil groupCount guards.
	if fg := FilterGroups(&scratch, "core", nil, nil, nil, nil, nil); len(fg) != 0 {
		t.Fatal("nil groupCount must return nil")
	}
	if fg := FilterGroups(&scratch, "core", func(int) int { return 0 }, func(int, int) (string, int) { return "", 0 }, func(int, int, int) SearchEntryMeta { return SearchEntryMeta{} }, nil, nil); len(fg) != 0 {
		t.Fatal("empty root groups must return nil")
	}

	// Steady-state 0 allocs/op for FilterGroups with reused SearchScratch on ASCII menus.
	asciiTree := []searchTestGroup{{
		id: "facets",
		items: []searchTestEntry{
			{
				meta: SearchEntryMeta{ID: "ws", Label: "Workspace", HasChildren: true},
				children: []searchTestGroup{{
					id: "ws-opts",
					items: []searchTestEntry{
						{meta: SearchEntryMeta{ID: "core", Label: "Core SDK", Value: "v2"}},
						{meta: SearchEntryMeta{ID: "runner", Label: "Pipeline Runner", Description: "Fast runner"}},
					},
				}},
			},
			{meta: SearchEntryMeta{ID: "direct", Label: "Direct Core"}},
		},
	}}
	levelBuf := make([][]searchTestGroup, 0, 8)
	gcFn := func(lvl int) int { return len(levelBuf[lvl]) }
	giFn := func(lvl, gi int) (string, int) { return levelBuf[lvl][gi].id, len(levelBuf[lvl][gi].items) }
	emFn := func(lvl, gi, ii int) SearchEntryMeta { return levelBuf[lvl][gi].items[ii].meta }
	lkFn := func(lvl int) (any, bool) {
		gs := levelBuf[lvl]
		if len(gs) == 0 {
			return nil, false
		}
		return &gs[0], true
	}
	chFn := func(lvl, gi, ii int, _ PathStep) (int, bool) {
		ch := levelBuf[lvl][gi].items[ii].children
		if len(ch) == 0 {
			return 0, false
		}
		idx := len(levelBuf)
		levelBuf = append(levelBuf, ch)
		return idx, true
	}
	runZeroAllocFilter := func() {
		levelBuf = append(levelBuf[:0], asciiTree)
		_ = FilterGroups(&scratch, "core", gcFn, giFn, emFn, lkFn, chFn)
	}
	runZeroAllocFilter()
	if allocs := testing.AllocsPerRun(200, runZeroAllocFilter); allocs != 0 {
		t.Fatalf("FilterGroups steady-state allocs = %v, want 0", allocs)
	}

	// A matching parent stays ahead of its promoted leaf in the same group.
	asciiTree[0].items[0].meta.Label = "Core workspace"
	runZeroAllocFilter()
	if len(scratch.groups) != 1 || len(scratch.items) != 3 {
		t.Fatalf("matching parent and leaf produced %d groups and %d rows", len(scratch.groups), len(scratch.items))
	}
	parent, child := scratch.items[0], scratch.items[1]
	if parent.Promoted || !child.Promoted || child.Path.Root != parent.Path.Root || child.Category != "Core workspace" {
		t.Fatalf("unexpected parent and leaf order: %+v, %+v", parent, child)
	}
	if allocs := testing.AllocsPerRun(200, runZeroAllocFilter); allocs != 0 {
		t.Fatalf("matching parent and leaf allocated %v times per search", allocs)
	}
}

func TestFilterGroupsDeepTreesDAGAndCycles(t *testing.T) {
	// Acyclic depths 31, 32, and 33 must all surface promoted leaves with exact paths.
	for _, depth := range []int{31, 32, 33} {
		t.Run("depth-"+strconv.Itoa(depth), func(t *testing.T) {
			leafGroup := []searchTestGroup{{
				id:    "leaf-group",
				items: []searchTestEntry{{meta: SearchEntryMeta{ID: "leaf-id", Label: "Deep Match"}}},
			}}
			cur := leafGroup
			for lvl := depth - 1; lvl >= 0; lvl-- {
				cur = []searchTestGroup{{
					id: "g-" + strconv.Itoa(lvl),
					items: []searchTestEntry{{
						meta:     SearchEntryMeta{ID: "n-" + strconv.Itoa(lvl), Label: "Cat-" + strconv.Itoa(lvl), HasChildren: true},
						children: cur,
					}},
				}}
			}
			var sc SearchScratch
			fg, _ := filterSearchTestTree(&sc, cur, "deep match")
			if len(fg) != 1 {
				t.Fatalf("depth %d: got %d groups, want 1", depth, len(fg))
			}
			items := sc.Items(fg[0])
			if len(items) != 1 || !items[0].Promoted || len(items[0].Path.Deep) != depth {
				t.Fatalf("depth %d: items = %+v", depth, items)
			}
			gl, gi, ii, ancDis := ResolveEntryPath(searchTestGroupList(cur), CloneEntryPath(items[0].Path))
			if gl == nil || &gl.(searchTestGroupList)[gi].items[ii] != &leafGroup[0].items[0] || ancDis {
				t.Fatalf("depth %d: ResolveEntryPath = (%v, %d, %d, %v), want (&leafGroup[0].items[0], false)", depth, gl, gi, ii, ancDis)
			}
			// Reset shrinks deep trackers > maxRetainedTrackerDepth while keeping normal depth reusable.
			sc.Reset()
			if len(sc.groupTrackers) > maxRetainedTrackerDepth || len(sc.itemTrackers) > maxRetainedTrackerDepth {
				t.Fatalf("depth %d: trackers not trimmed after Reset: %d/%d", depth, len(sc.groupTrackers), len(sc.itemTrackers))
			}
		})
	}

	// Shared DAG subtree reachable from two sibling branches must produce matches for both.
	t.Run("shared-dag-subtree", func(t *testing.T) {
		shared := []searchTestGroup{{
			id:    "shared-g",
			items: []searchTestEntry{{meta: SearchEntryMeta{ID: "shared-leaf", Label: "Common Target"}}},
		}}
		root := []searchTestGroup{{
			id: "root",
			items: []searchTestEntry{
				{meta: SearchEntryMeta{ID: "branch-a", Label: "Alpha", HasChildren: true}, children: shared},
				{meta: SearchEntryMeta{ID: "branch-b", Label: "Beta", Disabled: true, HasChildren: true}, children: shared},
			},
		}}
		var sc SearchScratch
		fg, _ := filterSearchTestTree(&sc, root, "common")
		if len(fg) != 1 {
			t.Fatalf("expected 1 group, got %d", len(fg))
		}
		items := sc.Items(fg[0])
		if len(items) != 2 {
			t.Fatalf("expected 2 promoted hits from shared DAG, got %d: %+v", len(items), items)
		}
		if items[0].Category != "Alpha" || items[0].AncestorDisabled {
			t.Fatalf("branch-a hit = %+v", items[0])
		}
		if items[1].Category != "Beta" || !items[1].AncestorDisabled {
			t.Fatalf("branch-b hit = %+v", items[1])
		}
	})

	// True cycles (1-node, 2-node, and deep >16-level cycle) must terminate and keep sibling hits.
	t.Run("true-cycles", func(t *testing.T) {
		self := []searchTestGroup{{
			id:    "g-self",
			items: []searchTestEntry{{meta: SearchEntryMeta{ID: "loop", Label: "Loop", HasChildren: true}}},
		}}
		self[0].items[0].children = self
		var sc SearchScratch
		if fg, _ := filterSearchTestTree(&sc, self, "nope"); len(fg) != 0 {
			t.Fatalf("self-cycle unexpected hits: %+v", fg)
		}

		// 20-level cycle looping back to level 3 alongside a matching sibling leaf.
		chain := make([][]searchTestGroup, 20)
		for i := range chain {
			chain[i] = []searchTestGroup{{
				id:    "cg-" + strconv.Itoa(i),
				items: []searchTestEntry{{meta: SearchEntryMeta{ID: "ce-" + strconv.Itoa(i), Label: "Node", HasChildren: true}}},
			}}
		}
		for i := range len(chain) - 1 {
			chain[i][0].items[0].children = chain[i+1]
		}
		chain[len(chain)-1][0].items[0].children = chain[3]
		root := []searchTestGroup{{
			id: "root",
			items: []searchTestEntry{
				chain[0][0].items[0],
				{meta: SearchEntryMeta{ID: "survivor", Label: "Survivor Match"}},
			},
		}}
		fg, _ := filterSearchTestTree(&sc, root, "survivor")
		if len(fg) != 1 || len(sc.Items(fg[0])) != 1 || sc.Items(fg[0])[0].Path.Root.Entry.ID != "survivor" {
			t.Fatalf("deep cycle lost sibling match: fg=%+v", fg)
		}
	})
}

func TestSearchScratchZeroesBackingSlotsAfterPopAndReset(t *testing.T) {
	bigA := strings.Repeat("ancestor-group-", 16)
	bigB := strings.Repeat("ancestor-entry-", 16)
	bigC := strings.Repeat("deep-group-", 16)
	bigD := strings.Repeat("deep-entry-", 16)
	tree := []searchTestGroup{{
		id: bigA,
		items: []searchTestEntry{{
			meta: SearchEntryMeta{ID: bigB, Label: "Parent", HasChildren: true},
			children: []searchTestGroup{{
				id: bigC,
				items: []searchTestEntry{{
					meta: SearchEntryMeta{ID: bigD, Label: "Mid", HasChildren: true},
					children: []searchTestGroup{{
						id:    "leaf-g",
						items: []searchTestEntry{{meta: SearchEntryMeta{ID: "leaf-e", Label: "Alpha"}}},
					}},
				}},
			}},
		}},
	}}

	var scratch SearchScratch
	// Traverse deep ancestors with a non-matching query so len(pathStack) returns to 0.
	if fg, _ := filterSearchTestTree(&scratch, tree, "no-such-match"); len(fg) != 0 {
		t.Fatalf("expected 0 hits, got %d", len(fg))
	}
	if len(scratch.pathStack) != 0 || cap(scratch.pathStack) == 0 {
		t.Fatalf("expected len=0, cap>0 pathStack; got len=%d cap=%d", len(scratch.pathStack), cap(scratch.pathStack))
	}
	for i, step := range scratch.pathStack[:cap(scratch.pathStack)] {
		if step != (PathStep{}) {
			t.Fatalf("popped pathStack backing slot %d retained stale strings: %+v", i, step)
		}
	}
	if len(scratch.activePath) != 0 || cap(scratch.activePath) == 0 {
		t.Fatalf("expected len=0, cap>0 activePath; got len=%d cap=%d", len(scratch.activePath), cap(scratch.activePath))
	}
	for i, key := range scratch.activePath[:cap(scratch.activePath)] {
		if key.head != nil {
			t.Fatalf("popped activePath backing slot %d retained pointer: %v", i, key)
		}
	}

	// Run a matching query then Reset and verify every backing slot up to cap is zeroed.
	fg, _ := filterSearchTestTree(&scratch, tree, "alpha")
	if len(fg) != 1 || len(scratch.Items(fg[0])) != 1 {
		t.Fatalf("expected 1 match, got fg=%+v", fg)
	}
	scratch.Reset()
	for i, g := range scratch.groups[:cap(scratch.groups)] {
		if g != (FilteredGroup{}) {
			t.Fatalf("groups backing slot %d not zeroed on Reset: %+v", i, g)
		}
	}
	for i, it := range scratch.items[:cap(scratch.items)] {
		if it.Path.Root != (PathStep{}) || it.Path.Deep != nil || it.Category != "" {
			t.Fatalf("items backing slot %d not zeroed on Reset: %+v", i, it)
		}
	}
	for i, step := range scratch.deepSteps[:cap(scratch.deepSteps)] {
		if step != (PathStep{}) {
			t.Fatalf("deepSteps backing slot %d not zeroed on Reset: %+v", i, step)
		}
	}
	for i, step := range scratch.pathStack[:cap(scratch.pathStack)] {
		if step != (PathStep{}) {
			t.Fatalf("pathStack backing slot %d not zeroed on Reset: %+v", i, step)
		}
	}
}

func TestSearchScratchDropsOversizedTrackerAcrossSubmenuRealloc(t *testing.T) {
	const (
		preItems  = 17
		postItems = 400
		total     = preItems + 1 + postItems
	)
	buildLevel := func(prefix string, child []searchTestGroup) []searchTestGroup {
		items := make([]searchTestEntry, 0, total)
		for i := range preItems {
			items = append(items, searchTestEntry{meta: SearchEntryMeta{ID: prefix + "-pre-" + strconv.Itoa(i), Label: "item"}})
		}
		items = append(items, searchTestEntry{
			meta:     SearchEntryMeta{ID: prefix + "-sub", Label: "Sub", HasChildren: len(child) > 0},
			children: child,
		})
		for i := range postItems {
			items = append(items, searchTestEntry{meta: SearchEntryMeta{ID: prefix + "-post-" + strconv.Itoa(i), Label: "item"}})
		}
		return []searchTestGroup{{id: prefix + "-g", items: items}}
	}

	leaf := []searchTestGroup{{id: "leaf-g", items: []searchTestEntry{{meta: SearchEntryMeta{ID: "leaf-1", Label: "Leaf"}}}}}
	mid := buildLevel("mid", leaf)
	root := buildLevel("root", mid)

	var scratch SearchScratch
	if fg, _ := filterSearchTestTree(&scratch, root, "no-such-match"); len(fg) != 0 {
		t.Fatalf("expected 0 hits, got %d", len(fg))
	}
	scratch.Reset()

	for depth := range 2 {
		ov := reflect.ValueOf(&scratch.itemTrackers[depth]).Elem().FieldByName("overflow")
		if !ov.IsNil() {
			t.Fatalf("depth %d oversized overflow map was not released by Reset", depth)
		}
	}
}

func TestSearchViews(t *testing.T) {
	var s SearchScratch
	tree := make([]searchTestGroup, 3)
	for i := range tree {
		tree[i].items = []searchTestEntry{{meta: SearchEntryMeta{Label: "hit", ID: strconv.Itoa(i)}}}
	}
	groups, _ := filterSearchTestTree(&s, tree, "hit")
	if cap(groups) != len(groups) {
		t.Error("group view exposes spare capacity")
	}
	_ = append(s.Items(groups[0]), FilteredEntry{})
	if s.Items(groups[1])[0].Path.Root.Entry.ID != "1" {
		t.Error("append overwrote sibling")
	}
	tree[0].items[0] = searchTestEntry{meta: SearchEntryMeta{HasChildren: true}, children: tree}
	groups, _ = filterSearchTestTree(&s, tree[:1], "hit")
	if len(groups) != 1 || groups[0].Count != 2 {
		t.Errorf("longer view lost matches: %v", groups)
	}
}

func TestSearchOverflow(t *testing.T) {
	s := SearchScratch{items: make([]FilteredEntry, 1)}
	if s.Items(FilteredGroup{Start: 1, Count: math.MaxInt}) != nil {
		t.Fatal("overflow accepted")
	}
}

func TestSearchIndexCycle(t *testing.T) {
	for _, key := range []func(int) (any, bool){nil, func(int) (any, bool) { return []int{1}, false }} {
		visits := 0
		FilterGroups(nil, "x",
			func(int) int { return 1 },
			func(int, int) (string, int) { return "", 1 },
			func(int, int, int) SearchEntryMeta { return SearchEntryMeta{HasChildren: true} },
			key,
			func(int, int, int, PathStep) (int, bool) {
				visits++
				return 0, visits < 4
			},
		)
		if visits != 1 {
			t.Errorf("cycle revisited %d times", visits)
		}
	}
}

func searchUnicode(s *SearchScratch) []FilteredGroup {
	return FilterGroups(s, "Δέ",
		func(int) int { return 1 },
		func(int, int) (string, int) { return "", 100 },
		func(int, int, int) SearchEntryMeta {
			return SearchEntryMeta{Label: "École", Value: "Übung", Description: "Δέλτα"}
		}, nil, nil,
	)
}

func TestUnicodeSearchAllocations(t *testing.T) {
	var s SearchScratch
	if groups := searchUnicode(&s); len(groups) != 1 || groups[0].Count != 100 {
		t.Fatal(groups)
	}
	if n := testing.AllocsPerRun(10, func() { searchUnicode(&s) }); n > 6 {
		t.Errorf("Unicode search allocated %.0f times", n)
	}
}

func BenchmarkUnicodeSearch(b *testing.B) {
	var s SearchScratch
	for b.Loop() {
		searchUnicode(&s)
	}
}
