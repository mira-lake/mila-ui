package mila

import "testing"

func TestG12DetectionScopeAndReports(t *testing.T) {
	s := AboutSettingsState{Ref: PreferenceRef{Target: "program", Window: "w", Source: "s"}, Draft: DetectionDraft{Agent: "a", Environment: "node", Scope: "level1"}}
	x, ok := s.Begin()
	if !ok {
		t.Fatal("start")
	}
	s.Draft.Scope = "level2"
	if x.Draft.Scope != "level1" || len(s.Reports) != 0 {
		t.Fatal("start became pass")
	}
	if _, ok = s.Begin(); ok {
		t.Fatal("busy resend")
	}
	bad := x.Token
	bad.Ref.Source = "other"
	if s.Receive(bad, Confirmed, "", nil) {
		t.Fatal("source")
	}
	if !s.Receive(x.Token, SaveUnknown, "lost", nil) {
		t.Fatal("unknown")
	}
	if _, ok = s.Begin(); ok {
		t.Fatal("unknown resend")
	}
	report := DetectionReport{ID: "run1", Scope: "level1", Status: "cancelled", Items: []DetectionItem{{ID: "basic", State: "unverified"}}}
	if !s.Receive(x.Token, Confirmed, "cancelled and cleaned", &report) {
		t.Fatal("cancel report")
	}
	report.Items[0].State = "passed"
	if s.Reports[0].Items[0].State != "unverified" {
		t.Fatal("aliased report")
	}
	y, _ := s.Begin()
	s.Close()
	if s.Receive(y.Token, Confirmed, "", nil) {
		t.Fatal("closed window")
	}
}

func TestG12DetectionBlockedCapabilityDoesNotStart(t *testing.T) {
	s := AboutSettingsState{StartBlocked: "actual host capability unavailable"}
	if _, ok := s.Begin(); ok {
		t.Fatal("disabled detection started")
	}
	if s.Pending.Token.Request != 0 || len(s.Reports) != 0 {
		t.Fatal("disabled capability fabricated evidence")
	}
}
