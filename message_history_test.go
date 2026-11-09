package mila

import "testing"

func TestHistoryReadActionsNotLayoutAndLateSelection(t *testing.T) {
	s := NewMessageHistory(MessageFlowRef{Session: "s", Window: "w", Source: "saved", Version: "1"}, false)
	s.Window = HistoryWindow{Before: "b", After: "a", EndLoaded: true}
	s.Anchor = HistoryAnchor{"old", -9}
	r, ok := s.Read(-1, true, false, s.Anchor)
	if !ok || r.Cursor != "b" || r.LimitRounds != 0 {
		t.Fatal(r)
	}
	if _, ok := s.Read(-1, true, false, s.Anchor); ok {
		t.Fatal("duplicate")
	}
	old := s.Window
	s.Accept(r, HistoryResult{}, "failure")
	if s.Window != old || s.Anchor.ID != "old" {
		t.Fatal("failed read moved")
	}
	r, _ = s.Read(1, true, true, s.Anchor)
	if s.Following {
		t.Fatal("page end not latest")
	}
	s.Accept(r, HistoryResult{Window: old, ResultAnchor: s.Anchor}, "")
	latest, _ := s.Latest()
	s.Read(-1, false, false, s.Anchor)
	if s.Accept(latest, HistoryResult{Window: HistoryWindow{Latest: true}}, "") {
		t.Fatal("late latest")
	}
	loc, _ := s.Locate("far-1")
	next, _ := s.Locate("far-2")
	if loc.LimitRounds != 3 || s.Accept(loc, HistoryResult{}, "") || !s.Accept(next, HistoryResult{Window: old, ResultAnchor: s.Anchor}, "") {
		t.Fatal("last selection")
	}
}
func TestHistoryLatestThreeMoreThanFiftyWithoutNewOutput(t *testing.T) {
	s := NewMessageHistory(MessageFlowRef{Session: "s", Window: "w"}, true)
	s.SetProcessCursors([]string{"r0", "r1", "r2", "r3"}, []string{"skip", "p1", "p2", "p3"})
	seen := 0
	for {
		r, ok := s.NextProcessRead()
		if !ok {
			break
		}
		if r.Round == "r0" {
			t.Fatal("outside latest three")
		}
		if _, ok := s.NextProcessRead(); ok {
			t.Fatal("duplicate process read")
		}
		seen++
		next := ""
		if r.Round == "r1" && seen < 60 {
			next = "original-token"
		}
		if !s.AcceptProcess(r, next, "") {
			t.Fatal("receipt rejected")
		}
	}
	if seen != 62 {
		t.Fatalf("read %d", seen)
	}
	s.SetProcessCursors([]string{"r3"}, []string{"last"})
	r, _ := s.NextProcessRead()
	s.Pause()
	if s.AcceptProcess(r, "", "") {
		t.Fatal("late process accepted")
	}
}
func TestHistoryVisibleIntentAndDirectLatest(t *testing.T) {
	s := NewMessageHistory(MessageFlowRef{Session: "s"}, false)
	calls := 0
	emit := func(MessageFlowRef, string) { calls++ }
	s.VisibleLatest("reply", true, emit)
	if calls != 0 {
		t.Fatal("cache read")
	}
	s.Window = HistoryWindow{Latest: true, EndLoaded: true}
	s.VisibleLatest("reply", false, emit)
	s.VisibleLatest("reply", true, emit)
	if calls != 1 {
		t.Fatal("intent")
	}
	if _, ok := s.Latest(); ok || !s.Following {
		t.Fatal("prepared latest navigated")
	}
	s.Read(-1, false, false, HistoryAnchor{})
	s.Read(1, false, true, HistoryAnchor{})
	if !s.Following {
		t.Fatal("true end no follow")
	}
}
func TestHistoryPausedAnchorAdjustment(t *testing.T) {
	s := NewMessageHistory(MessageFlowRef{}, false)
	s.Scroll.Y = 100
	s.Anchor = HistoryAnchor{"first-visible", -8}
	if s.RestoreAnchor("other", 100) || s.Scroll.Y != 100 {
		t.Fatal("wrong row moved")
	}
	if !s.RestoreAnchor("first-visible", 42) || s.Scroll.Y != 150 || s.Following {
		t.Fatal("prepend offset")
	}
	s.Following = true
	if s.RestoreAnchor("first-visible", 90) {
		t.Fatal("following anchor override")
	}
}
func TestHistoryDirectLatestRejectsInFlightAdjacent(t *testing.T) {
	s := NewMessageHistory(MessageFlowRef{Session: "s", Window: "w"}, false)
	s.Window = HistoryWindow{Before: "previous", Latest: true, EndLoaded: true}
	old, _ := s.Read(-1, true, false, HistoryAnchor{ID: "visible"})
	if _, request := s.Latest(); request {
		t.Fatal("redundant latest request")
	}
	if s.Accept(old, HistoryResult{Window: HistoryWindow{}}, "") {
		t.Fatal("old adjacency took over direct latest")
	}
}
