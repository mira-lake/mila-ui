package mila

import "testing"

func TestInboxEligibilityAndOriginalReads(t *testing.T) {
	s := InboxState{Ref: InboxRef{Program: "p", Window: "w", Source: "s", Version: "1"}}
	n := Notification{ID: "a", Kind: "failed", Body: "original", Exits: []NotificationExit{{ID: "ok", State: "success"}, {ID: "bad", State: "failed"}, {ID: "unknown", State: "unknown"}}}
	r := s.BeginList("1")
	s.ApplyList(r, []Notification{{ID: "normal", Kind: "complete"}, n}, -1, "")
	if len(s.Rows) != 1 {
		t.Fatal("normal persisted")
	}
	old := s.BeginDetail("a", "old")
	fresh := s.BeginDetail("a", "new")
	if s.ApplyDetail(old, n, "") {
		t.Fatal("stale detail")
	}
	if !s.ApplyDetail(fresh, n, "") {
		t.Fatal("current detail rejected")
	}
	r = s.BeginDetail("a", "fail")
	s.ApplyDetail(r, Notification{ID: "a"}, "read failed")
	if s.Details["a"].Body != "original" {
		t.Fatal("failed read lost original")
	}
	r = s.BeginDetail("a", "close")
	s.Close()
	if s.ApplyDetail(r, n, "") {
		t.Fatal("closed read accepted")
	}
}
