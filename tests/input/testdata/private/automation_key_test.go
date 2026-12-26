package input

import (
	"regexp"
	"strings"
	"testing"
)

func TestSegmentAutomationKeys(t *testing.T) {
	long := strings.Repeat("x", 512) + "\x00\r\n"
	items := []InputSegment{{}, {ID: "#0"}, {ID: "sample"}, {ID: long}, {ID: long + "x"}}
	a, b := prepareSegments(items), prepareSegments(items)
	safe := regexp.MustCompile("^input-segment-h-[0-9a-f]{16}-[0-9]+$")
	seen := make(map[string]bool)
	for i, got := range a.keys {
		entry := a.lookup(got)
		if got != b.keys[i] || entry == nil || entry.index != i || !safe.MatchString(got) || seen[got] {
			t.Errorf("unexpected segment key at %d: %q", i, got)
		}
		seen[got] = true
	}
}
