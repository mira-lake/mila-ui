package mila

import "testing"

func TestG13SyncPartialResultsStayOnOriginal(t *testing.T) {
	a := ManagedOperation{Ref: ManagedRef{"a", "public", "w"}, Version: 1}
	b := ManagedOperation{Ref: ManagedRef{"b", "public", "w"}, Version: 1}
	ar, _ := a.Begin("sync")
	br, _ := b.Begin("sync")
	if !a.Receive(ar, Confirmed, 2, "") || !b.Receive(br, SaveUnknown, 1, "") {
		t.Fatal("partial rejected")
	}
	if b.Receive(ar, Confirmed, 2, "") || !b.Busy() || a.Busy() {
		t.Fatal("cross-source partial corrupt")
	}
	if _, ok := b.Begin("sync"); ok {
		t.Fatal("unknown resent")
	}
}
