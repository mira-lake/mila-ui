package sidebarcore

import "testing"

func TestProjectStatus(t *testing.T) {
	for _, tc := range []struct {
		session SessionMeta
		want    SessionTone
	}{
		{SessionMeta{Tone: ToneRunning, Unread: true}, ToneRunning},
		{SessionMeta{Tone: ToneInterrupting}, ToneRunning},
		{SessionMeta{Tone: ToneAgents}, ToneRunning},
		{SessionMeta{Tone: ToneIdle, ActiveWorkers: 1}, ToneRunning},
		{SessionMeta{Tone: ToneError, ActiveWorkers: 1}, ToneWaiting},
		{SessionMeta{Tone: ToneWaiting}, ToneWaiting},
		{SessionMeta{Tone: ToneHibernated}, ""},
		{SessionMeta{Tone: "offline"}, ""},
		{SessionMeta{Tone: "unknown"}, ""},
		{SessionMeta{Tone: ToneHibernated, Unread: true}, ToneUnread},
		{SessionMeta{Tone: ToneError, Unread: true, Exiting: true}, ""},
	} {
		var status ProjectStatus
		status.Add(tc.session)
		if status.Tone != tc.want || status.Unread != (!tc.session.Exiting && tc.session.Unread) {
			t.Errorf("session %+v: got %+v, want tone %q", tc.session, status, tc.want)
		}
	}
	for _, order := range [][]SessionTone{{ToneWaiting, ToneRunning, ToneUnread}, {ToneUnread, ToneRunning, ToneWaiting}} {
		var status ProjectStatus
		for _, tone := range order {
			status.Add(SessionMeta{Tone: tone})
		}
		if status.Tone != ToneWaiting || !status.Unread {
			t.Errorf("order %v: got %+v", order, status)
		}
	}
}

func TestProjectSummaryHierarchyAndEarlyExit(t *testing.T) {
	tree := &countedSessionTree{testTree: testTree{
		{sessions: []testSession{{tone: ToneError}}, worktrees: []testWorktree{
			{sessions: []testSession{{tone: ToneRunning}}},
			{sessions: []testSession{{tone: ToneUnread}, {tone: ToneIdle}}},
		}},
		{sessions: []testSession{{tone: ToneIdle}, {tone: ""}}},
	}}
	if got := ProjectSummary(tree, 0); got.Tone != ToneRunning || !got.Unread || tree.reads != 3 {
		t.Fatalf("worktrees: %+v, reads=%d", got, tree.reads)
	}
	tree.testTree[0].worktrees[0].sessions[0].tone = ToneWaiting
	tree.reads = 0
	if got := ProjectSummary(tree, 0); got.Tone != ToneWaiting || !got.Unread || tree.reads != 2 {
		t.Fatalf("waiting with unread: %+v, reads=%d", got, tree.reads)
	}
	if got := ProjectSummary(tree, 1); got != (ProjectStatus{}) {
		t.Fatalf("resting sessions: %+v", got)
	}
}
