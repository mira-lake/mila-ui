package sidebarcore

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

type testSession struct {
	id            string
	title         string
	tone          SessionTone
	runtime       SessionRuntime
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
func (t testTree) ProjectMeta(pi int) ProjectMeta {
	p := &t[pi]
	return ProjectMeta{
		ID:            p.id,
		Label:         p.label,
		Open:          p.open,
		Disabled:      p.disabled,
		WorktreeCount: len(p.worktrees),
		SessionCount:  len(p.sessions),
	}
}
func (t testTree) WorktreeCount(pi int) int { return len(t[pi].worktrees) }
func (t testTree) WorktreeMeta(pi, wi int) WorktreeMeta {
	w := &t[pi].worktrees[wi]
	return WorktreeMeta{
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
func (t testTree) SessionMeta(pi, wi, si int) SessionMeta {
	var s *testSession
	if wi >= 0 {
		s = &t[pi].worktrees[wi].sessions[si]
	} else {
		s = &t[pi].sessions[si]
	}
	return SessionMeta{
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

var testMetrics = LayoutMetrics{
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
						{id: "s-run", title: "Build pipeline", tone: ToneRunning, runtime: SessionRuntime("agent"), activeWorkers: 2},
						{id: "s-unread", title: "Release notes", tone: ToneIdle, runtime: RuntimeKindCLI, unread: true},
						{id: "s-hib", title: "Old draft", tone: ToneHibernated, runtime: SessionRuntime("agent")},
					},
				},
				{
					id: "wt-feat", branch: "feat/search", open: false,
					sessions: []testSession{
						{id: "s-wait", title: "Needs approval", tone: ToneWaiting, runtime: SessionRuntime("agent")},
						{id: "s-err", title: "Broken compile", tone: ToneError, runtime: RuntimeKindCLI, activeWorkers: 1},
						{id: "s-exit", title: "Exiting error", tone: ToneError, exiting: true},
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
				{id: "s-idle", title: "Scratch pad", tone: ToneIdle, runtime: SessionRuntime("agent")},
				{id: "s-legacy", title: "Legacy unread", tone: ToneUnread, runtime: RuntimeKindCLI},
			},
		},
	}
}

func TestModelTonesKeysAndMetrics(t *testing.T) {
	if !ToneError.NeedsAttention(false, false) ||
		!ToneWaiting.NeedsAttention(false, false) ||
		!ToneInterrupting.NeedsAttention(false, false) ||
		!ToneUnread.NeedsAttention(false, false) ||
		!ToneIdle.NeedsAttention(false, true) ||
		ToneIdle.NeedsAttention(false, false) ||
		ToneError.NeedsAttention(true, true) {
		t.Fatal("NeedsAttention tone classification mismatch")
	}

	ranks := []int{
		ToneError.Rank(false),
		ToneWaiting.Rank(false),
		ToneInterrupting.Rank(false),
		ToneRunning.Rank(false),
		ToneAgents.Rank(false),
		ToneUnread.Rank(false),
		ToneIdle.Rank(true),
		ToneIdle.Rank(false),
		ToneHibernated.Rank(false),
		SessionTone("offline").Rank(false),
		SessionTone("unknown").Rank(false),
	}
	wantRanks := []int{0, 1, 1, 2, 3, 4, 4, 5, 6, 7, 7}
	if !slices.Equal(ranks, wantRanks) {
		t.Fatalf("Tone.Rank = %v, want %v", ranks, wantRanks)
	}

	if !(SessionMeta{}).Interactive(false) ||
		(SessionMeta{Disabled: true}).Interactive(false) ||
		(SessionMeta{Exiting: true}).Interactive(false) ||
		(SessionMeta{}).Interactive(true) {
		t.Fatal("SessionMeta.Interactive mismatch")
	}

	// Row keys and collision safety.
	var zero NodeID
	if zero.Valid() || zero.RowKey() != "" {
		t.Fatalf("zero NodeID = (%v, %q)", zero.Valid(), zero.RowKey())
	}
	pID := ProjectNodeID("alpha")
	wID := WorktreeNodeID("alpha", "main")
	sDirect := SessionNodeID("alpha", "", false, "s1")
	sWT := SessionNodeID("alpha", "main", true, "s1")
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
	if WorktreeRowKey("a/b", "c") == WorktreeRowKey("a", "b/c") {
		t.Fatal("WorktreeRowKey collided on slash boundary")
	}
	if ProjectRowKey("") == ProjectRowKey("a") {
		t.Fatal("ProjectRowKey empty collided")
	}
	long := strings.Repeat("x", 60)
	if !strings.HasPrefix(ProjectRowKey(long), "p:h-") ||
		!strings.HasPrefix(WorktreeRowKey("a\nb", "c"), "w:h-") ||
		!strings.HasPrefix(SessionRowKey("a\x00b", "", false, "s"), "s:dh-") ||
		!strings.HasPrefix(SessionRowKey("a", "b\x7fc", true, "s"), "s:wh-") {
		t.Fatal("dirty/long key did not hash")
	}
	if HashKeyParts("h:", "a", "bc") == HashKeyParts("h:", "ab", "c") {
		t.Fatal("HashKeyParts collided across framing boundary")
	}

	if testMetrics.SessionPitch() != 35 ||
		testMetrics.SlotGap(NodeProject) != 7 ||
		testMetrics.SlotGap(NodeWorktree) != 5 ||
		testMetrics.SlotGap(NodeSession) != 1 {
		t.Fatal("LayoutMetrics pitch/slot gap mismatch")
	}
}

func TestPrefsCloneAndActions(t *testing.T) {
	// Oversized empty backing arrays must be released to nil by Clone, while
	// preserving baseline persisted hidden_projects entries (including empty ID).
	highCap := make([]string, 0, 64)
	dirty := Prefs{
		Sort:             "unknown-sort",
		UnreadFilter:     "bogus",
		WorkersFilter:    "bogus",
		ExcludedStatuses: highCap,
		ExcludedRuntimes: []string{"cli", "agent"},
		HiddenProjects:   map[string]bool{"": true, "p-false": false, "p-hidden": true},
	}
	if dirty.EffectiveSort() != SortRecent ||
		UnreadMode(dirty.UnreadFilter) != UnreadAll ||
		WorkersMode(dirty.WorkersFilter) != WorkersAll {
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
	falseOnly := Prefs{
		ExcludedRuntimes: make([]string, 0, 32),
		HiddenProjects:   map[string]bool{"x": false},
	}.Clone()
	if falseOnly.ExcludedRuntimes != nil || cap(falseOnly.ExcludedRuntimes) != 0 || falseOnly.HiddenProjects != nil {
		t.Fatalf("Clone false-only = %+v", falseOnly)
	}

	// Nil pointer guards.
	var nilPrefs *Prefs
	if nilPrefs.SwitchToManualSort() {
		t.Fatal("nil SwitchToManualSort returned true")
	}
	nilPrefs.SetStatusIncluded(StatusIdle, false)
	nilPrefs.SetRuntimeIncluded(RuntimeCLI, false)
	nilPrefs.SetProjectVisible("p1", false)
	nilPrefs.ShowAllProjects(1, func(int) string { return "p1" })
	nilPrefs.PruneHiddenProjects(1, func(int) string { return "p1" })
	nilPrefs.ClearFilters()
	nilPrefs.ResetView()

	// Setters, empty IDs, ShowAllProjects, PruneHiddenProjects.
	var p Prefs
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
	p = Prefs{AttentionOnly: true}
	if !p.IsPureAttentionFilter("   ", false) {
		t.Fatal("expected pure attention filter")
	}
	if p.IsPureAttentionFilter("q", false) || p.IsPureAttentionFilter("", true) {
		t.Fatal("search or a hidden project should disable pure attention filter")
	}
	p.HideHibernated = true
	if p.IsPureAttentionFilter("", false) {
		t.Fatal("HideHibernated should disable pure attention filter")
	}

	// DisplayControls + ApplyViewMenuAction coverage.
	dc := DisplayControls{
		Worktrees:       true,
		WorktreeGuides:  true,
		WorktreeNodes:   true,
		WorkerBadges:    true,
		RuntimeTag:      true,
		HoverCard:       true,
		RevealHighlight: true,
	}
	var mp Prefs
	if total, vis := dc.DisplayProps(mp); total != 5 || vis != 5 || dc.IsModified(mp) || dc.IsViewModified(mp, 0, 0) {
		t.Fatalf("default DisplayControls = (%d, %d, mod=%v)", total, vis, dc.IsModified(mp))
	}
	dc.ShowAllDisplayProps(nil)
	dc.ResetControlledView(nil)
	if changed, act := ApplyViewMenuAction(nil, "sort-name"); changed || act != "" {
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
		_, _ = ApplyViewMenuAction(&mp, id)
	}
	if !dc.IsModified(mp) || !dc.IsViewModified(mp, 1, 0) {
		t.Fatal("expected modified state after toggles")
	}
	for _, hostAct := range []string{"act-expand-all", "act-mark-all-read", "act-open-settings"} {
		changed, got := ApplyViewMenuAction(&mp, hostAct)
		if changed || got != hostAct {
			t.Fatalf("ApplyViewMenuAction(%q) = (%v, %q)", hostAct, changed, got)
		}
	}
	dc.ResetControlledView(&mp)
	if dc.IsModified(mp) || mp.ActiveFacetCount() != 0 || mp.HiddenProjects != nil {
		t.Fatalf("ResetControlledView left state: %+v", mp)
	}
	// ResetView & ClearFilters & SwitchToManualSort.
	mp.Sort = SortName
	mp.AttentionOnly = true
	mp.SectionCollapsed = true
	mp.HideWorktrees = false
	mp.HideHibernated = true
	mp.HideEmptyWorktrees = true
	mp.SetStatusIncluded(StatusIdle, false)
	mp.SetRuntimeIncluded(RuntimeCLI, false)
	mp.UnreadFilter = UnreadOnly
	mp.WorkersFilter = WorkersWith
	mp.SetProjectVisible("p1", false)
	if mp.ActiveFacetCount() != 4 || mp.ActiveViewFilterCount() != 6 {
		t.Fatalf("ActiveFacetCount=%d ActiveViewFilterCount=%d", mp.ActiveFacetCount(), mp.ActiveViewFilterCount())
	}
	mp.SetProjectVisible("p1", true)
	if mp.HiddenProjects != nil {
		t.Fatalf("SetProjectVisible(true) did not normalize to nil: %v", mp.HiddenProjects)
	}
	mp.HideWorktrees = true
	if !mp.SwitchToManualSort() || mp.SwitchToManualSort() {
		t.Fatal("SwitchToManualSort transition mismatch")
	}
	if !mp.HasActiveFilters() {
		t.Fatal("HasActiveFilters = false")
	}
	mp.ClearFilters()
	if mp.HasActiveFilters() || mp.Sort != SortManual || !mp.SectionCollapsed {
		t.Fatalf("ClearFilters unexpected state: %+v", mp)
	}
	mp.AttentionOnly = true
	mp.ResetView()
	if mp.EffectiveSort() != SortRecent || !mp.AttentionOnly || !mp.SectionCollapsed || !mp.ShowWorktrees() {
		t.Fatalf("ResetView unexpected state: %+v", mp)
	}
}

func TestFilterTreeAndSignatureInvalidation(t *testing.T) {
	tree := sampleTree()

	// Unfiltered pass-through.
	var overrides map[string]*bool
	var lastSig FilterSignature
	filtered, dec := FilterTree(tree, "", Prefs{}, &overrides, &lastSig)
	if !dec.PassThrough || dec.Filtering || filtered != nil {
		t.Fatalf("unfiltered pass-through = (%v, %+v)", filtered, dec)
	}

	// AttentionOnly auto-switches to status sort and reveals collapsed matching worktree.
	prefs := Prefs{AttentionOnly: true}
	filtered, dec = FilterTree(tree, "", prefs, &overrides, &lastSig)
	if dec.PassThrough || !dec.Filtering || dec.EffectiveSort != SortStatus {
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
	filtered2, _ := FilterTree(tree, "", prefs, &overrides, &lastSig)
	if *filtered2[0].Worktrees[1].OpenOverride {
		t.Fatal("collapsed override did not persist")
	}
	prefs.HideHibernated = true
	prefs.HideEmptyWorktrees = true
	filteredDisp, _ := FilterTree(tree, "", prefs, &overrides, &lastSig)
	if *filteredDisp[0].Worktrees[1].OpenOverride {
		t.Fatal("display-only toggles should preserve manual collapse override")
	}
	ExpandAllOverrides(overrides)
	if !*filteredDisp[0].Worktrees[1].OpenOverride {
		t.Fatal("ExpandAllOverrides did not re-open override")
	}
	*filteredDisp[0].Worktrees[1].OpenOverride = false
	prefs.SetStatusIncluded(StatusHibernated, false)
	filtered3, _ := FilterTree(tree, "", prefs, &overrides, &lastSig)
	if !*filtered3[0].Worktrees[1].OpenOverride {
		t.Fatal("changing facet filter did not invalidate FilterOpenOverrides")
	}

	// Cross-project same worktree ID must not share disclosure override pointers.
	sharedWT := testTree{
		{id: "proj-a", label: "Alpha", worktrees: []testWorktree{{id: "main", branch: "main", sessions: []testSession{{id: "a1", title: "needle", tone: ToneRunning}}}}},
		{id: "proj-b", label: "Beta", worktrees: []testWorktree{{id: "main", branch: "main", sessions: []testSession{{id: "b1", title: "needle", tone: ToneRunning}}}}},
	}
	var sharedOv map[string]*bool
	var sharedSig FilterSignature
	sharedOut, _ := FilterTree(sharedWT, "needle", Prefs{}, &sharedOv, &sharedSig)
	if len(sharedOut) != 2 || sharedOut[0].Worktrees[0].OpenOverride == sharedOut[1].Worktrees[0].OpenOverride {
		t.Fatal("same worktree ID across distinct projects shared one override pointer")
	}
	*sharedOut[0].Worktrees[0].OpenOverride = false
	sharedOut2, _ := FilterTree(sharedWT, "needle", Prefs{}, &sharedOv, &sharedSig)
	if *sharedOut2[0].Worktrees[0].OpenOverride || !*sharedOut2[1].Worktrees[0].OpenOverride {
		t.Fatal("collapsing proj-a/main leaked into proj-b/main")
	}

	// Empty-ID and duplicate-ID rows receive unshared fresh overrides and never
	// transfer folds when a new row is inserted before them.
	unidentTree := testTree{
		{id: "", label: "Anon", worktrees: []testWorktree{{id: "wt", branch: "b", sessions: []testSession{{id: "s1", title: "hit", tone: ToneRunning}}}}},
		{id: "dup", label: "Dup1", sessions: []testSession{{id: "s2", title: "hit", tone: ToneRunning}}},
		{id: "dup", label: "Dup2", sessions: []testSession{{id: "s3", title: "hit", tone: ToneRunning}}},
	}
	var unidentOv map[string]*bool
	var unidentSig FilterSignature
	u1, _ := FilterTree(unidentTree, "hit", Prefs{}, &unidentOv, &unidentSig)
	if u1[1].OpenOverride == u1[2].OpenOverride {
		t.Fatal("duplicate project IDs shared an override pointer")
	}
	*u1[0].OpenOverride = false
	prepended := append(testTree{{id: "", label: "Inserted", sessions: []testSession{{id: "s0", title: "hit", tone: ToneRunning}}}}, unidentTree...)
	u2, _ := FilterTree(prepended, "hit", Prefs{}, &unidentOv, &unidentSig)
	if !*u2[0].OpenOverride {
		t.Fatal("inserting before empty-ID project transferred stale collapse override")
	}
	if len(unidentOv) != 0 {
		t.Fatalf("unidentifiable rows populated override map: %v", unidentOv)
	}

	// Long-lived unchanged signature prunes removed project/worktree IDs while
	// keeping still-present manual folds.
	var pruneOv map[string]*bool
	var pruneSig FilterSignature
	keepProj := testProject{id: "keep", label: "Keep", sessions: []testSession{{id: "ks", title: "Keep", tone: ToneError}}}
	attnPrefs := Prefs{AttentionOnly: true}
	pInit, _ := FilterTree(testTree{keepProj}, "", attnPrefs, &pruneOv, &pruneSig)
	*pInit[0].OpenOverride = false
	for i := range 200 {
		ephemeral := testProject{
			id:        fmt.Sprintf("ep-%d", i),
			label:     "Ep",
			worktrees: []testWorktree{{id: "wt", branch: "b", sessions: []testSession{{id: "es", title: "E", tone: ToneError}}}},
		}
		res, _ := FilterTree(testTree{keepProj, ephemeral}, "", attnPrefs, &pruneOv, &pruneSig)
		if *res[0].OpenOverride {
			t.Fatalf("iter %d lost manual collapse on retained project", i)
		}
	}
	if len(pruneOv) > 3 {
		t.Fatalf("override map grew unboundedly under churn: len=%d", len(pruneOv))
	}

	// Clearing filter clears overrides.
	_, dec = FilterTree(tree, "", Prefs{}, &overrides, &lastSig)
	if !dec.PassThrough || len(overrides) != 0 || lastSig.Active {
		t.Fatalf("clearing filter did not reset overrides: len=%d active=%v", len(overrides), lastSig.Active)
	}

	// Plain branch match keeps all sessions under matching branch when no facets/hide-hibernated are active.
	filtered, dec = FilterTree(tree, "FEAT/SEARCH", Prefs{}, &overrides, &lastSig)
	if len(filtered) != 1 || len(filtered[0].Worktrees) != 1 || len(filtered[0].Worktrees[0].SessionIndices) != 3 {
		t.Fatalf("branch match = %+v", filtered)
	}

	// Unicode query + CompareFold + HideEmptyWorktrees + HiddenProjects + Name sort + empty ID fallback.
	uniTree := testTree{
		{
			id: "", label: "项目", open: true,
			worktrees: []testWorktree{
				{id: "", branch: "main", open: true, sessions: []testSession{
					{id: "b", title: "Ümlaut", tone: ToneIdle},
					{id: "a", title: "äpfel", tone: ToneIdle},
				}},
				{id: "empty-wt", branch: "empty", open: true},
			},
		},
		{id: "hidden-p", label: "hidden", open: true, sessions: []testSession{{id: "h1", title: "Ümlaut"}}},
	}
	uPrefs := Prefs{
		Sort:               SortName,
		HideEmptyWorktrees: true,
		HiddenProjects:     map[string]bool{"hidden-p": true},
	}
	uOut, uDec := FilterTree(uniTree, "  üMLAUT ", uPrefs, &overrides, &lastSig)
	if !uDec.Filtering || len(uOut) != 1 || len(uOut[0].Worktrees) != 1 || len(uOut[0].Worktrees[0].SessionIndices) != 1 {
		t.Fatalf("unicode filter = %+v", uOut)
	}
	if uOut[0].OpenOverride == nil || uOut[0].Worktrees[0].OpenOverride == nil {
		t.Fatal("empty-ID fallback overrides were nil")
	}

	// Facet edge cases: unread/read, workers with/without, runtime, uncategorized tones.
	if SessionMatches(Prefs{UnreadFilter: UnreadOnly}, SessionMeta{Tone: ToneIdle}, "", "", "") {
		t.Fatal("UnreadOnly matched read session")
	}
	if SessionMatches(Prefs{UnreadFilter: ReadOnly}, SessionMeta{Tone: ToneUnread}, "", "", "") {
		t.Fatal("ReadOnly matched unread session")
	}
	if SessionMatches(Prefs{WorkersFilter: WorkersWith}, SessionMeta{Tone: ToneIdle, ActiveWorkers: 0}, "", "", "") {
		t.Fatal("WorkersWith matched 0 workers")
	}
	if SessionMatches(Prefs{WorkersFilter: WorkersWithout}, SessionMeta{Tone: ToneIdle, ActiveWorkers: 1}, "", "", "") {
		t.Fatal("WorkersWithout matched active workers")
	}
	var exclAgent Prefs
	exclAgent.SetRuntimeIncluded(RuntimeAgent, false)
	if SessionMatches(exclAgent, SessionMeta{Tone: ToneIdle, Runtime: SessionRuntime("agent")}, "", "", "") {
		t.Fatal("excluded Agent runtime matched")
	}
	var exclCLI Prefs
	exclCLI.SetRuntimeIncluded(RuntimeCLI, false)
	if SessionMatches(exclCLI, SessionMeta{Tone: ToneIdle, Runtime: RuntimeKindCLI}, "", "", "") {
		t.Fatal("excluded CLI runtime matched")
	}
	var exclRun Prefs
	exclRun.SetStatusIncluded(StatusRunning, false)
	if SessionMatches(exclRun, SessionMeta{Tone: SessionTone("unknown")}, "", "", "") {
		t.Fatal("uncategorized tone matched while status facet narrowed")
	}
	if !SessionMatches(Prefs{}, SessionMeta{Tone: SessionTone("offline")}, "", "", "") {
		t.Fatal("uncategorized tone failed when all status facets included")
	}
	if CompareSessions(SessionMeta{Title: "A"}, SessionMeta{Title: "B"}, SortRecent) != 0 {
		t.Fatal("CompareSessions on SortRecent should return 0")
	}
	if CompareFold("alpha", "BETA") >= 0 || CompareFold("a", "ab") >= 0 || CompareFold("Ü", "ü") != 0 {
		t.Fatal("CompareFold ordering mismatch")
	}
	if !ContainsFold("Hello World", "world") || ContainsFold("hi", "longer") || !ContainsFold("Über", "üb") {
		t.Fatal("ContainsFold mismatch")
	}
	if FilterOverridePtr(nil, "k") != nil || FilterOverridePtr(&overrides, "") != nil {
		t.Fatal("FilterOverridePtr should reject nil map ptr or empty key")
	}
	// SyncFilterOverrides with nil lastSig should not panic.
	SyncFilterOverrides(overrides, nil, dec)
}

func TestLabelsFormatting(t *testing.T) {
	if got := NormalizeNodeLabel("  west1 \t"); got != "west1" {
		t.Fatalf("NormalizeNodeLabel = %q", got)
	}
	if !NeedsUnreadWrap(ToneIdle, true) || NeedsUnreadWrap(ToneUnread, true) || NeedsUnreadWrap(ToneIdle, false) {
		t.Fatal("NeedsUnreadWrap mismatch")
	}
	s, w, r := WorktreeLabelFlags(2, true, false, 3, 1)
	if !s || !w || !r {
		t.Fatalf("WorktreeLabelFlags = (%v,%v,%v)", s, w, r)
	}
	s, w, r = WorktreeLabelFlags(0, true, true, 3, 0)
	if s || w || r {
		t.Fatalf("WorktreeLabelFlags hidden = (%v,%v,%v)", s, w, r)
	}
	b, sw, u, p := SessionLabelFlags("feat", false, 2, ToneIdle, true, true)
	if !b || !sw || !u || !p {
		t.Fatalf("SessionLabelFlags = (%v,%v,%v,%v)", b, sw, u, p)
	}
	if got := FormatWorktreeLabel(WorktreeLabelParts{Branch: "main"}); got != "main" {
		t.Fatalf("plain FormatWorktreeLabel = %q", got)
	}
	if got := FormatWorktreeLabel(WorktreeLabelParts{
		Branch: "main", Node: "west1", ShellText: "2 shells", WorkersText: "3 workers", RunningText: "1 running",
	}); got != "main · west1 · 2 shells · 3 workers · 1 running" {
		t.Fatalf("full FormatWorktreeLabel = %q", got)
	}
	if got := FormatSessionLabel(SessionLabelParts{
		Title: "Audit", BranchText: "feat", WorkersText: "2 workers", StatusText: "Running",
	}); got != "Audit · feat · 2 workers · Running" {
		t.Fatalf("full FormatSessionLabel = %q", got)
	}
	if got := FormatSessionLabel(SessionLabelParts{
		Title: "Audit", StatusText: "Idle",
	}); got != "Audit · Idle" {
		t.Fatalf("plain FormatSessionLabel = %q", got)
	}
	// Ensure fmt import used cleanly for formatting checks.
	_ = fmt.Sprint(Prefs{})
}

type countingFilterTree struct {
	testTree
	reads int
}

func (t *countingFilterTree) WorktreeMeta(pi, wi int) WorktreeMeta {
	t.reads++
	return t.testTree.WorktreeMeta(pi, wi)
}

func TestFilterTreeSharesWorktreeCountsWithOverridePruning(t *testing.T) {
	tree := &countingFilterTree{testTree: sampleTree()[:1]}
	var overrides map[string]*bool
	key := worktreeOverrideKey("p-main", "wt-main")
	folded := FilterOverridePtr(&overrides, key)
	*folded = false
	for _, hidden := range []bool{false, true} {
		tree.reads = 0
		overrides["stale"] = new(bool)
		prefs := Prefs{HiddenProjects: map[string]bool{"p-main": hidden}}
		FilterTree(tree, "pipeline", prefs, &overrides, nil)
		if overrides[key] != folded || *folded || overrides["stale"] != nil {
			t.Fatalf("hidden=%t: stale or lost overrides %v", hidden, overrides)
		}
		if tree.reads > 2*tree.WorktreeCount(0) {
			t.Fatalf("visited %d worktrees %d times", tree.WorktreeCount(0), tree.reads)
		}
	}
}
