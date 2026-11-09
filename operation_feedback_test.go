package mila

import "testing"

func TestOperationClearSnapshotPartialAndSourceIsolation(t *testing.T) {
	ref := OperationRef{Program: "p", Session: "a", Window: "w", Source: "s", Version: "1"}
	a, b := ref, ref
	a.Operation = "a"
	b.Operation = "b"
	s := OperationFeedbackState{Ref: ref, ClearTotal: -1}
	r := s.Begin("read")
	s.Apply(r, []OperationFeedback{{Ref: a, State: "unknown", Local: true}, {Ref: b, State: "failed", Local: true, FormalTakenOver: true}, {Ref: ref, State: "complete"}}, "")
	if len(s.Rows) != 1 {
		t.Fatal("normal or formal duplicate retained")
	}
	if _, ok := s.StartClear(); ok {
		t.Fatal("unknown count cleared")
	}
	s.ClearComplete = true
	s.ClearTotal = 2
	s.ClearCandidates = []OperationRef{a, b}
	sent, ok := s.StartClear()
	if !ok {
		t.Fatal("valid batch rejected")
	}
	sent.Targets[0].Operation = "mutation"
	if s.batch.Targets[0] != a {
		t.Fatal("batch aliases caller")
	}
	sent.Targets[0] = a
	if _, ok := s.StartClear(); ok {
		t.Fatal("overlap allowed")
	}
	if !s.FinishClear(sent, []OperationRef{a}, "partial") {
		t.Fatal("partial result rejected")
	}
	if s.ClearTotal != 1 || s.ClearCandidates[0] != b || s.ClearError != "partial" {
		t.Fatal("partial discarded remainder")
	}
	sent, _ = s.StartClear()
	s.Close()
	if s.FinishClear(sent, []OperationRef{b}, "") {
		t.Fatal("closed batch accepted")
	}
}
