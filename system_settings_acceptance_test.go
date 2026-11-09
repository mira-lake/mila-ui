package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestCleanupNewRequestDoesNotRelabelOldResults(t *testing.T) {
	s := StorageSettingsState{Scope: StorageCleanupScope{Range: "已归档", Project: "old"}}
	x, _ := s.BeginCleanup()
	s.ReceiveCleanup(x.Token, Confirmed, "old progress", "old outcome", []LifecyclePart{{ID: "old", State: LifecycleSucceeded}})
	s.Scope.Project = "new"
	s.BeginCleanup()
	if s.Progress != "" || s.Outcome != "" || len(s.Parts) > 0 {
		t.Fatal("old results now labeled as new operation")
	}
	w := WorkspaceSettingsState{Detail: "old error", Result: SaveFailed}
	w.Begin("create", WorkspaceTree{})
	if w.Detail != "" {
		t.Fatal("new worktree request carries previous receipt")
	}
}
func TestAccessCredentialAndLoginWritesCannotOverlap(t *testing.T) {
	s := AccessSettingsState{Known: true, Configured: true, Draft: AccessCredentials{Username: "synthetic", Password: SecretEdit{Clear: true}}}
	s.Login.Known = true
	s.Login.StoredKnown = true
	x, ok := s.Begin()
	if !ok {
		t.Fatal("stable off cannot remove")
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			AccessSettings(c, &s, AccessSettingsOptions{PreferencePageOptions: PreferencePageOptions{Width: 600}})
		})
	}, 600, 1300)
	a, ok := tt.AccessByRole(ui.RoleSwitch, "启用登录")
	if !ok || !a.Disabled {
		t.Fatal("login can enable while password removal pending")
	}
	s.Receive(x.Token, Confirmed, "", "", "")
	s.Draft.Password = SecretEdit{}
	s.Configured = true
	s.Login.State = SaveUnknown
	if _, ok := s.Begin(); ok {
		t.Fatal("credential write overlapped unknown login write")
	}
}
func TestAccessPasswordRemovalWaitsForAuthoritativeOff(t *testing.T) {
	for _, known := range []bool{false, true} {
		s := AccessSettingsState{Known: true, Configured: true, Draft: AccessCredentials{Username: "synthetic", Password: SecretEdit{Clear: true}}}
		s.Login.Known = known
		s.Login.Stored = true
		s.Login.Value = false
		s.Login.State = SaveFailed
		if _, ok := s.Begin(); ok {
			t.Fatal("removal trusted unconfirmed login-off draft", known)
		}
	}
}
func TestDetectionCancelRemainsPendingAcrossUnknownProgress(t *testing.T) {
	s := AboutSettingsState{}
	x, _ := s.Begin()
	s.CancelPending = true
	s.Receive(x.Token, SaveUnknown, "unknown cancel", nil)
	s.Receive(x.Token, Saving, "still running", nil)
	if !s.CancelPending {
		t.Fatal("unknown cancel can be sent twice after progress")
	}
}

func TestSystemSettingsCloseRejectsOrdinaryPreferenceReceipts(t *testing.T) {
	w := WorkspaceSettingsState{}
	w.Location = PreferenceField[string]{Ref: PreferenceRef{Window: "w"}, ID: "location", Value: "draft"}
	x := w.Location.Begin("save")
	w.Close()
	if w.Location.Receive(x.PreferenceRequest, Confirmed, "", " ") {
		t.Fatal("closed workspace accepted preference receipt")
	}
	s := StorageSettingsState{}
	s.Retention = PreferenceField[string]{Ref: PreferenceRef{Window: "w"}, ID: "retention", Value: "draft"}
	x = s.Retention.Begin("save")
	s.Close()
	if s.Retention.Receive(x.PreferenceRequest, Confirmed, "", "") {
		t.Fatal("closed storage accepted preference receipt")
	}
	a := AccessSettingsState{}
	a.Login = PreferenceField[bool]{Ref: PreferenceRef{Window: "w"}, ID: "login"}
	y := a.Login.Begin("save")
	a.Close()
	if a.Login.Receive(y.PreferenceRequest, Confirmed, "", "") {
		t.Fatal("closed access accepted login receipt")
	}
}

func TestClosedPreferenceClearsSecretAndCannotRestart(t *testing.T) {
	f := PreferenceField[SecretEdit]{Ref: PreferenceRef{Window: "w"}, ID: "secret", Value: SecretEdit{NewValue: "synthetic-new"}}
	x := f.Begin("save")
	f.Close()
	if f.Value.NewValue != "" || f.pendingValue.NewValue != "" || f.secretEpoch == 0 {
		t.Fatal("closed field retained secret payload or editor identity")
	}
	f.Edit(SecretEdit{NewValue: "late"})
	if f.Value.NewValue != "" || f.Begin("save").Request != 0 || f.Receive(x.PreferenceRequest, Confirmed, "", "") {
		t.Fatal("closed field restarted")
	}
}
