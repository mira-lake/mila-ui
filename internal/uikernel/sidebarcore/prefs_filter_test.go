package sidebarcore_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
)

type testSession struct {
	id            string
	title         string
	tone          sidebarcore.SessionTone
	runtime       sidebarcore.SessionRuntime
	unread        bool
	activeWorkers int
	disabled      bool
	exiting       bool
}

type testWorktree struct {
	id       string
	branch   string
	node     string
	open     bool
	disabled bool
	sessions []testSession
}

type testProject struct {
	id        string
	label     string
	open      bool
	disabled  bool
	worktrees []testWorktree
	sessions  []testSession
}

type testTree []testProject

func (t testTree) ProjectCount() int { return len(t) }
func (t testTree) ProjectMeta(pi int) sidebarcore.ProjectMeta {
	p := &t[pi]
	return sidebarcore.ProjectMeta{
		ID:            p.id,
		Label:         p.label,
		Open:          p.open,
		Disabled:      p.disabled,
		WorktreeCount: len(p.worktrees),
		SessionCount:  len(p.sessions),
	}
}
func (t testTree) WorktreeCount(pi int) int { return len(t[pi].worktrees) }
func (t testTree) WorktreeMeta(pi, wi int) sidebarcore.WorktreeMeta {
	w := &t[pi].worktrees[wi]
	return sidebarcore.WorktreeMeta{
		ID:           w.id,
		Branch:       w.branch,
		Node:         w.node,
		Open:         w.open,
		Disabled:     w.disabled,
		SessionCount: len(w.sessions),
	}
}
func (t testTree) SessionCount(pi, wi int) int {
	if wi >= 0 {
		return len(t[pi].worktrees[wi].sessions)
	}
	return len(t[pi].sessions)
}
func (t testTree) SessionMeta(pi, wi, si int) sidebarcore.SessionMeta {
	var s *testSession
	if wi >= 0 {
		s = &t[pi].worktrees[wi].sessions[si]
	} else {
		s = &t[pi].sessions[si]
	}
	return sidebarcore.SessionMeta{
		ID:            s.id,
		Title:         s.title,
		Tone:          s.tone,
		Runtime:       s.runtime,
		Unread:        s.unread,
		ActiveWorkers: s.activeWorkers,
		Disabled:      s.disabled,
		Exiting:       s.exiting,
	}
}
func (t testTree) SetProjectOpen(pi int, open bool)      { t[pi].open = open }
func (t testTree) SetWorktreeOpen(pi, wi int, open bool) { t[pi].worktrees[wi].open = open }

var testMetrics = sidebarcore.LayoutMetrics{
	RowGap:          1,
	ProjectTopGap:   6,
	WorktreeTopGap:  4,
	ProjectHeight:   30,
	WorktreeHeight:  30,
	SessionHeight:   34,
	SessionIndent:   28,
	FlatIndent:      12,
	VirtualOverscan: 6,
}

func sampleTree() testTree {
	return testTree{
		{
			id: "p-main", label: "core", open: true,
			worktrees: []testWorktree{
				{
					id: "wt-main", branch: "main", node: "west1", open: true,
					sessions: []testSession{
						{id: "s-run", title: "Build pipeline", tone: sidebarcore.ToneRunning, runtime: sidebarcore.RuntimeKindAgent, activeWorkers: 2},
						{id: "s-unread", title: "Release notes", tone: sidebarcore.ToneIdle, runtime: sidebarcore.RuntimeKindCLI, unread: true},
						{id: "s-hib", title: "Old draft", tone: sidebarcore.ToneHibernated, runtime: sidebarcore.RuntimeKindAgent},
					},
				},
				{
					id: "wt-feat", branch: "feat/search", open: false,
					sessions: []testSession{
						{id: "s-wait", title: "Needs approval", tone: sidebarcore.ToneWaiting, runtime: sidebarcore.RuntimeKindAgent},
						{id: "s-err", title: "Broken compile", tone: sidebarcore.ToneError, runtime: sidebarcore.RuntimeKindCLI, activeWorkers: 1},
						{id: "s-exit", title: "Exiting error", tone: sidebarcore.ToneError, exiting: true},
					},
				},
				{
					id: "wt-empty", branch: "chore/empty", open: false,
				},
			},
		},
		{
			id: "p-notes", label: "notes", open: true,
			sessions: []testSession{
				{id: "s-idle", title: "Scratch pad", tone: sidebarcore.ToneIdle, runtime: sidebarcore.RuntimeKindAgent},
				{id: "s-legacy", title: "Legacy unread", tone: sidebarcore.ToneUnread, runtime: sidebarcore.RuntimeKindCLI},
			},
		},
	}
}

func TestModelTonesKeysAndMetrics(t *testing.T) {
	if !sidebarcore.ToneError.NeedsAttention(false, false) ||
		!sidebarcore.ToneWaiting.NeedsAttention(false, false) ||
		!sidebarcore.ToneInterrupting.NeedsAttention(false, false) ||
		!sidebarcore.ToneUnread.NeedsAttention(false, false) ||
		!sidebarcore.ToneIdle.NeedsAttention(false, true) ||
		sidebarcore.ToneIdle.NeedsAttention(false, false) ||
		sidebarcore.ToneError.NeedsAttention(true, true) {
		t.Fatal("NeedsAttention tone classification mismatch")
	}

	ranks := []int{
		sidebarcore.ToneError.Rank(false),
		sidebarcore.ToneWaiting.Rank(false),
		sidebarcore.ToneInterrupting.Rank(false),
		sidebarcore.ToneRunning.Rank(false),
		sidebarcore.ToneAgents.Rank(false),
		sidebarcore.ToneUnread.Rank(false),
		sidebarcore.ToneIdle.Rank(true),
		sidebarcore.ToneIdle.Rank(false),
		sidebarcore.ToneHibernated.Rank(false),
		sidebarcore.ToneOffline.Rank(false),
		sidebarcore.ToneUnknown.Rank(false),
	}
	wantRanks := []int{0, 1, 1, 2, 3, 4, 4, 5, 6, 7, 7}
	if !slices.Equal(ranks, wantRanks) {
		t.Fatalf("Tone.Rank = %v, want %v", ranks, wantRanks)
	}

	if !(sidebarcore.SessionMeta{}).Interactive(false) ||
		(sidebarcore.SessionMeta{Disabled: true}).Interactive(false) ||
		(sidebarcore.SessionMeta{Exiting: true}).Interactive(false) ||
		(sidebarcore.SessionMeta{}).Interactive(true) {
		t.Fatal("SessionMeta.Interactive mismatch")
	}

	// Row keys and collision safety.
	var zero sidebarcore.NodeID
	if zero.Valid() || zero.RowKey() != "" {
		t.Fatalf("zero NodeID = (%v, %q)", zero.Valid(), zero.RowKey())
	}
	pID := sidebarcore.ProjectNodeID("alpha")
	wID := sidebarcore.WorktreeNodeID("alpha", "main")
	sDirect := sidebarcore.SessionNodeID("alpha", "", false, "s1")
	sWT := sidebarcore.SessionNodeID("alpha", "main", true, "s1")
	if !pID.Valid() || pID.RowKey() != "p:k-alpha" {
		t.Fatalf("project RowKey = %q", pID.RowKey())
	}
	if !wID.Valid() || wID.RowKey() != "w:k-5:alpha/main" {
		t.Fatalf("worktree RowKey = %q", wID.RowKey())
	}
	if sDirect.RowKey() != "s:d-5:alpha/s1" || sWT.RowKey() != "s:w-5:alpha/4:main/s1" {
		t.Fatalf("session RowKeys = (%q, %q)", sDirect.RowKey(), sWT.RowKey())
	}
	// Embedded delimiter / empty / long / control character hashing must never collide.
	if sidebarcore.WorktreeRowKey("a/b", "c") == sidebarcore.WorktreeRowKey("a", "b/c") {
		t.Fatal("WorktreeRowKey collided on slash boundary")
	}
	if sidebarcore.ProjectRowKey("") == sidebarcore.ProjectRowKey("a") {
		t.Fatal("ProjectRowKey empty collided")
	}
	long := strings.Repeat("x", 60)
	if !strings.HasPrefix(sidebarcore.ProjectRowKey(long), "p:h-") ||
		!strings.HasPrefix(sidebarcore.WorktreeRowKey("a\nb", "c"), "w:h-") ||
		!strings.HasPrefix(sidebarcore.SessionRowKey("a\x00b", "", false, "s"), "s:dh-") ||
		!strings.HasPrefix(sidebarcore.SessionRowKey("a", "b\x7fc", true, "s"), "s:wh-") {
		t.Fatal("dirty/long key did not hash")
	}
	if sidebarcore.HashKeyParts("h:", "a", "bc") == sidebarcore.HashKeyParts("h:", "ab", "c") {
		t.Fatal("HashKeyParts collided across framing boundary")
	}

	if testMetrics.SessionPitch() != 35 ||
		testMetrics.SlotGap(sidebarcore.NodeProject) != 7 ||
		testMetrics.SlotGap(sidebarcore.NodeWorktree) != 5 ||
		testMetrics.SlotGap(sidebarcore.NodeSession) != 1 {
		t.Fatal("LayoutMetrics pitch/slot gap mismatch")
	}
}

func TestPrefsCloneAndActions(t *testing.T) {
	// Oversized empty backing arrays must be released to nil by Clone, while
	// preserving baseline persisted hidden_projects entries (including empty ID).
	highCap := make([]string, 0, 64)
	dirty := sidebarcore.Prefs{
		Sort:             "unknown-sort",
		UnreadFilter:     "bogus",
		WorkersFilter:    "bogus",
		ExcludedStatuses: highCap,
		ExcludedRuntimes: []string{"cli", "agent"},
		HiddenProjects:   map[string]bool{"": true, "p-false": false, "p-hidden": true},
	}
	if dirty.EffectiveSort() != sidebarcore.SortRecent ||
		sidebarcore.UnreadMode(dirty.UnreadFilter) != sidebarcore.UnreadAll ||
		sidebarcore.WorkersMode(dirty.WorkersFilter) != sidebarcore.WorkersAll {
		t.Fatalf("invalid tokens did not resolve to defaults: %+v", dirty)
	}
	cloned := dirty.Clone()
	if cloned.ExcludedStatuses != nil || cap(cloned.ExcludedStatuses) != 0 {
		t.Fatalf("Clone retained empty high-cap ExcludedStatuses: cap=%d", cap(cloned.ExcludedStatuses))
	}
	if len(cloned.HiddenProjects) != 2 || !cloned.HiddenProjects["p-hidden"] || !cloned.HiddenProjects[""] {
		t.Fatalf("Clone HiddenProjects = %v, want {p-hidden:true, \"\":true}", cloned.HiddenProjects)
	}
	if cloned.IsProjectVisible("") || cloned.IsProjectVisible("p-hidden") || !cloned.IsProjectVisible("p-other") {
		t.Fatal("IsProjectVisible persisted empty/hidden mismatch")
	}

	// False-only HiddenProjects compacts to nil on Clone.
	falseOnly := sidebarcore.Prefs{
		ExcludedRuntimes: make([]string, 0, 32),
		HiddenProjects:   map[string]bool{"x": false},
	}.Clone()
	if falseOnly.ExcludedRuntimes != nil || cap(falseOnly.ExcludedRuntimes) != 0 || falseOnly.HiddenProjects != nil {
		t.Fatalf("Clone false-only = %+v", falseOnly)
	}

	// Nil pointer guards.
	var nilPrefs *sidebarcore.Prefs
	if nilPrefs.SwitchToManualSort() {
		t.Fatal("nil SwitchToManualSort returned true")
	}
	nilPrefs.SetStatusIncluded(sidebarcore.StatusIdle, false)
	nilPrefs.SetRuntimeIncluded(sidebarcore.RuntimeCLI, false)
	nilPrefs.SetProjectVisible("p1", false)
	nilPrefs.ShowAllProjects(1, func(int) string { return "p1" })
	nilPrefs.PruneHiddenProjects(1, func(int) string { return "p1" })
	nilPrefs.ClearFilters()
	nilPrefs.ResetView()

	// Setters, empty IDs, ShowAllProjects, PruneHiddenProjects.
	var p sidebarcore.Prefs
	p.SetStatusIncluded("", false)
	p.SetRuntimeIncluded("", false)
	p.SetProjectVisible("", false)
	p.SetProjectVisible("p1", true) // on empty map
	if p.HiddenProjects != nil || p.HasAnyHiddenProject() {
		t.Fatal("empty mutations dirtied Prefs")
	}
	p.SetProjectVisible("p1", false)
	p.SetProjectVisible("p2", false)
	if !p.HasAnyHiddenProject() {
		t.Fatal("HasAnyHiddenProject = false, want true")
	}
	ids := []string{"p1", "", "p3"}
	idAt := func(i int) string { return ids[i] }
	if got := p.HiddenProjectCount(len(ids), idAt); got != 1 {
		t.Fatalf("HiddenProjectCount = %d, want 1", got)
	}
	if got := p.HiddenProjectCount(0, nil); got != 0 {
		t.Fatalf("HiddenProjectCount(0, nil) = %d, want 0", got)
	}
	p.PruneHiddenProjects(len(ids), idAt)
	if len(p.HiddenProjects) != 1 || !p.HiddenProjects["p1"] {
		t.Fatalf("PruneHiddenProjects = %v, want {p1:true}", p.HiddenProjects)
	}
	p.ShowAllProjects(len(ids), idAt)
	if p.HiddenProjects != nil {
		t.Fatalf("ShowAllProjects left map: %v", p.HiddenProjects)
	}
	p.SetProjectVisible("p9", false)
	p.PruneHiddenProjects(0, nil)
	if p.HiddenProjects != nil {
		t.Fatalf("PruneHiddenProjects(0, nil) did not clear map: %v", p.HiddenProjects)
	}

	// IsPureAttentionFilter
	p = sidebarcore.Prefs{AttentionOnly: true}
	if !p.IsPureAttentionFilter("   ") {
		t.Fatal("expected pure attention filter")
	}
	if p.IsPureAttentionFilter("q") {
		t.Fatal("search query should disable pure attention filter")
	}
	p.HideHibernated = true
	if p.IsPureAttentionFilter("") {
		t.Fatal("HideHibernated should disable pure attention filter")
	}

	// DisplayControls + ApplyViewMenuAction coverage.
	dc := sidebarcore.DisplayControls{
		Worktrees:       true,
		WorktreeGuides:  true,
		WorktreeNodes:   true,
		WorkerBadges:    true,
		RuntimeTag:      true,
		HoverCard:       true,
		RevealHighlight: true,
	}
	var mp sidebarcore.Prefs
	if total, vis := dc.DisplayProps(mp); total != 5 || vis != 5 || dc.IsModified(mp) || dc.IsViewModified(mp, 0) {
		t.Fatalf("default DisplayControls = (%d, %d, mod=%v)", total, vis, dc.IsModified(mp))
	}
	dc.ShowAllDisplayProps(nil)
	dc.ResetControlledView(nil)
	if changed, act := sidebarcore.ApplyViewMenuAction(nil, "sort-name"); changed || act != "" {
		t.Fatal("nil ApplyViewMenuAction mutated")
	}

	actions := []string{
		"sort-name", "sort-status", "sort-recent", "sort-recent",
		"f-st-run", "f-st-wait", "f-st-idle", "f-st-hib",
		"f-rt-agent", "f-rt-cli",
		"f-unread-yes", "f-unread-yes", "f-unread-no", "f-unread-no",
		"f-workers-yes", "f-workers-yes", "f-workers-no", "f-workers-no",
		"vis-guides", "vis-nodes", "vis-workers", "vis-runtime", "vis-hover",
		"sw-worktrees", "sw-hide-hib", "sw-hide-empty", "sw-reveal-highlight",
		"proj-vis:p1", "proj-vis:", "unknown-action",
	}
	for _, id := range actions {
		_, _ = sidebarcore.ApplyViewMenuAction(&mp, id)
	}
	if !dc.IsModified(mp) || !dc.IsViewModified(mp, 1) {
		t.Fatal("expected modified state after toggles")
	}
	for _, hostAct := range []string{"act-expand-all", "act-mark-all-read", "act-open-settings"} {
		changed, got := sidebarcore.ApplyViewMenuAction(&mp, hostAct)
		if changed || got != hostAct {
			t.Fatalf("ApplyViewMenuAction(%q) = (%v, %q)", hostAct, changed, got)
		}
	}
	dc.ResetControlledView(&mp)
	if dc.IsModified(mp) || mp.ActiveFacetCount() != 0 || mp.HiddenProjects != nil {
		t.Fatalf("ResetControlledView left state: %+v", mp)
	}
	// ResetView & ClearFilters & SwitchToManualSort.
	mp.Sort = sidebarcore.SortName
	mp.AttentionOnly = true
	mp.SectionCollapsed = true
	mp.HideWorktrees = false
	mp.HideHibernated = true
	mp.HideEmptyWorktrees = true
	mp.SetStatusIncluded(sidebarcore.StatusIdle, false)
	mp.SetRuntimeIncluded(sidebarcore.RuntimeCLI, false)
	mp.UnreadFilter = sidebarcore.UnreadOnly
	mp.WorkersFilter = sidebarcore.WorkersWith
	mp.SetProjectVisible("p1", false)
	if mp.ActiveFacetCount() != 4 || mp.ActiveViewFilterCount(len(ids), idAt) != 7 {
		t.Fatalf("ActiveFacetCount=%d ActiveViewFilterCount=%d", mp.ActiveFacetCount(), mp.ActiveViewFilterCount(len(ids), idAt))
	}
	mp.SetProjectVisible("p1", true)
	if mp.HiddenProjects != nil {
		t.Fatalf("SetProjectVisible(true) did not normalize to nil: %v", mp.HiddenProjects)
	}
	mp.HideWorktrees = true
	if !mp.SwitchToManualSort() || mp.SwitchToManualSort() {
		t.Fatal("SwitchToManualSort transition mismatch")
	}
	if !mp.HasActiveFilters(len(ids), idAt) {
		t.Fatal("HasActiveFilters = false")
	}
	mp.ClearFilters()
	if mp.HasActiveFilters(len(ids), idAt) || mp.Sort != sidebarcore.SortManual || !mp.SectionCollapsed {
		t.Fatalf("ClearFilters unexpected state: %+v", mp)
	}
	mp.AttentionOnly = true
	mp.ResetView()
	if mp.EffectiveSort() != sidebarcore.SortRecent || !mp.AttentionOnly || !mp.SectionCollapsed || !mp.ShowWorktrees() {
		t.Fatalf("ResetView unexpected state: %+v", mp)
	}
}

func TestFilterTreeAndSignatureInvalidation(t *testing.T) {
	tree := sampleTree()
	if got := sidebarcore.AttentionCount(tree); got != 4 {
		t.Fatalf("AttentionCount = %d, want 4", got)
	}
	if !sidebarcore.HasUnreadSessions(tree) {
		t.Fatal("HasUnreadSessions = false, want true")
	}
	noUnread := testTree{{id: "p", sessions: []testSession{{id: "s", tone: sidebarcore.ToneIdle}, {id: "e", tone: sidebarcore.ToneUnread, exiting: true}}}}
	if sidebarcore.HasUnreadSessions(noUnread) {
		t.Fatal("HasUnreadSessions should ignore exiting sessions")
	}

	// Unfiltered pass-through.
	var overrides map[string]*bool
	var lastSig sidebarcore.FilterSignature
	filtered, dec := sidebarcore.FilterTree(tree, "", sidebarcore.Prefs{}, &overrides, &lastSig)
	if !dec.PassThrough || dec.Filtering || filtered != nil {
		t.Fatalf("unfiltered pass-through = (%v, %+v)", filtered, dec)
	}

	// AttentionOnly auto-switches to status sort and reveals collapsed matching worktree.
	prefs := sidebarcore.Prefs{AttentionOnly: true}
	filtered, dec = sidebarcore.FilterTree(tree, "", prefs, &overrides, &lastSig)
	if dec.PassThrough || !dec.Filtering || dec.EffectiveSort != sidebarcore.SortStatus {
		t.Fatalf("AttentionOnly decision = %+v", dec)
	}
	if len(filtered) != 2 || len(filtered[0].Worktrees) != 2 {
		t.Fatalf("AttentionOnly filtered = %+v", filtered)
	}
	// Within wt-feat, error sorts before waiting.
	featSessions := filtered[0].Worktrees[1].SessionIndices
	if !slices.Equal(featSessions, []int{1, 0}) {
		t.Fatalf("AttentionOnly featSessions = %v, want [1 0] (s-err, s-wait)", featSessions)
	}
	if filtered[0].Worktrees[1].OpenOverride == nil || !*filtered[0].Worktrees[1].OpenOverride {
		t.Fatal("expected open override for matched worktree")
	}
	// Collapse override persists on identical signature and across display-only
	// toggles (HideHibernated, HideEmptyWorktrees, HideWorktrees), resets on
	// query/facet change, and re-opens on ExpandAllOverrides.
	*filtered[0].Worktrees[1].OpenOverride = false
	filtered2, _ := sidebarcore.FilterTree(tree, "", prefs, &overrides, &lastSig)
	if *filtered2[0].Worktrees[1].OpenOverride {
		t.Fatal("collapsed override did not persist")
	}
	prefs.HideHibernated = true
	prefs.HideEmptyWorktrees = true
	filteredDisp, _ := sidebarcore.FilterTree(tree, "", prefs, &overrides, &lastSig)
	if *filteredDisp[0].Worktrees[1].OpenOverride {
		t.Fatal("display-only toggles should preserve manual collapse override")
	}
	sidebarcore.ExpandAllOverrides(overrides)
	if !*filteredDisp[0].Worktrees[1].OpenOverride {
		t.Fatal("ExpandAllOverrides did not re-open override")
	}
	*filteredDisp[0].Worktrees[1].OpenOverride = false
	prefs.SetStatusIncluded(sidebarcore.StatusHibernated, false)
	filtered3, _ := sidebarcore.FilterTree(tree, "", prefs, &overrides, &lastSig)
	if !*filtered3[0].Worktrees[1].OpenOverride {
		t.Fatal("changing facet filter did not invalidate FilterOpenOverrides")
	}

	// Cross-project same worktree ID must not share disclosure override pointers.
	sharedWT := testTree{
		{id: "proj-a", label: "Alpha", worktrees: []testWorktree{{id: "main", branch: "main", sessions: []testSession{{id: "a1", title: "needle", tone: sidebarcore.ToneRunning}}}}},
		{id: "proj-b", label: "Beta", worktrees: []testWorktree{{id: "main", branch: "main", sessions: []testSession{{id: "b1", title: "needle", tone: sidebarcore.ToneRunning}}}}},
	}
	var sharedOv map[string]*bool
	var sharedSig sidebarcore.FilterSignature
	sharedOut, _ := sidebarcore.FilterTree(sharedWT, "needle", sidebarcore.Prefs{}, &sharedOv, &sharedSig)
	if len(sharedOut) != 2 || sharedOut[0].Worktrees[0].OpenOverride == sharedOut[1].Worktrees[0].OpenOverride {
		t.Fatal("same worktree ID across distinct projects shared one override pointer")
	}
	*sharedOut[0].Worktrees[0].OpenOverride = false
	sharedOut2, _ := sidebarcore.FilterTree(sharedWT, "needle", sidebarcore.Prefs{}, &sharedOv, &sharedSig)
	if *sharedOut2[0].Worktrees[0].OpenOverride || !*sharedOut2[1].Worktrees[0].OpenOverride {
		t.Fatal("collapsing proj-a/main leaked into proj-b/main")
	}

	// Empty-ID and duplicate-ID rows receive unshared fresh overrides and never
	// transfer folds when a new row is inserted before them.
	unidentTree := testTree{
		{id: "", label: "Anon", worktrees: []testWorktree{{id: "wt", branch: "b", sessions: []testSession{{id: "s1", title: "hit", tone: sidebarcore.ToneRunning}}}}},
		{id: "dup", label: "Dup1", sessions: []testSession{{id: "s2", title: "hit", tone: sidebarcore.ToneRunning}}},
		{id: "dup", label: "Dup2", sessions: []testSession{{id: "s3", title: "hit", tone: sidebarcore.ToneRunning}}},
	}
	var unidentOv map[string]*bool
	var unidentSig sidebarcore.FilterSignature
	u1, _ := sidebarcore.FilterTree(unidentTree, "hit", sidebarcore.Prefs{}, &unidentOv, &unidentSig)
	if u1[1].OpenOverride == u1[2].OpenOverride {
		t.Fatal("duplicate project IDs shared an override pointer")
	}
	*u1[0].OpenOverride = false
	prepended := append(testTree{{id: "", label: "Inserted", sessions: []testSession{{id: "s0", title: "hit", tone: sidebarcore.ToneRunning}}}}, unidentTree...)
	u2, _ := sidebarcore.FilterTree(prepended, "hit", sidebarcore.Prefs{}, &unidentOv, &unidentSig)
	if !*u2[0].OpenOverride {
		t.Fatal("inserting before empty-ID project transferred stale collapse override")
	}
	if len(unidentOv) != 0 {
		t.Fatalf("unidentifiable rows populated override map: %v", unidentOv)
	}

	// Long-lived unchanged signature prunes removed project/worktree IDs while
	// keeping still-present manual folds.
	var pruneOv map[string]*bool
	var pruneSig sidebarcore.FilterSignature
	keepProj := testProject{id: "keep", label: "Keep", sessions: []testSession{{id: "ks", title: "Keep", tone: sidebarcore.ToneError}}}
	attnPrefs := sidebarcore.Prefs{AttentionOnly: true}
	pInit, _ := sidebarcore.FilterTree(testTree{keepProj}, "", attnPrefs, &pruneOv, &pruneSig)
	*pInit[0].OpenOverride = false
	for i := range 200 {
		ephemeral := testProject{
			id:        fmt.Sprintf("ep-%d", i),
			label:     "Ep",
			worktrees: []testWorktree{{id: "wt", branch: "b", sessions: []testSession{{id: "es", title: "E", tone: sidebarcore.ToneError}}}},
		}
		res, _ := sidebarcore.FilterTree(testTree{keepProj, ephemeral}, "", attnPrefs, &pruneOv, &pruneSig)
		if *res[0].OpenOverride {
			t.Fatalf("iter %d lost manual collapse on retained project", i)
		}
	}
	if len(pruneOv) > 3 {
		t.Fatalf("override map grew unboundedly under churn: len=%d", len(pruneOv))
	}

	// Clearing filter clears overrides.
	_, dec = sidebarcore.FilterTree(tree, "", sidebarcore.Prefs{}, &overrides, &lastSig)
	if !dec.PassThrough || len(overrides) != 0 || lastSig.Active {
		t.Fatalf("clearing filter did not reset overrides: len=%d active=%v", len(overrides), lastSig.Active)
	}

	// Plain branch match keeps all sessions under matching branch when no facets/hide-hibernated are active.
	filtered, dec = sidebarcore.FilterTree(tree, "FEAT/SEARCH", sidebarcore.Prefs{}, &overrides, &lastSig)
	if len(filtered) != 1 || len(filtered[0].Worktrees) != 1 || len(filtered[0].Worktrees[0].SessionIndices) != 3 {
		t.Fatalf("branch match = %+v", filtered)
	}

	// Unicode query + CompareFold + HideEmptyWorktrees + HiddenProjects + Name sort + empty ID fallback.
	uniTree := testTree{
		{
			id: "", label: "项目", open: true,
			worktrees: []testWorktree{
				{id: "", branch: "main", open: true, sessions: []testSession{
					{id: "b", title: "Ümlaut", tone: sidebarcore.ToneIdle},
					{id: "a", title: "äpfel", tone: sidebarcore.ToneIdle},
				}},
				{id: "empty-wt", branch: "empty", open: true},
			},
		},
		{id: "hidden-p", label: "hidden", open: true, sessions: []testSession{{id: "h1", title: "Ümlaut"}}},
	}
	uPrefs := sidebarcore.Prefs{
		Sort:               sidebarcore.SortName,
		HideEmptyWorktrees: true,
		HiddenProjects:     map[string]bool{"hidden-p": true},
	}
	uOut, uDec := sidebarcore.FilterTree(uniTree, "  üMLAUT ", uPrefs, &overrides, &lastSig)
	if !uDec.Filtering || len(uOut) != 1 || len(uOut[0].Worktrees) != 1 || len(uOut[0].Worktrees[0].SessionIndices) != 1 {
		t.Fatalf("unicode filter = %+v", uOut)
	}
	if uOut[0].OpenOverride == nil || uOut[0].Worktrees[0].OpenOverride == nil {
		t.Fatal("empty-ID fallback overrides were nil")
	}

	// Facet edge cases: unread/read, workers with/without, runtime, uncategorized tones.
	if sidebarcore.SessionMatches(sidebarcore.Prefs{UnreadFilter: sidebarcore.UnreadOnly}, sidebarcore.SessionMeta{Tone: sidebarcore.ToneIdle}, "", "", "") {
		t.Fatal("UnreadOnly matched read session")
	}
	if sidebarcore.SessionMatches(sidebarcore.Prefs{UnreadFilter: sidebarcore.ReadOnly}, sidebarcore.SessionMeta{Tone: sidebarcore.ToneUnread}, "", "", "") {
		t.Fatal("ReadOnly matched unread session")
	}
	if sidebarcore.SessionMatches(sidebarcore.Prefs{WorkersFilter: sidebarcore.WorkersWith}, sidebarcore.SessionMeta{Tone: sidebarcore.ToneIdle, ActiveWorkers: 0}, "", "", "") {
		t.Fatal("WorkersWith matched 0 workers")
	}
	if sidebarcore.SessionMatches(sidebarcore.Prefs{WorkersFilter: sidebarcore.WorkersWithout}, sidebarcore.SessionMeta{Tone: sidebarcore.ToneIdle, ActiveWorkers: 1}, "", "", "") {
		t.Fatal("WorkersWithout matched active workers")
	}
	var exclAgent sidebarcore.Prefs
	exclAgent.SetRuntimeIncluded(sidebarcore.RuntimeAgent, false)
	if sidebarcore.SessionMatches(exclAgent, sidebarcore.SessionMeta{Tone: sidebarcore.ToneIdle, Runtime: sidebarcore.RuntimeKindAgent}, "", "", "") {
		t.Fatal("excluded Agent runtime matched")
	}
	var exclCLI sidebarcore.Prefs
	exclCLI.SetRuntimeIncluded(sidebarcore.RuntimeCLI, false)
	if sidebarcore.SessionMatches(exclCLI, sidebarcore.SessionMeta{Tone: sidebarcore.ToneIdle, Runtime: sidebarcore.RuntimeKindCLI}, "", "", "") {
		t.Fatal("excluded CLI runtime matched")
	}
	var exclRun sidebarcore.Prefs
	exclRun.SetStatusIncluded(sidebarcore.StatusRunning, false)
	if sidebarcore.SessionMatches(exclRun, sidebarcore.SessionMeta{Tone: sidebarcore.ToneUnknown}, "", "", "") {
		t.Fatal("uncategorized tone matched while status facet narrowed")
	}
	if !sidebarcore.SessionMatches(sidebarcore.Prefs{}, sidebarcore.SessionMeta{Tone: sidebarcore.ToneOffline}, "", "", "") {
		t.Fatal("uncategorized tone failed when all status facets included")
	}
	if sidebarcore.CompareSessions(sidebarcore.SessionMeta{Title: "A"}, sidebarcore.SessionMeta{Title: "B"}, sidebarcore.SortRecent) != 0 {
		t.Fatal("CompareSessions on SortRecent should return 0")
	}
	if sidebarcore.CompareFold("alpha", "BETA") >= 0 || sidebarcore.CompareFold("a", "ab") >= 0 || sidebarcore.CompareFold("Ü", "ü") != 0 {
		t.Fatal("CompareFold ordering mismatch")
	}
	if !sidebarcore.ContainsFold("Hello World", "world") || sidebarcore.ContainsFold("hi", "longer") || !sidebarcore.ContainsFold("Über", "üb") {
		t.Fatal("ContainsFold mismatch")
	}
	if sidebarcore.FilterOverridePtr(nil, "k") != nil || sidebarcore.FilterOverridePtr(&overrides, "") != nil {
		t.Fatal("FilterOverridePtr should reject nil map ptr or empty key")
	}
	// SyncFilterOverrides with nil lastSig should not panic.
	sidebarcore.SyncFilterOverrides(overrides, nil, dec)
}

func TestLabelsFormatting(t *testing.T) {
	if got := sidebarcore.NormalizeNodeLabel("  west1 \t"); got != "west1" {
		t.Fatalf("NormalizeNodeLabel = %q", got)
	}
	if !sidebarcore.NeedsUnreadWrap(sidebarcore.ToneIdle, true) || sidebarcore.NeedsUnreadWrap(sidebarcore.ToneUnread, true) || sidebarcore.NeedsUnreadWrap(sidebarcore.ToneIdle, false) {
		t.Fatal("NeedsUnreadWrap mismatch")
	}
	s, w, r := sidebarcore.WorktreeLabelFlags(2, true, false, 3, 1)
	if !s || !w || !r {
		t.Fatalf("WorktreeLabelFlags = (%v,%v,%v)", s, w, r)
	}
	s, w, r = sidebarcore.WorktreeLabelFlags(0, true, true, 3, 0)
	if s || w || r {
		t.Fatalf("WorktreeLabelFlags hidden = (%v,%v,%v)", s, w, r)
	}
	b, sw, u, p := sidebarcore.SessionLabelFlags("feat", false, 2, sidebarcore.ToneIdle, true, true)
	if !b || !sw || !u || !p {
		t.Fatalf("SessionLabelFlags = (%v,%v,%v,%v)", b, sw, u, p)
	}
	if got := sidebarcore.FormatWorktreeLabel(sidebarcore.WorktreeLabelParts{Branch: "main"}); got != "main" {
		t.Fatalf("plain FormatWorktreeLabel = %q", got)
	}
	if got := sidebarcore.FormatWorktreeLabel(sidebarcore.WorktreeLabelParts{
		Branch: "main", Node: "west1", ShellText: "2 shells", WorkersText: "3 workers", RunningText: "1 running",
	}); got != "main · west1 · 2 shells · 3 workers · 1 running" {
		t.Fatalf("full FormatWorktreeLabel = %q", got)
	}
	if got := sidebarcore.FormatSessionLabel(sidebarcore.SessionLabelParts{
		Title: "Audit", BranchText: "feat", WorkersText: "2 workers", StatusText: "Running",
	}); got != "Audit · feat · 2 workers · Running" {
		t.Fatalf("full FormatSessionLabel = %q", got)
	}
	if got := sidebarcore.FormatSessionLabel(sidebarcore.SessionLabelParts{
		Title: "Audit", StatusText: "Idle",
	}); got != "Audit · Idle" {
		t.Fatalf("plain FormatSessionLabel = %q", got)
	}
	// Ensure fmt import used cleanly for formatting checks.
	_ = fmt.Sprint(sidebarcore.Prefs{})
}
