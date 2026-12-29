package threadcore

import "testing"

func TestCompletedMemberPromotesSubscribedDescendants(t *testing.T) {
	const sub = CollabRelationSubagent
	members := []CollabMemberMeta{
		{ID: "root", ParentID: "current", Relation: CollabRelationChildSession},
		{ID: "worker", ParentID: "root", Relation: sub, Completed: true},
		{ID: "waiting", ParentID: "worker", Relation: sub, Tone: SessionToneWaiting},
		{ID: "done", ParentID: "worker", Relation: sub, Completed: true},
	}
	var planner CollabPlanner
	plan := planner.Build(len(members), "current", func(i int) CollabMemberMeta { return members[i] })
	if len(plan.Dispatched) != 1 {
		t.Fatalf("dispatched = %v", plan.Dispatched)
	}
	root := plan.Dispatched[0]
	if root.Alerts.Waiting.Count != 1 || len(root.Children) != 1 || root.Children[0].Entry.Meta.ID != "waiting" {
		t.Errorf("waiting descendant missing from root: %+v", root)
	}
	if len(plan.Completed) != 2 || plan.Completed[0].Meta.ID != "worker" || plan.Completed[1].Meta.ID != "done" {
		t.Errorf("completed = %v, want worker and done", plan.Completed)
	}
}
