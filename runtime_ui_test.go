package mila

import "testing"

func TestRuntimeSampleRetentionAndIdentity(t *testing.T) {
	s := RuntimeState{Ref: RuntimeRef{Program: "p", Window: "w", Source: "src", Version: "1"}}
	task := RuntimeTask{Ref: TaskRef{Task: "t", Input: "i", Window: "w"}, Session: "a"}
	first := s.Begin("1")
	rows := []RuntimeResource{{ID: "unknown", Tasks: []RuntimeTask{task}}, {ID: "zero", PSSKnown: true}}
	if !s.Apply(first, rows, "old", "") {
		t.Fatal("sample rejected")
	}
	sorted := runtimeSorted(s.Rows, false)
	if sorted[0].ID != "zero" || len(sorted[1].Tasks) != 1 {
		t.Fatal("unknown metrics lost ownership or zero")
	}
	old := s.Begin("2")
	now := s.Begin("3")
	if s.Apply(old, nil, "wrong", "") {
		t.Fatal("stale accepted")
	}
	s.Apply(now, nil, "new", "failed")
	if len(s.Rows) != 2 || s.SampledAt != "old" || s.Error == "" {
		t.Fatal("failure cleared valid sample")
	}
	r := s.Begin("4")
	s.Close()
	if s.Apply(r, nil, "closed", "") {
		t.Fatal("closed accepted")
	}
	r = s.Begin("5")
	s.Apply(r, nil, "empty", "")
	if len(s.Rows) != 0 || s.SampledAt != "empty" {
		t.Fatal("successful empty ignored")
	}
}
