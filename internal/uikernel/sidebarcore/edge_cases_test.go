package sidebarcore

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestPrefsNormalizationCloningJSONAndMenuEdges(t *testing.T) {
	// Nil receiver guards must never panic.
	var nilPrefs *Prefs
	if nilPrefs.SwitchToManualSort() {
		t.Fatal("nil SwitchToManualSort should return false")
	}
	nilPrefs.SetStatusIncluded(StatusRunning, false)
	nilPrefs.SetRuntimeIncluded(RuntimeAgent, false)
	nilPrefs.SetProjectVisible("p1", false)
	nilPrefs.ShowAllProjects(1, func(int) string { return "p1" })
	nilPrefs.PruneHiddenProjects(1, func(int) string { return "p1" })
	nilPrefs.ClearFilters()
	nilPrefs.ResetView()
	if ch, act := ApplyViewMenuAction(nilPrefs, "sort-name"); ch || act != "" {
		t.Fatalf("nil ApplyViewMenuAction = (%t, %q)", ch, act)
	}

	// Clone normalizes empty slices and omits false HiddenProjects entries.
	raw := Prefs{
		Sort:             "unknown",
		ExcludedStatuses: []string{},
		ExcludedRuntimes: []string{},
		HiddenProjects:   map[string]bool{"p1": false, "p2": true, "": true},
	}
	cloned := raw.Clone()
	if cloned.ExcludedStatuses != nil || cloned.ExcludedRuntimes != nil {
		t.Fatalf("Clone should normalize empty slices to nil: %+v", cloned)
	}
	if cloned.HiddenProjects["p1"] || len(cloned.HiddenProjects) != 2 {
		t.Fatalf("Clone should drop false HiddenProjects entries: %+v", cloned.HiddenProjects)
	}
	if cloned.EffectiveSort() != SortRecent {
		t.Fatalf("unknown sort resolved to %q", cloned.EffectiveSort())
	}

	// setExcludedFacet deduplicates, drops empty items, sorts, and normalizes empty to nil.
	p := Prefs{
		ExcludedStatuses: []string{"", StatusIdle, StatusIdle, StatusRunning},
		HiddenProjects:   map[string]bool{"p1": true, "p2": false},
	}
	p.SetStatusIncluded(StatusRunning, true)
	if len(p.ExcludedStatuses) != 1 || p.ExcludedStatuses[0] != StatusIdle {
		t.Fatalf("ExcludedStatuses after re-including running = %v", p.ExcludedStatuses)
	}
	p.SetStatusIncluded(StatusIdle, true)
	if p.ExcludedStatuses != nil {
		t.Fatalf("empty ExcludedStatuses should be nil, got %v", p.ExcludedStatuses)
	}
	// SetProjectVisible compacts false entries and nil-s map when empty.
	p.SetProjectVisible("p1", true)
	if p.HiddenProjects != nil {
		t.Fatalf("compacted HiddenProjects should be nil, got %v", p.HiddenProjects)
	}
	p.SetProjectVisible("p1", true) // already empty no-op
	p.SetProjectVisible("", false)  // empty ID ignored

	// PruneHiddenProjects removes false, empty, and absent IDs, and nil-s on projectCount <= 0.
	p.HiddenProjects = map[string]bool{"": true, "stale": true, "falseEntry": false, "keep": true}
	p.PruneHiddenProjects(1, func(int) string { return "keep" })
	if len(p.HiddenProjects) != 1 || !p.HiddenProjects["keep"] {
		t.Fatalf("PruneHiddenProjects = %v, want only keep", p.HiddenProjects)
	}
	p.PruneHiddenProjects(0, nil)
	if p.HiddenProjects != nil {
		t.Fatalf("PruneHiddenProjects(0) should clear map: %v", p.HiddenProjects)
	}

	// DisplayControls DisplayProps / IsModified / ResetControlledView.
	dc := DisplayControls{Worktrees: true, WorktreeGuides: true, RevealHighlight: true}
	var dp Prefs
	if dc.IsModified(dp) {
		t.Fatal("default prefs should not be modified")
	}
	dp.DisableReveal = true
	if !dc.IsModified(dp) {
		t.Fatal("DisableReveal should mark DisplayControls modified")
	}
	dp.DisableReveal = false
	dp.HideWorktreeGuides = true
	total, vis := dc.DisplayProps(dp)
	if total != 1 || vis != 0 || !dc.IsModified(dp) {
		t.Fatalf("DisplayProps = (%d, %d) modified=%t", total, vis, dc.IsModified(dp))
	}
	dc.ResetControlledView(nil)
	dc.ResetControlledView(&dp)
	if dp.HideWorktreeGuides {
		t.Fatal("ResetControlledView should restore HideWorktreeGuides")
	}

	// ApplyViewMenuAction idempotent sort no-ops and empty proj-vis rejection.
	var mp Prefs
	if ch, _ := ApplyViewMenuAction(&mp, "sort-recent"); ch {
		t.Fatal("sort-recent on default should be no-op")
	}
	if ch, _ := ApplyViewMenuAction(&mp, "sort-name"); !ch {
		t.Fatal("sort-name should change")
	}
	if ch, _ := ApplyViewMenuAction(&mp, "sort-name"); ch {
		t.Fatal("repeated sort-name should be no-op")
	}
	if ch, _ := ApplyViewMenuAction(&mp, "sort-status"); !ch {
		t.Fatal("sort-status should change")
	}
	if ch, _ := ApplyViewMenuAction(&mp, "sort-status"); ch {
		t.Fatal("repeated sort-status should be no-op")
	}
	if ch, _ := ApplyViewMenuAction(&mp, "proj-vis:"); ch {
		t.Fatal("empty proj-vis: should be no-op")
	}

	// JSON round-trip of zero and populated Prefs.
	zeroJSON, err := json.Marshal(Prefs{})
	if err != nil || string(zeroJSON) != "{}" {
		t.Fatalf("zero Prefs JSON = %q, err=%v", zeroJSON, err)
	}
	pop := Prefs{
		Sort:             SortStatus,
		AttentionOnly:    true,
		ExcludedStatuses: []string{StatusHibernated},
		ExcludedRuntimes: []string{RuntimeCLI},
		UnreadFilter:     UnreadOnly,
		WorkersFilter:    WorkersWith,
		HiddenProjects:   map[string]bool{"p1": true},
	}
	data, err := json.Marshal(pop)
	if err != nil {
		t.Fatal(err)
	}
	var round Prefs
	if err := json.Unmarshal(data, &round); err != nil {
		t.Fatal(err)
	}
	if round.Sort != pop.Sort || !round.AttentionOnly || !round.HiddenProjects["p1"] {
		t.Fatalf("JSON round-trip mismatch: %+v", round)
	}
}

func TestFilterDuplicateIDsUncategorizedTonesAndUnicode(t *testing.T) {
	// SessionMatches: uncategorized tones (offline, unknown, zero), all statuses/runtimes/unread/workers.
	uncat := SessionMeta{ID: "u", Title: "Offline", Tone: SessionTone("offline"), Runtime: SessionRuntime("agent")}
	var allOpen Prefs
	if !SessionMatches(allOpen, uncat, "proj", "main", "") {
		t.Fatal("uncategorized tone should pass when all 4 status facets enabled")
	}
	exclHib := allOpen
	exclHib.SetStatusIncluded(StatusHibernated, false)
	if SessionMatches(exclHib, uncat, "proj", "main", "") {
		t.Fatal("uncategorized tone should fail when any status facet excluded")
	}
	hibSess := SessionMeta{ID: "h", Title: "Hib", Tone: ToneHibernated, Runtime: RuntimeKindCLI}
	if SessionMatches(exclHib, hibSess, "proj", "main", "") {
		t.Fatal("excluded hibernated status should fail")
	}
	exclCLI := allOpen
	exclCLI.SetRuntimeIncluded(RuntimeCLI, false)
	if SessionMatches(exclCLI, hibSess, "proj", "main", "") {
		t.Fatal("excluded CLI runtime should fail")
	}
	exclAgent := allOpen
	exclAgent.SetRuntimeIncluded(RuntimeAgent, false)
	if SessionMatches(exclAgent, uncat, "proj", "main", "") {
		t.Fatal("excluded Agent runtime should fail")
	}

	// CompareSessions across SortStatus (different ranks & equal rank tie-break) and default mode.
	errS := SessionMeta{Title: "Z", Tone: ToneError}
	runS := SessionMeta{Title: "A", Tone: ToneRunning}
	errS2 := SessionMeta{Title: "A", Tone: ToneError}
	if CompareSessions(errS, runS, SortStatus) >= 0 {
		t.Fatal("ToneError should sort before ToneRunning")
	}
	if CompareSessions(runS, errS, SortStatus) <= 0 {
		t.Fatal("ToneRunning should sort after ToneError")
	}
	if CompareSessions(errS, errS2, SortStatus) <= 0 {
		t.Fatal("equal rank should tie-break by folded title")
	}
	if CompareSessions(errS, runS, SortRecent) != 0 {
		t.Fatal("SortRecent CompareSessions should return 0")
	}

	// Duplicate project IDs and duplicate worktree IDs + stale override pruning + Unicode/long labels.
	longLabel := strings.Repeat("项目日本語🚀", 64)
	dupTree := testTree{
		{
			id: "dup-p", label: longLabel, open: false,
			worktrees: []testWorktree{
				{id: "dup-w", branch: "feat/αβγ", open: false, sessions: []testSession{{id: "s1", title: "Alpha 🚀", tone: ToneRunning}}},
				{id: "dup-w", branch: "feat/empty", open: false, sessions: nil},
			},
		},
		{
			id: "dup-p", label: "second dup", open: false,
			sessions: []testSession{{id: "s2", title: "Alpha direct", tone: ToneRunning}},
		},
		{
			id: "uniq-p", label: "Unique", open: false,
			worktrees: []testWorktree{
				{id: "uniq-w", branch: "main", open: false, sessions: []testSession{{id: "s3", title: "Alpha uniq", tone: ToneRunning}}},
			},
		},
	}
	overrides := map[string]*bool{}
	staleFlag := false
	overrides["p:gone"] = &staleFlag
	var sig FilterSignature
	prefs := Prefs{HideEmptyWorktrees: true}
	filtered, dec := FilterTree(dupTree, "alpha", prefs, &overrides, &sig)
	if len(filtered) != 3 || !dec.RevealMatches {
		t.Fatalf("dupTree FilterTree = len %d dec=%+v", len(filtered), dec)
	}
	// Duplicate project/worktree IDs get fresh overrides rather than polluting the shared map.
	if _, exists := overrides["p:dup-p"]; exists {
		t.Fatal("duplicate project ID should not persist in overrides map")
	}
	if overrides["p:uniq-p"] == nil || overrides["w:6:uniq-p:uniq-w"] == nil {
		t.Fatalf("unique project/worktree overrides missing: %v", overrides)
	}
	// Re-running with same signature after removing uniq-p prunes stale overrides.
	shrunk := dupTree[:2]
	_, _ = FilterTree(shrunk, "alpha", prefs, &overrides, &sig)
	if _, exists := overrides["p:uniq-p"]; exists {
		t.Fatal("removed project override should have been pruned")
	}
	// FilterTree with nil overrides and nil tree.
	if res, _ := FilterTree(nil, "alpha", prefs, nil, &sig); res != nil {
		t.Fatalf("nil tree FilterTree = %+v", res)
	}
}

func TestArchivedProjectionResolutionAndOrderEdges(t *testing.T) {
	records := []ArchivedRecord{
		{ID: "", Title: "ignored empty ID"},
		{ID: "a1", Title: "First 🚀", ProjectID: "", ProjectLabel: "", WorktreeID: "wt1", Worktree: "", ArchivedAtLabel: "1h", ArchivedAtOrder: 10},
		{ID: "a1", Title: "Duplicate ignored", ProjectID: "other"},
		{ID: "a2", Title: "Second", ProjectID: "p1", ProjectLabel: "", WorktreeID: "", Worktree: "branch-only", Node: "n1", ArchivedAtLabel: "2h", ArchivedAtOrder: 20},
		{ID: "a3", Title: "Direct", ProjectID: "p1", ProjectLabel: "Proj One", ArchivedAtLabel: "3h", ArchivedAtOrder: 30},
	}
	proj := BuildArchivedProjection(len(records), func(i int) ArchivedRecord { return records[i] }, "")
	if proj.VisibleLeaves != 3 || len(proj.LiveIndices) != 3 {
		t.Fatalf("ArchivedProjection = (leaves=%d live=%d)", proj.VisibleLeaves, len(proj.LiveIndices))
	}
	// Empty ID or missing ID returns nil from ResolveArchivedIndices.
	if got := ResolveArchivedIndices(proj.LiveIndices, nil); got != nil {
		t.Fatalf("empty ids = %v", got)
	}
	if got := ResolveArchivedIndices(proj.LiveIndices, []string{""}); got != nil {
		t.Fatalf("empty id element = %v", got)
	}
	if got := ResolveArchivedIndices(proj.LiveIndices, []string{"a1", "missing"}); got != nil {
		t.Fatalf("missing id = %v", got)
	}
	if got := ResolveArchivedIndices(proj.LiveIndices, []string{"a1", "a3"}); len(got) != 2 || got[0] != 1 || got[1] != 4 {
		t.Fatalf("valid ResolveArchivedIndices = %v, want [1 4]", got)
	}

	// MatchesArchivedRowOrder guards: empty rowID, 0 targetLen, nil idAt, wrong length, empty element, missing live.
	p1Row := ArchivedProjectRowID("p1")
	if MatchesArchivedRowOrder(proj.Rows, proj.LiveIndices, "", 2, func(i int) string { return "a2" }) {
		t.Fatal("empty rowID should fail")
	}
	if MatchesArchivedRowOrder(proj.Rows, proj.LiveIndices, p1Row, 0, nil) {
		t.Fatal("zero targetLen should fail")
	}
	if MatchesArchivedRowOrder(proj.Rows, proj.LiveIndices, p1Row, 1, func(int) string { return "a2" }) {
		t.Fatal("mismatched length should fail")
	}
	if MatchesArchivedRowOrder(proj.Rows, proj.LiveIndices, p1Row, 2, func(int) string { return "" }) {
		t.Fatal("empty target ID should fail")
	}
	if MatchesArchivedRowOrder(proj.Rows, map[string]int{"a2": 3}, p1Row, 2, func(i int) string { return []string{"a2", "a3"}[i] }) {
		t.Fatal("missing live ID should fail")
	}
	if !MatchesArchivedRowOrder(proj.Rows, proj.LiveIndices, p1Row, 2, func(i int) string { return []string{"a2", "a3"}[i] }) {
		t.Fatal("exact MatchesArchivedRowOrder should succeed")
	}
}

func TestNavigationRevealAndFocusFallbackEdges(t *testing.T) {
	// Nil / empty / disabled guards.
	if found, sweep := RevealTarget(nil, true, "", "", "s1"); found.Valid() || sweep {
		t.Fatal("nil RevealTarget should return false, false")
	}
	if r, w := WorktreeSummary(nil, 0, 0); r != 0 || w != 0 {
		t.Fatal("nil WorktreeSummary should return 0, 0")
	}
	if _, ok := FirstNavigableSession(nil, 0, 0, "p", "w", true, false); ok {
		t.Fatal("nil FirstNavigableSession should fail")
	}
	if _, ok := LastNavigableSession(nil, 0, 0, "p", "w", true, false); ok {
		t.Fatal("nil LastNavigableSession should fail")
	}
	if _, ok := FirstNavigableKey(nil, false); ok {
		t.Fatal("nil FirstNavigableKey should fail")
	}
	if _, ok := LastNavigableKey(nil, false, true); ok {
		t.Fatal("nil LastNavigableKey should fail")
	}

	tree := testTree{
		{
			id: "p-dis", label: "Disabled", open: true, disabled: true,
			sessions: []testSession{{id: "sd", title: "SD"}},
		},
		{
			id: "p1", label: "One", open: true,
			worktrees: []testWorktree{
				{
					id: "w-empty", branch: "empty", open: true,
					sessions: nil,
				},
				{
					id: "w-live", branch: "live", open: false,
					sessions: []testSession{
						{id: "s-exit", title: "Exit", tone: ToneRunning, activeWorkers: 3, exiting: true},
						{id: "s-int", title: "Int", tone: ToneInterrupting, activeWorkers: 2},
						{id: "s-dis", title: "Dis", tone: ToneIdle, disabled: true},
					},
				},
				{
					id: "w-dis", branch: "dis", open: true, disabled: true,
					sessions: []testSession{{id: "s-wdis", title: "Under disabled wt"}},
				},
			},
		},
		{
			id: "p2", label: "Direct", open: true,
			sessions: []testSession{
				{id: "d-exit", title: "Exit direct", exiting: true},
				{id: "d1", title: "Direct 1", tone: ToneIdle},
			},
		},
	}

	// WorktreeSummary ignores exiting sessions and counts ToneInterrupting.
	if run, workers := WorktreeSummary(tree, 1, 1); run != 1 || workers != 2 {
		t.Fatalf("WorktreeSummary = (%d, %d), want (1, 2)", run, workers)
	}
	if run, workers := WorktreeSummary(tree, 99, 0); run != 0 || workers != 0 {
		t.Fatalf("out-of-range WorktreeSummary = (%d, %d)", run, workers)
	}

	// RevealTarget: exiting session rejected across 3-level, flattened, and direct; worktree ID expands project.
	if found, _ := RevealTarget(tree, true, "", "", "s-exit"); found.Valid() {
		t.Fatal("exiting worktree session should not be revealed (3-level)")
	}
	if found, _ := RevealTarget(tree, false, "", "", "s-exit"); found.Valid() {
		t.Fatal("exiting worktree session should not be revealed (flattened)")
	}
	if found, _ := RevealTarget(tree, true, "", "", "d-exit"); found.Valid() {
		t.Fatal("exiting direct session should not be revealed")
	}
	if found, sweep := RevealTarget(tree, true, "", "w-dis", ""); !found.Valid() || sweep {
		t.Fatalf("disabled worktree reveal = (%t, %t), want (true, false)", found.Valid(), sweep)
	}
	if found, sweep := RevealTarget(tree, false, "", "", "s-int"); !found.Valid() || !sweep {
		t.Fatalf("flattened live session reveal = (%t, %t), want (true, true)", found.Valid(), sweep)
	}

	// LastNavigableKey in flattened mode with trailing direct project collapsed -> falls back through worktrees.
	tree[2].open = false
	if last, ok := LastNavigableKey(tree, false, false); !ok || last != ProjectNodeID("p2") {
		t.Fatalf("LastNavigableKey collapsed tail = (%+v, %t)", last, ok)
	}
	// Remove p2 so p1 is last; w-live is closed, w-dis is disabled -> 3-level lands on w-live, flattened lands on s-int.
	p1Only := tree[:2]
	if last3, ok := LastNavigableKey(p1Only, false, true); !ok || last3 != WorktreeNodeID("p1", "w-live") {
		t.Fatalf("LastNavigableKey 3-level closed wt = (%+v, %t)", last3, ok)
	}
	if lastFlat, ok := LastNavigableKey(p1Only, false, false); !ok || lastFlat != SessionNodeID("p1", "w-live", true, "s-int") {
		t.Fatalf("LastNavigableKey flattened = (%+v, %t)", lastFlat, ok)
	}

	// ApplyVirtualNavMove: invalid currentKey NavNext/NavPrev, NavForth/NavBack across flattened & direct & disabled.
	if k, moved, _ := ApplyVirtualNavMove(tree, false, true, NodeID{}, NavNext); !moved || k != ProjectNodeID("p1") {
		t.Fatalf("invalid currentKey NavNext = (%+v, %t)", k, moved)
	}
	if k, moved, _ := ApplyVirtualNavMove(tree, false, true, NodeID{}, NavPrev); !moved || k != ProjectNodeID("p2") {
		t.Fatalf("invalid currentKey NavPrev = (%+v, %t)", k, moved)
	}
	// NavPrev at first navigable item stays put.
	if k, moved, _ := ApplyVirtualNavMove(tree, false, true, ProjectNodeID("p1"), NavPrev); moved || k != ProjectNodeID("p1") {
		t.Fatalf("NavPrev at first = (%+v, %t)", k, moved)
	}
	// NavForth on open project in flattened mode jumps straight to first interactive worktree session.
	if k, moved, _ := ApplyVirtualNavMove(tree, false, false, ProjectNodeID("p1"), NavForth); !moved || k != SessionNodeID("p1", "w-live", true, "s-int") {
		t.Fatalf("flattened NavForth on project = (%+v, %t)", k, moved)
	}
	// NavBack on session in flattened mode returns to parent project.
	if k, moved, _ := ApplyVirtualNavMove(tree, false, false, SessionNodeID("p1", "w-live", true, "s-int"), NavBack); !moved || k != ProjectNodeID("p1") {
		t.Fatalf("flattened NavBack on session = (%+v, %t)", k, moved)
	}
	// NavForth on collapsed direct project expands, then enters direct session, then NavBack returns to project.
	if _, _, toggled := ApplyVirtualNavMove(tree, false, true, ProjectNodeID("p2"), NavForth); !toggled || !tree[2].open {
		t.Fatal("NavForth on collapsed p2 should expand")
	}
	if k, moved, _ := ApplyVirtualNavMove(tree, false, true, ProjectNodeID("p2"), NavForth); !moved || k != SessionNodeID("p2", "", false, "d1") {
		t.Fatalf("NavForth into direct session = (%+v, %t)", k, moved)
	}
	if k, moved, _ := ApplyVirtualNavMove(tree, false, true, SessionNodeID("p2", "", false, "d1"), NavBack); !moved || k != ProjectNodeID("p2") {
		t.Fatalf("NavBack from direct session = (%+v, %t)", k, moved)
	}
	// Unknown NavMove is a no-op.
	if _, moved, toggled := ApplyVirtualNavMove(tree, false, true, ProjectNodeID("p2"), NavMove(99)); moved || toggled {
		t.Fatal("unknown NavMove should be no-op")
	}

	// ProjectContainsNode & WorktreeContainsSessionNode bounds/negative paths.
	if ProjectContainsNode(nil, 0, ProjectNodeID("p1")) ||
		ProjectContainsNode(tree, -1, ProjectNodeID("p1")) ||
		ProjectContainsNode(tree, 1, ProjectNodeID("p1")) ||
		ProjectContainsNode(tree, 1, WorktreeNodeID("p1", "missing")) ||
		ProjectContainsNode(tree, 2, SessionNodeID("p2", "", false, "missing")) {
		t.Fatal("ProjectContainsNode negative cases returned true")
	}
	if WorktreeContainsSessionNode(nil, 0, 0, "p1", NodeID{}) ||
		WorktreeContainsSessionNode(tree, 99, 0, "p1", SessionNodeID("p1", "w-live", true, "s-int")) ||
		WorktreeContainsSessionNode(tree, 1, 0, "p1", SessionNodeID("p1", "w-live", true, "s-int")) {
		t.Fatal("WorktreeContainsSessionNode negative cases returned true")
	}

	// ResolveFocusKey: switching showWorktrees=false on empty worktree falls back to parent project.
	if rk, ok := ResolveFocusKey(tree, false, false, WorktreeNodeID("p1", "w-empty"), 2); !ok || rk != ProjectNodeID("p1") {
		t.Fatalf("ResolveFocusKey empty worktree flattened = (%+v, %t), want p1", rk, ok)
	}
	// ResolveFocusKey on vanished key falls back to lastBefore when lastRowIdx is past end.
	if rk, ok := ResolveFocusKey(tree, false, true, SessionNodeID("gone", "", false, "x"), 999); !ok || rk != SessionNodeID("p2", "", false, "d1") {
		t.Fatalf("ResolveFocusKey vanished past-end = (%+v, %t)", rk, ok)
	}
}

func TestGeometryOverridesVirtualRangesAndSiblingsEdges(t *testing.T) {
	// Nil SlotModel safety.
	var nilModel *SlotModel
	if nilModel.Len() != 0 || nilModel.SlotAt(0) != (DragSlot{}) || nilModel.LandingY(0, 1) != 0 || nilModel.ClampDragVisualY(0, 10, 0) != 0 {
		t.Fatal("nil SlotModel guard failed")
	}
	if lo, hi := nilModel.Span(); lo != 0 || hi != 0 {
		t.Fatalf("nil SlotModel.Span = (%v, %v)", lo, hi)
	}

	// Uniform SlotModel with unsorted overrides (linear findOverride path), Pitch<=0 linear NearestLanding, and Span override bounds.
	um := &SlotModel{
		Uniform: true,
		Count:   4,
		BaseY:   20,
		ItemH:   30,
		Pitch:   0, // forces linear fallback in NearestLanding
		Overrides: []SlotOverride{
			{Index: 3, Y: 100, W: 200, H: 40},
			{Index: 1, Y: 10, W: 200, H: 30},
		},
	}
	if s1 := um.SlotAt(1); s1.Y != 10 {
		t.Fatalf("unsorted override SlotAt(1) = %+v", s1)
	}
	if minY, maxB := um.Span(); minY != 10 || maxB != 140 {
		t.Fatalf("override Span = (%v, %v), want (10, 140)", minY, maxB)
	}
	if got := um.NearestLanding(0, 0, 110); got != 3 {
		t.Fatalf("Pitch<=0 NearestLanding = %d, want 3", got)
	}
	// Non-uniform SlotModel with out-of-range SlotAt.
	nu := &SlotModel{Uniform: false, Count: 2, Slots: nil}
	if nu.SlotAt(1) != (DragSlot{}) {
		t.Fatal("non-uniform empty Slots guard failed")
	}

	// RunVisibleIndices edge cases: NaN, qTop>qBottom, pitch<=0, disjoint above/below, exact boundary refinement.
	if lo, hi := RunVisibleIndices(0, 10, 30, 0, 0, 100); lo != 0 || hi != 0 {
		t.Fatalf("pitch<=0 RunVisibleIndices = (%d, %d)", lo, hi)
	}
	if lo, hi := RunVisibleIndices(float32(math.NaN()), 10, 30, 31, 0, 100); lo != 0 || hi != 0 {
		t.Fatalf("NaN firstY RunVisibleIndices = (%d, %d)", lo, hi)
	}
	if lo, hi := RunVisibleIndices(0, 10, 30, 31, 500, 600); lo != 0 || hi != 0 {
		t.Fatalf("below run RunVisibleIndices = (%d, %d)", lo, hi)
	}
	if lo, hi := RunVisibleIndices(200, 10, 30, 31, 0, 100); lo != 0 || hi != 0 {
		t.Fatalf("above run RunVisibleIndices = (%d, %d)", lo, hi)
	}
	// Query slicing exact gap between item 1 bottom (61) and item 2 top (62) returns empty.
	if lo, hi := RunVisibleIndices(0, 5, 30, 32, 30.5, 31.5); lo != 0 || hi != 0 {
		t.Fatalf("strict gap RunVisibleIndices = (%d, %d), want (0, 0)", lo, hi)
	}

	// AddRowRange edge cases.
	if r := AddRowRange(nil, 0, 5, 0); len(r) != 0 {
		t.Fatalf("totalRows<=0 AddRowRange = %+v", r)
	}
	if r := AddRowRange(nil, 5, 3, 10); len(r) != 0 {
		t.Fatalf("start>=end AddRowRange = %+v", r)
	}
	ranges := AddRowRange(nil, 5, 8, 10)
	ranges = AddRowRange(ranges, -2, 6, 10) // inserts before & merges
	if len(ranges) != 1 || ranges[0] != (RowRange{Start: 0, End: 8}) {
		t.Fatalf("merged AddRowRange = %+v", ranges)
	}

	// PredictScrollNearest & RevealTargetY edge cases.
	if got := PredictScrollNearest(50, 10, 40, 100, -5); got != 0 {
		t.Fatalf("negative maxScroll PredictScrollNearest = %v", got)
	}
	if got := PredictScrollNearest(50, 60, 90, 100, 200); got != 50 {
		t.Fatalf("visible PredictScrollNearest = %v, want 50", got)
	}
	if next, moved := RevealTargetY(Rect{Y: 0, H: 20}, Rect{Y: 50, H: 40}, 10, 200, 8, 12); !moved || next != 60 {
		t.Fatalf("tall row RevealTargetY = (%v, %t), want (60, true)", next, moved)
	}
	if _, moved := RevealTargetY(Rect{Y: 0, H: 0}, Rect{Y: 10, H: 20}, 0, 100, 8, 12); moved {
		t.Fatal("zero viewport height should not move")
	}

	// SlotVisibleRowRange invalid indices + AppendActiveVirtualRanges upward & downward shifts.
	tree := largeVirtualTree(20)
	if _, _, ok := SlotVisibleRowRange(tree, true, NodeWorktree, DragSlot{PI: 99, WI: 0, RowStart: 0, RowEnd: 5, Y: 0, H: 100}, testMetrics, 0, 50); ok {
		t.Fatal("invalid PI SlotVisibleRowRange should return false")
	}
	if _, _, ok := SlotVisibleRowRange(tree, true, NodeWorktree, DragSlot{PI: 0, WI: 99, RowStart: 0, RowEnd: 5, Y: 0, H: 100}, testMetrics, 0, 50); ok {
		t.Fatal("invalid WI SlotVisibleRowRange should return false")
	}
	if _, _, ok := SlotVisibleRowRange(tree, true, NodeProject, DragSlot{PI: 99, RowStart: 0, RowEnd: 5, Y: 0, H: 100}, testMetrics, 0, 50); ok {
		t.Fatal("invalid project PI SlotVisibleRowRange should return false")
	}
	var scratch []DragSlot
	projModel := ComputeAnalyticalSlots(&scratch, tree, true, DragScope{Kind: NodeProject}, testMetrics, 240)
	// Active == target returns only active range; downward/upward shift exercises shifted loop.
	rSame := AppendActiveVirtualRanges(nil, tree, true, 56, &projModel, testMetrics, 0, 0, 0, 0, 200)
	if len(rSame) == 0 {
		t.Fatal("AppendActiveVirtualRanges active==target returned empty")
	}
	rUp := AppendActiveVirtualRanges(nil, tree, true, 56, &projModel, testMetrics, 1, 0, 0, 0, 300)
	if len(rUp) == 0 {
		t.Fatal("AppendActiveVirtualRanges upward returned empty")
	}

	// Siblings duplicate project ID, duplicate worktree ID, empty worktree ID, and NodeNone scope.
	dupSib := testTree{
		{id: "dup", open: true, worktrees: []testWorktree{{id: "w1", open: true, sessions: []testSession{{id: "a"}, {id: "b"}}}, {id: "w2", open: true}}},
		{id: "dup", open: true, worktrees: []testWorktree{{id: "w3", open: true}, {id: "w4", open: true}}},
		{id: "p2", open: true, worktrees: []testWorktree{
			{id: "dw", open: true, sessions: []testSession{{id: "x"}, {id: "y"}}},
			{id: "dw", open: true, sessions: []testSession{{id: "z"}, {id: "w"}}},
		}},
	}
	if _, ok := ResolveSiblingContainer(dupSib, false, true, DragScope{Kind: NodeWorktree, ProjectID: "dup"}); ok {
		t.Fatal("duplicate project ID should fail worktree sibling resolution")
	}
	if _, ok := ResolveSiblingContainer(dupSib, false, true, DragScope{Kind: NodeSession, ProjectID: "dup", WorktreeID: "w1", HasWorktree: true}); ok {
		t.Fatal("duplicate project ID should fail session sibling resolution")
	}
	if _, ok := ResolveSiblingContainer(dupSib, false, true, DragScope{Kind: NodeSession, ProjectID: "p2", WorktreeID: "", HasWorktree: true}); ok {
		t.Fatal("empty worktree ID should fail session sibling resolution")
	}
	if _, ok := ResolveSiblingContainer(dupSib, false, true, DragScope{Kind: NodeSession, ProjectID: "p2", WorktreeID: "dw", HasWorktree: true}); ok {
		t.Fatal("duplicate worktree ID should fail session sibling resolution")
	}
	if _, ok := ResolveSiblingContainer(dupSib, false, true, DragScope{Kind: NodeNone}); ok {
		t.Fatal("NodeNone should fail sibling resolution")
	}
	// VerifySiblings & MatchPostCommitSiblings edge rejections.
	if idx, ok := VerifySiblings(dupSib, false, true, DragScope{Kind: NodeProject}, "", []string{"dup", "dup", "p2"}); ok || idx != -1 {
		t.Fatal("empty itemID VerifySiblings should fail")
	}
	if idx, ok := VerifySiblings(dupSib, false, true, DragScope{Kind: NodeProject}, "dup", []string{"dup", "dup", "p2"}); ok || idx != -1 {
		t.Fatal("duplicate itemID VerifySiblings should fail")
	}
	if got := MatchPostCommitSiblings(dupSib, false, true, DragScope{Kind: NodeProject}, []string{"a", "b"}, 0, 0); got != PostCommitMismatch {
		t.Fatalf("from==to MatchPostCommitSiblings = %v, want Mismatch", got)
	}
}

func TestDragRevealNonFiniteOverflowAndExitingRevealGuards(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))

	// ClampDragVisualY rejects non-finite pointer/grab inputs.
	m := SlotModel{Uniform: true, Count: 4, BaseY: 10, Pitch: 30, ItemH: 28}
	if got := m.ClampDragVisualY(1, nan, 0); math.IsNaN(float64(got)) || math.IsInf(float64(got), 0) {
		t.Fatalf("ClampDragVisualY(NaN pointer) = %v, want finite", got)
	}
	if got := m.ClampDragVisualY(1, 50, inf); math.IsNaN(float64(got)) || math.IsInf(float64(got), 0) {
		t.Fatalf("ClampDragVisualY(Inf grabOffset) = %v, want finite", got)
	}

	// NearestLanding handles extreme finite dragTop without int overflow.
	if got := m.NearestLanding(0, 0, 1e30); got != 3 {
		t.Fatalf("NearestLanding(dragTop=1e30) = %d, want last slot 3", got)
	}
	if got := m.NearestLanding(3, 3, -1e30); got != 0 {
		t.Fatalf("NearestLanding(dragTop=-1e30) = %d, want first slot 0", got)
	}

	// RevealTargetY rejects non-finite rect or scroll inputs without returning NaN.
	vp := Rect{X: 0, Y: 0, W: 200, H: 100}
	if next, ok := RevealTargetY(vp, Rect{Y: nan, H: 28}, 10, 500, 20, 30); ok || math.IsNaN(float64(next)) {
		t.Fatalf("RevealTargetY(NaN row.Y) = (%v, %v), want (10, false)", next, ok)
	}
	if next, ok := RevealTargetY(vp, Rect{Y: 200, H: 28}, nan, 500, 20, 30); ok || math.IsNaN(float64(next)) {
		t.Fatalf("RevealTargetY(NaN scrollY) = (%v, %v), want finite false", next, ok)
	}

	// InspectVirtualTree skips exiting sessions when resolving reveal target.
	tree := testTree{
		{
			id: "p1", open: true,
			worktrees: []testWorktree{
				{
					id: "w1", open: true,
					sessions: []testSession{
						{id: "exiting-sess", exiting: true},
						{id: "live-sess"},
					},
				},
			},
		},
	}
	plan := InspectVirtualTree(tree, false, true, testMetrics, map[NodeID]bool{}, SessionNodeID("p1", "w1", true, "exiting-sess"), NodeID{}, NodeID{})
	if plan.RevealFound {
		t.Fatalf("InspectVirtualTree revealed exiting session: %+v", plan)
	}
}
