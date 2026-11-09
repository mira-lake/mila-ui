package mila

import "testing"

func TestCompressionACKAndFormalHandoff(t *testing.T) {
	s := CompressionState{Ref: CompressionRef{Session: "s", Round: "r", Operation: "one", Window: "w"}}
	r := s.BeginUpdate()
	v := CompressionSnapshot{Phase: CompressionWaiting, Acknowledged: true}
	if !s.Apply(r, v) || s.Snapshot.Phase == CompressionComplete {
		t.Fatal("ack completed")
	}
	r = s.BeginUpdate()
	wrong := r
	wrong.Ref.Window = "other"
	if s.Apply(wrong, CompressionSnapshot{}) {
		t.Fatal("wrong window")
	}
	if !s.Apply(r, CompressionSnapshot{Phase: CompressionComplete, Before: "0", After: "0"}) {
		t.Fatal("complete")
	}
	if s.Handoff(s.Ref, "formal", false) || s.FormalID != "" {
		t.Fatal("removed before original slot loaded")
	}
	if !s.Handoff(s.Ref, "formal", true) || s.Snapshot.Phase != CompressionComplete {
		t.Fatal("handoff")
	}
	r = s.BeginUpdate()
	s.Close()
	if s.Apply(r, v) {
		t.Fatal("closed accepted")
	}
}
