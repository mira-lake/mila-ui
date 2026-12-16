package threadcore_test

import (
	"fmt"
	"math"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
)

func TestCollabPlannerHoldOverviewAndColumnsEdges(t *testing.T) {
	// All CollabTonePriority branches including unknown default.
	tones := []threadcore.SessionTone{
		threadcore.SessionToneWaiting,
		threadcore.SessionToneError,
		threadcore.SessionToneInterrupting,
		threadcore.SessionToneRunning,
		threadcore.SessionToneAgents,
		threadcore.SessionToneUnknown,
		threadcore.SessionToneIdle,
		threadcore.SessionToneHibernated,
		threadcore.SessionToneOffline,
	}
	for i := 1; i < len(tones); i++ {
		if threadcore.CollabTonePriority(tones[i-1]) >= threadcore.CollabTonePriority(tones[i]) {
			t.Fatalf("tone priority order broken between %s and %s", tones[i-1], tones[i])
		}
	}
	if threadcore.CollabTonePriority(threadcore.SessionTone("custom")) != threadcore.CollabTonePriority(threadcore.SessionToneUnknown) {
		t.Fatal("unknown tone should match SessionToneUnknown priority")
	}

	// CollabHoverDuration all branches: explicit Duration, FinishedAt, UpdatedAt fallback, empty, active, inactive.
	t0 := time.Unix(1000, 0)
	if got := threadcore.CollabHoverDuration(threadcore.CollabMemberMeta{Completed: true, Duration: 95 * time.Second}, threadcore.SessionToneIdle, t0); got != "1m 35s" {
		t.Fatalf("completed Duration = %q", got)
	}
	if got := threadcore.CollabHoverDuration(threadcore.CollabMemberMeta{Completed: true, StartedAt: t0, FinishedAt: t0.Add(2 * time.Minute)}, threadcore.SessionToneIdle, t0); got != "2m" {
		t.Fatalf("completed FinishedAt = %q", got)
	}
	if got := threadcore.CollabHoverDuration(threadcore.CollabMemberMeta{Completed: true, StartedAt: t0, UpdatedAt: t0.Add(45 * time.Second)}, threadcore.SessionToneIdle, t0); got != "45s" {
		t.Fatalf("completed UpdatedAt fallback = %q", got)
	}
	if got := threadcore.CollabHoverDuration(threadcore.CollabMemberMeta{Completed: true}, threadcore.SessionToneIdle, t0); got != "" {
		t.Fatalf("completed empty timestamps = %q", got)
	}
	if got := threadcore.CollabHoverDuration(threadcore.CollabMemberMeta{StartedAt: t0}, threadcore.SessionToneIdle, t0.Add(10*time.Second)); got != "" {
		t.Fatalf("inactive active-branch = %q", got)
	}

	// HasMixedLayer3Relations empty, uniform, mixed.
	if threadcore.HasMixedLayer3Relations(nil) {
		t.Fatal("empty children should not be mixed")
	}
	subNode := threadcore.CollabTreeNode{Entry: threadcore.CollabEntry{Relation: threadcore.CollabRelationSubagent}}
	childNode := threadcore.CollabTreeNode{Entry: threadcore.CollabEntry{Relation: threadcore.CollabRelationChildSession}}
	if threadcore.HasMixedLayer3Relations([]threadcore.CollabTreeNode{subNode, subNode}) {
		t.Fatal("subagents-only should not be mixed")
	}
	if !threadcore.HasMixedLayer3Relations([]threadcore.CollabTreeNode{childNode, subNode}) {
		t.Fatal("child-session + subagent should be mixed")
	}

	// Nil planner and nil hold receiver guards.
	var nilPlanner *threadcore.CollabPlanner
	nilPlanner.Reset()
	nilPlanner.ClearFiltered()
	nilPlanner.ClearSplit()
	p0 := nilPlanner.Build(0, "", nil)
	if p0.TotalRaw != 0 {
		t.Fatalf("nil planner Build = %+v", p0)
	}
	if _, active := nilPlanner.Filter(p0, "abc"); !active {
		t.Fatal("nil planner Filter with non-empty query should report active=true")
	}
	if cs, sa := nilPlanner.SplitDispatched([]threadcore.CollabTreeNode{childNode, subNode}); len(cs) != 1 || len(sa) != 1 {
		t.Fatalf("nil planner SplitDispatched = (%d, %d)", len(cs), len(sa))
	}

	var nilHold *threadcore.CollabOrderHold
	nilHold.Reset()
	nilHold.Release()
	nilHold.ClearLast()
	if got := nilHold.Apply(true, "cur", []threadcore.CollabTreeNode{childNode}); len(got) != 1 {
		t.Fatalf("nil hold Apply len = %d", len(got))
	}

	// CollabPlanner complex graph: auto-detect currentID, cycles, completed-parent promotion,
	// completed Layer-3 descendant marking, 4-level hidden descendant count & status bubbling,
	// parent/sibling descendants ignored, anonymous entries, and shrinking scratch buffers.
	members := []threadcore.CollabMemberMeta{
		{ID: "parent", Title: "Parent", Relation: threadcore.CollabRelationParent, Runtime: threadcore.RuntimeAgent, Tone: threadcore.SessionToneRunning, StartedAt: t0},
		{ID: "p-desc", ParentID: "parent", Title: "Ignored parent child", Relation: threadcore.CollabRelationChildSession},
		{ID: "cur", Title: "Current", Relation: threadcore.CollabRelationCurrent, Runtime: threadcore.RuntimeCLI},
		{ID: "comp-root", ParentID: "cur", Title: "Completed root", Relation: threadcore.CollabRelationChildSession, Subscription: threadcore.CollabSubscriptionSubscribed, Completed: true},
		{ID: "promoted", ParentID: "comp-root", Title: "Promoted active", Relation: threadcore.CollabRelationChildSession, Subscription: threadcore.CollabSubscriptionSubscribed, Tone: threadcore.SessionToneRunning, StartedAt: t0},
		{ID: "l3-comp", ParentID: "promoted", Title: "L3 Completed", Relation: threadcore.CollabRelationChildSession, Subscription: threadcore.CollabSubscriptionSubscribed, Completed: true},
		{ID: "l4-comp", ParentID: "l3-comp", Title: "L4 Completed", Relation: threadcore.CollabRelationSubagent, Completed: true},
		{ID: "l3-active", ParentID: "promoted", Title: "L3 Active", Relation: threadcore.CollabRelationChildSession, Subscription: threadcore.CollabSubscriptionSubscribed, Tone: threadcore.SessionToneIdle, StartedAt: t0},
		{ID: "l4-wait", ParentID: "l3-active", Title: "L4 Waiting", Relation: threadcore.CollabRelationSubagent, Tone: threadcore.SessionToneWaiting, QueuePaused: true, StartedAt: t0},
		{ID: "", ParentID: "cur", Title: "Anon active", Relation: threadcore.CollabRelationSubagent, Tone: threadcore.SessionToneRunning},
		{ID: "promoted", Title: "Duplicate ignored"},
	}
	var planner threadcore.CollabPlanner
	plan := planner.Build(len(members), "", func(i int) threadcore.CollabMemberMeta { return members[i] })
	if plan.CurrentID != "cur" || len(plan.Dispatched) != 2 || len(plan.Completed) != 3 {
		t.Fatalf("complex Build = (cur=%q disp=%d comp=%d)", plan.CurrentID, len(plan.Dispatched), len(plan.Completed))
	}
	// Direct active root comes before promoted active descendants of completed roots.
	if !plan.Dispatched[0].Entry.Key.IsAnon || plan.Dispatched[0].Entry.Meta.Title != "Anon active" {
		t.Fatalf("expected direct anonymous root at Dispatched[0], got %+v", plan.Dispatched[0])
	}
	// Promoted node bubbled Waiting + QueuePaused from l4-wait through l3-active, and l3-active has HiddenDescendants == 1.
	prom := plan.Dispatched[1]
	if prom.Entry.Meta.ID != "promoted" || len(prom.Children) != 1 || prom.Children[0].HiddenDescendants != 1 ||
		prom.BubbledStatus.Tone != threadcore.SessionToneWaiting || !prom.BubbledStatus.QueuePaused {
		t.Fatalf("promoted node bubbling mismatch: %+v", prom)
	}

	// ComputeCollabColumns covers early exit, child HiddenDescendants bubbled tone, and completed runtime tag scan.
	childSess, subs := planner.SplitDispatched(plan.Dispatched)
	colsZero := threadcore.ComputeCollabColumns(plan, childSess, subs, true, false, time.Time{}, 30, 50)
	if colsZero.HasRuntime || colsZero.ElapsedWidth != 0 {
		t.Fatalf("zero now & no runtime tags = %+v", colsZero)
	}
	colsLong := threadcore.ComputeCollabColumns(plan, childSess, subs, true, true, t0.Add(90*time.Minute), 30, 50)
	if !colsLong.HasRuntime || colsLong.ElapsedWidth != 50 {
		t.Fatalf("long elapsed cols = %+v", colsLong)
	}
	// Completed-only runtime tag fallback.
	compOnlyPlan := threadcore.CollabPlan{
		Completed: []threadcore.CollabEntry{{
			Relation: threadcore.CollabRelationChildSession,
			Meta:     threadcore.CollabMemberMeta{Runtime: threadcore.RuntimeExec, Completed: true},
		}},
	}
	colsComp := threadcore.ComputeCollabColumns(compOnlyPlan, nil, nil, true, true, time.Time{}, 30, 50)
	if !colsComp.HasRuntime {
		t.Fatalf("completed runtime fallback failed: %+v", colsComp)
	}

	// Filter clearing and shrinking buffers.
	filt, active := planner.Filter(plan, "l3 active")
	if !active || len(filt.Dispatched) != 1 || !filt.Dispatched[0].MatchedChildren {
		t.Fatalf("Filter child match = %+v active=%t", filt, active)
	}
	filtNone, _ := planner.Filter(plan, "no-such-match")
	if len(filtNone.Dispatched) != 0 || len(filtNone.Context) != 0 || len(filtNone.Completed) != 0 {
		t.Fatalf("Filter shrink mismatch: %+v", filtNone)
	}
	_, activeEmpty := planner.Filter(plan, "   ")
	if activeEmpty {
		t.Fatal("empty query Filter should return active=false")
	}
	// Shrinking Build to 0 clears split buffers.
	emptyPlan := planner.Build(0, "cur", nil)
	if emptyPlan.TotalRaw != 0 {
		t.Fatalf("empty Build = %+v", emptyPlan)
	}

	// CollabOrderHold: freeze with children, reorder, drop parent (pruneParentMap), ClearLast, switch currentID.
	var hold threadcore.CollabOrderHold
	nodeA := threadcore.CollabTreeNode{
		Entry: threadcore.CollabEntry{Key: threadcore.CollabKey{ID: "A"}},
		Children: []threadcore.CollabTreeNode{
			{Entry: threadcore.CollabEntry{Key: threadcore.CollabKey{ID: "A1"}}},
			{Entry: threadcore.CollabEntry{Key: threadcore.CollabKey{ID: "A2"}}},
		},
	}
	nodeB := threadcore.CollabTreeNode{
		Entry: threadcore.CollabEntry{Key: threadcore.CollabKey{ID: "B"}},
		Children: []threadcore.CollabTreeNode{
			{Entry: threadcore.CollabEntry{Key: threadcore.CollabKey{ID: "B1"}}},
		},
	}
	nodeAnon := threadcore.CollabTreeNode{
		Entry: threadcore.CollabEntry{Key: threadcore.CollabKey{IsAnon: true, AnonIdx: 1}},
	}
	// Record initial order unhovered, then hover and reverse input order -> hold preserves A before B and A1 before A2.
	_ = hold.Apply(false, "cur", []threadcore.CollabTreeNode{nodeA, nodeB, nodeAnon})
	nodeARev := nodeA
	nodeARev.Children = []threadcore.CollabTreeNode{nodeA.Children[1], nodeA.Children[0]}
	held := hold.Apply(true, "cur", []threadcore.CollabTreeNode{nodeB, nodeARev, nodeAnon})
	if len(held) != 3 || held[0].Entry.Key.ID != "A" || held[0].Children[0].Entry.Key.ID != "A1" {
		t.Fatalf("hovered hold failed to freeze order: %+v", held)
	}
	// Drop B while hovered -> triggers pruneParentMap for childKeys and lastChildKeys.
	held2 := hold.Apply(true, "cur", []threadcore.CollabTreeNode{nodeARev})
	if len(held2) != 1 || held2[0].Entry.Key.ID != "A" {
		t.Fatalf("hovered drop parent = %+v", held2)
	}
	// Empty slice while hovered + ClearLast + switch currentID.
	if emptyHeld := hold.Apply(true, "cur", nil); len(emptyHeld) != 0 {
		t.Fatalf("empty hovered = %+v", emptyHeld)
	}
	hold.ClearLast()
	_ = hold.Apply(false, "other-cur", []threadcore.CollabTreeNode{nodeB})

	// OverviewCollabIndex cycles, empty IDs, duplicates, nil isOpen, and ancestor cycle termination.
	ovMeta := []threadcore.OverviewCollabMeta{
		{ID: "", ParentID: "", Title: "skip empty"},
		{ID: "r1", ParentID: "", Title: "Root One"},
		{ID: "r1", ParentID: "other", Title: "Duplicate ignored"},
		{ID: "c1", ParentID: "r1", Title: "Child Alpha"},
		{ID: "cycA", ParentID: "cycB", Title: "Cycle A"},
		{ID: "cycB", ParentID: "cycA", Title: "Cycle B"},
	}
	ovIdx := threadcore.BuildOverviewCollabIndex(len(ovMeta), func(i int) threadcore.OverviewCollabMeta { return ovMeta[i] })
	if ovIdx.Descendants["r1"] != 1 || ovIdx.Descendants["cycA"] < 0 {
		t.Fatalf("OverviewCollabIndex descendants = %+v", ovIdx.Descendants)
	}
	if vis := threadcore.CountVisibleOverviewCollabs(ovIdx, nil); vis != 1 {
		t.Fatalf("CountVisibleOverviewCollabs(nil isOpen) = %d, want 1", vis)
	}
	if roots, _ := threadcore.ProjectOverviewCollab(ovIdx, "alpha", func(id string) string {
		if idx, ok := ovIdx.IndexByID[id]; ok {
			return ovMeta[idx].Title
		}
		return ""
	}); len(roots) != 1 || roots[0] != "r1" {
		t.Fatalf("ProjectOverviewCollab descendant match = %v", roots)
	}
	if anc := threadcore.OverviewCollabAncestors(len(ovMeta), func(i int) threadcore.OverviewCollabMeta { return ovMeta[i] }, "cycA"); len(anc) != 1 || anc[0] != "cycB" {
		t.Fatalf("OverviewCollabAncestors cycle = %v, want [cycB]", anc)
	}
	if anc := threadcore.OverviewCollabAncestors(0, nil, ""); anc != nil {
		t.Fatalf("empty OverviewCollabAncestors = %v", anc)
	}
}

func TestChangesTrackerQueryAndPoolEvictionEdges(t *testing.T) {
	// Nil tracker & empty path guards.
	var nilTracker *threadcore.ChangesReviewTracker
	viewed := map[string]string{}
	expanded := map[string]bool{}
	nilTracker.SetViewed(&viewed, "", "r1", true)
	if nilTracker.IsFileViewed(viewed, "", "r1", false) || nilTracker.WasEntryViewedForToken(viewed, "", false, "r1") {
		t.Fatal("empty path viewed checks should be false")
	}
	nilTracker.SetFileViewed(&viewed, "a.go", "r1", false, true)
	nilTracker.SetEntryExpanded(&expanded, threadcore.ChangeEntryKey{Path: ""}, true, false)
	nilTracker.SetEntryExpanded(&expanded, threadcore.ChangeEntryKey{Path: "a.go", Staged: false}, true, false)
	if nilTracker.ResolveEntryExpanded(expanded, threadcore.ChangeEntryKey{Path: ""}) {
		t.Fatal("empty path ResolveEntryExpanded should be false")
	}
	nilTracker.SyncRevisions(viewed, &expanded, 0, true, nil, nil)
	nilTracker.PruneStale(nil, nil)

	// Staged vs unstaged duplicate viewed isolation and restoration on unmark.
	var tr threadcore.ChangesReviewTracker
	viewed = nil
	expanded = nil
	tr.SetFileViewed(&viewed, "dup.go", "r1", true, true)
	if !tr.IsFileViewed(viewed, "dup.go", "r1", true) || tr.IsFileViewed(viewed, "dup.go", "r1", false) {
		t.Fatal("staged-only viewed should not mark unstaged sibling viewed")
	}
	if !tr.WasEntryViewedForToken(viewed, "dup.go", true, "r1") || tr.WasEntryViewedForToken(viewed, "dup.go", false, "r1") {
		t.Fatal("WasEntryViewedForToken staged isolation failed")
	}
	tr.SetFileViewed(&viewed, "dup.go", "r2", false, true)
	// Unmarking unstaged restores viewedRevisions["dup.go"] back to staged r1!
	tr.SetFileViewed(&viewed, "dup.go", "r2", false, false)
	if viewed["dup.go"] != "r1" {
		t.Fatalf("unmarking unstaged should restore staged revision r1, got %q", viewed["dup.go"])
	}
	// SetExpanded clears staged override and autoCollapsedByViewed.
	tr.SetEntryExpanded(&expanded, threadcore.ChangeEntryKey{Path: "dup.go", Staged: true}, false, true)
	tr.SetExpanded(&expanded, "dup.go", true)
	if !tr.ResolveEntryExpanded(expanded, threadcore.ChangeEntryKey{Path: "dup.go", Staged: true}) {
		t.Fatal("SetExpanded should override cleared staged expansion")
	}
	// SyncRevisions with empty path skipped & empty BaseName resolved via PathBaseOrTitle & PruneStale full clear.
	files := []threadcore.ChangeFileMeta{
		{Path: "", Revision: "r1"},
		{Path: "pkg/app.go", Revision: "r1", OldText: "a", NewText: "b"},
	}
	tr.SetFileViewed(&viewed, "pkg/app.go", "r1", false, true)
	tr.SyncRevisions(viewed, &expanded, len(files), false, nil, func(i int) threadcore.ChangeFileMeta { return files[i] })
	files[1].Revision = "r2"
	tr.SyncRevisions(viewed, &expanded, len(files), false, nil, func(i int) threadcore.ChangeFileMeta { return files[i] })
	if !expanded["pkg/app.go"] {
		t.Fatal("revision bump on viewed non-large non-noise file should auto-expand")
	}
	tr.PruneStale(nil, nil) // clears all internal maps

	// EvictCollapsedPool: negative cap, zero cap, small cap (<=32), and large cap (>32 sort path).
	var evicted []string
	small := []threadcore.DiffPoolEntryMeta{
		{Key: threadcore.ChangeEntryKey{Path: "a"}, LastUsed: 10},
		{Key: threadcore.ChangeEntryKey{Path: "b"}, LastUsed: 2},
		{Key: threadcore.ChangeEntryKey{Path: "c"}, LastUsed: 5},
	}
	threadcore.EvictCollapsedPool(append([]threadcore.DiffPoolEntryMeta(nil), small...), -1, func(k threadcore.ChangeEntryKey) {
		evicted = append(evicted, k.Path)
	})
	if len(evicted) != 3 {
		t.Fatalf("negative cap eviction count = %d, want 3", len(evicted))
	}
	large := make([]threadcore.DiffPoolEntryMeta, 40)
	for i := range large {
		large[i] = threadcore.DiffPoolEntryMeta{
			Key:      threadcore.ChangeEntryKey{Path: fmt.Sprintf("f%02d", i)},
			LastUsed: uint64(40 - i),
		}
	}
	evicted = evicted[:0]
	threadcore.EvictCollapsedPool(large, 35, func(k threadcore.ChangeEntryKey) {
		evicted = append(evicted, k.Path)
	})
	if len(evicted) != 5 {
		t.Fatalf("large cap (>32) eviction count = %d, want 5", len(evicted))
	}

	// changes_query edge cases: custom scope appended, empty/nil queries, Unicode noise, negative NormalizeLineRange,
	// ChangesFilesMatchSnapshot guards, FormatReviewNotes body-only/loc-only, ComputeDiffStatsExtremes empty/saturating.
	scopes, activeScope := threadcore.ResolveChangeScopes(threadcore.ChangeScope("custom"), nil)
	if activeScope != "custom" || len(scopes) != 5 {
		t.Fatalf("custom default scope = (%v, %q)", scopes, activeScope)
	}
	if idx, clean := threadcore.DedupeChangeFileIndices(0, true, nil); !clean || idx != nil {
		t.Fatalf("empty dedupe = (%v, %t)", idx, clean)
	}
	if dups := threadcore.DuplicateStagedPaths(2, true, func(i int) (string, bool) { return "", i == 1 }); dups != nil {
		t.Fatalf("empty path DuplicateStagedPaths = %v", dups)
	}
	if out, all := threadcore.FilterChangeFileIndices(0, true, "q", nil); all || out != nil {
		t.Fatalf("empty FilterChangeFileIndices = (%v, %t)", out, all)
	}
	if n, ns, unsplit := threadcore.SplitNoiseChangeFileIndices(2, true, func(i int) (string, string, bool) {
		if i == 0 {
			return "", "", false
		}
		return "中文/bundle.min.js", "中文.MIN.JS", false
	}); unsplit || len(n) != 0 || len(ns) != 1 {
		t.Fatalf("Unicode noise split = (normal=%v noise=%v unsplit=%t)", n, ns, unsplit)
	}
	if st, un := threadcore.PartitionChangeFileIndices(0, nil); st != nil || un != nil {
		t.Fatalf("empty Partition = (%v, %v)", st, un)
	}
	if got := threadcore.FindChangeFileIndex(1, "", false, false, nil); got != -1 {
		t.Fatalf("empty target FindChangeFileIndex = %d", got)
	}
	if !threadcore.ChangesFilesMatchSnapshot(nil, 0, nil) {
		t.Fatal("empty snapshot should match count=0")
	}
	if threadcore.ChangesFilesMatchSnapshot([]threadcore.ChangesTreeSig{{Path: "a"}}, 1, nil) {
		t.Fatal("nil sigAt should fail match")
	}
	if threadcore.ChangesFilesMatchSnapshot([]threadcore.ChangesTreeSig{{Path: "a"}}, 1, func(int) threadcore.ChangesTreeSig { return threadcore.ChangesTreeSig{} }) {
		t.Fatal("empty sig.Path should fail match")
	}
	if lo, hi := threadcore.NormalizeLineRange(-5, -2); lo != 0 || hi != 0 {
		t.Fatalf("both-negative NormalizeLineRange = (%d, %d), want (0, 0)", lo, hi)
	}
	if got := threadcore.FormatReviewNotes(0, nil); got != "" {
		t.Fatalf("empty FormatReviewNotes = %q", got)
	}
	if got := threadcore.FormatReviewNotes(2, func(i int) (string, int, int, string) {
		if i == 0 {
			return "a.go", 10, 0, ""
		}
		return "", 0, 0, "body only"
	}); got != "a.go:10\nbody only" {
		t.Fatalf("FormatReviewNotes loc-only/body-only = %q", got)
	}
	if ext := threadcore.ComputeDiffStatsExtremes(0, nil); ext != (threadcore.DiffStatsExtremes{}) {
		t.Fatalf("empty ComputeDiffStatsExtremes = %+v", ext)
	}
	ext := threadcore.ComputeDiffStatsExtremes(3, func(i int) (string, threadcore.ChangeFileKind, uint64, uint64) {
		switch i {
		case 0:
			return "", threadcore.ChangeFileModified, 1, 1
		case 1:
			return "a", threadcore.ChangeFileModified, 10, 20
		default:
			return "b", threadcore.ChangeFileModified, 25, 30
		}
	})
	if !ext.HasBoth || ext.BestBothA != 25 || ext.BestBothD != 30 {
		t.Fatalf("ComputeDiffStatsExtremes tie-break = %+v", ext)
	}
}

func TestArtifactsFilesGitPrefsAndViewportEdges(t *testing.T) {
	// Artifacts edge cases.
	if got := threadcore.ResolveSelectedVersionID("a1", 0, nil, nil); got != "" {
		t.Fatalf("zero revCount ResolveSelectedVersionID = %q", got)
	}
	if ord, byID := threadcore.PrepareArtifacts(0, nil, nil); ord != nil || byID != nil {
		t.Fatalf("empty PrepareArtifacts = (%v, %v)", ord, byID)
	}
	if idx, _, ok := threadcore.ResolveArtifactWithSiblings(0, "", nil, nil, nil); ok || idx != -1 {
		t.Fatal("empty ResolveArtifactWithSiblings should fail")
	}
	if out, all := threadcore.FilterArtifactIndices(0, threadcore.ArtifactKindDoc, "q", nil, nil); all || out != nil {
		t.Fatalf("empty FilterArtifactIndices = (%v, %t)", out, all)
	}
	if threadcore.ArtifactMatchesQuery("T", "", "excerpt hit", "session", "excerpt", 0, nil) != true {
		t.Fatal("turnExcerpt match should succeed")
	}
	if threadcore.ResolveSiblingIDs("a", nil, nil) != nil {
		t.Fatal("empty ResolveSiblingIDs should return nil")
	}
	// Multi-byte UTF-8 truncation never cuts inside a rune.
	utf8Str := "中文🚀测试数据"
	for capB := 1; capB <= len(utf8Str)+2; capB++ {
		tr := threadcore.TruncatePreviewContent(utf8Str, capB)
		if !utf8.ValidString(tr) {
			t.Fatalf("TruncatePreviewContent(%q, %d) produced invalid UTF-8: %q", utf8Str, capB, tr)
		}
	}

	// Files edge cases: non-ASCII extension, ComputeVisibleFileTabs nil/NaN/overflow, PruneStringKeys nil, nil roots/children.
	if got := threadcore.ResolveFileKind("笔记.MD", threadcore.FileKindAuto); got != threadcore.FileKindMarkdown {
		t.Fatalf("Unicode filename .MD = %v", got)
	}
	if got := threadcore.ResolveFileKind("a.mdx", threadcore.FileKindAuto); got != threadcore.FileKindMarkdown {
		t.Fatalf(".mdx = %v", got)
	}
	if got := threadcore.ResolveFileKind("a.htm", threadcore.FileKindAuto); got != threadcore.FileKindHTML {
		t.Fatalf(".htm = %v", got)
	}
	if got := threadcore.ResolveFileKind("a.webp", threadcore.FileKindAuto); got != threadcore.FileKindImage {
		t.Fatalf(".webp = %v", got)
	}
	if got := threadcore.ResolveFileKind("a.markdown", threadcore.FileKindAuto); got != threadcore.FileKindMarkdown {
		t.Fatalf(".markdown = %v", got)
	}
	if got := threadcore.ResolveFileKind("a.日本", threadcore.FileKindAuto); got != threadcore.FileKindCode {
		t.Fatalf("non-ASCII unknown ext = %v", got)
	}
	tabs, overflow := threadcore.ComputeVisibleFileTabs([]float32{60, 60, 60, 60, 60}, 99, 150, 4, 24, nil)
	if !overflow || len(tabs) == 0 || tabs[0] != 0 {
		t.Fatalf("out-of-range activeIdx tabs = (%v, %t)", tabs, overflow)
	}
	// Anchored around middle activeIdx expanding both left and right.
	tabsMid, overflowMid := threadcore.ComputeVisibleFileTabs([]float32{40, 40, 40, 40, 40, 40}, 4, 160, 4, 24, nil)
	if !overflowMid || len(tabsMid) < 2 {
		t.Fatalf("anchored middle tabs = (%v, %t)", tabsMid, overflowMid)
	}
	threadcore.PruneStringKeys([]string{"a"}, nil) // nil callback no-op

	// Git edge cases: multi-byte ShortCommitSHA, empty filter/totals, saturating totals.
	if got := threadcore.ShortCommitSHA("一二三四五六七八九", ""); got != "一二三四五六七" || !utf8.ValidString(got) {
		t.Fatalf("UTF-8 ShortCommitSHA = %q", got)
	}
	if got := threadcore.ShortCommitSHA("一二三", ""); got != "一二三" {
		t.Fatalf("short UTF-8 ShortCommitSHA = %q", got)
	}
	if got := threadcore.FilterGitMenuActionIndices(0, "p", nil); got != nil {
		t.Fatalf("empty FilterGitMenuActionIndices = %v", got)
	}
	if a, d := threadcore.OverviewFileTotals(0, nil); a != 0 || d != 0 {
		t.Fatalf("empty OverviewFileTotals = (%d, %d)", a, d)
	}
	if a, d := threadcore.OverviewFileTotals(2, func(int) (uint64, uint64) { return math.MaxUint64, 5 }); a != math.MaxUint64 || d != 10 {
		t.Fatalf("saturating OverviewFileTotals = (%d, %d)", a, d)
	}

	// CompanionPrefs >32 unique & duplicate fast-path check, empty OrderCompanionItemIndices, AnyCompanionVisible, subset move.
	ids40 := make([]string, 40)
	for i := range ids40 {
		ids40[i] = fmt.Sprintf("card-%02d", i)
	}
	if idx, inOrder := threadcore.OrderCompanionItemIndices(nil, 40, func(i int) string { return ids40[i] }); !inOrder || idx != nil {
		t.Fatalf("40 unique IDs should fast-path inOrder=true, got (%v, %t)", idx, inOrder)
	}
	ids40[39] = ids40[0]
	if idx, inOrder := threadcore.OrderCompanionItemIndices(nil, 40, func(i int) string { return ids40[i] }); inOrder || len(idx) != 39 {
		t.Fatalf("40 IDs with dup = (len=%d, inOrder=%t)", len(idx), inOrder)
	}
	ids40[39] = ""
	if idx, inOrder := threadcore.OrderCompanionItemIndices(nil, 40, func(i int) string { return ids40[i] }); inOrder || len(idx) != 39 {
		t.Fatalf("40 IDs with empty = (len=%d, inOrder=%t)", len(idx), inOrder)
	}
	if threadcore.AnyCompanionVisible(nil, 0, nil) {
		t.Fatal("empty AnyCompanionVisible should be false")
	}
	cp := threadcore.CompanionPrefs{Order: []string{"", "x", "a", "b"}}
	threadcore.ApplyCompanionSubsetMove(&cp, 2, func(i int) string { return []string{"a", "b"}[i] }, 1, 0)
	if len(cp.Order) != 3 || cp.Order[0] != "x" || cp.Order[1] != "b" || cp.Order[2] != "a" {
		t.Fatalf("ApplyCompanionSubsetMove backward = %v", cp.Order)
	}

	// Viewport edge cases: +Inf/NaN ClampPaneWidth, NaN Remaining & non-finite Cost in FitViewportSections,
	// ComputeGitAutoCommitLimit tight/invalid, ComputeCollabAutoLimits empty/tight, OverviewVisibleTreeRows empty/dup.
	shown, minW, maxW := threadcore.ClampPaneWidth(float32(math.NaN()), float32(math.NaN()), 180, 100, float32(math.Inf(1)), 100)
	if shown != 180 || minW != 180 || maxW != 180 {
		t.Fatalf("ClampPaneWidth extreme = (%v, %v, %v)", shown, minW, maxW)
	}
	openA := false
	limA := 0
	threadcore.FitViewportSections([]threadcore.ViewportFitSection{
		{Open: &openA, Total: 5, Limit: &limA, MinKeep: 2, Cost: func(int) float32 { return float32(math.NaN()) }},
	}, threadcore.ViewportFitConfig{Remaining: 500, MinQuota: 2, MaxQuota: 4, FoldOnOverflow: false})
	if !openA || limA != 2 {
		t.Fatalf("non-finite Cost FitViewportSections = (open=%t lim=%d), want (true, 2)", openA, limA)
	}
	if lim := threadcore.ComputeGitAutoCommitLimit(threadcore.GitViewportFitInput{
		TotalCommits: 10, ViewportH: 180, HasWarning: true, ShowChanges: true, ShowActions: true, ShowCommitBox: true,
	}); lim != 2 {
		t.Fatalf("tight ComputeGitAutoCommitLimit = %d, want 2", lim)
	}
	if lim := threadcore.ComputeGitAutoCommitLimit(threadcore.GitViewportFitInput{TotalCommits: 10, ViewportH: 0, FallbackH: 0}); lim != 0 {
		t.Fatalf("zero height ComputeGitAutoCommitLimit = %d, want 0", lim)
	}
	if cl := threadcore.ComputeCollabAutoLimits(threadcore.CollabViewportFitInput{AvailH: 200, RowStepH: 28}); cl != (threadcore.CollabAutoLimits{}) {
		t.Fatalf("zero sections ComputeCollabAutoLimits = %+v", cl)
	}
	if cl := threadcore.ComputeCollabAutoLimits(threadcore.CollabViewportFitInput{
		AvailH: 60, HeaderH: 40, RowStepH: 28, SectionHeaderH: 24, SectionGapH: 8, ContextCount: 5, ChildRowCount: 5, SubagentCount: 5,
	}); cl.Context != 2 || cl.Child != 1 || cl.Subagent != 1 {
		t.Fatalf("tight ComputeCollabAutoLimits = %+v, want {2 1 1}", cl)
	}
	if rows := threadcore.OverviewVisibleTreeRows(0, nil); rows != 0 {
		t.Fatalf("empty OverviewVisibleTreeRows = %d", rows)
	}
	if rows := threadcore.OverviewVisibleTreeRows(3, func(i int) string { return []string{"", "a/b.go", "a/b.go"}[i] }); rows != 2 {
		t.Fatalf("dedup OverviewVisibleTreeRows = %d, want 2", rows)
	}
	if ov := threadcore.ComputeOverviewViewportFit(threadcore.OverviewViewportFitInput{AvailH: 0}); ov != (threadcore.OverviewAutoLimits{}) {
		t.Fatalf("zero AvailH ComputeOverviewViewportFit = %+v", ov)
	}
}
