package diffviewer

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func TestFindFirstRegexMatchAllocations(t *testing.T) {
	s := editor.NewBuffer(strings.Repeat("a", 100000)).Snapshot()
	var m findMatcher
	if !m.prepare("a", true, true) {
		t.Fatal("query rejected")
	}
	allocs := testing.AllocsPerRun(3, func() {
		if n, at := m.scan(&s, 0, s.Len(), 1); n != 1 || at != 0 {
			t.Fatalf("first match: %d at %d", n, at)
		}
	})
	if allocs > 50 {
		t.Errorf("collecting extra matches: %g allocations", allocs)
	}
}
