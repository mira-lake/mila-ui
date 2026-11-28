package filedrag

import "testing"

func TestIsValidRequiresItems(t *testing.T) {
	for _, items := range [][]Entry{nil, {}} {
		p := Payload{Items: items, Valid: func() bool {
			t.Fatal("empty payload consulted its source")
			return true
		}}
		if p.IsValid() {
			t.Error("empty payload is valid")
		}
	}
}

func TestIsValidUsesLiveSource(t *testing.T) {
	p := Payload{Items: []Entry{{ID: "document"}}}
	if !p.IsValid() {
		t.Fatal("a populated payload without a guard should be valid")
	}
	authorized := true
	p.Valid = func() bool { return authorized }
	received := p
	for _, allowed := range []bool{true, false, true} {
		authorized = allowed
		if got := received.IsValid(); got != allowed {
			t.Errorf("IsValid() = %t after source authorization changed to %t", got, allowed)
		}
	}
}
