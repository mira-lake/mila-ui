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
