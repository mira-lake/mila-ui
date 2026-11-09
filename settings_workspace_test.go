package mila

import "testing"

func TestG12WorkspaceOriginalIdentity(t *testing.T) {
	s := WorkspaceSettingsState{Ref: PreferenceRef{Target: "repo", Window: "window1", Source: "source1"}}
	s.Location.Value = "/candidate"
	s.Baseline.Value = "local"
	tree := WorkspaceTree{ID: "same-name", Server: "server-a", Root: "/repo", Worktree: "/original", Ref: "main"}
	x, ok := s.Begin("clean", tree)
	if !ok {
		t.Fatal("cannot start")
	}
	s.Location.Value = "/new-draft"
	s.Trees = []WorkspaceTree{{ID: "other", Server: "server-b"}}
	if x.Tree != tree || x.Location != "/candidate" {
		t.Fatal("intent changed")
	}
	if _, ok = s.Begin("create", WorkspaceTree{}); ok {
		t.Fatal("busy resend")
	}
	bad := x
	bad.Token.Ref.Source = "other"
	if s.Receive(bad, Confirmed, "") {
		t.Fatal("wrong source accepted")
	}
	if !s.Receive(x, SaveUnknown, "lost") {
		t.Fatal("unknown rejected")
	}
	if _, ok = s.Begin("create", WorkspaceTree{}); ok {
		t.Fatal("unknown resend")
	}
	s.Close()
	if s.Receive(x, Confirmed, "") {
		t.Fatal("old window accepted")
	}
}
