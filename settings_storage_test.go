package mila

import "testing"

func TestG12StorageFrozenScopeAndObservations(t *testing.T) {
	s := StorageSettingsState{Ref: PreferenceRef{Target: "store", Window: "window", Source: "source"}, Scope: StorageCleanupScope{Range: "已归档", Project: "project-a", Sessions: []string{"a", "b"}}}
	s.Retention.Value = "仅保留对话"
	x, ok := s.BeginCleanup()
	if !ok {
		t.Fatal("start")
	}
	s.Scope.Project = "project-b"
	s.Scope.Sessions[0] = "c"
	s.Retention.Value = "清空会话内容"
	if x.Scope.Project != "project-a" || x.Scope.Sessions[0] != "a" || x.Scope.Retention != "仅保留对话" {
		t.Fatal("scope expanded")
	}
	if _, ok = s.BeginCleanup(); ok {
		t.Fatal("busy resend")
	}
	if !s.ReceiveCleanup(x.Token, SaveUnknown, "waiting", "", nil) {
		t.Fatal("unknown")
	}
	if _, ok = s.BeginCleanup(); ok {
		t.Fatal("unknown resend")
	}
	bad := x.Token
	bad.Ref.Source = "other"
	if s.ReceiveCleanup(bad, Confirmed, "", "", nil) {
		t.Fatal("wrong source")
	}
	if !s.ReceiveCleanup(x.Token, SaveFailed, "2 targets, 1 incomplete", "remaining", []LifecyclePart{{ID: "center", State: LifecycleSucceeded}, {ID: "node", State: LifecycleFailed}}) || len(s.Parts) != 2 {
		t.Fatal("partial lost")
	}
	r1 := s.BeginRead()
	r2 := s.BeginRead()
	if s.ApplyRead(r1, nil, "old", "") {
		t.Fatal("old read")
	}
	if !s.ApplyRead(r2, []StorageEndpoint{{ID: "center", Database: "0 bytes"}}, "observed", "") {
		t.Fatal("read")
	}
	r3 := s.BeginRead()
	s.ApplyRead(r3, nil, "bad time", "offline")
	if s.ObservedAt != "observed" || len(s.Endpoints) != 1 {
		t.Fatal("failure erased old observation")
	}
	s.Close()
	if s.ReceiveCleanup(x.Token, Confirmed, "", "", nil) {
		t.Fatal("closed window")
	}
}
func TestG12DeletedScopeDoesNotCarryArchiveSelection(t *testing.T) {
	s := StorageSettingsState{Scope: StorageCleanupScope{Range: "已删除会话及残留", Project: "hidden", Sessions: []string{"hidden"}}}
	x, _ := s.BeginCleanup()
	if x.Scope.Project != "" || len(x.Scope.Sessions) != 0 {
		t.Fatal("hidden archive filter leaked into deleted range")
	}
}

func TestG12StorageEmptyObservationIsNotFailedOrUnknown(t *testing.T) {
	s := StorageSettingsState{Ref: PreferenceRef{Target: "empty", Window: "w", Source: "s"}, Endpoints: []StorageEndpoint{{ID: "old", Database: "未知"}}, ObservedAt: "old"}
	r := s.BeginRead()
	if !s.ApplyRead(r, nil, "new", "") || len(s.Endpoints) != 0 || s.ObservedAt != "new" {
		t.Fatal("real empty observation was not adopted")
	}
	s.Close()
	if s.Observe(s.Ref, []StorageEndpoint{{ID: "late"}}, "late", "") {
		t.Fatal("disposed state accepted observation")
	}
}
