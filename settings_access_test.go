package mila

import "testing"

func TestG12AccessNewDraftAndUnknown(t *testing.T) {
	s := AccessSettingsState{Ref: PreferenceRef{Target: "access", Window: "w", Source: "s"}, Known: true, Draft: AccessCredentials{Username: "synthetic", Password: SecretEdit{NewValue: "synthetic-only"}}}
	s.Login.Value = true
	x, ok := s.Begin()
	if !ok {
		t.Fatal("start")
	}
	s.Draft.Username = "new"
	s.Edit()
	if !s.Receive(x.Token, Confirmed, "ack", "applied", "unknown") {
		t.Fatal("receipt")
	}
	if s.State != Unsaved || s.Draft.Username != "new" || s.Draft.Password.NewValue == "" {
		t.Fatal("newer draft lost")
	}
	x, _ = s.Begin()
	if !s.Receive(x.Token, SaveUnknown, "lost", "unknown", "unknown") {
		t.Fatal("unknown")
	}
	s.Edit()
	if _, ok = s.Begin(); ok {
		t.Fatal("unknown resent")
	}
	bad := x.Token
	bad.Ref.Window = "old"
	if s.Receive(bad, Confirmed, "", "", "") {
		t.Fatal("old window")
	}
	if !s.Receive(x.Token, Confirmed, "ack", "applied", "unknown") || s.State != Unsaved {
		t.Fatal("reconcile new draft")
	}
	x, _ = s.Begin()
	s.Receive(x.Token, Confirmed, "ack", "applied", "unknown")
	if s.Draft.Password.Intent() != KeepSecret {
		t.Fatal("confirmed password kept in editor")
	}
	s.Draft.Password.Clear = true
	if _, ok = s.Begin(); ok {
		t.Fatal("remove enabled login password")
	}
	s.Close()
	if s.Receive(x.Token, Confirmed, "", "", "") {
		t.Fatal("closed receipt")
	}
}
