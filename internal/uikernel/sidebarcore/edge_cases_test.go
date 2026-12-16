package sidebarcore_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
)

func TestPrefsNormalizationCloningJSONAndMenuEdges(t *testing.T) {
	// Nil receiver guards must never panic.
	var nilPrefs *sidebarcore.Prefs
	if nilPrefs.SwitchToManualSort() {
		t.Fatal("nil SwitchToManualSort should return false")
	}
	nilPrefs.SetStatusIncluded(sidebarcore.StatusRunning, false)
	nilPrefs.SetRuntimeIncluded(sidebarcore.RuntimeAgent, false)
	nilPrefs.SetProjectVisible("p1", false)
	nilPrefs.ShowAllProjects(1, func(int) string { return "p1" })
	nilPrefs.PruneHiddenProjects(1, func(int) string { return "p1" })
	nilPrefs.ClearFilters()
	nilPrefs.ResetView()
	if ch, act := sidebarcore.ApplyViewMenuAction(nilPrefs, "sort-name"); ch || act != "" {
		t.Fatalf("nil ApplyViewMenuAction = (%t, %q)", ch, act)
	}

	// Clone normalizes empty slices and omits false HiddenProjects entries.
	raw := sidebarcore.Prefs{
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
	if cloned.EffectiveSort() != sidebarcore.SortRecent {
		t.Fatalf("unknown sort resolved to %q", cloned.EffectiveSort())
	}

	// setExcludedFacet deduplicates, drops empty items, sorts, and normalizes empty to nil.
	p := sidebarcore.Prefs{
		ExcludedStatuses: []string{"", sidebarcore.StatusIdle, sidebarcore.StatusIdle, sidebarcore.StatusRunning},
		HiddenProjects:   map[string]bool{"p1": true, "p2": false},
	}
	p.SetStatusIncluded(sidebarcore.StatusRunning, true)
	if len(p.ExcludedStatuses) != 1 || p.ExcludedStatuses[0] != sidebarcore.StatusIdle {
		t.Fatalf("ExcludedStatuses after re-including running = %v", p.ExcludedStatuses)
	}
	p.SetStatusIncluded(sidebarcore.StatusIdle, true)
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
	dc := sidebarcore.DisplayControls{Worktrees: true, WorktreeGuides: true, RevealHighlight: true}
	var dp sidebarcore.Prefs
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
	var mp sidebarcore.Prefs
	if ch, _ := sidebarcore.ApplyViewMenuAction(&mp, "sort-recent"); ch {
		t.Fatal("sort-recent on default should be no-op")
	}
	if ch, _ := sidebarcore.ApplyViewMenuAction(&mp, "sort-name"); !ch {
		t.Fatal("sort-name should change")
	}
	if ch, _ := sidebarcore.ApplyViewMenuAction(&mp, "sort-name"); ch {
		t.Fatal("repeated sort-name should be no-op")
	}
	if ch, _ := sidebarcore.ApplyViewMenuAction(&mp, "sort-status"); !ch {
		t.Fatal("sort-status should change")
	}
	if ch, _ := sidebarcore.ApplyViewMenuAction(&mp, "sort-status"); ch {
		t.Fatal("repeated sort-status should be no-op")
	}
	if ch, _ := sidebarcore.ApplyViewMenuAction(&mp, "proj-vis:"); ch {
		t.Fatal("empty proj-vis: should be no-op")
	}

	// JSON round-trip of zero and populated Prefs.
	zeroJSON, err := json.Marshal(sidebarcore.Prefs{})
	if err != nil || string(zeroJSON) != "{}" {
		t.Fatalf("zero Prefs JSON = %q, err=%v", zeroJSON, err)
	}
	pop := sidebarcore.Prefs{
		Sort:             sidebarcore.SortStatus,
		AttentionOnly:    true,
		ExcludedStatuses: []string{sidebarcore.StatusHibernated},
		ExcludedRuntimes: []string{sidebarcore.RuntimeCLI},
		UnreadFilter:     sidebarcore.UnreadOnly,
		WorkersFilter:    sidebarcore.WorkersWith,
		HiddenProjects:   map[string]bool{"p1": true},
	}
	data, err := json.Marshal(pop)
	if err != nil {
		t.Fatal(err)
	}
	var round sidebarcore.Prefs
	if err := json.Unmarshal(data, &round); err != nil {
		t.Fatal(err)
	}
	if round.Sort != pop.Sort || !round.AttentionOnly || !round.HiddenProjects["p1"] {
		t.Fatalf("JSON round-trip mismatch: %+v", round)
	}
}

func TestFilterDuplicateIDsUncategorizedTonesAndUnicode(t *testing.T) {
	// AttentionCount and HasUnreadSessions on nil, empty, exiting, direct, and worktree sessions.
	if sidebarcore.AttentionCount(nil) != 0 || sidebarcore.HasUnreadSessions(nil) {
		t.Fatal("nil tree attention/unread should be 0/false")
	}
	exitingOnly := testTree{
		{
			id: "p1", label: "P1", open: true,
			sessions: []testSession{
				{id: "s1", title: "Exiting error", tone: sidebarcore.ToneError, unread: true, exiting: true},
				{id: "s2", title: "Live waiting", tone: sidebarcore.ToneWaiting},
			},
			worktrees: []testWorktree{
				{id: "w1", branch: "b", open: true, sessions: []testSession{
					{id: "s3", title: "Unread worktree", tone: sidebarcore.ToneUnread},
				}},
			},
		},
	}
	if got := sidebarcore.AttentionCount(exitingOnly); got != 2 {
		t.Fatalf("AttentionCount = %d, want 2", got)
	}
	if !sidebarcore.HasUnreadSessions(exitingOnly) {
		t.Fatal("HasUnreadSessions should find worktree unread session")
	}
	noUnread := testTree{{id: "p1", open: true, sessions: []testSession{{id: "s1", tone: sidebarcore.ToneIdle}}}}
	if sidebarcore.HasUnreadSessions(noUnread) {
		t.Fatal("HasUnreadSessions should be false when none unread")
	}

	// SessionMatches: uncategorized tones (ToneOffline, ToneUnknown, zero), all statuses/runtimes/unread/workers.
	uncat := sidebarcore.SessionMeta{ID: "u", Title: "Offline", Tone: sidebarcore.ToneOffline, Runtime: sidebarcore.RuntimeKindAgent}
	var allOpen sidebarcore.Prefs
	if !sidebarcore.SessionMatches(allOpen, uncat, "proj", "main", "") {
		t.Fatal("uncategorized tone should pass when all 4 status facets enabled")
	}
	exclHib := allOpen
	exclHib.SetStatusIncluded(sidebarcore.StatusHibernated, false)
	if sidebarcore.SessionMatches(exclHib, uncat, "proj", "main", "") {
		t.Fatal("uncategorized tone should fail when any status facet excluded")
	}
	hibSess := sidebarcore.SessionMeta{ID: "h", Title: "Hib", Tone: sidebarcore.ToneHibernated, Runtime: sidebarcore.RuntimeKindCLI}
	if sidebarcore.SessionMatches(exclHib, hibSess, "proj", "main", "") {
		t.Fatal("excluded hibernated status should fail")
	}
	exclCLI := allOpen
	exclCLI.SetRuntimeIncluded(sidebarcore.RuntimeCLI, false)
	if sidebarcore.SessionMatches(exclCLI, hibSess, "proj", "main", "") {
		t.Fatal("excluded CLI runtime should fail")
	}
	exclAgent := allOpen
	exclAgent.SetRuntimeIncluded(sidebarcore.RuntimeAgent, false)
	if sidebarcore.SessionMatches(exclAgent, uncat, "proj", "main", "") {
		t.Fatal("excluded Agent runtime should fail")
	}

	// CompareSessions across SortStatus (different ranks & equal rank tie-break) and default mode.
	errS := sidebarcore.SessionMeta{Title: "Z", Tone: sidebarcore.ToneError}
	runS := sidebarcore.SessionMeta{Title: "A", Tone: sidebarcore.ToneRunning}
	errS2 := sidebarcore.SessionMeta{Title: "A", Tone: sidebarcore.ToneError}
	if sidebarcore.CompareSessions(errS, runS, sidebarcore.SortStatus) >= 0 {
		t.Fatal("ToneError should sort before ToneRunning")
	}
	if sidebarcore.CompareSessions(runS, errS, sidebarcore.SortStatus) <= 0 {
		t.Fatal("ToneRunning should sort after ToneError")
	}
	if sidebarcore.CompareSessions(errS, errS2, sidebarcore.SortStatus) <= 0 {
		t.Fatal("equal rank should tie-break by folded title")
	}
	if sidebarcore.CompareSessions(errS, runS, sidebarcore.SortRecent) != 0 {
		t.Fatal("SortRecent CompareSessions should return 0")
	}

	// Duplicate project IDs and duplicate worktree IDs + stale override pruning + Unicode/long labels.
	longLabel := strings.Repeat("项目日本語🚀", 64)
	dupTree := testTree{
		{
			id: "dup-p", label: longLabel, open: false,
			worktrees: []testWorktree{
				{id: "dup-w", branch: "feat/αβγ", open: false, sessions: []testSession{{id: "s1", title: "Alpha 🚀", tone: sidebarcore.ToneRunning}}},
				{id: "dup-w", branch: "feat/empty", open: false, sessions: nil},
			},
		},
		{
			id: "dup-p", label: "second dup", open: false,
			sessions: []testSession{{id: "s2", title: "Alpha direct", tone: sidebarcore.ToneRunning}},
		},
		{
			id: "uniq-p", label: "Unique", open: false,
			worktrees: []testWorktree{
				{id: "uniq-w", branch: "main", open: false, sessions: []testSession{{id: "s3", title: "Alpha uniq", tone: sidebarcore.ToneRunning}}},
			},
		},
	}
	overrides := map[string]*bool{}
	staleFlag := false
	overrides["p:gone"] = &staleFlag
	var sig sidebarcore.FilterSignature
	prefs := sidebarcore.Prefs{HideEmptyWorktrees: true}
	filtered, dec := sidebarcore.FilterTree(dupTree, "alpha", prefs, &overrides, &sig)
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
	_, _ = sidebarcore.FilterTree(shrunk, "alpha", prefs, &overrides, &sig)
	if _, exists := overrides["p:uniq-p"]; exists {
		t.Fatal("removed project override should have been pruned")
	}
	// FilterTree with nil overrides and nil tree.
	if res, _ := sidebarcore.FilterTree(nil, "alpha", prefs, nil, &sig); res != nil {
		t.Fatalf("nil tree FilterTree = %+v", res)
	}
}

func TestArchivedProjectionResolutionAndOrderEdges(t *testing.T) {
	records := []sidebarcore.ArchivedRecord{
		{ID: "", Title: "ignored empty ID"},
		{ID: "a1", Title: "First 🚀", ProjectID: "", ProjectLabel: "", WorktreeID: "wt1", Worktree: "", ArchivedAtLabel: "1h", ArchivedAtOrder: 10},
		{ID: "a1", Title: "Duplicate ignored", ProjectID: "other"},
		{ID: "a2", Title: "Second", ProjectID: "p1", ProjectLabel: "", WorktreeID: "", Worktree: "branch-only", Node: "n1", ArchivedAtLabel: "2h", ArchivedAtOrder: 20},
		{ID: "a3", Title: "Direct", ProjectID: "p1", ProjectLabel: "Proj One", ArchivedAtLabel: "3h", ArchivedAtOrder: 30},
	}
	proj := sidebarcore.BuildArchivedProjection(len(records), func(i int) sidebarcore.ArchivedRecord { return records[i] }, "")
	if proj.VisibleLeaves != 3 || len(proj.LiveIndices) != 3 {
		t.Fatalf("ArchivedProjection = (leaves=%d live=%d)", proj.VisibleLeaves, len(proj.LiveIndices))
	}
	// Empty ID or missing ID returns nil from ResolveArchivedIndices.
	if got := sidebarcore.ResolveArchivedIndices(proj.LiveIndices, nil); got != nil {
		t.Fatalf("empty ids = %v", got)
	}
	if got := sidebarcore.ResolveArchivedIndices(proj.LiveIndices, []string{""}); got != nil {
		t.Fatalf("empty id element = %v", got)
	}
	if got := sidebarcore.ResolveArchivedIndices(proj.LiveIndices, []string{"a1", "missing"}); got != nil {
		t.Fatalf("missing id = %v", got)
	}
	if got := sidebarcore.ResolveArchivedIndices(proj.LiveIndices, []string{"a1", "a3"}); len(got) != 2 || got[0] != 1 || got[1] != 4 {
		t.Fatalf("valid ResolveArchivedIndices = %v, want [1 4]", got)
	}

	// MatchesArchivedRowOrder guards: empty rowID, 0 targetLen, nil idAt, wrong length, empty element, missing live.
	p1Row := sidebarcore.ArchivedProjectRowID("p1")
	if sidebarcore.MatchesArchivedRowOrder(proj.Rows, proj.LiveIndices, "", 2, func(i int) string { return "a2" }) {
		t.Fatal("empty rowID should fail")
	}
	if sidebarcore.MatchesArchivedRowOrder(proj.Rows, proj.LiveIndices, p1Row, 0, nil) {
		t.Fatal("zero targetLen should fail")
	}
	if sidebarcore.MatchesArchivedRowOrder(proj.Rows, proj.LiveIndices, p1Row, 1, func(int) string { return "a2" }) {
		t.Fatal("mismatched length should fail")
	}
	if sidebarcore.MatchesArchivedRowOrder(proj.Rows, proj.LiveIndices, p1Row, 2, func(int) string { return "" }) {
		t.Fatal("empty target ID should fail")
	}
	if sidebarcore.MatchesArchivedRowOrder(proj.Rows, map[string]int{"a2": 3}, p1Row, 2, func(i int) string { return []string{"a2", "a3"}[i] }) {
		t.Fatal("missing live ID should fail")
	}
	if !sidebarcore.MatchesArchivedRowOrder(proj.Rows, proj.LiveIndices, p1Row, 2, func(i int) string { return []string{"a2", "a3"}[i] }) {
		t.Fatal("exact MatchesArchivedRowOrder should succeed")
	}
}

func TestNavigationRevealAndFocusFallbackEdges(t *testing.T) {
	// Nil / empty / disabled guards.
	if found, sweep := sidebarcore.RevealTarget(nil, true, "s1"); found || sweep {
		t.Fatal("nil RevealTarget should return false, false")
	}
	if r, w := sidebarcore.WorktreeSummary(nil, 0, 0); r != 0 || w != 0 {
		t.Fatal("nil WorktreeSummary should return 0, 0")
	}
	if _, ok := sidebarcore.FirstNavigableSession(nil, 0, 0, "p", "w", true, false); ok {
		t.Fatal("nil FirstNavigableSession should fail")
	}
	if _, ok := sidebarcore.LastNavigableSession(nil, 0, 0, "p", "w", true, false); ok {
		t.Fatal("nil LastNavigableSession should fail")
	}
	if _, ok := sidebarcore.FirstNavigableKey(nil, false); ok {
		t.Fatal("nil FirstNavigableKey should fail")
	}
	if _, ok := sidebarcore.LastNavigableKey(nil, false, true); ok {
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
						{id: "s-exit", title: "Exit", tone: sidebarcore.ToneRunning, activeWorkers: 3, exiting: true},
						{id: "s-int", title: "Int", tone: sidebarcore.ToneInterrupting, activeWorkers: 2},
						{id: "s-dis", title: "Dis", tone: sidebarcore.ToneIdle, disabled: true},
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
				{id: "d1", title: "Direct 1", tone: sidebarcore.ToneIdle},
			},
		},
	}

	// WorktreeSummary ignores exiting sessions and counts ToneInterrupting.
	if run, workers := sidebarcore.WorktreeSummary(tree, 1, 1); run != 1 || workers != 2 {
		t.Fatalf("WorktreeSummary = (%d, %d), want (1, 2)", run, workers)
	}
	if run, workers := sidebarcore.WorktreeSummary(tree, 99, 0); run != 0 || workers != 0 {
		t.Fatalf("out-of-range WorktreeSummary = (%d, %d)", run, workers)
	}

	// RevealTarget: exiting session rejected across 3-level, flattened, and direct; worktree ID expands project.
	if found, _ := sidebarcore.RevealTarget(tree, true, "s-exit"); found {
		t.Fatal("exiting worktree session should not be revealed (3-level)")
	}
	if found, _ := sidebarcore.RevealTarget(tree, false, "s-exit"); found {
		t.Fatal("exiting worktree session should not be revealed (flattened)")
	}
	if found, _ := sidebarcore.RevealTarget(tree, true, "d-exit"); found {
		t.Fatal("exiting direct session should not be revealed")
	}
	if found, sweep := sidebarcore.RevealTarget(tree, true, "w-dis"); !found || sweep {
		t.Fatalf("disabled worktree reveal = (%t, %t), want (true, false)", found, sweep)
	}
	if found, sweep := sidebarcore.RevealTarget(tree, false, "s-int"); !found || !sweep {
		t.Fatalf("flattened live session reveal = (%t, %t), want (true, true)", found, sweep)
	}

	// LastNavigableKey in flattened mode with trailing direct project collapsed -> falls back through worktrees.
	tree[2].open = false
	if last, ok := sidebarcore.LastNavigableKey(tree, false, false); !ok || last != sidebarcore.ProjectNodeID("p2") {
		t.Fatalf("LastNavigableKey collapsed tail = (%+v, %t)", last, ok)
	}
	// Remove p2 so p1 is last; w-live is closed, w-dis is disabled -> 3-level lands on w-live, flattened lands on s-int.
	p1Only := tree[:2]
	if last3, ok := sidebarcore.LastNavigableKey(p1Only, false, true); !ok || last3 != sidebarcore.WorktreeNodeID("p1", "w-live") {
		t.Fatalf("LastNavigableKey 3-level closed wt = (%+v, %t)", last3, ok)
	}
	if lastFlat, ok := sidebarcore.LastNavigableKey(p1Only, false, false); !ok || lastFlat != sidebarcore.SessionNodeID("p1", "w-live", true, "s-int") {
		t.Fatalf("LastNavigableKey flattened = (%+v, %t)", lastFlat, ok)
	}

	// ApplyVirtualNavMove: invalid currentKey NavNext/NavPrev, NavForth/NavBack across flattened & direct & disabled.
	if k, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, true, sidebarcore.NodeID{}, sidebarcore.NavNext); !moved || k != sidebarcore.ProjectNodeID("p1") {
		t.Fatalf("invalid currentKey NavNext = (%+v, %t)", k, moved)
	}
	if k, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, true, sidebarcore.NodeID{}, sidebarcore.NavPrev); !moved || k != sidebarcore.ProjectNodeID("p2") {
		t.Fatalf("invalid currentKey NavPrev = (%+v, %t)", k, moved)
	}
	// NavPrev at first navigable item stays put.
	if k, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, true, sidebarcore.ProjectNodeID("p1"), sidebarcore.NavPrev); moved || k != sidebarcore.ProjectNodeID("p1") {
		t.Fatalf("NavPrev at first = (%+v, %t)", k, moved)
	}
	// NavForth on open project in flattened mode jumps straight to first interactive worktree session.
	if k, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, false, sidebarcore.ProjectNodeID("p1"), sidebarcore.NavForth); !moved || k != sidebarcore.SessionNodeID("p1", "w-live", true, "s-int") {
		t.Fatalf("flattened NavForth on project = (%+v, %t)", k, moved)
	}
	// NavBack on session in flattened mode returns to parent project.
	if k, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, false, sidebarcore.SessionNodeID("p1", "w-live", true, "s-int"), sidebarcore.NavBack); !moved || k != sidebarcore.ProjectNodeID("p1") {
		t.Fatalf("flattened NavBack on session = (%+v, %t)", k, moved)
	}
	// NavForth on collapsed direct project expands, then enters direct session, then NavBack returns to project.
	if _, _, toggled := sidebarcore.ApplyVirtualNavMove(tree, false, true, sidebarcore.ProjectNodeID("p2"), sidebarcore.NavForth); !toggled || !tree[2].open {
		t.Fatal("NavForth on collapsed p2 should expand")
	}
	if k, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, true, sidebarcore.ProjectNodeID("p2"), sidebarcore.NavForth); !moved || k != sidebarcore.SessionNodeID("p2", "", false, "d1") {
		t.Fatalf("NavForth into direct session = (%+v, %t)", k, moved)
	}
	if k, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, true, sidebarcore.SessionNodeID("p2", "", false, "d1"), sidebarcore.NavBack); !moved || k != sidebarcore.ProjectNodeID("p2") {
		t.Fatalf("NavBack from direct session = (%+v, %t)", k, moved)
	}
	// Unknown NavMove is a no-op.
	if _, moved, toggled := sidebarcore.ApplyVirtualNavMove(tree, false, true, sidebarcore.ProjectNodeID("p2"), sidebarcore.NavMove(99)); moved || toggled {
		t.Fatal("unknown NavMove should be no-op")
	}

	// ProjectContainsNode & WorktreeContainsSessionNode bounds/negative paths.
	if sidebarcore.ProjectContainsNode(nil, 0, sidebarcore.ProjectNodeID("p1")) ||
		sidebarcore.ProjectContainsNode(tree, -1, sidebarcore.ProjectNodeID("p1")) ||
		sidebarcore.ProjectContainsNode(tree, 1, sidebarcore.ProjectNodeID("p1")) ||
		sidebarcore.ProjectContainsNode(tree, 1, sidebarcore.WorktreeNodeID("p1", "missing")) ||
		sidebarcore.ProjectContainsNode(tree, 2, sidebarcore.SessionNodeID("p2", "", false, "missing")) {
		t.Fatal("ProjectContainsNode negative cases returned true")
	}
	if sidebarcore.WorktreeContainsSessionNode(nil, 0, 0, "p1", sidebarcore.NodeID{}) ||
		sidebarcore.WorktreeContainsSessionNode(tree, 99, 0, "p1", sidebarcore.SessionNodeID("p1", "w-live", true, "s-int")) ||
		sidebarcore.WorktreeContainsSessionNode(tree, 1, 0, "p1", sidebarcore.SessionNodeID("p1", "w-live", true, "s-int")) {
		t.Fatal("WorktreeContainsSessionNode negative cases returned true")
	}

	// ResolveFocusKey: switching showWorktrees=false on empty worktree falls back to parent project.
	if rk, ok := sidebarcore.ResolveFocusKey(tree, false, false, sidebarcore.WorktreeNodeID("p1", "w-empty"), 2); !ok || rk != sidebarcore.ProjectNodeID("p1") {
		t.Fatalf("ResolveFocusKey empty worktree flattened = (%+v, %t), want p1", rk, ok)
	}
	// ResolveFocusKey on vanished key falls back to lastBefore when lastRowIdx is past end.
	if rk, ok := sidebarcore.ResolveFocusKey(tree, false, true, sidebarcore.SessionNodeID("gone", "", false, "x"), 999); !ok || rk != sidebarcore.SessionNodeID("p2", "", false, "d1") {
		t.Fatalf("ResolveFocusKey vanished past-end = (%+v, %t)", rk, ok)
	}
}

func TestGeometryOverridesVirtualRangesAndSiblingsEdges(t *testing.T) {
	// Nil SlotModel safety.
	var nilModel *sidebarcore.SlotModel
	if nilModel.Len() != 0 || nilModel.SlotAt(0) != (sidebarcore.DragSlot{}) || nilModel.LandingY(0, 1) != 0 || nilModel.ClampDragVisualY(0, 10, 0) != 0 {
		t.Fatal("nil SlotModel guard failed")
	}
	if lo, hi := nilModel.Span(); lo != 0 || hi != 0 {
		t.Fatalf("nil SlotModel.Span = (%v, %v)", lo, hi)
	}
	if clone := nilModel.CloneForCommit(); clone.Count != 0 {
		t.Fatalf("nil CloneForCommit = %+v", clone)
	}

	// Uniform SlotModel with unsorted overrides (linear findOverride path), Pitch<=0 linear NearestLanding, and Span override bounds.
	um := &sidebarcore.SlotModel{
		Uniform: true,
		Count:   4,
		BaseY:   20,
		ItemH:   30,
		Pitch:   0, // forces linear fallback in NearestLanding
		Overrides: []sidebarcore.SlotOverride{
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
	cloneU := um.CloneForCommit()
	if len(cloneU.Overrides) != 2 {
		t.Fatalf("CloneForCommit uniform overrides = %d", len(cloneU.Overrides))
	}
	// Non-uniform SlotModel with out-of-range SlotAt and empty CloneForCommit.
	nu := &sidebarcore.SlotModel{Uniform: false, Count: 2, Slots: nil}
	if nu.SlotAt(1) != (sidebarcore.DragSlot{}) || nu.CloneForCommit().Slots != nil {
		t.Fatal("non-uniform empty Slots guard failed")
	}

	// RunVisibleIndices edge cases: NaN, qTop>qBottom, pitch<=0, disjoint above/below, exact boundary refinement.
	if lo, hi := sidebarcore.RunVisibleIndices(0, 10, 30, 0, 0, 100); lo != 0 || hi != 0 {
		t.Fatalf("pitch<=0 RunVisibleIndices = (%d, %d)", lo, hi)
	}
	if lo, hi := sidebarcore.RunVisibleIndices(float32(math.NaN()), 10, 30, 31, 0, 100); lo != 0 || hi != 0 {
		t.Fatalf("NaN firstY RunVisibleIndices = (%d, %d)", lo, hi)
	}
	if lo, hi := sidebarcore.RunVisibleIndices(0, 10, 30, 31, 500, 600); lo != 0 || hi != 0 {
		t.Fatalf("below run RunVisibleIndices = (%d, %d)", lo, hi)
	}
	if lo, hi := sidebarcore.RunVisibleIndices(200, 10, 30, 31, 0, 100); lo != 0 || hi != 0 {
		t.Fatalf("above run RunVisibleIndices = (%d, %d)", lo, hi)
	}
	// Query slicing exact gap between item 1 bottom (61) and item 2 top (62) returns empty.
	if lo, hi := sidebarcore.RunVisibleIndices(0, 5, 30, 32, 30.5, 31.5); lo != 0 || hi != 0 {
		t.Fatalf("strict gap RunVisibleIndices = (%d, %d), want (0, 0)", lo, hi)
	}

	// AddRowRange edge cases.
	if r := sidebarcore.AddRowRange(nil, 0, 5, 0); len(r) != 0 {
		t.Fatalf("totalRows<=0 AddRowRange = %+v", r)
	}
	if r := sidebarcore.AddRowRange(nil, 5, 3, 10); len(r) != 0 {
		t.Fatalf("start>=end AddRowRange = %+v", r)
	}
	ranges := sidebarcore.AddRowRange(nil, 5, 8, 10)
	ranges = sidebarcore.AddRowRange(ranges, -2, 6, 10) // inserts before & merges
	if len(ranges) != 1 || ranges[0] != (sidebarcore.RowRange{Start: 0, End: 8}) {
		t.Fatalf("merged AddRowRange = %+v", ranges)
	}

	// PredictScrollNearest & RevealTargetY edge cases.
	if got := sidebarcore.PredictScrollNearest(50, 10, 40, 100, -5); got != 0 {
		t.Fatalf("negative maxScroll PredictScrollNearest = %v", got)
	}
	if got := sidebarcore.PredictScrollNearest(50, 60, 90, 100, 200); got != 50 {
		t.Fatalf("visible PredictScrollNearest = %v, want 50", got)
	}
	if next, moved := sidebarcore.RevealTargetY(sidebarcore.Rect{Y: 0, H: 20}, sidebarcore.Rect{Y: 50, H: 40}, 10, 200, 8, 12); !moved || next != 60 {
		t.Fatalf("tall row RevealTargetY = (%v, %t), want (60, true)", next, moved)
	}
	if _, moved := sidebarcore.RevealTargetY(sidebarcore.Rect{Y: 0, H: 0}, sidebarcore.Rect{Y: 10, H: 20}, 0, 100, 8, 12); moved {
		t.Fatal("zero viewport height should not move")
	}

	// SlotVisibleRowRange invalid indices + AppendActiveVirtualRanges upward & downward shifts.
	tree := largeVirtualTree(20)
	if _, _, ok := sidebarcore.SlotVisibleRowRange(tree, true, sidebarcore.NodeWorktree, sidebarcore.DragSlot{PI: 99, WI: 0, RowStart: 0, RowEnd: 5, Y: 0, H: 100}, testMetrics, 0, 50); ok {
		t.Fatal("invalid PI SlotVisibleRowRange should return false")
	}
	if _, _, ok := sidebarcore.SlotVisibleRowRange(tree, true, sidebarcore.NodeWorktree, sidebarcore.DragSlot{PI: 0, WI: 99, RowStart: 0, RowEnd: 5, Y: 0, H: 100}, testMetrics, 0, 50); ok {
		t.Fatal("invalid WI SlotVisibleRowRange should return false")
	}
	if _, _, ok := sidebarcore.SlotVisibleRowRange(tree, true, sidebarcore.NodeProject, sidebarcore.DragSlot{PI: 99, RowStart: 0, RowEnd: 5, Y: 0, H: 100}, testMetrics, 0, 50); ok {
		t.Fatal("invalid project PI SlotVisibleRowRange should return false")
	}
	var scratch []sidebarcore.DragSlot
	projModel := sidebarcore.ComputeAnalyticalSlots(&scratch, tree, true, sidebarcore.DragScope{Kind: sidebarcore.NodeProject}, testMetrics, 240)
	// Active == target returns only active range; downward/upward shift exercises shifted loop.
	rSame := sidebarcore.AppendActiveVirtualRanges(nil, tree, true, 56, &projModel, testMetrics, 0, 0, 0, 0, 200)
	if len(rSame) == 0 {
		t.Fatal("AppendActiveVirtualRanges active==target returned empty")
	}
	rUp := sidebarcore.AppendActiveVirtualRanges(nil, tree, true, 56, &projModel, testMetrics, 1, 0, 0, 0, 300)
	if len(rUp) == 0 {
		t.Fatal("AppendActiveVirtualRanges upward returned empty")
	}

	// Siblings duplicate project ID, duplicate worktree ID, empty worktree ID, and NodeNone scope.
	if (sidebarcore.DragScope{}).MatchesSibling(sidebarcore.NodeNone, "", "", false) {
		t.Fatal("NodeNone MatchesSibling should be false")
	}
	dupSib := testTree{
		{id: "dup", open: true, worktrees: []testWorktree{{id: "w1", open: true, sessions: []testSession{{id: "a"}, {id: "b"}}}, {id: "w2", open: true}}},
		{id: "dup", open: true, worktrees: []testWorktree{{id: "w3", open: true}, {id: "w4", open: true}}},
		{id: "p2", open: true, worktrees: []testWorktree{
			{id: "dw", open: true, sessions: []testSession{{id: "x"}, {id: "y"}}},
			{id: "dw", open: true, sessions: []testSession{{id: "z"}, {id: "w"}}},
		}},
	}
	if _, ok := sidebarcore.ResolveSiblingContainer(dupSib, false, true, sidebarcore.DragScope{Kind: sidebarcore.NodeWorktree, ProjectID: "dup"}); ok {
		t.Fatal("duplicate project ID should fail worktree sibling resolution")
	}
	if _, ok := sidebarcore.ResolveSiblingContainer(dupSib, false, true, sidebarcore.DragScope{Kind: sidebarcore.NodeSession, ProjectID: "dup", WorktreeID: "w1", HasWorktree: true}); ok {
		t.Fatal("duplicate project ID should fail session sibling resolution")
	}
	if _, ok := sidebarcore.ResolveSiblingContainer(dupSib, false, true, sidebarcore.DragScope{Kind: sidebarcore.NodeSession, ProjectID: "p2", WorktreeID: "", HasWorktree: true}); ok {
		t.Fatal("empty worktree ID should fail session sibling resolution")
	}
	if _, ok := sidebarcore.ResolveSiblingContainer(dupSib, false, true, sidebarcore.DragScope{Kind: sidebarcore.NodeSession, ProjectID: "p2", WorktreeID: "dw", HasWorktree: true}); ok {
		t.Fatal("duplicate worktree ID should fail session sibling resolution")
	}
	if _, ok := sidebarcore.ResolveSiblingContainer(dupSib, false, true, sidebarcore.DragScope{Kind: sidebarcore.NodeNone}); ok {
		t.Fatal("NodeNone should fail sibling resolution")
	}
	// VerifySiblings & MatchPostCommitSiblings edge rejections.
	if idx, ok := sidebarcore.VerifySiblings(dupSib, false, true, sidebarcore.DragScope{Kind: sidebarcore.NodeProject}, "", []string{"dup", "dup", "p2"}); ok || idx != -1 {
		t.Fatal("empty itemID VerifySiblings should fail")
	}
	if idx, ok := sidebarcore.VerifySiblings(dupSib, false, true, sidebarcore.DragScope{Kind: sidebarcore.NodeProject}, "dup", []string{"dup", "dup", "p2"}); ok || idx != -1 {
		t.Fatal("duplicate itemID VerifySiblings should fail")
	}
	if got := sidebarcore.MatchPostCommitSiblings(dupSib, false, true, sidebarcore.DragScope{Kind: sidebarcore.NodeProject}, []string{"a", "b"}, 0, 0); got != sidebarcore.PostCommitMismatch {
		t.Fatalf("from==to MatchPostCommitSiblings = %v, want Mismatch", got)
	}
}
