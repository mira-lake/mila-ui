package mila

import "testing"

func TestUsageOriginalScopeAndFailure(t *testing.T) {
	ref := UsageRef{Program: "p", Server: "s", Session: "a", Window: "w", Source: "local", Version: "1", Timezone: "UTC", Period: "year"}
	s := UsageState{}
	r := s.Begin(ref)
	input := UsageSnapshot{Scope: "original", Sampled: "old", Summary: []ValueOptions{{Known: true, Value: "900719925474099312345"}}}
	if !s.Apply(r, input, "") {
		t.Fatal("initial rejected")
	}
	input.Summary[0].Value = "mutated"
	r = s.Begin(ref)
	if !s.Apply(r, UsageSnapshot{}, "offline") || s.Snapshot.Summary[0].Value != "900719925474099312345" || s.Snapshot.Sampled != "old" {
		t.Fatal("failure lost exact old data")
	}
	old := s.Begin(ref)
	ref.Version = "2"
	now := s.Begin(ref)
	if s.Loaded || s.Apply(old, input, "") {
		t.Fatal("old version leaked")
	}
	if !s.Apply(now, UsageSnapshot{}, "") || !s.Loaded || len(s.Snapshot.Summary) != 0 {
		t.Fatal("empty is unknown")
	}
	r = s.Begin(ref)
	s.Close()
	if s.Apply(r, input, "") {
		t.Fatal("closed accepted")
	}
	for _, change := range []func(*UsageRef){func(r *UsageRef) { r.Window = "other" }, func(r *UsageRef) { r.Session = "b" }, func(r *UsageRef) { r.Source = "official" }, func(r *UsageRef) { r.Query = "filter" }, func(r *UsageRef) { r.Timezone = "Asia/Shanghai" }} {
		r = s.Begin(ref)
		next := ref
		change(&next)
		s.Begin(next)
		if s.Apply(r, input, "") {
			t.Fatal("identity leak")
		}
	}
}
