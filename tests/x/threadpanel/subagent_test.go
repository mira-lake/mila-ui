package threadpanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestCompletedSubagentRetainsWaitingAlert(t *testing.T) {
	snapshot := func(done bool) *threadpanel.CollaborationData {
		const sub = session.CollabRelationSubagent
		const watch = session.CollabSubscriptionSubscribed
		return &threadpanel.CollaborationData{CurrentID: "cur", Members: []threadpanel.CollabMember{
			{ID: "R", Title: "Runner", ParentID: "cur", Relation: session.CollabRelationChildSession, Subscription: watch, Tone: session.Idle},
			{ID: "S", Title: "Worker", ParentID: "R", Relation: sub, Subscription: watch, Completed: done},
			{ID: "W", Title: "Approval", ParentID: "S", Relation: sub, Subscription: watch, Tone: session.Waiting},
			{ID: "D", Title: "Finished", ParentID: "S", Relation: sub, Subscription: watch, Completed: true},
		}}
	}
	data := ui.NewSignal(snapshot(false))
	var state threadpanel.CollaborationState
	h := testkit.New(t, func() {
		ui.OnCleanup(state.Reset)
		threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{})
	}, testkit.WithSize(380, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	check := func() bool {
		h.SettleFrames(3)
		h.MustAccessByRole(ui.RoleTreeItem, "Runner")
		_, ok := h.Find("A question or approval needs attention; execution may continue")
		return ok
	}
	if !check() {
		t.Fatal("missing initial alert")
	}
	data.Set(snapshot(true))
	if !check() {
		t.Error("runner lost its alert while a descendant still waits")
	}
}
