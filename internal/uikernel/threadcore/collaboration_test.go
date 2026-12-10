package threadcore_test

import (
	"slices"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
)

func TestCollabVocabularyStatusPriorityAndDurations(t *testing.T) {
	if got := threadcore.NormalizeCollabRelation("", "cur", "cur"); got != threadcore.CollabRelationCurrent {
		t.Fatalf("NormalizeCollabRelation empty matching currentID = %q", got)
	}
	if got := threadcore.NormalizeCollabRelation("bogus", "x", "cur"); got != threadcore.CollabRelationChildSession {
		t.Fatalf("NormalizeCollabRelation bogus = %q", got)
	}

	if got := threadcore.EffectiveCollabSubscription(threadcore.CollabRelationSubagent, threadcore.CollabSubscriptionUnwatched); got != threadcore.CollabSubscriptionSubscribed {
		t.Fatalf("subagent must always be subscribed, got %q", got)
	}
	if got := threadcore.EffectiveCollabSubscription(threadcore.CollabRelationChildSession, ""); got != threadcore.CollabSubscriptionSubscribed {
		t.Fatalf("child session default subscription = %q", got)
	}
	if got := threadcore.EffectiveCollabSubscription(threadcore.CollabRelationChildSession, threadcore.CollabSubscriptionUnwatched); got != threadcore.CollabSubscriptionUnwatched {
		t.Fatalf("child session unwatched = %q", got)
	}
	if got := threadcore.EffectiveCollabSubscription(threadcore.CollabRelationSibling, ""); got != threadcore.CollabSubscriptionUnwatched {
		t.Fatalf("sibling default subscription = %q", got)
	}
	if got := threadcore.EffectiveCollabSubscription(threadcore.CollabRelationSibling, threadcore.CollabSubscriptionSubscribed); got != threadcore.CollabSubscriptionSubscribed {
		t.Fatalf("sibling subscribed = %q", got)
	}
	if got := threadcore.EffectiveCollabSubscription(threadcore.CollabRelationParent, threadcore.CollabSubscriptionSubscribed); got != threadcore.CollabSubscriptionUnwatched {
		t.Fatalf("parent must stay unwatched, got %q", got)
	}

	if got := threadcore.EffectiveCollabDeliveryMode(threadcore.CollabRelationSubagent, ""); got != threadcore.CollabDeliveryImmediate {
		t.Fatalf("subagent default delivery = %q", got)
	}
	if got := threadcore.EffectiveCollabDeliveryMode(threadcore.CollabRelationChildSession, ""); got != threadcore.CollabDeliveryQueued {
		t.Fatalf("child session default delivery = %q", got)
	}
	if got := threadcore.EffectiveCollabRuntime(threadcore.CollabRelationSubagent, threadcore.RuntimeAgent); got != "" {
		t.Fatalf("subagent runtime must be stripped, got %q", got)
	}
	if got := threadcore.EffectiveCollabRuntime(threadcore.CollabRelationChildSession, threadcore.RuntimeShell); got != "" {
		t.Fatalf("shell runtime must be stripped, got %q", got)
	}
	if got := threadcore.EffectiveCollabRuntime(threadcore.CollabRelationChildSession, threadcore.RuntimeCLI); got != threadcore.RuntimeCLI {
		t.Fatalf("CLI runtime = %q", got)
	}

	if !threadcore.CanToggleCollabSubscription("s1", false, threadcore.CollabRelationSibling, true) {
		t.Fatal("active sibling with callback should allow subscription toggle")
	}
	if threadcore.CanToggleCollabSubscription("", false, threadcore.CollabRelationChildSession, true) ||
		threadcore.CanToggleCollabSubscription("s1", true, threadcore.CollabRelationChildSession, true) ||
		threadcore.CanToggleCollabSubscription("s1", false, threadcore.CollabRelationSubagent, true) {
		t.Fatal("invalid subscription toggle targets must be rejected")
	}
	if !threadcore.CanStopCollabMember("s1", true, false, threadcore.CollabRelationChildSession, threadcore.CollabSubscriptionSubscribed, true) {
		t.Fatal("active subscribed child session with CanStop should allow stop")
	}
	if threadcore.CanStopCollabMember("", true, false, threadcore.CollabRelationChildSession, threadcore.CollabSubscriptionSubscribed, true) ||
		threadcore.CanStopCollabMember("s1", true, false, threadcore.CollabRelationChildSession, threadcore.CollabSubscriptionUnwatched, true) {
		t.Fatal("anonymous or unwatched members must not allow stop")
	}

	if got := threadcore.CollabDisplayTitle("   ", "id-1"); got != "id-1" {
		t.Fatalf("CollabDisplayTitle blank = %q", got)
	}
	if got := threadcore.CollabEffectiveTone(threadcore.SessionToneUnread); got != threadcore.SessionToneIdle {
		t.Fatalf("unread tone must normalize to idle, got %q", got)
	}
	if got := threadcore.CollabEffectiveTone("custom"); got != threadcore.SessionToneUnknown {
		t.Fatalf("unrecognized tone = %q, want unknown", got)
	}

	// Verify strict status priority ordering.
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
			t.Fatalf("tone priority out of order: %q (%d) vs %q (%d)",
				tones[i-1], threadcore.CollabTonePriority(tones[i-1]),
				tones[i], threadcore.CollabTonePriority(tones[i]))
		}
	}
	merged := threadcore.MergeCollabStatus(
		threadcore.CollabStatusSummary{Tone: threadcore.SessionToneRunning, QueuePaused: false},
		threadcore.CollabStatusSummary{Tone: threadcore.SessionToneWaiting, QueuePaused: true},
	)
	if merged.Tone != threadcore.SessionToneWaiting || !merged.QueuePaused {
		t.Fatalf("MergeCollabStatus = %+v", merged)
	}

	// Elapsed width and duration formatting.
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	if got := threadcore.FormatCollabElapsed(false, now.Add(-45*time.Second), threadcore.SessionToneRunning, now); got != "45s" {
		t.Fatalf("45s elapsed = %q", got)
	}
	if got := threadcore.FormatCollabElapsed(false, now.Add(-12*time.Minute), threadcore.SessionToneRunning, now); got != "12m" {
		t.Fatalf("12m elapsed = %q", got)
	}
	if got := threadcore.FormatCollabElapsed(false, now.Add(-2*time.Hour), threadcore.SessionToneRunning, now); got != "2h" {
		t.Fatalf("2h elapsed = %q", got)
	}
	if got := threadcore.FormatCollabElapsed(false, now.Add(-(2*time.Hour + 5*time.Minute)), threadcore.SessionToneRunning, now); got != "2h 5m" {
		t.Fatalf("2h 5m elapsed = %q", got)
	}
	if w := threadcore.CollabElapsedWidth(false, now.Add(-(2*time.Hour + 5*time.Minute)), threadcore.SessionToneRunning, now, 30, 46); w != 46 {
		t.Fatalf("long elapsed width = %v, want 46", w)
	}
	if w := threadcore.CollabElapsedWidth(false, now.Add(-2*time.Hour), threadcore.SessionToneRunning, now, 30, 46); w != 30 {
		t.Fatalf("exact-hour elapsed width = %v, want 30", w)
	}
	if got := threadcore.FormatCollabElapsed(false, now.Add(-10*time.Second), threadcore.SessionToneIdle, now); got != "" {
		t.Fatalf("idle elapsed = %q, want empty", got)
	}
	if got := threadcore.FormatCollabDuration(3*time.Minute + 7*time.Second); got != "3m 7s" {
		t.Fatalf("FormatCollabDuration(3m7s) = %q", got)
	}
	if got := threadcore.FormatCollabDuration(3 * time.Minute); got != "3m" {
		t.Fatalf("FormatCollabDuration(3m) = %q", got)
	}
	if got := threadcore.FormatCollabDuration(2 * time.Hour); got != "2h" {
		t.Fatalf("FormatCollabDuration(2h) = %q", got)
	}
	if got := threadcore.FormatCollabDuration(2*time.Hour + 15*time.Minute); got != "2h 15m" {
		t.Fatalf("FormatCollabDuration(2h 15m) = %q", got)
	}
	if got := threadcore.FormatCollabDuration(-5 * time.Second); got != "0s" {
		t.Fatalf("FormatCollabDuration(-5s) = %q", got)
	}
	if got := threadcore.CollabDisplayTitle("Actual Title", "id-1"); got != "Actual Title" {
		t.Fatalf("CollabDisplayTitle non-blank = %q", got)
	}
	if got := threadcore.EffectiveCollabDeliveryMode(threadcore.CollabRelationChildSession, threadcore.CollabDeliveryImmediate); got != threadcore.CollabDeliveryImmediate {
		t.Fatalf("explicit delivery mode = %q", got)
	}

	// Hover duration precedence: explicit Duration > FinishedAt-StartedAt > UpdatedAt-StartedAt > active.
	if got := threadcore.CollabHoverDuration(threadcore.CollabMemberMeta{
		Completed: true, Duration: 95 * time.Second, StartedAt: now.Add(-5 * time.Minute), FinishedAt: now,
	}, threadcore.SessionToneIdle, now); got != "1m 35s" {
		t.Fatalf("hover explicit duration = %q", got)
	}
	if got := threadcore.CollabHoverDuration(threadcore.CollabMemberMeta{
		Completed: true, StartedAt: now.Add(-125 * time.Second), FinishedAt: now,
	}, threadcore.SessionToneIdle, now); got != "2m 5s" {
		t.Fatalf("hover FinishedAt duration = %q", got)
	}
	if got := threadcore.CollabHoverDuration(threadcore.CollabMemberMeta{
		Completed: true, StartedAt: now.Add(-70 * time.Second), UpdatedAt: now,
	}, threadcore.SessionToneIdle, now); got != "1m 10s" {
		t.Fatalf("hover UpdatedAt duration = %q", got)
	}
	if got := threadcore.CollabHoverDuration(threadcore.CollabMemberMeta{
		StartedAt: now.Add(-90 * time.Second),
	}, threadcore.SessionToneRunning, now); got != "1m 30s" {
		t.Fatalf("hover active duration = %q", got)
	}
}

func TestCollabPlannerTreeRulesDepthCeilingBubblingAndZeroAlloc(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	members := []threadcore.CollabMemberMeta{
		{ID: "parent", Title: "Parent Session", Relation: threadcore.CollabRelationParent, Tone: threadcore.SessionToneIdle},
		{ID: "cur", ParentID: "parent", Title: "Focal", Relation: threadcore.CollabRelationCurrent, Tone: threadcore.SessionToneRunning, StartedAt: now.Add(-5 * time.Minute)},
		{ID: "sib", ParentID: "parent", Title: "Sibling", Relation: threadcore.CollabRelationSibling, Tone: threadcore.SessionToneIdle},
		// Descendant of sibling must be dropped (siblings stay flat).
		{ID: "sib-child", ParentID: "sib", Title: "Sibling Child", Relation: threadcore.CollabRelationChildSession, Tone: threadcore.SessionToneRunning},
		// Duplicate ID must be ignored (first wins).
		{ID: "cur", Title: "Duplicate Focal", Relation: threadcore.CollabRelationCurrent, Tone: threadcore.SessionToneError},
		// Layer-2 subscribed child session with Layer-3 children + Layer-4 hidden descendant.
		{ID: "c1", ParentID: "cur", Title: "Worker One", Relation: threadcore.CollabRelationChildSession, Subscription: threadcore.CollabSubscriptionSubscribed, Runtime: threadcore.RuntimeAgent, Tone: threadcore.SessionToneRunning, StartedAt: now.Add(-2 * time.Minute)},
		{ID: "c1-a", ParentID: "c1", Title: "Nested Child", Relation: threadcore.CollabRelationChildSession, Subscription: threadcore.CollabSubscriptionSubscribed, Tone: threadcore.SessionToneRunning},
		{ID: "c1-a-deep", ParentID: "c1-a", Title: "Layer 4 Hidden", Relation: threadcore.CollabRelationChildSession, Subscription: threadcore.CollabSubscriptionSubscribed, Tone: threadcore.SessionToneWaiting, QueuePaused: true},
		{ID: "c1-a-done", ParentID: "c1-a", Title: "Layer 4 Done", Relation: threadcore.CollabRelationChildSession, Subscription: threadcore.CollabSubscriptionSubscribed, Completed: true},
		{ID: "c1-sub", ParentID: "c1", Title: "Nested Subagent", Relation: threadcore.CollabRelationSubagent, Tone: threadcore.SessionToneIdle},
		// Layer-2 unwatched child session must not expand its children.
		{ID: "c2", ParentID: "cur", Title: "Unwatched Worker", Relation: threadcore.CollabRelationChildSession, Subscription: threadcore.CollabSubscriptionUnwatched, Tone: threadcore.SessionToneIdle},
		{ID: "c2-kid", ParentID: "c2", Title: "Unwatched Kid", Relation: threadcore.CollabRelationSubagent, Tone: threadcore.SessionToneError},
		// Direct subagent.
		{ID: "sub1", ParentID: "cur", Title: "Direct Subagent", Relation: threadcore.CollabRelationSubagent, Tone: threadcore.SessionToneRunning, Worktree: "feat/sub", Summary: "checking tests"},
		// Completed parent with active child -> active child promoted to Layer-2 root!
		{ID: "done-parent", ParentID: "cur", Title: "Settled Parent", Relation: threadcore.CollabRelationChildSession, Subscription: threadcore.CollabSubscriptionSubscribed, Completed: true, Runtime: threadcore.RuntimeCLI},
		{ID: "promoted-live", ParentID: "done-parent", Title: "Promoted Live Child", Relation: threadcore.CollabRelationChildSession, Subscription: threadcore.CollabSubscriptionSubscribed, Tone: threadcore.SessionToneRunning},
		// Completed Layer-3 child under c1 with subscribed hidden completed Layer-4 child.
		{ID: "c1-done", ParentID: "c1", Title: "Completed Child", Relation: threadcore.CollabRelationChildSession, Subscription: threadcore.CollabSubscriptionSubscribed, Completed: true},
		{ID: "c1-done-sub", ParentID: "c1-done", Title: "Completed Grandchild", Relation: threadcore.CollabRelationChildSession, Subscription: threadcore.CollabSubscriptionSubscribed, Completed: true},
		// Orphan whose parent is missing from snapshot attaches as top-level root.
		{ID: "orphan", ParentID: "missing-parent", Title: "Orphan Worker", Relation: threadcore.CollabRelationChildSession, Tone: threadcore.SessionToneIdle},
		// Anonymous member coexisting with real "anon:15" lookalike.
		{ID: "", ParentID: "cur", Title: "Anonymous Leaf", Relation: threadcore.CollabRelationChildSession, Tone: threadcore.SessionToneIdle},
		{ID: "anon:15", ParentID: "cur", Title: "Real Lookalike", Relation: threadcore.CollabRelationChildSession, Tone: threadcore.SessionToneIdle},
	}

	var planner threadcore.CollabPlanner
	metaAt := func(i int) threadcore.CollabMemberMeta { return members[i] }
	plan := planner.Build(len(members), "", metaAt)

	if plan.CurrentID != "cur" {
		t.Fatalf("inferred CurrentID = %q, want cur", plan.CurrentID)
	}
	if len(plan.Context) != 3 || plan.Context[0].Meta.ID != "parent" || plan.Context[1].Meta.ID != "cur" || plan.Context[2].Meta.ID != "sib" {
		t.Fatalf("unexpected Context order: %+v", plan.Context)
	}

	// Verify c1 has 2 Layer-3 children, c1-a has 1 hidden active descendant and bubbled Waiting + QueuePaused.
	var c1Node, c2Node *threadcore.CollabTreeNode
	hasPromoted := false
	hasAnon := false
	hasLookalike := false
	for i := range plan.Dispatched {
		n := &plan.Dispatched[i]
		switch {
		case n.Entry.Key.IsAnon:
			hasAnon = true
			if n.Entry.Key.ElementKey() == (threadcore.CollabKey{ID: "anon:15"}).ElementKey() {
				t.Fatal("anonymous ElementKey collided with real ID")
			}
		case n.Entry.Meta.ID == "c1":
			c1Node = n
		case n.Entry.Meta.ID == "c2":
			c2Node = n
		case n.Entry.Meta.ID == "promoted-live":
			hasPromoted = true
		case n.Entry.Meta.ID == "anon:15":
			hasLookalike = true
		case n.Entry.Meta.ID == "sib-child":
			t.Fatal("sibling child leaked into dispatched")
		}
	}
	if c1Node == nil || len(c1Node.Children) != 2 {
		t.Fatalf("expected c1 with 2 Layer-3 children, got %+v", c1Node)
	}
	if !threadcore.HasMixedLayer3Relations(c1Node.Children) {
		t.Fatal("expected c1 children to report mixed Layer-3 relations")
	}
	if c1Node.Children[0].HiddenDescendants != 1 {
		t.Fatalf("c1-a HiddenDescendants = %d, want 1", c1Node.Children[0].HiddenDescendants)
	}
	if c1Node.BubbledStatus.Tone != threadcore.SessionToneWaiting || !c1Node.BubbledStatus.QueuePaused {
		t.Fatalf("c1 BubbledStatus = %+v, want Waiting+QueuePaused", c1Node.BubbledStatus)
	}
	if c2Node == nil || len(c2Node.Children) != 0 || c2Node.BubbledStatus.Tone != threadcore.SessionToneIdle {
		t.Fatalf("unwatched c2 must stay unexpanded leaf: %+v", c2Node)
	}
	if !hasPromoted || !hasAnon || !hasLookalike {
		t.Fatalf("missing promoted=%v anon=%v lookalike=%v", hasPromoted, hasAnon, hasLookalike)
	}
	// Completed should include done-parent, c1-a-done, c1-done, c1-done-sub.
	if len(plan.Completed) != 4 {
		t.Fatalf("Completed len = %d, want 4", len(plan.Completed))
	}

	// Empty query returns unchanged plan with searching=false.
	if same, isSearch := planner.Filter(plan, "   "); isSearch || len(same.Dispatched) != len(plan.Dispatched) {
		t.Fatalf("empty query filter unexpected: isSearch=%v", isSearch)
	}
	// Filter matching Context and Completed entries.
	if ctxMatch, ok := planner.Filter(plan, "parent session"); !ok || len(ctxMatch.Context) != 1 {
		t.Fatalf("context filter failed: %+v", ctxMatch.Context)
	}
	if compMatch, ok := planner.Filter(plan, "settled parent"); !ok || len(compMatch.Completed) != 1 {
		t.Fatalf("completed filter failed: %+v", compMatch.Completed)
	}
	// Filter matching parent title without matching children keeps node with its children.
	if parMatch, ok := planner.Filter(plan, "worker one"); !ok || len(parMatch.Dispatched) != 1 || parMatch.Dispatched[0].MatchedChildren {
		t.Fatalf("parent-only match unexpected: %+v", parMatch.Dispatched)
	}

	// Nil planner and nil order hold are safe.
	var nilPlanner *threadcore.CollabPlanner
	nilPlanner.Reset()
	nilPlan := nilPlanner.Build(len(members), "cur", metaAt)
	_, _ = nilPlanner.Filter(nilPlan, "worker")
	_, _ = nilPlanner.SplitDispatched(nilPlan.Dispatched)
	var nilHold *threadcore.CollabOrderHold
	nilHold.Reset()
	nilHold.Release()
	_ = nilHold.Apply(true, "cur", nilPlan.Dispatched)

	// Completed-only runtime column detection + zero-time no-tags shortcut.
	if cZero := threadcore.ComputeCollabColumns(plan, nil, nil, false, false, time.Time{}, 30, 46); cZero.HasRuntime || cZero.ElapsedWidth != 0 {
		t.Fatalf("zero-time no-tags cols = %+v", cZero)
	}
	if cComp := threadcore.ComputeCollabColumns(plan, nil, nil, true, true, time.Time{}, 30, 46); !cComp.HasRuntime {
		t.Fatalf("expected runtime detected from completed item, got %+v", cComp)
	}

	// Child-level hover hold + parent removal pruning (pruneParentMap).
	var childHold threadcore.CollabOrderHold
	_ = childHold.Apply(false, "cur", plan.Dispatched)
	_ = childHold.Apply(true, "cur", plan.Dispatched)
	// Reverse c1's children while hovered -> held order preserved!
	flippedKids := slices.Clone(plan.Dispatched)
	for i := range flippedKids {
		if flippedKids[i].Entry.Meta.ID == "c1" {
			kids := slices.Clone(flippedKids[i].Children)
			slices.Reverse(kids)
			flippedKids[i].Children = kids
		}
	}
	heldKids := childHold.Apply(true, "cur", flippedKids)
	for _, n := range heldKids {
		if n.Entry.Meta.ID == "c1" && n.Children[0].Entry.Meta.ID != "c1-a" {
			t.Fatalf("child hover hold did not freeze Layer-3 order: first child = %s", n.Children[0].Entry.Meta.ID)
		}
	}
	// Drop c1 while hovered so pruneParentMap cleans stale childKeys/lastChildKeys!
	withoutC1 := make([]threadcore.CollabTreeNode, 0, len(plan.Dispatched))
	for _, n := range plan.Dispatched {
		if n.Entry.Meta.ID != "c1" {
			withoutC1 = append(withoutC1, n)
		}
	}
	_ = childHold.Apply(true, "cur", withoutC1)
	_ = childHold.Apply(true, "cur", nil)
	_ = childHold.Apply(false, "cur", nil)

	// Filter by query matching Layer-3 child and Worktree/Summary.
	filtered, searching := planner.Filter(plan, "nested subagent")
	if !searching || len(filtered.Dispatched) != 1 || !filtered.Dispatched[0].MatchedChildren || len(filtered.Dispatched[0].Children) != 1 {
		t.Fatalf("filtered Layer-3 match unexpected: searching=%v disp=%+v", searching, filtered.Dispatched)
	}
	filteredWT, _ := planner.Filter(plan, "feat/sub")
	if len(filteredWT.Dispatched) != 1 || filteredWT.Dispatched[0].Entry.Meta.ID != "sub1" {
		t.Fatalf("Worktree filter failed: %+v", filteredWT.Dispatched)
	}

	// SplitDispatched + ComputeCollabColumns.
	childSecs, subagents := planner.SplitDispatched(plan.Dispatched)
	if len(subagents) != 1 || subagents[0].Entry.Meta.ID != "sub1" || len(childSecs) == 0 {
		t.Fatalf("SplitDispatched unexpected: child=%d sub=%d", len(childSecs), len(subagents))
	}
	cols := threadcore.ComputeCollabColumns(plan, childSecs, subagents, true, true, now, 30, 46)
	if !cols.HasRuntime || cols.ElapsedWidth != 30 {
		t.Fatalf("ComputeCollabColumns = %+v", cols)
	}

	// Hover order hold: freeze order, drop removed, append newly arrived, release restores natural.
	var hold threadcore.CollabOrderHold
	held1 := hold.Apply(false, "cur", plan.Dispatched)
	origFirst := held1[0].Entry.Meta.ID
	origSecond := held1[1].Entry.Meta.ID

	// Hover starts -> freezes [origFirst, origSecond, ...].
	_ = hold.Apply(true, "cur", plan.Dispatched)
	// Swap first two entries in natural input while hovered.
	swapped := slices.Clone(plan.Dispatched)
	swapped[0], swapped[1] = swapped[1], swapped[0]
	held2 := hold.Apply(true, "cur", swapped)
	if held2[0].Entry.Meta.ID != origFirst || held2[1].Entry.Meta.ID != origSecond {
		t.Fatalf("hover hold did not preserve order: got [%s, %s], want [%s, %s]",
			held2[0].Entry.Meta.ID, held2[1].Entry.Meta.ID, origFirst, origSecond)
	}
	// Release restores natural order.
	released := hold.Apply(false, "cur", swapped)
	if released[0].Entry.Meta.ID != origSecond {
		t.Fatalf("release did not restore natural order: first=%s want %s", released[0].Entry.Meta.ID, origSecond)
	}
	// CurrentID switch resets hold state cleanly.
	_ = hold.Apply(true, "cur", plan.Dispatched)
	switched := hold.Apply(true, "other", swapped)
	if switched[0].Entry.Meta.ID != origSecond {
		t.Fatalf("currentID switch did not reset hold: first=%s", switched[0].Entry.Meta.ID)
	}

	// Steady-state zero-allocation test for Build + Filter + OrderHold.Apply + SplitDispatched!
	// Warm up both paths first.
	pWarm := planner.Build(len(members), "cur", metaAt)
	fWarm, _ := planner.Filter(pWarm, "worker")
	_ = hold.Apply(true, "cur", pWarm.Dispatched)
	_ = hold.Apply(true, "cur", pWarm.Dispatched)
	_, _ = planner.SplitDispatched(fWarm.Dispatched)

	if allocs := testing.AllocsPerRun(50, func() {
		p := planner.Build(len(members), "cur", metaAt)
		f, _ := planner.Filter(p, "worker")
		_, _ = planner.SplitDispatched(f.Dispatched)
	}); allocs != 0 {
		t.Fatalf("steady-state CollabPlanner Build+Filter+Split allocs = %v, want 0", allocs)
	}

	// Hold steady-state zero alloc when hovered with named nodes.
	namedNodes := make([]threadcore.CollabTreeNode, 0, len(pWarm.Dispatched))
	for _, n := range pWarm.Dispatched {
		if !n.Entry.Key.IsAnon {
			namedNodes = append(namedNodes, n)
		}
	}
	var steadyHold threadcore.CollabOrderHold
	_ = steadyHold.Apply(false, "cur", namedNodes)
	_ = steadyHold.Apply(true, "cur", namedNodes)
	_ = steadyHold.Apply(true, "cur", namedNodes)
	if allocs := testing.AllocsPerRun(50, func() {
		_ = steadyHold.Apply(true, "cur", namedNodes)
	}); allocs != 0 {
		t.Fatalf("steady-state CollabOrderHold.Apply(hovered) allocs = %v, want 0", allocs)
	}
	_ = steadyHold.Apply(false, "cur", namedNodes)
	if allocs := testing.AllocsPerRun(50, func() {
		_ = steadyHold.Apply(false, "cur", namedNodes)
	}); allocs != 0 {
		t.Fatalf("steady-state CollabOrderHold.Apply(unhovered) allocs = %v, want 0", allocs)
	}

	// Reset clears state safely.
	planner.Reset()
	steadyHold.Reset()
}

func TestCollabOrderHoldDoesNotMigrateAnonymousByPosition(t *testing.T) {
	makeNodes := func(entries ...threadcore.CollabMemberMeta) []threadcore.CollabTreeNode {
		var p threadcore.CollabPlanner
		plan := p.Build(len(entries), "cur", func(i int) threadcore.CollabMemberMeta { return entries[i] })
		return slices.Clone(plan.Dispatched)
	}
	var hold threadcore.CollabOrderHold
	frame1 := makeNodes(
		threadcore.CollabMemberMeta{ID: "a", ParentID: "cur", Title: "Named A"},
		threadcore.CollabMemberMeta{ID: "", ParentID: "cur", Title: "Anon Old"},
		threadcore.CollabMemberMeta{ID: "b", ParentID: "cur", Title: "Named B"},
	)
	_ = hold.Apply(false, "cur", frame1)
	_ = hold.Apply(true, "cur", frame1)

	// Structural shift: "a" removed, new anonymous row occupies index 0 while "b" stays.
	frame2 := makeNodes(
		threadcore.CollabMemberMeta{ID: "", ParentID: "cur", Title: "Anon New"},
		threadcore.CollabMemberMeta{ID: "b", ParentID: "cur", Title: "Named B"},
	)
	out := hold.Apply(true, "cur", frame2)
	// Held named node "b" stays first; anonymous node never stole "a"'s or old anon's held slot.
	if len(out) != 2 || out[0].Entry.Meta.ID != "b" || !out[1].Entry.Key.IsAnon {
		t.Fatalf("anonymous row should append after held named rows, got %+v", out)
	}
}

func TestOverviewCollabIndexCyclesProjectionAndAncestors(t *testing.T) {
	items := []threadcore.OverviewCollabMeta{
		{ID: "", ParentID: "", Title: "Empty ID ignored"},
		{ID: "root", ParentID: "", Title: "Coordinator"},
		{ID: "root", ParentID: "", Title: "Duplicate Root ignored"},
		{ID: "w1", ParentID: "root", Title: "Worker Alpha"},
		{ID: "w2", ParentID: "w1", Title: "Nested Beta"},
		// Cycle between cycA and cycB.
		{ID: "cycA", ParentID: "cycB", Title: "Cycle A"},
		{ID: "cycB", ParentID: "cycA", Title: "Cycle B"},
	}
	metaAt := func(i int) threadcore.OverviewCollabMeta { return items[i] }
	idx := threadcore.BuildOverviewCollabIndex(len(items), metaAt)

	if len(idx.Children[""]) != 1 || idx.Children[""][0] != "root" {
		t.Fatalf("roots = %v, want [root]", idx.Children[""])
	}
	if idx.Descendants["root"] != 2 || idx.Descendants["w1"] != 1 || idx.Descendants["w2"] != 0 {
		t.Fatalf("unexpected descendants: %+v", idx.Descendants)
	}
	if vis := threadcore.CountVisibleOverviewCollabs(idx, func(id string) bool { return id == "root" }); vis != 2 {
		t.Fatalf("CountVisibleOverviewCollabs(root open) = %d, want 2", vis)
	}
	if vis := threadcore.CountVisibleOverviewCollabs(idx, func(id string) bool { return true }); vis != 3 {
		t.Fatalf("CountVisibleOverviewCollabs(all open) = %d, want 3", vis)
	}

	roots, proj := threadcore.ProjectOverviewCollab(idx, "beta", func(id string) string {
		if pos, ok := idx.IndexByID[id]; ok {
			return items[pos].Title
		}
		return ""
	})
	if !slices.Equal(roots, []string{"root"}) || !slices.Equal(proj["root"], []string{"w1"}) || !slices.Equal(proj["w1"], []string{"w2"}) {
		t.Fatalf("ProjectOverviewCollab mismatch: roots=%v proj=%+v", roots, proj)
	}

	anc := threadcore.OverviewCollabAncestors(len(items), metaAt, "w2")
	if !slices.Equal(anc, []string{"w1", "root"}) {
		t.Fatalf("OverviewCollabAncestors(w2) = %v", anc)
	}
	cycAnc := threadcore.OverviewCollabAncestors(len(items), metaAt, "cycA")
	if !slices.Equal(cycAnc, []string{"cycB"}) {
		t.Fatalf("OverviewCollabAncestors(cycA) = %v", cycAnc)
	}
	if pos := threadcore.FindOverviewCollaboratorIndex(len(items), metaAt, "Worker Alpha"); pos != 3 {
		t.Fatalf("FindOverviewCollaboratorIndex by title = %d, want 3", pos)
	}
	if pos := threadcore.FindOverviewCollaboratorIndex(len(items), metaAt, "w2"); pos != 4 {
		t.Fatalf("FindOverviewCollaboratorIndex by ID = %d, want 4", pos)
	}
	if pos := threadcore.FindOverviewCollaboratorIndex(len(items), metaAt, ""); pos != -1 {
		t.Fatalf("FindOverviewCollaboratorIndex empty = %d, want -1", pos)
	}
}
