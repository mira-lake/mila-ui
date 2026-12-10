package sidebarcore_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
)

func largeVirtualTree(sessionsPerWT int) testTree {
	makeSessions := func(prefix string, n int) []testSession {
		out := make([]testSession, n)
		for i := range n {
			out[i] = testSession{
				id:      fmt.Sprintf("%s-%03d", prefix, i),
				title:   fmt.Sprintf("Session %s %03d", prefix, i),
				tone:    sidebarcore.ToneIdle,
				runtime: sidebarcore.RuntimeKindAgent,
			}
		}
		return out
	}
	return testTree{
		{
			id: "p1", label: "alpha", open: true,
			worktrees: []testWorktree{
				{id: "w1", branch: "main", node: "west1", open: true, sessions: makeSessions("a", sessionsPerWT)},
				{id: "w2", branch: "feat", open: true, disabled: true, sessions: makeSessions("b", 12)},
			},
		},
		{
			id: "p2", label: "beta", open: true,
			sessions: makeSessions("c", 20),
		},
	}
}

func TestVirtualTreeInspectWindowAndCollect(t *testing.T) {
	tree := largeVirtualTree(60)
	// ShowWorktrees=true: p1(1) + w1(1) + 60 + w2(1) + 12 + p2(1) + 20 = 96 rows.
	total := sidebarcore.CountVisibleRows(tree, true)
	if total != 96 {
		t.Fatalf("CountVisibleRows(showWT=true) = %d, want 96", total)
	}
	// ShowWorktrees=false: p1(1) + 60 + 12 + p2(1) + 20 = 94 rows.
	if flatTotal := sidebarcore.CountVisibleRows(tree, false); flatTotal != 94 {
		t.Fatalf("CountVisibleRows(showWT=false) = %d, want 94", flatTotal)
	}

	openGroups := make(map[sidebarcore.NodeID]bool)
	focusKey := sidebarcore.SessionNodeID("p2", "", false, "c-005")
	dragKey := sidebarcore.SessionNodeID("p1", "w2", true, "b-003")
	plan := sidebarcore.InspectVirtualTree(tree, false, true, testMetrics, openGroups, "b-002", focusKey, dragKey)
	if plan.TotalRows != 96 || plan.JumpCount != 9 {
		t.Fatalf("VirtualPlan = (rows=%d, jumps=%d), want (96, 9)", plan.TotalRows, plan.JumpCount)
	}
	if plan.JumpSlotFor(0, 0, 0) != 1 || plan.JumpSlotFor(0, 0, 8) != 9 || plan.JumpSlotFor(0, 0, 9) != 0 {
		t.Fatal("JumpSlotFor mismatch")
	}
	if !plan.FocusFound || !plan.RevealFound || !plan.DragFound {
		t.Fatalf("plan targets not found: focus=%v reveal=%v drag=%v", plan.FocusFound, plan.RevealFound, plan.DragFound)
	}
	if !openGroups[sidebarcore.ProjectNodeID("p1")] || !openGroups[sidebarcore.WorktreeNodeID("p1", "w1")] {
		t.Fatal("openGroups missing expanded containers")
	}

	// Window range near middle and past end (with overscan and zero overscan).
	startRow, endRow := sidebarcore.VirtualWindowRange(tree, true, plan.TotalRows, testMetrics, 1200, 1600)
	if startRow <= 0 || endRow <= startRow || endRow > plan.TotalRows {
		t.Fatalf("VirtualWindowRange mid = (%d, %d)", startRow, endRow)
	}
	sEnd, eEnd := sidebarcore.VirtualWindowRange(tree, true, plan.TotalRows, testMetrics, 99999, 100500)
	if sEnd != plan.TotalRows-testMetrics.VirtualOverscan || eEnd != plan.TotalRows {
		t.Fatalf("VirtualWindowRange past-end = (%d, %d)", sEnd, eEnd)
	}
	zeroOverscan := testMetrics
	zeroOverscan.VirtualOverscan = 0
	sZ, eZ := sidebarcore.VirtualWindowRange(tree, true, plan.TotalRows, zeroOverscan, 99999, 100500)
	if sZ != plan.TotalRows-1 || eZ != plan.TotalRows {
		t.Fatalf("VirtualWindowRange zero-overscan past-end = (%d, %d)", sZ, eZ)
	}
	if s0, e0 := sidebarcore.VirtualWindowRange(tree, true, 0, testMetrics, 0, 100); s0 != 0 || e0 != 0 {
		t.Fatalf("VirtualWindowRange empty = (%d, %d)", s0, e0)
	}
	// Window range in flattened mode (worktrees collapsed into flat session runs + direct project sessions).
	if sf, ef := sidebarcore.VirtualWindowRange(tree, false, 94, testMetrics, 2000, 2600); sf <= 0 || ef <= sf {
		t.Fatalf("VirtualWindowRange flattened = (%d, %d)", sf, ef)
	}

	// CollectVirtualRows with pinned focus + reveal + tail of w1 (testing GuideLast & skipped-run nav counting).
	var rangeBuf [16]sidebarcore.RowRange
	ranges := sidebarcore.AddRowRange(rangeBuf[:0], 0, 5, plan.TotalRows)
	ranges = sidebarcore.AddRowRange(ranges, 61, 62, plan.TotalRows) // last session of w1 -> GuideLast
	ranges = sidebarcore.AddRowRange(ranges, plan.RevealRowIdx, plan.RevealRowIdx+2, plan.TotalRows)
	ranges = sidebarcore.AddRowRange(ranges, plan.FocusRowIdx, plan.FocusRowIdx+1, plan.TotalRows)
	var rowBuf [96]sidebarcore.VirtualRowRef
	mounted := sidebarcore.CollectVirtualRows(rowBuf[:0], tree, false, true, false, false, testMetrics, &plan, ranges)
	if len(mounted) != 9 {
		t.Fatalf("mounted len = %d, want 9", len(mounted))
	}
	// First session under w1 must have GuideLine | GuideFirst, jumpSlot 1, and ShowNodeColumn on w1.
	if mounted[1].Kind != sidebarcore.NodeWorktree || !mounted[1].ShowNodeColumn {
		t.Fatalf("worktree row ref = %+v", mounted[1])
	}
	if mounted[2].Kind != sidebarcore.NodeSession || mounted[2].Guide != sidebarcore.GuideLine|sidebarcore.GuideFirst || mounted[2].JumpSlot != 1 {
		t.Fatalf("first session ref = %+v", mounted[2])
	}
	if mounted[5].Guide != sidebarcore.GuideLine|sidebarcore.GuideLast {
		t.Fatalf("last session guide = %v, want GuideLine|GuideLast", mounted[5].Guide)
	}
	// Disabled worktree session has ParentDisabled=true and NavPos=0.
	if !mounted[6].ParentDisabled || mounted[6].NavPos != 0 {
		t.Fatalf("disabled session ref = %+v", mounted[6])
	}
	// CollectVirtualRows skipping entire first run (ranges only in second project) exercises non-wanted navRunning path.
	tailOnly := sidebarcore.CollectVirtualRows(rowBuf[:0], tree, false, true, false, false, testMetrics, &plan, []sidebarcore.RowRange{{Start: 75, End: 78}})
	if len(tailOnly) != 3 || tailOnly[0].Kind != sidebarcore.NodeProject || tailOnly[0].NavPos <= 60 {
		t.Fatalf("tailOnly mounted = %+v", tailOnly)
	}
	if empty := sidebarcore.CollectVirtualRows(rowBuf[:0], tree, false, true, false, false, testMetrics, &plan, nil); len(empty) != 0 {
		t.Fatalf("empty ranges mounted = %d", len(empty))
	}
	// Flattened CollectVirtualRows & InspectVirtualTree (including direct & disabled worktree rows).
	flatPlan := sidebarcore.InspectVirtualTree(tree, false, false, testMetrics, nil, "c-001", sidebarcore.ProjectNodeID("p1"), sidebarcore.ProjectNodeID("p2"))
	flatMounted := sidebarcore.CollectVirtualRows(rowBuf[:0], tree, false, false, true, true, testMetrics, &flatPlan, []sidebarcore.RowRange{{Start: 0, End: 4}, {Start: 73, End: 76}})
	if len(flatMounted) != 7 || flatMounted[1].Indent != testMetrics.FlatIndent {
		t.Fatalf("flattened mounted = %+v", flatMounted)
	}
	var nilPlan *sidebarcore.VirtualPlan
	if nilPlan.JumpSlotFor(0, 0, 0) != 0 {
		t.Fatal("nil VirtualPlan.JumpSlotFor should return 0")
	}
}

func TestNavigationRevealAndFocusFallback(t *testing.T) {
	tree := sampleTree()
	// Summary & selection checks (both Tree and index-callback variants).
	run, workers := sidebarcore.WorktreeSummary(tree, 0, 0)
	if run != 1 || workers != 2 {
		t.Fatalf("WorktreeSummary(0,0) = (%d, %d), want (1, 2)", run, workers)
	}
	run2, workers2 := sidebarcore.SummarizeSessions(tree.SessionCount(0, 0), func(i int) sidebarcore.SessionMeta { return tree.SessionMeta(0, 0, i) })
	if run2 != 1 || workers2 != 2 {
		t.Fatalf("SummarizeSessions = (%d, %d), want (1, 2)", run2, workers2)
	}
	if r0, w0 := sidebarcore.SummarizeSessions(0, nil); r0 != 0 || w0 != 0 {
		t.Fatal("SummarizeSessions(0, nil) should return (0,0)")
	}
	if !sidebarcore.SessionsContainSelected(tree.SessionCount(0, 0), func(i int) sidebarcore.SessionMeta { return tree.SessionMeta(0, 0, i) }, "wt-main", "s-run") ||
		sidebarcore.SessionsContainSelected(tree.SessionCount(0, 0), func(i int) sidebarcore.SessionMeta { return tree.SessionMeta(0, 0, i) }, "wt-main", "wt-main") ||
		sidebarcore.SessionsContainSelected(0, nil, "wt-main", "s-run") {
		t.Fatal("SessionsContainSelected mismatch")
	}
	if !sidebarcore.WorktreeContainsSelected(tree, 0, 0, "s-run") ||
		sidebarcore.WorktreeContainsSelected(tree, 0, 0, "wt-main") ||
		sidebarcore.WorktreeContainsSelected(tree, 0, 1, "s-exit") ||
		sidebarcore.WorktreeContainsSelected(tree, 0, 0, "") {
		t.Fatal("WorktreeContainsSelected mismatch")
	}
	if !sidebarcore.ProjectHasWorktreeNodes(tree, 0, true, false) ||
		sidebarcore.ProjectHasWorktreeNodes(tree, 0, true, true) ||
		sidebarcore.ProjectHasWorktreeNodes(tree, 0, false, false) ||
		sidebarcore.ProjectHasWorktreeNodes(tree, 1, true, false) {
		t.Fatal("ProjectHasWorktreeNodes mismatch")
	}

	// RevealTarget expands collapsed worktree and rejects exiting/empty/missing targets.
	tree[0].open = false
	tree[0].worktrees[1].open = false
	if found, sweep := sidebarcore.RevealTarget(tree, true, "s-wait"); !found || !sweep || !tree[0].open || !tree[0].worktrees[1].open {
		t.Fatalf("RevealTarget(s-wait) = (%v, %v)", found, sweep)
	}
	if found, _ := sidebarcore.RevealTarget(tree, true, "s-exit"); found {
		t.Fatal("RevealTarget should reject exiting session")
	}
	if found, _ := sidebarcore.RevealTarget(tree, true, ""); found {
		t.Fatal("RevealTarget should reject empty ID")
	}
	tree[0].open = false
	if found, sweep := sidebarcore.RevealTarget(tree, true, "wt-empty"); !found || !sweep || !tree[0].open {
		t.Fatalf("RevealTarget(wt-empty) = (%v, %v)", found, sweep)
	}
	tree[0].open = false
	if found, sweep := sidebarcore.RevealTarget(tree, false, "s-wait"); !found || !sweep || !tree[0].open {
		t.Fatalf("flattened RevealTarget(s-wait) = (%v, %v)", found, sweep)
	}
	tree[1].open = false
	if found, sweep := sidebarcore.RevealTarget(tree, true, "s-idle"); !found || !sweep || !tree[1].open {
		t.Fatalf("direct RevealTarget(s-idle) = (%v, %v)", found, sweep)
	}

	// Keyboard navigation: First, Last, Next, Prev, Forth (expand + step into), Back (collapse + parent).
	tree = sampleTree()
	first, ok := sidebarcore.FirstNavigableKey(tree, false)
	if !ok || first != sidebarcore.ProjectNodeID("p-main") {
		t.Fatalf("FirstNavigableKey = (%+v, %v)", first, ok)
	}
	last, ok := sidebarcore.LastNavigableKey(tree, false, true)
	if !ok || last != sidebarcore.SessionNodeID("p-notes", "", false, "s-legacy") {
		t.Fatalf("LastNavigableKey = (%+v, %v)", last, ok)
	}
	// Disabled tree returns no navigable keys.
	if _, ok := sidebarcore.FirstNavigableKey(tree, true); ok {
		t.Fatal("disabled FirstNavigableKey succeeded")
	}
	if _, ok := sidebarcore.LastNavigableKey(tree, true, true); ok {
		t.Fatal("disabled LastNavigableKey succeeded")
	}
	// LastNavigableKey on Git-only tree (with ShowWorktrees true & false).
	gitOnly := tree[:1]
	if lk, ok := sidebarcore.LastNavigableKey(gitOnly, false, true); !ok || lk != sidebarcore.WorktreeNodeID("p-main", "wt-empty") {
		t.Fatalf("LastNavigableKey(gitOnly, showWT=true) = (%+v, %v)", lk, ok)
	}
	if lk, ok := sidebarcore.LastNavigableKey(gitOnly, false, false); !ok || lk != sidebarcore.SessionNodeID("p-main", "wt-feat", true, "s-err") {
		t.Fatalf("LastNavigableKey(gitOnly, showWT=false) = (%+v, %v)", lk, ok)
	}
	// NavFirst / NavLast / NavForth on closed & open worktree / flattened / direct project.
	if k, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, true, last, sidebarcore.NavFirst); !moved || k != first {
		t.Fatalf("NavFirst = (%+v, %v)", k, moved)
	}
	if k, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, true, first, sidebarcore.NavLast); !moved || k != last {
		t.Fatalf("NavLast = (%+v, %v)", k, moved)
	}
	// NavForth on closed wt-feat expands it, then steps into s-wait.
	wtFeatKey := sidebarcore.WorktreeNodeID("p-main", "wt-feat")
	if _, moved, toggled := sidebarcore.ApplyVirtualNavMove(tree, false, true, wtFeatKey, sidebarcore.NavForth); moved || !toggled || !tree[0].worktrees[1].open {
		t.Fatal("NavForth did not expand closed wt-feat")
	}
	if k, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, true, wtFeatKey, sidebarcore.NavForth); !moved || k.ItemID != "s-wait" {
		t.Fatalf("NavForth on open wt-feat = (%+v, %v)", k, moved)
	}
	// NavForth on open project in flattened mode -> first worktree session; on direct project -> first direct session.
	if k, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, false, first, sidebarcore.NavForth); !moved || k.ItemID != "s-run" {
		t.Fatalf("flattened NavForth on p-main = (%+v, %v)", k, moved)
	}
	if k, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, true, sidebarcore.ProjectNodeID("p-notes"), sidebarcore.NavForth); !moved || k.ItemID != "s-idle" {
		t.Fatalf("direct NavForth on p-notes = (%+v, %v)", k, moved)
	}
	// Flattened NavNext across worktree sessions and direct sessions.
	if k, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, false, first, sidebarcore.NavNext); !moved || k.ItemID != "s-run" {
		t.Fatalf("flattened NavNext from p-main = (%+v, %v)", k, moved)
	}
	// ProjectContainsNode for worktree and direct session.
	if !sidebarcore.ProjectContainsNode(tree, 0, wtFeatKey) || !sidebarcore.ProjectContainsNode(tree, 1, sidebarcore.SessionNodeID("p-notes", "", false, "s-idle")) ||
		sidebarcore.ProjectContainsNode(tree, 99, wtFeatKey) {
		t.Fatal("ProjectContainsNode mismatch")
	}

	// NavNext from invalid key selects first; NavPrev from invalid selects last.
	if k, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, true, sidebarcore.NodeID{}, sidebarcore.NavNext); !moved || k != first {
		t.Fatalf("NavNext from invalid = (%+v, %v)", k, moved)
	}
	if k, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, true, sidebarcore.NodeID{}, sidebarcore.NavPrev); !moved || k != last {
		t.Fatalf("NavPrev from invalid = (%+v, %v)", k, moved)
	}
	// Step Forth on open project -> first worktree.
	k, moved, toggled := sidebarcore.ApplyVirtualNavMove(tree, false, true, first, sidebarcore.NavForth)
	if !moved || toggled || k != sidebarcore.WorktreeNodeID("p-main", "wt-main") {
		t.Fatalf("Forth on open project = (%+v, moved=%v, toggled=%v)", k, moved, toggled)
	}
	// Step Back on open worktree -> collapses worktree.
	k, moved, toggled = sidebarcore.ApplyVirtualNavMove(tree, false, true, k, sidebarcore.NavBack)
	if moved || !toggled || tree[0].worktrees[0].open {
		t.Fatalf("Back on open worktree = (%+v, moved=%v, toggled=%v)", k, moved, toggled)
	}
	// Step Back again on closed worktree -> moves up to project.
	k, moved, toggled = sidebarcore.ApplyVirtualNavMove(tree, false, true, k, sidebarcore.NavBack)
	if !moved || toggled || k != first {
		t.Fatalf("Back on closed worktree = (%+v, moved=%v, toggled=%v)", k, moved, toggled)
	}
	// Step Back on open project -> collapses project; Forth re-expands.
	_, moved, toggled = sidebarcore.ApplyVirtualNavMove(tree, false, true, first, sidebarcore.NavBack)
	if moved || !toggled || tree[0].open {
		t.Fatal("Back did not collapse project")
	}
	_, moved, toggled = sidebarcore.ApplyVirtualNavMove(tree, false, true, first, sidebarcore.NavForth)
	if moved || !toggled || !tree[0].open {
		t.Fatal("Forth did not expand project")
	}
	// NavNext / NavPrev between session and parent worktree + Back from session to worktree.
	tree[0].worktrees[0].open = true
	s0 := sidebarcore.SessionNodeID("p-main", "wt-main", true, "s-run")
	if next, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, true, s0, sidebarcore.NavNext); !moved || next.ItemID != "s-unread" {
		t.Fatalf("NavNext from s-run = (%+v, %v)", next, moved)
	}
	if prev, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, true, s0, sidebarcore.NavPrev); !moved || prev != sidebarcore.WorktreeNodeID("p-main", "wt-main") {
		t.Fatalf("NavPrev from s-run = (%+v, %v)", prev, moved)
	}
	if back, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, true, s0, sidebarcore.NavBack); !moved || back != sidebarcore.WorktreeNodeID("p-main", "wt-main") {
		t.Fatalf("NavBack from s-run = (%+v, %v)", back, moved)
	}
	// Flattened mode Back from worktree session -> project.
	if back, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, false, s0, sidebarcore.NavBack); !moved || back != first {
		t.Fatalf("flattened NavBack from s-run = (%+v, %v)", back, moved)
	}
	// Direct session Back -> project.
	directS := sidebarcore.SessionNodeID("p-notes", "", false, "s-idle")
	if back, moved, _ := sidebarcore.ApplyVirtualNavMove(tree, false, true, directS, sidebarcore.NavBack); !moved || back != sidebarcore.ProjectNodeID("p-notes") {
		t.Fatalf("direct NavBack = (%+v, %v)", back, moved)
	}

	// ResolveFocusKey: visible, collapsed worktree ancestor, collapsed project ancestor, switched out of ShowWorktrees, deleted fallback.
	if rk, ok := sidebarcore.ResolveFocusKey(tree, false, true, s0, 2); !ok || rk != s0 {
		t.Fatalf("visible ResolveFocusKey = (%+v, %v)", rk, ok)
	}
	// Collapse wt-main -> resolves to wt-main.
	tree[0].worktrees[0].open = false
	if rk, ok := sidebarcore.ResolveFocusKey(tree, false, true, s0, 2); !ok || rk != sidebarcore.WorktreeNodeID("p-main", "wt-main") {
		t.Fatalf("collapsed wt ResolveFocusKey = (%+v, %v)", rk, ok)
	}
	// Collapse p-main -> resolves to p-main.
	tree[0].open = false
	if rk, ok := sidebarcore.ResolveFocusKey(tree, false, true, s0, 2); !ok || rk != sidebarcore.ProjectNodeID("p-main") {
		t.Fatalf("collapsed proj ResolveFocusKey = (%+v, %v)", rk, ok)
	}
	// Switch out of ShowWorktrees while focused on worktree -> resolves to its first session (or project if empty).
	tree[0].open = true
	if rk, ok := sidebarcore.ResolveFocusKey(tree, false, false, sidebarcore.WorktreeNodeID("p-main", "wt-main"), 1); !ok || rk != s0 {
		t.Fatalf("flattened wt focus fallback = (%+v, %v)", rk, ok)
	}
	if rk, ok := sidebarcore.ResolveFocusKey(tree, false, false, sidebarcore.WorktreeNodeID("p-main", "wt-empty"), 3); !ok || rk != sidebarcore.ProjectNodeID("p-main") {
		t.Fatalf("flattened empty wt focus fallback = (%+v, %v)", rk, ok)
	}
	// Deleted session falls back to nearest at/after lastRowIdx, then lastBefore.
	deleted := sidebarcore.SessionNodeID("p-notes", "", false, "gone")
	if rk, ok := sidebarcore.ResolveFocusKey(tree, false, true, deleted, 999); !ok || rk != last {
		t.Fatalf("deleted fallback lastBefore = (%+v, %v)", rk, ok)
	}
	if rk, ok := sidebarcore.ResolveFocusKey(tree, false, true, deleted, 0); !ok || rk != first {
		t.Fatalf("deleted fallback firstAtOrAfter = (%+v, %v)", rk, ok)
	}
}

func TestArchivedProjectionSortingAndIntegrity(t *testing.T) {
	records := []sidebarcore.ArchivedRecord{
		{ID: "", Title: "ignored empty"},
		{ID: "s1", Title: "Slash project", ProjectID: "a/b", ProjectLabel: "a/b", WorktreeID: "c", Worktree: "c", Node: "n1", ArchivedAtLabel: "1h ago", ArchivedAtOrder: 30},
		{ID: "s2", Title: "Slash worktree", ProjectID: "a", ProjectLabel: "a", WorktreeID: "b/c", Worktree: "b/c", Node: "n2", ArchivedAtLabel: "2h ago", ArchivedAtOrder: 20},
		{ID: "s1", Title: "Duplicate ignored", ProjectID: "a", ProjectLabel: "a", WorktreeID: "b/c", Worktree: "b/c", ArchivedAtLabel: "3h ago", ArchivedAtOrder: 99},
		{ID: "s3", Title: "Direct default", ArchivedAtLabel: "5m ago", ArchivedAtOrder: 40},
	}
	recAt := func(i int) sidebarcore.ArchivedRecord { return records[i] }

	proj := sidebarcore.BuildArchivedProjection(len(records), recAt, "")
	if proj.VisibleLeaves != 3 || len(proj.LiveIndices) != 3 || len(proj.Nodes) != 3 {
		t.Fatalf("BuildArchivedProjection = (leaves=%d, live=%d, nodes=%d)", proj.VisibleLeaves, len(proj.LiveIndices), len(proj.Nodes))
	}
	// Duplicate ID must keep first record index.
	if idx := proj.LiveIndices["s1"]; idx != 1 || records[idx].Title != "Slash project" {
		t.Fatalf("duplicate s1 kept index=%d title=%q, want first occurrence", idx, records[idx].Title)
	}
	// Length-prefixed worktree row IDs must not collide.
	wt1 := sidebarcore.ArchivedWorktreeRowID("a/b", "c")
	wt2 := sidebarcore.ArchivedWorktreeRowID("a", "b/c")
	if wt1 == wt2 {
		t.Fatal("ArchivedWorktreeRowID collided")
	}
	if proj.Rows[wt1].Count != 1 || proj.Rows[wt2].Count != 1 {
		t.Fatalf("worktree row meta missing: %v %v", proj.Rows[wt1], proj.Rows[wt2])
	}
	// Default project fallback.
	if proj.Rows[sidebarcore.ArchivedProjectRowID("default")].Order != 40 {
		t.Fatalf("default project meta = %+v", proj.Rows[sidebarcore.ArchivedProjectRowID("default")])
	}

	// Filtering by query narrows leaves while keeping all LiveIndices intact.
	filtered := sidebarcore.BuildArchivedProjection(len(records), recAt, "  n2 ")
	if filtered.VisibleLeaves != 1 || len(filtered.LiveIndices) != 3 {
		t.Fatalf("filtered archived = (leaves=%d, live=%d)", filtered.VisibleLeaves, len(filtered.LiveIndices))
	}
	// Empty input.
	empty := sidebarcore.BuildArchivedProjection(0, nil, "q")
	if empty.VisibleLeaves != 0 || len(empty.Nodes) != 0 || empty.Query != "q" {
		t.Fatalf("empty archived projection = %+v", empty)
	}

	// ArchivedRecordEqual & ArchivedRecordsEqual.
	if !sidebarcore.ArchivedRecordEqual(records[1], records[1]) || sidebarcore.ArchivedRecordEqual(records[1], records[2]) {
		t.Fatal("ArchivedRecordEqual mismatch")
	}
	if !sidebarcore.ArchivedRecordsEqual(len(records), recAt, records) {
		t.Fatal("ArchivedRecordsEqual = false for identical slice")
	}
	if sidebarcore.ArchivedRecordsEqual(1, nil, records[:1]) || !sidebarcore.ArchivedRecordsEqual(0, nil, nil) ||
		sidebarcore.ArchivedRecordsEqual(2, recAt, records[:1]) ||
		sidebarcore.ArchivedRecordsEqual(len(records), func(i int) sidebarcore.ArchivedRecord { return records[0] }, records) {
		t.Fatal("ArchivedRecordsEqual edge mismatch")
	}

	// CompareArchivedRows by archivedAt (both directions) and label tie-break.
	if sidebarcore.CompareArchivedRows(proj.Rows, "archivedAt", sidebarcore.ArchivedSessionRowID("s2"), sidebarcore.ArchivedSessionRowID("s1")) >= 0 ||
		sidebarcore.CompareArchivedRows(proj.Rows, "archivedAt", sidebarcore.ArchivedSessionRowID("s1"), sidebarcore.ArchivedSessionRowID("s2")) <= 0 {
		t.Fatal("CompareArchivedRows archivedAt order mismatch")
	}
	if sidebarcore.CompareArchivedRows(proj.Rows, "name", sidebarcore.ArchivedSessionRowID("s3"), sidebarcore.ArchivedSessionRowID("s1")) >= 0 {
		t.Fatal("CompareArchivedRows name order mismatch")
	}

	// CheckedArchivedSessionIDs.
	gotChecked := sidebarcore.CheckedArchivedSessionIDs([]string{"proj:a", "sess:", "sess:s1", "sess:s2"})
	if !slices.Equal(gotChecked, []string{"s1", "s2"}) {
		t.Fatalf("CheckedArchivedSessionIDs = %v, want [s1 s2]", gotChecked)
	}
	if sidebarcore.CheckedArchivedSessionIDs(nil) != nil {
		t.Fatal("CheckedArchivedSessionIDs(nil) should be nil")
	}

	// ResolveArchivedIndices / MatchesArchivedRowOrder & new branch diff.
	resolved := sidebarcore.ResolveArchivedIndices(proj.LiveIndices, []string{"s1", "s2"})
	if !slices.Equal(resolved, []int{1, 2}) {
		t.Fatalf("ResolveArchivedIndices = %v, want [1 2]", resolved)
	}
	if sidebarcore.ResolveArchivedIndices(proj.LiveIndices, []string{"s1", ""}) != nil ||
		sidebarcore.ResolveArchivedIndices(proj.LiveIndices, []string{"missing"}) != nil {
		t.Fatal("ResolveArchivedIndices accepted empty/missing ID")
	}
	if !sidebarcore.MatchesArchivedRowOrder(proj.Rows, proj.LiveIndices, wt1, 1, func(int) string { return "s1" }) {
		t.Fatal("MatchesArchivedRowOrder failed on exact match")
	}
	if sidebarcore.MatchesArchivedRowOrder(proj.Rows, map[string]int{}, wt1, 1, func(int) string { return "s1" }) ||
		sidebarcore.MatchesArchivedRowOrder(proj.Rows, proj.LiveIndices, wt1, 1, func(int) string { return "s2" }) {
		t.Fatal("MatchesArchivedRowOrder accepted missing or mismatched ID")
	}
	added := sidebarcore.NewArchivedBranchRowIDs(filtered.Rows, proj.Rows, nil)
	if len(added) == 0 {
		t.Fatal("NewArchivedBranchRowIDs missed newly appeared branch rows")
	}
}

func TestSteadyStateZeroAllocs(t *testing.T) {
	tree := largeVirtualTree(60)
	prefs := sidebarcore.Prefs{HiddenProjects: map[string]bool{"other": true}}
	idAt := func(i int) string { return tree[i].id }

	var lastSig sidebarcore.FilterSignature
	var overrides map[string]*bool
	openGroups := make(map[sidebarcore.NodeID]bool, 8)
	// Warm map capacity before measuring steady-state zero allocs.
	plan := sidebarcore.InspectVirtualTree(tree, false, true, testMetrics, openGroups, "", sidebarcore.NodeID{}, sidebarcore.NodeID{})

	scope := sidebarcore.DragScope{Kind: sidebarcore.NodeSession, ProjectID: "p1", WorktreeID: "w1", HasWorktree: true}
	snap, _, _ := sidebarcore.CaptureSiblingSnapshot(make([]string, 0, 64), tree, false, true, scope, "a-005")
	slotScratch := make([]sidebarcore.DragSlot, 0, 16)
	ovScratch := make([]sidebarcore.SlotOverride, 0, 16)
	var rangeBuf [16]sidebarcore.RowRange
	var rowBuf [96]sidebarcore.VirtualRowRef
	entries := []sidebarcore.SlotMeasureEntry{
		{Kind: sidebarcore.NodeSession, ProjectID: "p1", WorktreeID: "w1", HasWorktree: true, ItemID: "a-000", SessionIdx: 0, RowBounds: sidebarcore.Rect{X: 0, Y: 62, W: 280, H: 34}},
	}
	tb := sidebarcore.Rect{X: 0, Y: 0, W: 280, H: 600}
	archRecs := []sidebarcore.ArchivedRecord{
		{ID: "s1", Title: "Build Alpha", ProjectID: "p1", ProjectLabel: "core", Worktree: "main", Node: "west1", ArchivedAtOrder: 10},
		{ID: "s2", Title: "Fix Beta", ProjectID: "p1", ProjectLabel: "core", Worktree: "main", Node: "west1", ArchivedAtOrder: 20},
	}
	archProj := sidebarcore.BuildArchivedProjection(len(archRecs), func(i int) sidebarcore.ArchivedRecord { return archRecs[i] }, "")

	checkZero := func(name string, fn func()) {
		t.Helper()
		if allocs := testing.AllocsPerRun(50, fn); allocs != 0 {
			t.Errorf("%s allocated %v times per run, want 0", name, allocs)
		}
	}

	checkZero("Prefs.HiddenProjectCount+ActiveViewFilterCount+HasActiveFilters", func() {
		_ = prefs.HiddenProjectCount(len(tree), idAt)
		_ = prefs.ActiveViewFilterCount(len(tree), idAt)
		_ = prefs.HasActiveFilters(len(tree), idAt)
	})
	checkZero("FilterTree pass-through", func() {
		_, _ = sidebarcore.FilterTree(tree, "", sidebarcore.Prefs{}, &overrides, &lastSig)
	})
	checkZero("AttentionCount+HasUnreadSessions+SessionMatches", func() {
		_ = sidebarcore.AttentionCount(tree)
		_ = sidebarcore.HasUnreadSessions(tree)
		_ = sidebarcore.SessionMatches(sidebarcore.Prefs{}, tree.SessionMeta(0, 0, 0), "alpha", "main", "session")
	})
	checkZero("CountVisibleRows+InspectVirtualTree+VirtualWindowRange+CollectVirtualRows", func() {
		clear(openGroups)
		n := sidebarcore.CountVisibleRows(tree, true)
		p := sidebarcore.InspectVirtualTree(tree, false, true, testMetrics, openGroups, "a-030", sidebarcore.SessionNodeID("p1", "w1", true, "a-020"), sidebarcore.NodeID{})
		s, e := sidebarcore.VirtualWindowRange(tree, true, n, testMetrics, 400, 900)
		rs := sidebarcore.AddRowRange(rangeBuf[:0], s, e, n)
		_ = sidebarcore.CollectVirtualRows(rowBuf[:0], tree, false, true, false, false, testMetrics, &p, rs)
	})
	checkZero("VerifySiblings+MatchPostCommit+ComputeAnalyticalSlots+CalibrateSlotModel+NearestLanding", func() {
		_, _ = sidebarcore.VerifySiblings(tree, false, true, scope, "a-005", snap)
		_ = sidebarcore.MatchPostCommitSiblings(tree, false, true, scope, snap, 5, 10)
		m := sidebarcore.ComputeAnalyticalSlots(&slotScratch, tree, true, scope, testMetrics, 280)
		m = sidebarcore.CalibrateSlotModel(m, &ovScratch, tb, true, len(entries), func(i int) sidebarcore.SlotMeasureEntry { return entries[i] })
		_ = m.NearestLanding(5, 5, m.LandingY(5, 10))
		_ = sidebarcore.AppendActiveVirtualRanges(rangeBuf[:0], tree, true, plan.TotalRows, &m, testMetrics, 5, 10, m.LandingY(5, 10), 100, 600)
	})
	checkZero("Navigation+ResolveFocusKey+RevealTarget", func() {
		k, _ := sidebarcore.FirstNavigableKey(tree, false)
		_, _, _ = sidebarcore.ApplyVirtualNavMove(tree, false, true, k, sidebarcore.NavNext)
		_, _ = sidebarcore.ResolveFocusKey(tree, false, true, sidebarcore.SessionNodeID("p1", "w1", true, "a-010"), 12)
		_, _ = sidebarcore.RevealTarget(tree, true, "a-010")
	})
	checkZero("ArchivedRecordsEqual+ArchivedMatchesQuery+CompareArchivedRows", func() {
		_ = sidebarcore.ArchivedRecordsEqual(len(archRecs), func(i int) sidebarcore.ArchivedRecord { return archRecs[i] }, archRecs)
		_ = sidebarcore.ArchivedMatchesQuery(archRecs[0], "alpha")
		_ = sidebarcore.CompareArchivedRows(archProj.Rows, "archivedAt", "sess:s1", "sess:s2")
	})
	checkZero("FormatWorktreeLabel plain", func() {
		_ = sidebarcore.FormatWorktreeLabel(sidebarcore.WorktreeLabelParts{Branch: "main"})
	})
}
