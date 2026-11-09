package mila

import "testing"

func TestManagedOperationOriginalIdentityAndSerialization(t *testing.T) {
	ref := ManagedRef{"same-id", "source-a", "window-a"}
	s := ManagedOperation{Ref: ref, Version: 5}
	s.Edited()
	r, ok := s.Begin("save")
	if !ok {
		t.Fatal("begin")
	}
	for _, op := range []string{"save", "reload", "delete", "favorite", "extract"} {
		if _, ok := s.Begin(op); ok {
			t.Fatalf("overlapped %s", op)
		}
	}
	for _, change := range []func(*ManagedRequest){func(r *ManagedRequest) { r.Ref.Source = "source-b" }, func(r *ManagedRequest) { r.Ref.Window = "window-b" }, func(r *ManagedRequest) { r.Version-- }, func(r *ManagedRequest) { r.Request++ }, func(r *ManagedRequest) { r.Ref.ID = "other" }} {
		wrong := r
		change(&wrong)
		if s.Receive(wrong, Confirmed, 6, "") {
			t.Fatal("accepted mismatched reply")
		}
	}
	if !s.Receive(r, SaveUnknown, 5, "unknown") {
		t.Fatal("unknown rejected")
	}
	if s.Pending() != r || !s.Busy() {
		t.Fatal("unknown lost original")
	}
	s.Edited()
	if _, ok := s.Begin("delete"); ok {
		t.Fatal("edit unlocked unknown")
	}
	if !s.Receive(r, Confirmed, 6, "") || s.State != Unsaved || s.Version != 6 {
		t.Fatal("old ACK marked newer draft saved")
	}
	if s.Receive(r, Confirmed, 6, "") {
		t.Fatal("replay accepted")
	}
	if s.CanLeave() {
		t.Fatal("dirty leave unprotected")
	}
	r, _ = s.Begin("save")
	s.Close()
	if s.Receive(r, Confirmed, 7, "") {
		t.Fatal("disposed reply")
	}
}
func TestManagedFailureAndExternalVersion(t *testing.T) {
	s := ManagedOperation{Ref: ManagedRef{"a", "b", "c"}, Version: 1}
	r, _ := s.Begin("save")
	if !s.Receive(r, SaveFailed, 0, "conflict") || s.State != SaveFailed || s.CanLeave() {
		t.Fatal("failure lost protection")
	}
	r, _ = s.Begin("reload")
	s.Version = 3
	if s.Receive(r, Confirmed, 4, "") {
		t.Fatal("external revision overwritten")
	}
}
