package threadcore

import "testing"

func TestCollabScratchBuffersClearedOnDeactivateAndEmpty(t *testing.T) {
	members := []CollabMemberMeta{
		{ID: "cur", Title: "Current", Relation: CollabRelationCurrent, Tone: SessionToneRunning},
		{ID: "w1", ParentID: "cur", Title: "Worker Alpha", Summary: "heavy payload", Relation: CollabRelationChildSession, Subscription: CollabSubscriptionSubscribed, Tone: SessionToneRunning},
		{ID: "c1", ParentID: "w1", Title: "Sub Beta", Summary: "child payload", Relation: CollabRelationSubagent, Subscription: CollabSubscriptionSubscribed, Tone: SessionToneWaiting},
		{ID: "d1", ParentID: "cur", Title: "Done Gamma", Summary: "completed payload", Relation: CollabRelationChildSession, Completed: true, Tone: SessionToneIdle},
	}
	metaAt := func(i int) CollabMemberMeta { return members[i] }

	var planner CollabPlanner
	plan := planner.Build(len(members), "cur", metaAt)
	_, searching := planner.Filter(plan, "a")
	if !searching {
		t.Fatal("expected active search")
	}
	_, _ = planner.SplitDispatched(plan.Dispatched)

	// Capture backing arrays before clearing query and switching to empty plan.
	fCtxCap := planner.filteredContext[:cap(planner.filteredContext)]
	fDispCap := planner.filteredDispatched[:cap(planner.filteredDispatched)]
	fKidCap := planner.filteredChildren[:cap(planner.filteredChildren)]
	fCompCap := planner.filteredCompleted[:cap(planner.filteredCompleted)]
	sChildCap := planner.splitChildBuf[:cap(planner.splitChildBuf)]

	// Empty query clears retained filtered references while keeping capacities.
	_, searching = planner.Filter(plan, "")
	if searching || len(planner.filteredContext) != 0 || len(planner.filteredDispatched) != 0 || len(planner.filteredChildren) != 0 || len(planner.filteredCompleted) != 0 {
		t.Fatal("empty query did not reset filtered slices")
	}
	for i := range fCtxCap {
		if fCtxCap[i].Meta.Title != "" || fCtxCap[i].Meta.Summary != "" {
			t.Fatalf("filteredContext backing[%d] retained stale strings", i)
		}
	}
	for i := range fDispCap {
		if fDispCap[i].Entry.Meta.Title != "" || fDispCap[i].Children != nil {
			t.Fatalf("filteredDispatched backing[%d] retained stale node", i)
		}
	}
	for i := range fKidCap {
		if fKidCap[i].Entry.Meta.Title != "" {
			t.Fatalf("filteredChildren backing[%d] retained stale child", i)
		}
	}
	for i := range fCompCap {
		if fCompCap[i].Meta.Title != "" {
			t.Fatalf("filteredCompleted backing[%d] retained stale entry", i)
		}
	}

	// Empty plan clears split buffers.
	_ = planner.Build(0, "cur", metaAt)
	for i := range sChildCap {
		if sChildCap[i].Entry.Meta.Title != "" || sChildCap[i].Children != nil {
			t.Fatalf("splitChildBuf backing[%d] retained stale node after empty Build", i)
		}
	}

	// CollabOrderHold Release + ClearLast clear active and last-seen references.
	var hold CollabOrderHold
	plan = planner.Build(len(members), "cur", metaAt)
	_ = hold.Apply(false, "cur", plan.Dispatched)
	_ = hold.Apply(true, "cur", plan.Dispatched)
	rootOrderCap := hold.rootOrderBuf[:cap(hold.rootOrderBuf)]
	childOrderCap := hold.childOrderBuf[:cap(hold.childOrderBuf)]
	lastKeysCap := hold.lastRootKeys[:cap(hold.lastRootKeys)]

	hold.Release()
	if len(hold.rootOrderBuf) != 0 || len(hold.childOrderBuf) != 0 || len(hold.byKey) != 0 {
		t.Fatal("Release did not clear active order buffers/maps")
	}
	for i := range rootOrderCap {
		if rootOrderCap[i].Entry.Meta.Title != "" || rootOrderCap[i].Children != nil {
			t.Fatalf("rootOrderBuf backing[%d] retained stale node after Release", i)
		}
	}
	for i := range childOrderCap {
		if childOrderCap[i].Entry.Meta.Title != "" {
			t.Fatalf("childOrderBuf backing[%d] retained stale child after Release", i)
		}
	}
	hold.ClearLast()
	if len(hold.lastRootKeys) != 0 || len(hold.lastChildKeys) != 0 {
		t.Fatal("ClearLast did not reset last-order records")
	}
	for i := range lastKeysCap {
		if lastKeysCap[i].ID != "" {
			t.Fatalf("lastRootKeys backing[%d] retained stale ID %q", i, lastKeysCap[i].ID)
		}
	}
}
