package mila

import "testing"

func TestG13NativeResourceVersionsAndDisposal(t *testing.T) {
	op := ManagedOperation{Ref: ManagedRef{"mcp", "native", "w"}, Version: 8}
	if programWritable(&op, op.Ref, 7) {
		t.Fatal("old source writable")
	}
	if !programWritable(&op, op.Ref, 8) {
		t.Fatal("current source blocked")
	}
	r, _ := op.Begin("enable")
	op.Close()
	if op.Receive(r, Confirmed, 9, "") {
		t.Fatal("closed owner accepted reply")
	}
}
