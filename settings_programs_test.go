package mila

import "testing"

func TestG13ProgramOriginalRowGuard(t *testing.T) {
	op := &ManagedOperation{Ref: ManagedRef{"a", "source", "window"}, Version: 4}
	n := 0
	var sent ProgramIntent
	send := func(x ProgramIntent) { n++; sent = x }
	programSend(op, op.Ref, 3, "update", "", send)
	if n != 0 {
		t.Fatal("stale row wrote")
	}
	programSend(op, op.Ref, 4, "update", "", send)
	programSend(op, op.Ref, 4, "repair", "", send)
	if n != 1 {
		t.Fatal("busy request replaced")
	}
	wrong := sent.Request
	wrong.Ref.Window = "other"
	if op.Receive(wrong, Confirmed, 5, "") {
		t.Fatal("wrong window accepted")
	}
	if !op.Receive(sent.Request, SaveUnknown, 4, "") {
		t.Fatal("unknown rejected")
	}
	programSend(op, op.Ref, 4, "update", "", send)
	if n != 1 {
		t.Fatal("unknown resent")
	}
	op.Edited()
	if !op.Receive(sent.Request, Confirmed, 5, "") || op.State != Unsaved {
		t.Fatal("new draft marked saved")
	}
	if op.Receive(sent.Request, Confirmed, 6, "") {
		t.Fatal("duplicate accepted")
	}
}
