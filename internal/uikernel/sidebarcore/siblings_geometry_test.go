package sidebarcore_test

import (
	"math"
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
)

func TestDragScopeAndSiblingsVerification(t *testing.T) {
	// DragScope helpers across all kinds.
	pScope := sidebarcore.DragScope{Kind: sidebarcore.NodeProject}
	wScope := sidebarcore.DragScope{Kind: sidebarcore.NodeWorktree, ProjectID: "p1"}
	sScope := sidebarcore.DragScope{Kind: sidebarcore.NodeSession, ProjectID: "p1", WorktreeID: "w1", HasWorktree: true}
	noneScope := sidebarcore.DragScope{}

	pNode := sidebarcore.ProjectNodeID("p1")
	wNode := sidebarcore.WorktreeNodeID("p1", "w1")
	sNode := sidebarcore.SessionNodeID("p1", "w1", true, "s1")

	if !pScope.MatchesSibling(sidebarcore.NodeProject, "p1", "", false) ||
		pScope.MatchesSibling(sidebarcore.NodeWorktree, "p1", "w1", true) ||
		!wScope.MatchesSibling(sidebarcore.NodeWorktree, "p1", "w1", true) ||
		!sScope.MatchesSibling(sidebarcore.NodeSession, "p1", "w1", true) ||
		noneScope.MatchesSibling(sidebarcore.NodeProject, "p1", "", false) {
		t.Fatal("DragScope.MatchesSibling mismatch")
	}

	if id, ok := pScope.VirtualUnitID(sidebarcore.NodeSession, sNode, "p1", "w1", true); !ok || id != pNode {
		t.Fatalf("project VirtualUnitID = (%+v, %v)", id, ok)
	}
	if _, ok := pScope.VirtualUnitID(sidebarcore.NodeProject, pNode, "", "", false); ok {
		t.Fatal("empty projectID should fail VirtualUnitID")
	}
	if id, ok := wScope.VirtualUnitID(sidebarcore.NodeSession, sNode, "p1", "w1", true); !ok || id != wNode {
		t.Fatalf("worktree VirtualUnitID = (%+v, %v)", id, ok)
	}
	if _, ok := wScope.VirtualUnitID(sidebarcore.NodeWorktree, wNode, "p1", "", true); ok {
		t.Fatal("empty worktreeID should fail VirtualUnitID")
	}
	if id, ok := sScope.VirtualUnitID(sidebarcore.NodeSession, sNode, "p1", "w1", true); !ok || id != sNode {
		t.Fatalf("session VirtualUnitID = (%+v, %v)", id, ok)
	}
	if _, ok := sScope.VirtualUnitID(sidebarcore.NodeWorktree, wNode, "p1", "w1", true); ok {
		t.Fatal("wrong kind matched session VirtualUnitID")
	}
	if _, ok := noneScope.VirtualUnitID(sidebarcore.NodeProject, pNode, "p1", "", false); ok {
		t.Fatal("NodeNone should fail VirtualUnitID")
	}

	if pScope.SlotIndex(sidebarcore.NodeProject, "p1", "", false, 2, -1, -1) != 2 ||
		wScope.SlotIndex(sidebarcore.NodeWorktree, "p1", "w1", true, 0, 3, -1) != 3 ||
		wScope.SlotIndex(sidebarcore.NodeWorktree, "p2", "w1", true, 0, 3, -1) != -1 ||
		sScope.SlotIndex(sidebarcore.NodeSession, "p1", "w1", true, 0, 1, 4) != 4 ||
		sScope.SlotIndex(sidebarcore.NodeWorktree, "p1", "w1", true, 0, 1, 4) != -1 ||
		noneScope.SlotIndex(sidebarcore.NodeProject, "p1", "", false, 0, -1, -1) != -1 {
		t.Fatal("DragScope.SlotIndex mismatch")
	}

	if !pScope.ContainsNode(pNode, sNode) || !wScope.ContainsNode(wNode, sNode) || !sScope.ContainsNode(sNode, sNode) ||
		sScope.ContainsNode(sNode, wNode) || noneScope.ContainsNode(pNode, pNode) {
		t.Fatal("DragScope.ContainsNode mismatch")
	}

	// Sibling resolution, capture, verification, and post-commit matching.
	tree := sampleTree()
	if c, ok := sidebarcore.ResolveSiblingContainer(tree, false, true, pScope); !ok ||
		sidebarcore.SiblingID(tree, c, 0) != "p-main" || !sidebarcore.SiblingEligible(tree, c, 0) {
		t.Fatalf("project sibling lookup = (%+v, %v)", c, ok)
	}
	if c, ok := sidebarcore.ResolveSiblingContainer(tree, false, true, sidebarcore.DragScope{Kind: sidebarcore.NodeWorktree, ProjectID: "p-main"}); !ok ||
		sidebarcore.SiblingID(tree, c, 1) != "wt-feat" || !sidebarcore.SiblingEligible(tree, c, 1) {
		t.Fatalf("worktree sibling lookup = (%+v, %v)", c, ok)
	}
	if _, ok := sidebarcore.ResolveSiblingContainer(tree, false, true, noneScope); ok {
		t.Fatal("NodeNone scope should fail ResolveSiblingContainer")
	}
	if _, ok := sidebarcore.ResolveSiblingContainer(tree, false, true, sidebarcore.DragScope{Kind: sidebarcore.NodeSession, ProjectID: ""}); ok {
		t.Fatal("empty ProjectID should fail session ResolveSiblingContainer")
	}
	if _, ok := sidebarcore.ResolveSiblingContainer(tree, true, true, pScope); ok {
		t.Fatal("disabled tree should fail ResolveSiblingContainer")
	}
	if _, ok := sidebarcore.ResolveSiblingContainer(testTree{{id: "only"}}, false, true, pScope); ok {
		t.Fatal("single project should fail ResolveSiblingContainer")
	}
	// Duplicate project IDs must fail cleanly.
	dupProj := testTree{
		{id: "dup", open: true, worktrees: []testWorktree{{id: "w1", open: true, sessions: []testSession{{id: "s1"}, {id: "s2"}}}, {id: "w2"}}},
		{id: "dup", open: true, worktrees: []testWorktree{{id: "w3"}, {id: "w4"}}},
	}
	if _, ok := sidebarcore.ResolveSiblingContainer(dupProj, false, true, sidebarcore.DragScope{Kind: sidebarcore.NodeWorktree, ProjectID: "dup"}); ok {
		t.Fatal("duplicate project ID should fail worktree ResolveSiblingContainer")
	}
	if _, ok := sidebarcore.ResolveSiblingContainer(dupProj, false, true, sidebarcore.DragScope{Kind: sidebarcore.NodeSession, ProjectID: "dup", WorktreeID: "w1", HasWorktree: true}); ok {
		t.Fatal("duplicate project ID should fail session ResolveSiblingContainer")
	}
	// Duplicate worktree IDs and empty worktree IDs must fail cleanly.
	dupWT := testTree{
		{id: "p1", open: true, worktrees: []testWorktree{
			{id: "wdup", open: true, sessions: []testSession{{id: "s1"}, {id: "s2"}}},
			{id: "wdup", open: true, sessions: []testSession{{id: "s3"}, {id: "s4"}}},
		}},
	}
	if _, ok := sidebarcore.ResolveSiblingContainer(dupWT, false, true, sidebarcore.DragScope{Kind: sidebarcore.NodeSession, ProjectID: "p1", WorktreeID: "wdup", HasWorktree: true}); ok {
		t.Fatal("duplicate worktree ID should fail session ResolveSiblingContainer")
	}
	if _, ok := sidebarcore.ResolveSiblingContainer(dupWT, false, true, sidebarcore.DragScope{Kind: sidebarcore.NodeSession, ProjectID: "p1", WorktreeID: "", HasWorktree: true}); ok {
		t.Fatal("empty worktree ID should fail session ResolveSiblingContainer")
	}
	if _, ok := sidebarcore.ResolveSiblingContainer(tree, false, false, sidebarcore.DragScope{Kind: sidebarcore.NodeWorktree, ProjectID: "p-main"}); ok {
		t.Fatal("worktree scope should fail when showWorktrees is false")
	}
	if _, ok := sidebarcore.ResolveSiblingContainer(tree, false, true, sidebarcore.DragScope{Kind: sidebarcore.NodeSession, ProjectID: "p-main", WorktreeID: "wt-feat", HasWorktree: true}); ok {
		t.Fatal("closed worktree should fail when showWorktrees is true")
	}
	// Closed worktree succeeds when showWorktrees is false (flattened).
	if c, ok := sidebarcore.ResolveSiblingContainer(tree, false, false, sidebarcore.DragScope{Kind: sidebarcore.NodeSession, ProjectID: "p-main", WorktreeID: "wt-feat", HasWorktree: true}); !ok || c.Count != 3 {
		t.Fatalf("flattened closed worktree container = (%+v, %v)", c, ok)
	}
	// Direct project sessions.
	directScope := sidebarcore.DragScope{Kind: sidebarcore.NodeSession, ProjectID: "p-notes", HasWorktree: false}
	if c, ok := sidebarcore.ResolveSiblingContainer(tree, false, true, directScope); !ok || c.Count != 2 {
		t.Fatalf("direct sessions container = (%+v, %v)", c, ok)
	}
	// Direct scope fails on Git project with worktrees.
	if _, ok := sidebarcore.ResolveSiblingContainer(tree, false, true, sidebarcore.DragScope{Kind: sidebarcore.NodeSession, ProjectID: "p-main", HasWorktree: false}); ok {
		t.Fatal("direct session scope should fail on Git project with worktrees")
	}
	// Out-of-range SiblingID / SiblingEligible guards.
	if sidebarcore.SiblingID(tree, sidebarcore.SiblingContainer{Kind: sidebarcore.NodeNone, Count: 1}, 0) != "" ||
		sidebarcore.SiblingID(tree, sidebarcore.SiblingContainer{Kind: sidebarcore.NodeProject, Count: 2}, -1) != "" ||
		sidebarcore.SiblingEligible(tree, sidebarcore.SiblingContainer{Kind: sidebarcore.NodeNone, Count: 1}, 0) ||
		sidebarcore.SiblingEligible(tree, sidebarcore.SiblingContainer{Kind: sidebarcore.NodeProject, Count: 2}, 9) {
		t.Fatal("out-of-range SiblingID/SiblingEligible guard failed")
	}

	// CaptureSiblingSnapshot & VerifySiblings.
	wtSessScope := sidebarcore.DragScope{Kind: sidebarcore.NodeSession, ProjectID: "p-main", WorktreeID: "wt-main", HasWorktree: true}
	snap, idx, eligible := sidebarcore.CaptureSiblingSnapshot(nil, tree, false, true, wtSessScope, "s-unread")
	if !eligible || idx != 1 || !slices.Equal(snap, []string{"s-run", "s-unread", "s-hib"}) {
		t.Fatalf("CaptureSiblingSnapshot = (%v, %d, %v)", snap, idx, eligible)
	}
	if _, idx, ok := sidebarcore.CaptureSiblingSnapshot(snap, tree, false, true, wtSessScope, ""); ok || idx != -1 {
		t.Fatal("empty itemID should fail CaptureSiblingSnapshot")
	}
	// Duplicate item IDs among siblings must fail both Capture and Verify.
	dupSessTree := sampleTree()
	dupSessTree[0].worktrees[0].sessions[2].id = "s-run"
	if _, _, ok := sidebarcore.CaptureSiblingSnapshot(nil, dupSessTree, false, true, wtSessScope, "s-run"); ok {
		t.Fatal("duplicate itemID should fail CaptureSiblingSnapshot")
	}
	if _, ok := sidebarcore.VerifySiblings(dupSessTree, false, true, wtSessScope, "s-run", []string{"s-run", "s-unread", "s-run"}); ok {
		t.Fatal("duplicate itemID should fail VerifySiblings")
	}

	if vIdx, vElig := sidebarcore.VerifySiblings(tree, false, true, wtSessScope, "s-unread", snap); !vElig || vIdx != 1 {
		t.Fatalf("VerifySiblings = (%d, %v), want (1, true)", vIdx, vElig)
	}
	if _, ok := sidebarcore.VerifySiblings(tree, false, true, wtSessScope, "s-unread", []string{"s-run", "wrong", "s-hib"}); ok {
		t.Fatal("VerifySiblings accepted mismatched snapshot")
	}

	// ExpectedMovedID forward, backward, and bounds.
	base := []string{"a", "b", "c", "d"}
	var fwd, bwd []string
	for i := range base {
		fwd = append(fwd, sidebarcore.ExpectedMovedID(base, 0, 2, i))
		bwd = append(bwd, sidebarcore.ExpectedMovedID(base, 3, 1, i))
	}
	if !slices.Equal(fwd, []string{"b", "c", "a", "d"}) || !slices.Equal(bwd, []string{"a", "d", "b", "c"}) {
		t.Fatalf("ExpectedMovedID fwd=%v bwd=%v", fwd, bwd)
	}
	if sidebarcore.ExpectedMovedID(base, -1, 1, 0) != "" || sidebarcore.ExpectedMovedID(base, 0, 1, 9) != "" {
		t.Fatal("ExpectedMovedID did not guard out-of-bounds")
	}

	// MatchPostCommitSiblings: Declined, Accepted, Mismatch.
	if got := sidebarcore.MatchPostCommitSiblings(tree, false, true, wtSessScope, snap, 0, 2); got != sidebarcore.PostCommitDeclined {
		t.Fatalf("unchanged order outcome = %v, want Declined", got)
	}
	movedTree := sampleTree()
	movedTree[0].worktrees[0].sessions = []testSession{
		tree[0].worktrees[0].sessions[1],
		tree[0].worktrees[0].sessions[2],
		tree[0].worktrees[0].sessions[0],
	}
	if got := sidebarcore.MatchPostCommitSiblings(movedTree, false, true, wtSessScope, snap, 0, 2); got != sidebarcore.PostCommitAccepted {
		t.Fatalf("moved order outcome = %v, want Accepted", got)
	}
	otherTree := sampleTree()
	otherTree[0].worktrees[0].sessions[1].id = "s-other"
	if got := sidebarcore.MatchPostCommitSiblings(otherTree, false, true, wtSessScope, snap, 0, 2); got != sidebarcore.PostCommitMismatch {
		t.Fatalf("mutated order outcome = %v, want Mismatch", got)
	}
	if got := sidebarcore.MatchPostCommitSiblings(tree, false, true, wtSessScope, snap, 1, 1); got != sidebarcore.PostCommitMismatch {
		t.Fatalf("from==to outcome = %v, want Mismatch", got)
	}
}

func TestSlotGeometryCalibrationAndRanges(t *testing.T) {
	tree := sampleTree()
	var slotScratch []sidebarcore.DragSlot

	// Project analytical slots (use dedicated scratch so later wModel doesn't alias pModel.Slots).
	var pScratch []sidebarcore.DragSlot
	pScope := sidebarcore.DragScope{Kind: sidebarcore.NodeProject}
	pModel := sidebarcore.ComputeAnalyticalSlots(&pScratch, tree, true, pScope, testMetrics, 280)
	if pModel.Len() != 2 || pModel.Uniform {
		t.Fatalf("project SlotModel = (%d, uniform=%v)", pModel.Len(), pModel.Uniform)
	}
	// Worktree analytical slots.
	wScope := sidebarcore.DragScope{Kind: sidebarcore.NodeWorktree, ProjectID: "p-main"}
	wModel := sidebarcore.ComputeAnalyticalSlots(&slotScratch, tree, true, wScope, testMetrics, 280)
	if wModel.Len() != 3 || wModel.Uniform {
		t.Fatalf("worktree SlotModel = (%d, uniform=%v)", wModel.Len(), wModel.Uniform)
	}
	// Uniform session analytical slots (worktree & direct & flattened).
	sScope := sidebarcore.DragScope{Kind: sidebarcore.NodeSession, ProjectID: "p-main", WorktreeID: "wt-main", HasWorktree: true}
	sModel := sidebarcore.ComputeAnalyticalSlots(&slotScratch, tree, true, sScope, testMetrics, 280)
	if !sModel.Uniform || sModel.Len() != 3 || sModel.Pitch != 35 {
		t.Fatalf("session SlotModel = %+v", sModel)
	}
	flatModel := sidebarcore.ComputeAnalyticalSlots(&slotScratch, tree, false, sScope, testMetrics, 280)
	if !flatModel.Uniform || flatModel.Len() != 3 {
		t.Fatalf("flattened session SlotModel = %+v", flatModel)
	}
	directModel := sidebarcore.ComputeAnalyticalSlots(&slotScratch, tree, true, sidebarcore.DragScope{Kind: sidebarcore.NodeSession, ProjectID: "p-notes"}, testMetrics, 280)
	if !directModel.Uniform || directModel.Len() != 2 {
		t.Fatalf("direct session SlotModel = %+v", directModel)
	}

	// Uniform session model Span, LandingY, NearestLanding, ClampDragVisualY, CloneForCommit.
	sWithOv := sModel
	sWithOv.Overrides = []sidebarcore.SlotOverride{{Index: 1, X: 0, Y: 100, W: 280, H: 40}}
	if sWithOv.SlotAt(1).H != 40 {
		t.Fatalf("override slot1=%+v", sWithOv.SlotAt(1))
	}
	minY, maxB := sWithOv.Span()
	if minY > sWithOv.BaseY || maxB < sWithOv.SlotAt(2).Y+sWithOv.SlotAt(2).H {
		t.Fatalf("Span = (%v, %v)", minY, maxB)
	}
	if landed := sWithOv.LandingY(0, 2); landed <= sWithOv.SlotAt(0).Y {
		t.Fatalf("LandingY(0,2) = %v", landed)
	}
	if got := sWithOv.NearestLanding(0, 0, sWithOv.LandingY(0, 0)+2); got != 0 {
		t.Fatalf("NearestLanding near origin = %d, want 0", got)
	}
	if got := sWithOv.NearestLanding(0, 0, sWithOv.LandingY(0, 2)); got != 2 {
		t.Fatalf("NearestLanding at slot 2 = %d, want 2", got)
	}
	if clamped := sWithOv.ClampDragVisualY(0, -500, 0); clamped != minY-4 {
		t.Fatalf("ClampDragVisualY top = %v, want %v", clamped, minY-4)
	}
	clonedUniform := sWithOv.CloneForCommit()
	if clonedUniform.Slots != nil || len(clonedUniform.Overrides) != 1 {
		t.Fatalf("CloneForCommit uniform = %+v", clonedUniform)
	}
	calNoOv := sModel
	calNoOv.Overrides = make([]sidebarcore.SlotOverride, 0, 8)
	if c := calNoOv.CloneForCommit(); c.Overrides != nil {
		t.Fatal("CloneForCommit did not nil empty Overrides")
	}

	// Non-uniform Span, NearestLanding, CloneForCommit.
	if pMin, pMax := pModel.Span(); pMin != 0 || pMax <= 0 {
		t.Fatalf("non-uniform Span = (%v, %v)", pMin, pMax)
	}
	if sMin, sMax := sidebarcore.SlotsSpan(nil); sMin != 0 || sMax != 0 {
		t.Fatalf("SlotsSpan(nil) = (%v, %v)", sMin, sMax)
	}
	if got := pModel.NearestLanding(0, 0, pModel.LandingY(0, 1)); got != 1 {
		t.Fatalf("non-uniform NearestLanding = %d, want 1", got)
	}
	clonedP := pModel.CloneForCommit()
	if clonedP.Overrides != nil || len(clonedP.Slots) != 2 {
		t.Fatalf("CloneForCommit non-uniform = %+v", clonedP)
	}

	// Edge guards: nil SlotModel, zero Pitch, NaN dragTop.
	var nilModel *sidebarcore.SlotModel
	if nilModel.Len() != 0 || nilModel.SlotAt(0) != (sidebarcore.DragSlot{}) || nilModel.LandingY(0, 0) != 0 ||
		nilModel.NearestLanding(0, 0, 10) != 0 || nilModel.ClampDragVisualY(0, 10, 0) != 0 {
		t.Fatal("nil SlotModel guard failed")
	}
	zeroPitch := sidebarcore.SlotModel{Uniform: true, Count: 3, ItemH: 30, Pitch: 0}
	if zeroPitch.NearestLanding(0, 0, float32(math.NaN())) != 0 {
		t.Fatal("NaN/zero-pitch NearestLanding failed")
	}

	// Reusing slotScratch from a larger list to a smaller list clears truncated tail IDs.
	longScratch := make([]sidebarcore.DragSlot, 0, 8)
	_ = sidebarcore.ComputeAnalyticalSlots(&longScratch, tree, true, wScope, testMetrics, 280) // 3 worktrees
	if len(longScratch) != 3 {
		t.Fatalf("longScratch len = %d, want 3", len(longScratch))
	}
	backing := longScratch[:cap(longScratch)]
	_ = sidebarcore.ComputeAnalyticalSlots(&longScratch, tree, true, pScope, testMetrics, 280) // 2 projects
	if len(longScratch) != 2 {
		t.Fatalf("shortened longScratch len = %d, want 2", len(longScratch))
	}
	if backing[2].ID != "" {
		t.Fatalf("truncated slotScratch tail retained old ID %q", backing[2].ID)
	}

	// NeighborShift.
	if sidebarcore.NeighborShift(1, 0, 2, 35) != -35 ||
		sidebarcore.NeighborShift(1, 2, 0, 35) != 35 ||
		sidebarcore.NeighborShift(0, 0, 2, 35) != 0 {
		t.Fatal("NeighborShift mismatch")
	}

	// RowRange merging and membership.
	var ranges []sidebarcore.RowRange
	ranges = sidebarcore.AddRowRange(ranges, 5, 8, 12)
	ranges = sidebarcore.AddRowRange(ranges, -2, 3, 12)
	ranges = sidebarcore.AddRowRange(ranges, 3, 6, 12) // merges [0,3) + [3,6) + [5,8) => [0,8)
	ranges = sidebarcore.AddRowRange(ranges, 10, 20, 12)
	ranges = sidebarcore.AddRowRange(ranges, 4, 4, 12)
	wantRanges := []sidebarcore.RowRange{{Start: 0, End: 8}, {Start: 10, End: 12}}
	if !slices.Equal(ranges, wantRanges) {
		t.Fatalf("AddRowRange = %+v, want %+v", ranges, wantRanges)
	}
	if !sidebarcore.RowInRanges(7, ranges) || sidebarcore.RowInRanges(8, ranges) || !sidebarcore.RowInRanges(11, ranges) || sidebarcore.RowInRanges(12, ranges) {
		t.Fatal("RowInRanges mismatch")
	}

	// RunVisibleIndices, SlotVisibleRowRange, AppendActiveVirtualRanges.
	lo, hi := sidebarcore.RunVisibleIndices(100, 100, 34, 35, 200, 300)
	if lo != 2 || hi != 6 {
		t.Fatalf("RunVisibleIndices = (%d, %d), want (2, 6)", lo, hi)
	}
	if l2, h2 := sidebarcore.RunVisibleIndices(100, 10, 34, 0, 100, 200); l2 != 0 || h2 != 0 {
		t.Fatal("zero pitch should return (0,0)")
	}
	if l3, h3 := sidebarcore.RunVisibleIndices(100, 10, 34, 35, 5000, 6000); l3 != 0 || h3 != 0 {
		t.Fatal("disjoint query should return (0,0)")
	}

	totalRows := sidebarcore.InspectVirtualTree(tree, false, true, testMetrics, nil, "", sidebarcore.NodeID{}, sidebarcore.NodeID{}).TotalRows
	dragRanges := sidebarcore.AppendActiveVirtualRanges(nil, tree, true, totalRows, &pModel, testMetrics, 0, 1, pModel.LandingY(0, 1), 0, 300)
	if len(dragRanges) == 0 {
		t.Fatal("AppendActiveVirtualRanges project returned empty")
	}
	dragRanges = sidebarcore.AppendActiveVirtualRanges(nil, tree, true, totalRows, &wModel, testMetrics, 2, 0, wModel.LandingY(2, 0), 0, 300)
	if len(dragRanges) == 0 {
		t.Fatal("AppendActiveVirtualRanges worktree returned empty")
	}
	dragRanges = sidebarcore.AppendActiveVirtualRanges(nil, tree, true, totalRows, &sModel, testMetrics, 0, 2, sModel.LandingY(0, 2), 0, 300)
	if len(dragRanges) == 0 {
		t.Fatal("AppendActiveVirtualRanges uniform session returned empty")
	}
	// Flattened project slot visible row range.
	flatPModel := sidebarcore.ComputeAnalyticalSlots(&slotScratch, tree, false, pScope, testMetrics, 280)
	if s, e, ok := sidebarcore.SlotVisibleRowRange(tree, false, sidebarcore.NodeProject, flatPModel.SlotAt(0), testMetrics, 0, 500); !ok || s >= e {
		t.Fatalf("flattened SlotVisibleRowRange = (%d, %d, %v)", s, e, ok)
	}
	// Direct project slot visible row range.
	if s, e, ok := sidebarcore.SlotVisibleRowRange(tree, true, sidebarcore.NodeProject, pModel.SlotAt(1), testMetrics, 0, 1000); !ok || s >= e {
		t.Fatalf("direct SlotVisibleRowRange = (%d, %d, %v)", s, e, ok)
	}

	// PredictScrollNearest & RevealTargetY.
	if got := sidebarcore.PredictScrollNearest(100, 50, 84, 200, 500); got != 50 {
		t.Fatalf("PredictScrollNearest up = %v, want 50", got)
	}
	if got := sidebarcore.PredictScrollNearest(100, 320, 354, 200, 500); got != 154 {
		t.Fatalf("PredictScrollNearest down = %v, want 154", got)
	}
	if got := sidebarcore.PredictScrollNearest(100, 150, 184, 200, 500); got != 100 {
		t.Fatalf("PredictScrollNearest visible = %v, want 100", got)
	}

	vp := sidebarcore.Rect{X: 0, Y: 100, W: 300, H: 200}
	if y, moved := sidebarcore.RevealTargetY(vp, sidebarcore.Rect{Y: 150, H: 30}, 100, 600, 8, 56); moved || y != 100 {
		t.Fatalf("already-visible RevealTargetY = (%v, %v)", y, moved)
	}
	if y, moved := sidebarcore.RevealTargetY(vp, sidebarcore.Rect{Y: 500, H: 30}, 100, 600, 8, 56); !moved || y <= 100 {
		t.Fatalf("offscreen RevealTargetY = (%v, %v)", y, moved)
	}
	if y, moved := sidebarcore.RevealTargetY(vp, sidebarcore.Rect{Y: 102, H: 30}, 100, 600, 8, 56); !moved || y >= 100 {
		t.Fatalf("near-top RevealTargetY = (%v, %v)", y, moved)
	}
	if y, moved := sidebarcore.RevealTargetY(vp, sidebarcore.Rect{Y: 280, H: 30}, 100, 600, 8, 56); !moved || y <= 100 {
		t.Fatalf("near-bottom RevealTargetY = (%v, %v)", y, moved)
	}
	if y, moved := sidebarcore.RevealTargetY(vp, sidebarcore.Rect{Y: 140, H: 260}, 100, 600, 8, 56); !moved || y != 140 {
		t.Fatalf("tall-row RevealTargetY = (%v, %v)", y, moved)
	}
	if _, moved := sidebarcore.RevealTargetY(sidebarcore.Rect{}, sidebarcore.Rect{Y: 10, H: 30}, 0, 500, 8, 56); moved {
		t.Fatal("zero viewport RevealTargetY moved")
	}
}
