package searchresults

import (
	"fmt"
	"strings"
	"testing"
)

func TestAutomationKeysKeepSnapshotIdentityPrivate(t *testing.T) {
	doc := func(version string) *Document {
		return NewDocument("id\n"+strings.Repeat("a", 240), version, "private title", "/private/path", "private text")
	}
	a, b := doc("first"), doc("first")
	one, two := previewKey{a}, previewKey{b}
	if one == two || one.String() != two.String() || one.String() == (previewKey{doc("second")}).String() {
		t.Fatal("preview must keep object identity and present a stable version key")
	}
	result, err := NewResult("private\nmatch", a, Range{Start: 0, End: 7})
	if err != nil {
		t.Fatal(err)
	}
	first, next := result.hitKey(new(byte)), result.hitKey(new(byte))
	if first == next || first.String() != next.String() || first.String() == one.String() {
		t.Fatal("a repeated search reused a batch or changed the result label")
	}
	for _, k := range []fmt.Stringer{one, first, previewKey{}, hitKey{}} {
		s := fmt.Sprint(k)
		if len(s) == 0 || len(s) > 48 || strings.ContainsAny(s, "{}\x00\r\n") || strings.Contains(s, "private") || strings.Contains(s, "0x") {
			t.Errorf("unsafe automation key %q", s)
		}
	}
}
