package sidebarcore

import (
	"fmt"
	"math"
	"testing"
)

func TestPureAttentionIgnoresDisabledHideEmptyInFlatMode(t *testing.T) {
	flat := Prefs{
		AttentionOnly:      true,
		HideWorktrees:      true,
		HideEmptyWorktrees: true,
	}
	if flat.ActiveViewFilterCount() != 0 {
		t.Fatalf("flat ActiveViewFilterCount = %d, want 0", flat.ActiveViewFilterCount())
	}
	if !flat.IsPureAttentionFilter("", false) {
		t.Fatal("IsPureAttentionFilter returned false when HideEmptyWorktrees is disabled by HideWorktrees")
	}

	treeMode := Prefs{
		AttentionOnly:      true,
		HideWorktrees:      false,
		HideEmptyWorktrees: true,
	}
	if treeMode.ActiveViewFilterCount() != 1 {
		t.Fatalf("tree ActiveViewFilterCount = %d, want 1", treeMode.ActiveViewFilterCount())
	}
	if treeMode.IsPureAttentionFilter("", false) {
		t.Fatal("IsPureAttentionFilter returned true while HideEmptyWorktrees is active with worktrees shown")
	}
	if flat.IsPureAttentionFilter("query", false) || flat.IsPureAttentionFilter("", true) {
		t.Fatal("IsPureAttentionFilter ignored search query or hidden projects")
	}
}

func TestPredictScrollNearestTallRowIdempotentAndClamped(t *testing.T) {
	// Target row [100, 134] taller than 20-DIP viewport; repeated calls must converge immediately.
	y1 := PredictScrollNearest(0, 100, 134, 20, 300)
	y2 := PredictScrollNearest(y1, 100, 134, 20, 300)
	y3 := PredictScrollNearest(y2, 100, 134, 20, 300)
	if y1 != 100 || y2 != 100 || y3 != 100 {
		t.Fatalf("approaching tall row from above: got [%g, %g, %g], want [100, 100, 100]", y1, y2, y3)
	}

	// Approaching from below selects the nearest edge (itemBottom - viewH = 114) and stays stable.
	b1 := PredictScrollNearest(250, 100, 134, 20, 300)
	b2 := PredictScrollNearest(b1, 100, 134, 20, 300)
	if b1 != 114 || b2 != 114 {
		t.Fatalf("approaching tall row from below: got [%g, %g], want [114, 114]", b1, b2)
	}

	// Viewport already completely covered by the tall row keeps current position.
	if mid := PredictScrollNearest(107, 100, 134, 20, 300); mid != 107 {
		t.Fatalf("viewport covered by tall row moved to %g, want 107", mid)
	}

	// Shrinking content clamps cur to the new maxScroll even when the item is already inside [cur, cur+viewH].
	if clamped := PredictScrollNearest(100, 110, 144, 60, 90); clamped != 90 {
		t.Fatalf("shrunk content returned %g, want 90", clamped)
	}
	if clampedNeg := PredictScrollNearest(-10, 0, 34, 60, 90); clampedNeg != 0 {
		t.Fatalf("negative cur returned %g, want 0", clampedNeg)
	}
}

func TestCollectVirtualRowsSkipsWorktreeNodeScanForSessionWindow(t *testing.T) {
	const wtCount = 500
	const sessCount = 200
	worktrees := make([]testWorktree, wtCount)
	sessions := make([]testSession, sessCount)
	for i := range sessions {
		sessions[i] = testSession{id: fmt.Sprintf("s-%d", i), title: fmt.Sprintf("Session %d", i), tone: ToneIdle}
	}
	for i := range worktrees {
		worktrees[i] = testWorktree{id: fmt.Sprintf("w-%d", i), branch: fmt.Sprintf("b-%d", i)}
	}
	worktrees[0].open = true
	worktrees[0].sessions = sessions

	tree := &countingFilterTree{testTree: testTree{{id: "p0", label: "Project", open: true, worktrees: worktrees}}}
	plan := InspectVirtualTree(tree, false, true, testMetrics, nil, NodeID{}, NodeID{}, NodeID{})

	// Collect windows containing only sessions inside worktree 0 (rows 2..201).
	// Worktree 0 itself is row 1 and is outside the requested range.
	tree.reads = 0
	var buf [32]VirtualRowRef
	for i := range 20 {
		ranges := []RowRange{{Start: 20 + i, End: 44 + i}}
		rows := CollectVirtualRows(buf[:0], tree, false, true, false, false, testMetrics, &plan, ranges)
		if len(rows) != 24 {
			t.Fatalf("iter %d: len(rows) = %d, want 24", i, len(rows))
		}
	}
	// Each collection only needs to visit worktree 0 to enter its sessions (1 read per collection).
	if tree.reads > 20 {
		t.Fatalf("WorktreeMeta reads = %d across 20 session-only windows, want <= 20", tree.reads)
	}

	// When a worktree row IS in range, ShowNodeColumn still checks the entire project for alignment.
	worktrees[wtCount-1].node = "west1"
	rows := CollectVirtualRows(buf[:0], tree, false, true, false, false, testMetrics, &plan, []RowRange{{Start: 1, End: 5}})
	if len(rows) == 0 || rows[0].Kind != NodeWorktree || !rows[0].ShowNodeColumn {
		t.Fatalf("worktree row in range lost project-wide ShowNodeColumn alignment: %+v", rows)
	}
}

func TestSlotModelSpanRespectsHeadTailAndFullOverrides(t *testing.T) {
	verifyAgainstSlots := func(t *testing.T, name string, m SlotModel) {
		t.Helper()
		wantMin := float32(math.Inf(1))
		wantMax := float32(math.Inf(-1))
		for i := range m.Count {
			s := m.SlotAt(i)
			wantMin = min(wantMin, s.Y)
			wantMax = max(wantMax, s.Y+s.H)
		}
		gotMin, gotMax := m.Span()
		if gotMin != wantMin || gotMax != wantMax {
			t.Fatalf("%s: Span() = (%g, %g), want (%g, %g)", name, gotMin, gotMax, wantMin, wantMax)
		}
	}

	// Head and tail both overridden inward.
	m1 := SlotModel{
		Uniform: true, Count: 3, BaseY: 0, Pitch: 35, ItemH: 34,
		Overrides: []SlotOverride{
			{Index: 0, Y: 6, H: 28},
			{Index: 2, Y: 70, H: 26},
		},
		overridesSorted: true,
	}
	verifyAgainstSlots(t, "head-and-tail", m1)
	if clamped := m1.ClampDragVisualY(1, -100, 0); clamped != 2 {
		t.Fatalf("ClampDragVisualY upper limit = %g, want 2 (minY 6 - 4)", clamped)
	}

	// Consecutive head overrides (unsorted) plus out-of-range index ignored.
	m2 := SlotModel{
		Uniform: true, Count: 4, BaseY: 0, Pitch: 35, ItemH: 34,
		Overrides: []SlotOverride{
			{Index: 1, Y: 40, H: 20},
			{Index: 0, Y: 12, H: 22},
			{Index: -1, Y: -999, H: 10},
			{Index: 99, Y: 9999, H: 10},
		},
	}
	verifyAgainstSlots(t, "consecutive-head-unsorted", m2)

	// Full override (every slot overridden).
	m3 := SlotModel{
		Uniform: true, Count: 2, BaseY: 0, Pitch: 35, ItemH: 34,
		Overrides: []SlotOverride{
			{Index: 0, Y: 10, H: 20},
			{Index: 1, Y: 32, H: 18},
		},
		overridesSorted: true,
	}
	verifyAgainstSlots(t, "all-overridden", m3)
}

func TestFilterTreeFlatModeDropsEmptyBranchOnlyMatch(t *testing.T) {
	tree := testTree{
		{
			id: "p1", label: "Alpha", open: true,
			worktrees: []testWorktree{
				{id: "wt-empty", branch: "feature/empty", open: true},
			},
		},
	}

	// In flat mode (HideWorktrees=true), the worktree row is hidden so an empty
	// worktree branch match leaves an empty project with no visible matching content.
	flatPrefs := Prefs{HideWorktrees: true}
	var ov map[string]*bool
	var sig FilterSignature
	gotFlat, dec := FilterTree(tree, "feature/empty", flatPrefs, &ov, &sig)
	if !dec.Filtering {
		t.Fatal("expected Filtering=true")
	}
	if len(gotFlat) != 0 {
		t.Fatalf("flat mode kept empty project on invisible empty branch match: %+v", gotFlat)
	}

	// With worktrees shown, the matching empty worktree row IS visible and must remain.
	gotTree, _ := FilterTree(tree, "feature/empty", Prefs{}, &ov, &sig)
	if len(gotTree) != 1 || len(gotTree[0].Worktrees) != 1 {
		t.Fatalf("tree mode lost visible empty branch match: %+v", gotTree)
	}

	// In flat mode with a non-empty worktree, its sessions match via branch and remain visible.
	tree[0].worktrees[0].sessions = []testSession{{id: "s1", title: "Unrelated", tone: ToneIdle}}
	gotFlatWithSess, _ := FilterTree(tree, "feature/empty", flatPrefs, &ov, &sig)
	if len(gotFlatWithSess) != 1 || len(gotFlatWithSess[0].Worktrees) != 1 || len(gotFlatWithSess[0].Worktrees[0].SessionIndices) != 1 {
		t.Fatalf("flat mode lost session matched via worktree branch: %+v", gotFlatWithSess)
	}
}

func TestFilterAndArchivedUnicodeSearchMatches(t *testing.T) {
	tree := testTree{
		{
			id: "p1", label: "Project项目", open: true,
			worktrees: []testWorktree{
				{
					id: "w1", branch: "Feature分支", open: true,
					sessions: []testSession{
						{id: "s1", title: "Task任务1", tone: ToneRunning},
						{id: "s2", title: "Task任务2", tone: ToneHibernated},
					},
				},
			},
		},
	}
	var ov map[string]*bool
	var sig FilterSignature
	// Parent match combined with session-level filter (HideHibernated) must still drop s2.
	out, _ := FilterTree(tree, "PROJECT项目", Prefs{HideHibernated: true}, &ov, &sig)
	if len(out) != 1 || len(out[0].Worktrees) != 1 || len(out[0].Worktrees[0].SessionIndices) != 1 || out[0].Worktrees[0].SessionIndices[0] != 0 {
		t.Fatalf("parent match + HideHibernated = %+v, want only s1", out)
	}
	// Short ASCII match works.
	outASCII, _ := FilterTree(tree, "task", Prefs{}, &ov, &sig)
	if len(outASCII) != 1 || len(outASCII[0].Worktrees[0].SessionIndices) != 2 {
		t.Fatalf("short ASCII match = %+v, want 2 sessions", outASCII)
	}
	// Archived projection matches Unicode query across Title/ProjectLabel/Worktree/Node.
	recs := []ArchivedRecord{
		{ID: "a1", Title: "Task任务1", ProjectID: "p1", ProjectLabel: "Project项目", Worktree: "Feature分支", Node: "West节点"},
		{ID: "a2", Title: "Other", ProjectID: "p2", ProjectLabel: "Other", Worktree: "main", Node: "east"},
	}
	proj := BuildArchivedProjection(len(recs), func(i int) ArchivedRecord { return recs[i] }, "WEST节点")
	if proj.VisibleLeaves != 1 {
		t.Fatalf("archived Unicode node match = %d, want 1", proj.VisibleLeaves)
	}
}

func TestSessionMatchesAndFilterTreeParity(t *testing.T) {
	sessions := []testSession{
		{id: "s-run-u", title: "Deploy Alpha", tone: ToneRunning, unread: true, activeWorkers: 2},
		{id: "s-wait", title: "Review Beta", tone: ToneWaiting, runtime: RuntimeKindCLI},
		{id: "s-idle", title: "Idle Alpha", tone: ToneIdle},
		{id: "s-hib", title: "Sleep Alpha", tone: ToneHibernated, unread: true},
		{id: "s-exit", title: "Exiting Alpha", tone: ToneError, exiting: true},
	}
	tree := testTree{
		{
			id: "p1", label: "Core Project", open: true,
			worktrees: []testWorktree{
				{id: "w1", branch: "feat/search", open: true, sessions: sessions},
			},
		},
	}
	var exclIdle Prefs
	exclIdle.SetStatusIncluded(StatusIdle, false)
	var exclCLI Prefs
	exclCLI.SetRuntimeIncluded(RuntimeCLI, false)

	cases := []struct {
		name  string
		prefs Prefs
		query string
	}{
		{"attention-and-query", Prefs{AttentionOnly: true}, "alpha"},
		{"hide-hibernated-parent-match", Prefs{HideHibernated: true}, "feat/search"},
		{"exclude-status-and-unread", Prefs{ExcludedStatuses: exclIdle.ExcludedStatuses, UnreadFilter: UnreadOnly}, "core"},
		{"exclude-runtime-and-workers", Prefs{ExcludedRuntimes: exclCLI.ExcludedRuntimes, WorkersFilter: WorkersWithout}, ""},
		{"workers-with-read-only", Prefs{WorkersFilter: WorkersWith, UnreadFilter: ReadOnly}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var ov map[string]*bool
			var sig FilterSignature
			out, _ := FilterTree(tree, tc.query, tc.prefs, &ov, &sig)
			got := make(map[int]bool)
			if len(out) == 1 && len(out[0].Worktrees) == 1 {
				for _, idx := range out[0].Worktrees[0].SessionIndices {
					got[idx] = true
				}
			}
			norm := NormalizeQuery(tc.query)
			for i := range sessions {
				meta := tree.SessionMeta(0, 0, i)
				want := SessionMatches(tc.prefs, meta, "Core Project", "feat/search", norm)
				if got[i] != want {
					t.Fatalf("session %q: FilterTree=%v SessionMatches=%v", sessions[i].id, got[i], want)
				}
			}
		})
	}
}

func BenchmarkCollectVirtualRowsManyWorktreesSessionOnly(b *testing.B) {
	const wtCount = 2000
	worktrees := make([]testWorktree, wtCount)
	sessions := make([]testSession, 500)
	for i := range sessions {
		sessions[i] = testSession{id: fmt.Sprintf("s-%d", i), title: fmt.Sprintf("Session %d", i), tone: ToneIdle}
	}
	for i := range worktrees {
		worktrees[i] = testWorktree{id: fmt.Sprintf("w-%d", i), branch: fmt.Sprintf("b-%d", i)}
	}
	worktrees[0].open = true
	worktrees[0].sessions = sessions

	tree := &countingFilterTree{testTree: testTree{{id: "p0", label: "Project", open: true, worktrees: worktrees}}}
	plan := InspectVirtualTree(tree, false, true, testMetrics, nil, NodeID{}, NodeID{}, NodeID{})
	var buf [32]VirtualRowRef
	tree.reads = 0
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		off := i % 100
		CollectVirtualRows(buf[:0], tree, false, true, false, false, testMetrics, &plan, []RowRange{{Start: 100 + off, End: 124 + off}})
	}
	b.ReportMetric(float64(tree.reads)/float64(b.N), "wt-reads/op")
}

func BenchmarkFilterTreeMixedUnicodeMiss(b *testing.B) {
	sessions := make([]testSession, 2000)
	for i := range sessions {
		sessions[i] = testSession{id: fmt.Sprintf("s-%d", i), title: fmt.Sprintf("Task任务%d", i), tone: ToneIdle}
	}
	tree := testTree{{
		id: "p1", label: "Project项目", open: true,
		worktrees: []testWorktree{{id: "w1", branch: "Feature分支", open: true, sessions: sessions}},
	}}
	var ov map[string]*bool
	var sig FilterSignature
	b.ReportAllocs()
	for b.Loop() {
		FilterTree(tree, "缺失", Prefs{}, &ov, &sig)
	}
}

func BenchmarkFilterTreeShortASCII(b *testing.B) {
	sessions := make([]testSession, 2000)
	for i := range sessions {
		sessions[i] = testSession{id: fmt.Sprintf("s-%d", i), title: fmt.Sprintf("TaskSession%d", i), tone: ToneIdle}
	}
	tree := testTree{{
		id: "p1", label: "ProjectAlpha", open: true,
		worktrees: []testWorktree{{id: "w1", branch: "feature-branch", open: true, sessions: sessions}},
	}}
	var ov map[string]*bool
	var sig FilterSignature
	b.ReportAllocs()
	for b.Loop() {
		FilterTree(tree, "zz", Prefs{}, &ov, &sig)
	}
}

func BenchmarkBuildArchivedProjectionMixedUnicodeMiss(b *testing.B) {
	recs := make([]ArchivedRecord, 2000)
	for i := range recs {
		recs[i] = ArchivedRecord{
			ID:           fmt.Sprintf("a-%d", i),
			Title:        fmt.Sprintf("Task任务%d", i),
			ProjectID:    "p1",
			ProjectLabel: "Project项目",
			WorktreeID:   "w1",
			Worktree:     "Feature分支",
			Node:         "Node主机",
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		BuildArchivedProjection(len(recs), func(i int) ArchivedRecord { return recs[i] }, "缺失")
	}
}
