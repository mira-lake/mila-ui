package sidebarcore

import (
	"fmt"
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

func largeVirtualTree(sessionsPerWT int) testTree {
	makeSessions := func(prefix string, n int) []testSession {
		out := make([]testSession, n)
		for i := range n {
			out[i] = testSession{
				id:      fmt.Sprintf("%s-%03d", prefix, i),
				title:   fmt.Sprintf("Session %s %03d", prefix, i),
				tone:    ToneIdle,
				runtime: SessionRuntime("agent"),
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
	openGroups := make(map[NodeID]bool)
	focusKey := SessionNodeID("p2", "", false, "c-005")
	dragKey := SessionNodeID("p1", "w2", true, "b-003")
	plan := InspectVirtualTree(tree, false, true, testMetrics, openGroups, SessionNodeID("p1", "w2", true, "b-002"), focusKey, dragKey)
	if plan.TotalRows != 96 || plan.JumpCount != 9 {
		t.Fatalf("VirtualPlan = (rows=%d, jumps=%d), want (96, 9)", plan.TotalRows, plan.JumpCount)
	}
	if plan.JumpSlotFor(0, 0, 0) != 1 || plan.JumpSlotFor(0, 0, 8) != 9 || plan.JumpSlotFor(0, 0, 9) != 0 {
		t.Fatal("JumpSlotFor mismatch")
	}
	if !plan.FocusFound || !plan.RevealFound || !plan.DragFound {
		t.Fatalf("plan targets not found: focus=%v reveal=%v drag=%v", plan.FocusFound, plan.RevealFound, plan.DragFound)
	}
	if !openGroups[ProjectNodeID("p1")] || !openGroups[WorktreeNodeID("p1", "w1")] {
		t.Fatal("openGroups missing expanded containers")
	}

	// Window range near middle and past end (with overscan and zero overscan).
	startRow, endRow := VirtualWindowRange(tree, true, plan.TotalRows, testMetrics, 1200, 1600)
	if startRow <= 0 || endRow <= startRow || endRow > plan.TotalRows {
		t.Fatalf("VirtualWindowRange mid = (%d, %d)", startRow, endRow)
	}
	sEnd, eEnd := VirtualWindowRange(tree, true, plan.TotalRows, testMetrics, 99999, 100500)
	if sEnd != plan.TotalRows-testMetrics.VirtualOverscan || eEnd != plan.TotalRows {
		t.Fatalf("VirtualWindowRange past-end = (%d, %d)", sEnd, eEnd)
	}
	zeroOverscan := testMetrics
	zeroOverscan.VirtualOverscan = 0
	sZ, eZ := VirtualWindowRange(tree, true, plan.TotalRows, zeroOverscan, 99999, 100500)
	if sZ != plan.TotalRows-1 || eZ != plan.TotalRows {
		t.Fatalf("VirtualWindowRange zero-overscan past-end = (%d, %d)", sZ, eZ)
	}
	if s0, e0 := VirtualWindowRange(tree, true, 0, testMetrics, 0, 100); s0 != 0 || e0 != 0 {
		t.Fatalf("VirtualWindowRange empty = (%d, %d)", s0, e0)
	}
	// Window range in flattened mode (worktrees collapsed into flat session runs + direct project sessions).
	if sf, ef := VirtualWindowRange(tree, false, 94, testMetrics, 2000, 2600); sf <= 0 || ef <= sf {
		t.Fatalf("VirtualWindowRange flattened = (%d, %d)", sf, ef)
	}

	// CollectVirtualRows with pinned focus + reveal + tail of w1 (testing GuideLast & skipped-run nav counting).
	var rangeBuf [16]RowRange
	ranges := AddRowRange(rangeBuf[:0], 0, 5, plan.TotalRows)
	ranges = AddRowRange(ranges, 61, 62, plan.TotalRows) // last session of w1 -> GuideLast
	ranges = AddRowRange(ranges, plan.RevealRowIdx, plan.RevealRowIdx+2, plan.TotalRows)
	ranges = AddRowRange(ranges, plan.FocusRowIdx, plan.FocusRowIdx+1, plan.TotalRows)
	var rowBuf [96]VirtualRowRef
	mounted := CollectVirtualRows(rowBuf[:0], tree, false, true, false, false, testMetrics, &plan, ranges)
	if len(mounted) != 9 {
		t.Fatalf("mounted len = %d, want 9", len(mounted))
	}
	// First session under w1 must have GuideLine | GuideFirst, jumpSlot 1, and ShowNodeColumn on w1.
	if mounted[1].Kind != NodeWorktree || !mounted[1].ShowNodeColumn {
		t.Fatalf("worktree row ref = %+v", mounted[1])
	}
	if mounted[2].Kind != NodeSession || mounted[2].Guide != GuideLine|GuideFirst || mounted[2].JumpSlot != 1 {
		t.Fatalf("first session ref = %+v", mounted[2])
	}
	if mounted[5].Guide != GuideLine|GuideLast {
		t.Fatalf("last session guide = %v, want GuideLine|GuideLast", mounted[5].Guide)
	}
	// Disabled worktree session has ParentDisabled=true and NavPos=0.
	if !mounted[6].ParentDisabled || mounted[6].NavPos != 0 {
		t.Fatalf("disabled session ref = %+v", mounted[6])
	}
	// CollectVirtualRows skipping entire first run (ranges only in second project) keeps the global navigation position.
	tailOnly := CollectVirtualRows(rowBuf[:0], tree, false, true, false, false, testMetrics, &plan, []RowRange{{Start: 75, End: 78}})
	if len(tailOnly) != 3 || tailOnly[0].Kind != NodeProject || tailOnly[0].NavPos <= 60 {
		t.Fatalf("tailOnly mounted = %+v", tailOnly)
	}
	if empty := CollectVirtualRows(rowBuf[:0], tree, false, true, false, false, testMetrics, &plan, nil); len(empty) != 0 {
		t.Fatalf("empty ranges mounted = %d", len(empty))
	}
	// Flattened CollectVirtualRows & InspectVirtualTree (including direct & disabled worktree rows).
	flatPlan := InspectVirtualTree(tree, false, false, testMetrics, nil, SessionNodeID("p2", "", false, "c-001"), ProjectNodeID("p1"), ProjectNodeID("p2"))
	flatMounted := CollectVirtualRows(rowBuf[:0], tree, false, false, true, true, testMetrics, &flatPlan, []RowRange{{Start: 0, End: 4}, {Start: 73, End: 76}})
	if len(flatMounted) != 7 || flatMounted[1].Indent != testMetrics.FlatIndent {
		t.Fatalf("flattened mounted = %+v", flatMounted)
	}
	var nilPlan *VirtualPlan
	if nilPlan.JumpSlotFor(0, 0, 0) != 0 {
		t.Fatal("nil VirtualPlan.JumpSlotFor should return 0")
	}
}

func TestCollapsedUnreadRollupAndHierarchy(t *testing.T) {
	if WorktreeHasUnread(nil, 0, 0) || ProjectSummary(nil, 0).Unread {
		t.Fatal("nil tree should never report unread")
	}
	tree := testTree{
		{
			id: "p-git", label: "mila-ui", open: true,
			// Unrendered direct unread session must be ignored while Worktrees exist.
			sessions: []testSession{{id: "ghost", title: "Ghost", tone: ToneUnread}},
			worktrees: []testWorktree{
				{
					id: "wt-main", branch: "main", open: true,
					sessions: []testSession{
						{id: "s-run", title: "Running", tone: ToneRunning},
						{id: "s-wait", title: "Waiting", tone: ToneWaiting},
						{id: "s-err", title: "Error", tone: ToneError},
						{id: "s-exit", title: "Exiting", tone: ToneIdle, unread: true, exiting: true},
					},
				},
				{
					id: "wt-feat", branch: "feat/nav", open: false,
					sessions: []testSession{
						{id: "s-unread", title: "Unread", tone: ToneRunning, unread: true},
					},
				},
				{id: "wt-empty", branch: "chore/empty", open: false},
			},
		},
		{
			id: "p-dup", label: "docs-site", open: false,
			worktrees: []testWorktree{
				{
					id: "wt-main", branch: "main", open: false,
					sessions: []testSession{
						{id: "s-docs", title: "Docs", tone: ToneIdle},
					},
				},
			},
		},
		{
			id: "p-direct", label: "Notes", open: false,
			sessions: []testSession{
				{id: "s-legacy", title: "Legacy", tone: ToneUnread},
			},
		},
	}

	if WorktreeHasUnread(tree, 0, 0) || WorktreeHasUnread(tree, 0, 2) || WorktreeHasUnread(tree, 1, 0) {
		t.Fatal("read, waiting/running/error, exiting, or empty worktrees must not report unread")
	}
	if !WorktreeHasUnread(tree, 0, 1) {
		t.Fatal("wt-feat should report unread")
	}
	if !ProjectSummary(tree, 0).Unread || ProjectSummary(tree, 1).Unread || !ProjectSummary(tree, 2).Unread {
		t.Fatalf("ProjectSummary = (%v, %v, %v), want (true, false, true)",
			ProjectSummary(tree, 0).Unread, ProjectSummary(tree, 1).Unread, ProjectSummary(tree, 2).Unread)
	}
	// Clearing the sole unread worktree session must clear project unread despite unreachable direct session.
	tree[0].worktrees[1].sessions[0].unread = false
	if ProjectSummary(tree, 0).Unread {
		t.Fatal("git project with read worktrees must not inherit unrendered direct sessions")
	}
}

type countedSessionTree struct {
	testTree
	reads int
}

func (t *countedSessionTree) SessionMeta(pi, wi, si int) SessionMeta {
	t.reads++
	return t.testTree.SessionMeta(pi, wi, si)
}

func TestVirtualScrollSkipsCollapsedSessions(t *testing.T) {
	tree := &countedSessionTree{testTree: testTree{
		{id: "closed", sessions: make([]testSession, 100_000)},
		{id: "open", open: true, worktrees: []testWorktree{{id: "branch", sessions: make([]testSession, 64)}}},
	}}
	for range 60 {
		tree.testTree = append(tree.testTree, testProject{})
	}
	plan := InspectVirtualTree(tree, false, true, testMetrics, nil, NodeID{}, NodeID{}, NodeID{})
	tree.reads = 0
	var rows []VirtualRowRef
	for i := range 100 {
		// The focused project remains mounted while the viewport moves.
		ranges := []RowRange{{Start: 0, End: 1}, {Start: 1 + i/4, End: 8 + i/4}}
		rows = CollectVirtualRows(rows[:0], tree, false, true, false, false, testMetrics, &plan, ranges)
		if len(rows) == 0 || rows[0].PI != 0 || rows[0].Kind != NodeProject {
			t.Fatal("pinned project lost during scroll")
		}
	}
	if tree.reads != 0 {
		t.Fatalf("scrolling read %d hidden sessions", tree.reads)
	}
}

func TestNavigationRevealAndFocusFallback(t *testing.T) {
	tree := sampleTree()
	// Summary & selection checks.
	run, workers := WorktreeSummary(tree, 0, 0)
	if run != 1 || workers != 2 {
		t.Fatalf("WorktreeSummary(0,0) = (%d, %d), want (1, 2)", run, workers)
	}
	if !WorktreeContainsSelected(tree, 0, 0, "s-run") ||
		WorktreeContainsSelected(tree, 0, 0, "wt-main") ||
		WorktreeContainsSelected(tree, 0, 1, "s-exit") ||
		WorktreeContainsSelected(tree, 0, 0, "") {
		t.Fatal("WorktreeContainsSelected mismatch")
	}
	if !ProjectHasWorktreeNodes(tree, 0, true, false) ||
		ProjectHasWorktreeNodes(tree, 0, true, true) ||
		ProjectHasWorktreeNodes(tree, 0, false, false) ||
		ProjectHasWorktreeNodes(tree, 1, true, false) {
		t.Fatal("ProjectHasWorktreeNodes mismatch")
	}

	// RevealTarget expands collapsed worktree and rejects exiting/empty/missing targets.
	tree[0].open = false
	tree[0].worktrees[1].open = false
	if found, sweep := RevealTarget(tree, true, "", "", "s-wait"); !found.Valid() || !sweep || !tree[0].open || !tree[0].worktrees[1].open {
		t.Fatalf("RevealTarget(s-wait) = (%v, %v)", found, sweep)
	}
	if found, _ := RevealTarget(tree, true, "", "", "s-exit"); found.Valid() {
		t.Fatal("RevealTarget should reject exiting session")
	}
	if found, _ := RevealTarget(tree, true, "", "", ""); found.Valid() {
		t.Fatal("RevealTarget should reject empty ID")
	}
	tree[0].open = false
	if found, sweep := RevealTarget(tree, true, "", "wt-empty", ""); !found.Valid() || !sweep || !tree[0].open {
		t.Fatalf("RevealTarget(wt-empty) = (%v, %v)", found, sweep)
	}
	tree[0].open = false
	if found, sweep := RevealTarget(tree, false, "", "", "s-wait"); !found.Valid() || !sweep || !tree[0].open {
		t.Fatalf("flattened RevealTarget(s-wait) = (%v, %v)", found, sweep)
	}
	tree[1].open = false
	if found, sweep := RevealTarget(tree, true, "", "", "s-idle"); !found.Valid() || !sweep || !tree[1].open {
		t.Fatalf("direct RevealTarget(s-idle) = (%v, %v)", found, sweep)
	}

	// Keyboard navigation: First, Last, Next, Prev, Forth (expand + step into), Back (collapse + parent).
	tree = sampleTree()
	first, ok := FirstNavigableKey(tree, false)
	if !ok || first != ProjectNodeID("p-main") {
		t.Fatalf("FirstNavigableKey = (%+v, %v)", first, ok)
	}
	last, ok := LastNavigableKey(tree, false, true)
	if !ok || last != SessionNodeID("p-notes", "", false, "s-legacy") {
		t.Fatalf("LastNavigableKey = (%+v, %v)", last, ok)
	}
	// Disabled tree returns no navigable keys.
	if _, ok := FirstNavigableKey(tree, true); ok {
		t.Fatal("disabled FirstNavigableKey succeeded")
	}
	if _, ok := LastNavigableKey(tree, true, true); ok {
		t.Fatal("disabled LastNavigableKey succeeded")
	}
	// LastNavigableKey on Git-only tree (with ShowWorktrees true & false).
	gitOnly := tree[:1]
	if lk, ok := LastNavigableKey(gitOnly, false, true); !ok || lk != WorktreeNodeID("p-main", "wt-empty") {
		t.Fatalf("LastNavigableKey(gitOnly, showWT=true) = (%+v, %v)", lk, ok)
	}
	if lk, ok := LastNavigableKey(gitOnly, false, false); !ok || lk != SessionNodeID("p-main", "wt-feat", true, "s-err") {
		t.Fatalf("LastNavigableKey(gitOnly, showWT=false) = (%+v, %v)", lk, ok)
	}
	// NavFirst / NavLast / NavForth on closed & open worktree / flattened / direct project.
	if k, moved, _ := ApplyVirtualNavMove(tree, false, true, last, NavFirst); !moved || k != first {
		t.Fatalf("NavFirst = (%+v, %v)", k, moved)
	}
	if k, moved, _ := ApplyVirtualNavMove(tree, false, true, first, NavLast); !moved || k != last {
		t.Fatalf("NavLast = (%+v, %v)", k, moved)
	}
	// NavForth on closed wt-feat expands it, then steps into s-wait.
	wtFeatKey := WorktreeNodeID("p-main", "wt-feat")
	if _, moved, toggled := ApplyVirtualNavMove(tree, false, true, wtFeatKey, NavForth); moved || !toggled || !tree[0].worktrees[1].open {
		t.Fatal("NavForth did not expand closed wt-feat")
	}
	if k, moved, _ := ApplyVirtualNavMove(tree, false, true, wtFeatKey, NavForth); !moved || k.ItemID != "s-wait" {
		t.Fatalf("NavForth on open wt-feat = (%+v, %v)", k, moved)
	}
	// NavForth on open project in flattened mode -> first worktree session; on direct project -> first direct session.
	if k, moved, _ := ApplyVirtualNavMove(tree, false, false, first, NavForth); !moved || k.ItemID != "s-run" {
		t.Fatalf("flattened NavForth on p-main = (%+v, %v)", k, moved)
	}
	if k, moved, _ := ApplyVirtualNavMove(tree, false, true, ProjectNodeID("p-notes"), NavForth); !moved || k.ItemID != "s-idle" {
		t.Fatalf("direct NavForth on p-notes = (%+v, %v)", k, moved)
	}
	// Flattened NavNext across worktree sessions and direct sessions.
	if k, moved, _ := ApplyVirtualNavMove(tree, false, false, first, NavNext); !moved || k.ItemID != "s-run" {
		t.Fatalf("flattened NavNext from p-main = (%+v, %v)", k, moved)
	}
	// ProjectContainsNode for worktree and direct session.
	if !ProjectContainsNode(tree, 0, wtFeatKey) || !ProjectContainsNode(tree, 1, SessionNodeID("p-notes", "", false, "s-idle")) ||
		ProjectContainsNode(tree, 99, wtFeatKey) {
		t.Fatal("ProjectContainsNode mismatch")
	}

	// NavNext from invalid key selects first; NavPrev from invalid selects last.
	if k, moved, _ := ApplyVirtualNavMove(tree, false, true, NodeID{}, NavNext); !moved || k != first {
		t.Fatalf("NavNext from invalid = (%+v, %v)", k, moved)
	}
	if k, moved, _ := ApplyVirtualNavMove(tree, false, true, NodeID{}, NavPrev); !moved || k != last {
		t.Fatalf("NavPrev from invalid = (%+v, %v)", k, moved)
	}
	// Step Forth on open project -> first worktree.
	k, moved, toggled := ApplyVirtualNavMove(tree, false, true, first, NavForth)
	if !moved || toggled || k != WorktreeNodeID("p-main", "wt-main") {
		t.Fatalf("Forth on open project = (%+v, moved=%v, toggled=%v)", k, moved, toggled)
	}
	// Step Back on open worktree -> collapses worktree.
	k, moved, toggled = ApplyVirtualNavMove(tree, false, true, k, NavBack)
	if moved || !toggled || tree[0].worktrees[0].open {
		t.Fatalf("Back on open worktree = (%+v, moved=%v, toggled=%v)", k, moved, toggled)
	}
	// Step Back again on closed worktree -> moves up to project.
	k, moved, toggled = ApplyVirtualNavMove(tree, false, true, k, NavBack)
	if !moved || toggled || k != first {
		t.Fatalf("Back on closed worktree = (%+v, moved=%v, toggled=%v)", k, moved, toggled)
	}
	// Step Back on open project -> collapses project; Forth re-expands.
	_, moved, toggled = ApplyVirtualNavMove(tree, false, true, first, NavBack)
	if moved || !toggled || tree[0].open {
		t.Fatal("Back did not collapse project")
	}
	_, moved, toggled = ApplyVirtualNavMove(tree, false, true, first, NavForth)
	if moved || !toggled || !tree[0].open {
		t.Fatal("Forth did not expand project")
	}
	// NavNext / NavPrev between session and parent worktree + Back from session to worktree.
	tree[0].worktrees[0].open = true
	s0 := SessionNodeID("p-main", "wt-main", true, "s-run")
	if next, moved, _ := ApplyVirtualNavMove(tree, false, true, s0, NavNext); !moved || next.ItemID != "s-unread" {
		t.Fatalf("NavNext from s-run = (%+v, %v)", next, moved)
	}
	if prev, moved, _ := ApplyVirtualNavMove(tree, false, true, s0, NavPrev); !moved || prev != WorktreeNodeID("p-main", "wt-main") {
		t.Fatalf("NavPrev from s-run = (%+v, %v)", prev, moved)
	}
	if back, moved, _ := ApplyVirtualNavMove(tree, false, true, s0, NavBack); !moved || back != WorktreeNodeID("p-main", "wt-main") {
		t.Fatalf("NavBack from s-run = (%+v, %v)", back, moved)
	}
	// Flattened mode Back from worktree session -> project.
	if back, moved, _ := ApplyVirtualNavMove(tree, false, false, s0, NavBack); !moved || back != first {
		t.Fatalf("flattened NavBack from s-run = (%+v, %v)", back, moved)
	}
	// Direct session Back -> project.
	directS := SessionNodeID("p-notes", "", false, "s-idle")
	if back, moved, _ := ApplyVirtualNavMove(tree, false, true, directS, NavBack); !moved || back != ProjectNodeID("p-notes") {
		t.Fatalf("direct NavBack = (%+v, %v)", back, moved)
	}

	// ResolveFocusKey: visible, collapsed worktree ancestor, collapsed project ancestor, switched out of ShowWorktrees, deleted fallback.
	if rk, ok := ResolveFocusKey(tree, false, true, s0, 2); !ok || rk != s0 {
		t.Fatalf("visible ResolveFocusKey = (%+v, %v)", rk, ok)
	}
	// Collapse wt-main -> resolves to wt-main.
	tree[0].worktrees[0].open = false
	if rk, ok := ResolveFocusKey(tree, false, true, s0, 2); !ok || rk != WorktreeNodeID("p-main", "wt-main") {
		t.Fatalf("collapsed wt ResolveFocusKey = (%+v, %v)", rk, ok)
	}
	// Collapse p-main -> resolves to p-main.
	tree[0].open = false
	if rk, ok := ResolveFocusKey(tree, false, true, s0, 2); !ok || rk != ProjectNodeID("p-main") {
		t.Fatalf("collapsed proj ResolveFocusKey = (%+v, %v)", rk, ok)
	}
	// Switch out of ShowWorktrees while focused on worktree -> resolves to its first session (or project if empty).
	tree[0].open = true
	if rk, ok := ResolveFocusKey(tree, false, false, WorktreeNodeID("p-main", "wt-main"), 1); !ok || rk != s0 {
		t.Fatalf("flattened wt focus fallback = (%+v, %v)", rk, ok)
	}
	if rk, ok := ResolveFocusKey(tree, false, false, WorktreeNodeID("p-main", "wt-empty"), 3); !ok || rk != ProjectNodeID("p-main") {
		t.Fatalf("flattened empty wt focus fallback = (%+v, %v)", rk, ok)
	}
	// Deleted session falls back to nearest at/after lastRowIdx, then lastBefore.
	deleted := SessionNodeID("p-notes", "", false, "gone")
	if rk, ok := ResolveFocusKey(tree, false, true, deleted, 999); !ok || rk != last {
		t.Fatalf("deleted fallback lastBefore = (%+v, %v)", rk, ok)
	}
	if rk, ok := ResolveFocusKey(tree, false, true, deleted, 0); !ok || rk != first {
		t.Fatalf("deleted fallback firstAtOrAfter = (%+v, %v)", rk, ok)
	}
}

func TestArchivedProjectionSortingAndIntegrity(t *testing.T) {
	records := []ArchivedRecord{
		{ID: "", Title: "ignored empty"},
		{ID: "s1", Title: "Slash project", ProjectID: "a/b", ProjectLabel: "a/b", WorktreeID: "c", Worktree: "c", Node: "n1", ArchivedAtLabel: "1h ago", ArchivedAtOrder: 30},
		{ID: "s2", Title: "Slash worktree", ProjectID: "a", ProjectLabel: "a", WorktreeID: "b/c", Worktree: "b/c", Node: "n2", ArchivedAtLabel: "2h ago", ArchivedAtOrder: 20},
		{ID: "s1", Title: "Duplicate ignored", ProjectID: "a", ProjectLabel: "a", WorktreeID: "b/c", Worktree: "b/c", ArchivedAtLabel: "3h ago", ArchivedAtOrder: 99},
		{ID: "s3", Title: "Direct default", ArchivedAtLabel: "5m ago", ArchivedAtOrder: 40},
	}
	recAt := func(i int) ArchivedRecord { return records[i] }

	proj := BuildArchivedProjection(len(records), recAt, "")
	if proj.VisibleLeaves != 3 || len(proj.LiveIndices) != 3 || len(proj.Nodes) != 3 {
		t.Fatalf("BuildArchivedProjection = (leaves=%d, live=%d, nodes=%d)", proj.VisibleLeaves, len(proj.LiveIndices), len(proj.Nodes))
	}
	// Duplicate ID must keep first record index.
	if idx := proj.LiveIndices["s1"]; idx != 1 || records[idx].Title != "Slash project" {
		t.Fatalf("duplicate s1 kept index=%d title=%q, want first occurrence", idx, records[idx].Title)
	}
	// Length-prefixed worktree row IDs must not collide.
	wt1 := ArchivedWorktreeRowID("a/b", "c")
	wt2 := ArchivedWorktreeRowID("a", "b/c")
	if wt1 == wt2 {
		t.Fatal("ArchivedWorktreeRowID collided")
	}
	if proj.Rows[wt1].Count != 1 || proj.Rows[wt2].Count != 1 {
		t.Fatalf("worktree row meta missing: %v %v", proj.Rows[wt1], proj.Rows[wt2])
	}
	// Default project fallback.
	unassigned := proj.Nodes[2]
	if meta := proj.Rows[unassigned.ID]; unassigned.ID == ArchivedProjectRowID("default") ||
		meta.Kind != ArchivedRowProject || meta.Label != "default" || meta.Order != 40 ||
		!slices.Equal(meta.SessionIDs, []string{"s3"}) {
		t.Fatalf("default project %q meta = %+v", unassigned.ID, meta)
	}

	// Filtering by query narrows leaves while keeping all LiveIndices intact.
	filtered := BuildArchivedProjection(len(records), recAt, "  n2 ")
	if filtered.VisibleLeaves != 1 || len(filtered.LiveIndices) != 3 {
		t.Fatalf("filtered archived = (leaves=%d, live=%d)", filtered.VisibleLeaves, len(filtered.LiveIndices))
	}
	// Empty input.
	empty := BuildArchivedProjection(0, nil, "q")
	if empty.VisibleLeaves != 0 || len(empty.Nodes) != 0 || empty.Query != "q" {
		t.Fatalf("empty archived projection = %+v", empty)
	}

	// ArchivedRecordEqual.
	if !ArchivedRecordEqual(records[1], records[1]) || ArchivedRecordEqual(records[1], records[2]) {
		t.Fatal("ArchivedRecordEqual mismatch")
	}

	// CompareArchivedRows by archivedAt (both directions) and label tie-break.
	if CompareArchivedRows(proj.Rows, "archivedAt", ArchivedSessionRowID("s2"), ArchivedSessionRowID("s1")) >= 0 ||
		CompareArchivedRows(proj.Rows, "archivedAt", ArchivedSessionRowID("s1"), ArchivedSessionRowID("s2")) <= 0 {
		t.Fatal("CompareArchivedRows archivedAt order mismatch")
	}
	if CompareArchivedRows(proj.Rows, "name", ArchivedSessionRowID("s3"), ArchivedSessionRowID("s1")) >= 0 {
		t.Fatal("CompareArchivedRows name order mismatch")
	}

	// CheckedArchivedSessionIDs.
	gotChecked := CheckedArchivedSessionIDs([]string{"proj:a", "sess:", "sess:s1", "sess:s2"})
	if !slices.Equal(gotChecked, []string{"s1", "s2"}) {
		t.Fatalf("CheckedArchivedSessionIDs = %v, want [s1 s2]", gotChecked)
	}
	if CheckedArchivedSessionIDs(nil) != nil {
		t.Fatal("CheckedArchivedSessionIDs(nil) should be nil")
	}

	// ResolveArchivedIndices / MatchesArchivedRowOrder & new branch diff.
	resolved := ResolveArchivedIndices(proj.LiveIndices, []string{"s1", "s2"})
	if !slices.Equal(resolved, []int{1, 2}) {
		t.Fatalf("ResolveArchivedIndices = %v, want [1 2]", resolved)
	}
	if ResolveArchivedIndices(proj.LiveIndices, []string{"s1", ""}) != nil ||
		ResolveArchivedIndices(proj.LiveIndices, []string{"missing"}) != nil {
		t.Fatal("ResolveArchivedIndices accepted empty/missing ID")
	}
	if !MatchesArchivedRowOrder(proj.Rows, proj.LiveIndices, wt1, 1, func(int) string { return "s1" }) {
		t.Fatal("MatchesArchivedRowOrder failed on exact match")
	}
	if MatchesArchivedRowOrder(proj.Rows, map[string]int{}, wt1, 1, func(int) string { return "s1" }) ||
		MatchesArchivedRowOrder(proj.Rows, proj.LiveIndices, wt1, 1, func(int) string { return "s2" }) {
		t.Fatal("MatchesArchivedRowOrder accepted missing or mismatched ID")
	}
	added := NewArchivedBranchRowIDs(filtered.Rows, proj.Rows, nil)
	if len(added) == 0 {
		t.Fatal("NewArchivedBranchRowIDs missed newly appeared branch rows")
	}
}

func TestSteadyStateZeroAllocs(t *testing.T) {
	treeVal := largeVirtualTree(60)
	tree := &treeVal
	prefs := Prefs{HiddenProjects: map[string]bool{"other": true}}
	idAt := func(i int) string { return treeVal[i].id }

	var lastSig FilterSignature
	var overrides map[string]*bool
	openGroups := make(map[NodeID]bool, 8)
	// Warm map capacity before measuring steady-state zero allocs.
	plan := InspectVirtualTree(tree, false, true, testMetrics, openGroups, NodeID{}, NodeID{}, NodeID{})

	scope := DragScope{Kind: NodeSession, ProjectID: "p1", WorktreeID: "w1", HasWorktree: true}
	snap, _, _ := CaptureSiblingSnapshot(make([]string, 0, 64), tree, false, true, scope, "a-005")
	slotScratch := make([]DragSlot, 0, 16)
	var rangeBuf [16]RowRange
	var rowBuf [96]VirtualRowRef
	archRecs := []ArchivedRecord{
		{ID: "s1", Title: "Build Alpha", ProjectID: "p1", ProjectLabel: "core", Worktree: "main", Node: "west1", ArchivedAtOrder: 10},
		{ID: "s2", Title: "Fix Beta", ProjectID: "p1", ProjectLabel: "core", Worktree: "main", Node: "west1", ArchivedAtOrder: 20},
	}
	archProj := BuildArchivedProjection(len(archRecs), func(i int) ArchivedRecord { return archRecs[i] }, "")

	checkZero := func(name string, fn func()) {
		t.Helper()
		if allocs := testing.AllocsPerRun(50, fn); allocs != 0 {
			t.Errorf("%s allocated %v times per run, want 0", name, allocs)
		}
	}

	checkZero("Prefs.HiddenProjectCount+ActiveViewFilterCount+HasActiveFilters", func() {
		_ = prefs.HiddenProjectCount(len(treeVal), idAt)
		_ = prefs.ActiveViewFilterCount()
		_ = prefs.HasActiveFilters()
	})
	checkZero("FilterTree pass-through", func() {
		_, _ = FilterTree(tree, "", Prefs{}, &overrides, &lastSig)
	})
	checkZero("SessionMatches", func() {
		_ = SessionMatches(Prefs{}, tree.SessionMeta(0, 0, 0), "alpha", "main", "session")
	})
	checkZero("InspectVirtualTree+VirtualWindowRange+CollectVirtualRows", func() {
		clear(openGroups)
		p := InspectVirtualTree(tree, false, true, testMetrics, openGroups, SessionNodeID("p1", "w1", true, "a-030"), SessionNodeID("p1", "w1", true, "a-020"), NodeID{})
		s, e := VirtualWindowRange(tree, true, p.TotalRows, testMetrics, 400, 900)
		rs := AddRowRange(rangeBuf[:0], s, e, p.TotalRows)
		_ = CollectVirtualRows(rowBuf[:0], tree, false, true, false, false, testMetrics, &p, rs)
	})
	checkZero("VerifySiblings+MatchPostCommit+ComputeAnalyticalSlots+NearestLanding", func() {
		_, _ = VerifySiblings(tree, false, true, scope, "a-005", snap)
		_ = MatchPostCommitSiblings(tree, false, true, scope, snap, 5, 10)
		m := ComputeAnalyticalSlots(&slotScratch, tree, true, scope, testMetrics, 280)
		_ = m.NearestLanding(5, 5, m.LandingY(5, 10))
		_ = AppendActiveVirtualRanges(rangeBuf[:0], tree, true, plan.TotalRows, &m, testMetrics, 5, 10, m.LandingY(5, 10), 100, 600)
	})
	checkZero("Navigation+ResolveFocusKey+RevealTarget", func() {
		k, _ := FirstNavigableKey(tree, false)
		_, _, _ = ApplyVirtualNavMove(tree, false, true, k, NavNext)
		_, _ = ResolveFocusKey(tree, false, true, SessionNodeID("p1", "w1", true, "a-010"), 12)
		_, _ = RevealTarget(tree, true, "", "", "a-010")
	})
	alphaQuery := kernelbase.CompileLowerQuery("alpha")
	checkZero("archivedMatchesQuery+CompareArchivedRows", func() {
		_ = archivedMatchesQuery(archRecs[0], alphaQuery)
		_ = CompareArchivedRows(archProj.Rows, "archivedAt", "sess:s1", "sess:s2")
	})
	checkZero("FormatWorktreeLabel plain", func() {
		_ = FormatWorktreeLabel(WorktreeLabelParts{Branch: "main"})
	})
	checkZero("ProjectSummary+WorktreeHasUnread", func() {
		_ = ProjectSummary(tree, 0).Unread
		_ = WorktreeHasUnread(tree, 0, 0)
	})
}

func TestArchivedRollupPreservesMaxOrderWhenTimeLabelEmpty(t *testing.T) {
	records := []ArchivedRecord{
		{ID: "p1-new", Title: "Newer", ProjectID: "p1", ProjectLabel: "Alpha", WorktreeID: "w1", Worktree: "main", ArchivedAtLabel: "", ArchivedAtOrder: 500},
		{ID: "p1-old", Title: "Older", ProjectID: "p1", ProjectLabel: "Alpha", WorktreeID: "w1", Worktree: "main", ArchivedAtLabel: "2d ago", ArchivedAtOrder: 100},
		{ID: "p1-w2", Title: "Older WT", ProjectID: "p1", ProjectLabel: "Alpha", WorktreeID: "w2", Worktree: "feat", ArchivedAtLabel: "3d ago", ArchivedAtOrder: 50},
		{ID: "p2-mid", Title: "Mid", ProjectID: "p2", ProjectLabel: "Beta", WorktreeID: "w3", Worktree: "main", ArchivedAtLabel: "1d ago", ArchivedAtOrder: 250},
	}
	proj := BuildArchivedProjection(len(records), func(i int) ArchivedRecord { return records[i] }, "")
	wtRow := ArchivedWorktreeRowID("p1", "w1")
	p1Row := ArchivedProjectRowID("p1")
	p2Row := ArchivedProjectRowID("p2")

	if got := proj.Rows[wtRow].Order; got != 500 {
		t.Fatalf("worktree rollup Order = %d, want 500", got)
	}
	if got := proj.Rows[p1Row].Order; got != 500 {
		t.Fatalf("project rollup Order = %d, want 500", got)
	}
	if cmp := CompareArchivedRows(proj.Rows, "archivedAt", p1Row, p2Row); cmp <= 0 {
		t.Fatalf("CompareArchivedRows(p1[500], p2[250]) = %d, want > 0", cmp)
	}
}

func TestArchivedGroupIdentitySources(t *testing.T) {
	records := []ArchivedRecord{
		{ID: "none"},
		{ID: "id", ProjectID: "default"},
		{ID: "label", ProjectLabel: "default"},
		{ID: "direct", ProjectID: "core", ProjectLabel: "Team"},
		{ID: "dev", ProjectID: "core", ProjectLabel: "Team", WorktreeID: "main", Worktree: "dev", ArchivedAtOrder: 2},
		{ID: "main", ProjectID: "core", Worktree: "main", ArchivedAtOrder: 9, ArchivedAtLabel: "latest"},
		{ID: "dev2", ProjectID: "core", WorktreeID: "main", Worktree: "dev", ArchivedAtOrder: 3},
		{ID: "main2", ProjectID: "core", Worktree: "main", ArchivedAtOrder: 1},
		{ID: "other", ProjectLabel: "core", WorktreeID: "main", Worktree: "dev"},
		{ID: "other2", ProjectLabel: "core", Worktree: "main"},
	}
	project := func(query string) ArchivedProjection {
		return BuildArchivedProjection(len(records), func(i int) ArchivedRecord { return records[i] }, query)
	}
	p := project("")
	if len(p.Nodes) != 5 {
		t.Fatalf("project groups = %d, want 5 independent groups", len(p.Nodes))
	}
	seen := map[string]bool{}
	check := func(node ArchivedTreeNode, kind ArchivedRowKind, label string, ids ...string) {
		t.Helper()
		meta := p.Rows[node.ID]
		if node.ID == "" || seen[node.ID] || node.Label != label || meta.Label != label ||
			meta.Kind != kind || meta.Count != len(ids) || !slices.Equal(meta.SessionIDs, ids) {
			t.Fatalf("group %q = %+v, want %q with %v", node.ID, meta, label, ids)
		}
		seen[node.ID] = true
	}
	for i, id := range []string{"none", "id", "label"} {
		check(p.Nodes[i], ArchivedRowProject, "default", id)
	}
	team, named := p.Nodes[3], p.Nodes[4]
	check(team, ArchivedRowProject, "Team", "dev", "dev2", "main", "main2", "direct")
	check(named, ArchivedRowProject, "core", "other", "other2")
	if len(team.Children) != 3 || len(named.Children) != 2 || team.Children[2].ID != ArchivedSessionRowID("direct") {
		t.Fatalf("unexpected worktree or direct children: %v, %v", team.Children, named.Children)
	}
	check(team.Children[0], ArchivedRowWorktree, "dev", "dev", "dev2")
	check(team.Children[1], ArchivedRowWorktree, "main", "main", "main2")
	check(named.Children[0], ArchivedRowWorktree, "dev", "other")
	check(named.Children[1], ArchivedRowWorktree, "main", "other2")
	if team.ID != ArchivedProjectRowID("core") || team.Children[0].ID != ArchivedWorktreeRowID("core", "main") ||
		p.Nodes[1].ID != ArchivedProjectRowID("default") || p.Rows[team.ID].Order != 9 ||
		p.Rows[team.ID].TimeLabel != "latest" || p.Rows[team.Children[0].ID].Order != 3 {
		t.Fatal("explicit row identities or independent time rollups changed")
	}
	records[3].ProjectLabel = "Renamed"
	records[4].Worktree = "feature"
	renamed := project("").Nodes[3]
	if renamed.ID != team.ID || renamed.Children[0].ID != team.Children[0].ID || renamed.Label != "Renamed" || renamed.Children[0].Label != "feature" {
		t.Fatalf("renaming changed explicit identity or kept stale labels: %+v", renamed)
	}
	filtered := project("main")
	if len(filtered.Nodes) != 2 || filtered.Nodes[0].Children[0].ID != team.Children[1].ID ||
		filtered.Nodes[1].Children[0].ID != named.Children[1].ID ||
		!slices.Equal(filtered.Rows[team.ID].SessionIDs, []string{"main", "main2"}) {
		t.Fatalf("filtered project identity or membership changed: %v", filtered.Nodes)
	}
}

func TestVirtualScrollSkipsOffscreenSessions(t *testing.T) {
	tree := &countedSessionTree{testTree: largeVirtualTree(16000)}
	wt := &tree.testTree[0].worktrees[0]
	for i := range wt.sessions {
		wt.sessions[i].disabled = i%7 == 0
		wt.sessions[i].exiting = i%11 == 0
	}
	check := func() {
		t.Helper()
		plan := InspectVirtualTree(tree, false, true, testMetrics, nil, NodeID{}, NodeID{}, NodeID{})
		end, nav := 2, 2
		if wt.open {
			for _, s := range wt.sessions {
				end++
				if !s.disabled && !s.exiting {
					nav++
				}
			}
		}
		// Pin the first project and the last row of the following project.
		ranges := []RowRange{{0, 1}, {max(1, end-24), end}, {plan.TotalRows - 1, plan.TotalRows}}
		tree.reads = 0
		rows := CollectVirtualRows(nil, tree, false, true, false, false, testMetrics, &plan, ranges)
		if tree.reads != 0 {
			t.Errorf("read %d sessions for %d mounted rows", tree.reads, len(rows))
		}
		if got := rows[len(rows)-1].NavPos; got != nav+21 {
			t.Fatalf("last position = %d, want %d", got, nav+21)
		}
		for i := len(rows) - 2; i > 0; i-- {
			r := rows[i]
			want := nav
			if r.Kind == NodeSession && (wt.sessions[r.SI].disabled || wt.sessions[r.SI].exiting) {
				want = 0
			} else {
				nav--
			}
			if r.NavPos != want {
				t.Fatalf("row %d: position = %d, want %d", r.RowIdx, r.NavPos, want)
			}
		}
	}
	check()
	wt.sessions = slices.Insert(wt.sessions, 63, testSession{id: "added"})
	check()
	wt.sessions = slices.Delete(wt.sessions, 15, 92)
	check()
	wt.open = false
	check()
	wt.open = true
	wt.sessions = slices.DeleteFunc(wt.sessions, func(s testSession) bool { return s.disabled })
	check()
}

func BenchmarkCollectVirtualRows(b *testing.B) {
	tree := &countedSessionTree{testTree: largeVirtualTree(16000)[:1]}
	tree.testTree[0].worktrees = tree.testTree[0].worktrees[:1]
	for _, mixed := range []bool{false, true} {
		if mixed {
			for i := range tree.testTree[0].worktrees[0].sessions {
				s := &tree.testTree[0].worktrees[0].sessions[i]
				s.disabled = i%7 == 0
				s.exiting = i%11 == 0
			}
		}
		plan := InspectVirtualTree(tree, false, true, testMetrics, nil, NodeID{}, NodeID{}, NodeID{})
		for name, ranges := range map[string][]RowRange{
			"top":    {{2, 26}},
			"bottom": {{15978, 16002}},
			"pinned": {{2, 26}, {16001, 16002}},
		} {
			b.Run(fmt.Sprintf("%s/mixed=%t", name, mixed), func(b *testing.B) {
				var buf [25]VirtualRowRef
				tree.reads = 0
				b.ReportAllocs()
				for b.Loop() {
					CollectVirtualRows(buf[:0], tree, false, true, false, false, testMetrics, &plan, ranges)
				}
				b.ReportMetric(float64(tree.reads)/float64(b.N), "reads/op")
			})
		}
	}
}

func TestRevealResolvesOnePathBeforeOpeningAncestors(t *testing.T) {
	tree := testTree{{id: "same", worktrees: []testWorktree{
		{id: "other", sessions: []testSession{{id: "same"}}},
		{id: "same", sessions: []testSession{{id: "same"}}},
	}}}
	check := func(show bool, worktree, session string, want NodeID, row int) {
		t.Helper()
		id, sweep := RevealTarget(tree, show, "same", worktree, session)
		if id != want || sweep != want.Valid() {
			t.Fatalf("target (%q, %q) resolved to %+v sweep=%v, want %+v", worktree, session, id, sweep, want)
		}
		plan := InspectVirtualTree(tree, false, show, testMetrics, nil, id, NodeID{}, NodeID{})
		if plan.RevealFound != want.Valid() || plan.RevealFound && plan.RevealRowIdx != row {
			t.Fatalf("resolved %+v to row %d (found=%v), want %d", id, plan.RevealRowIdx, plan.RevealFound, row)
		}
	}
	check(true, "", "", ProjectNodeID("same"), 0)
	check(true, "", "same", NodeID{}, -1)
	check(false, "same", "", NodeID{}, -1)
	check(true, "missing", "same", NodeID{}, -1)
	if tree[0].open {
		t.Fatal("project or unresolved target opened the project")
	}
	check(true, "same", "", WorktreeNodeID("same", "same"), 2)
	check(false, "same", "same", SessionNodeID("same", "same", true, "same"), 2)
	if !tree[0].open || tree[0].worktrees[1].open {
		t.Fatal("worktree or flattened session changed worktree disclosure")
	}
	tree[0].worktrees[0].open = true
	check(true, "same", "same", SessionNodeID("same", "same", true, "same"), 4)
}
