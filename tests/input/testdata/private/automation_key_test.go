package input

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestSegmentAutomationKeys(t *testing.T) {
	long := strings.Repeat("x", 512) + "\x00\r\n"
	items := []InputSegment{{}, {ID: "#0"}, {ID: "sample"}, {ID: long}, {ID: long + "x"}}
	a, b := prepareSegments(items, 1), prepareSegments(items, 2)
	safe := regexp.MustCompile("^input-segment-h-[0-9a-f]{16}-[0-9]+$")
	seen := make(map[string]bool)
	for i, key := range a.keys {
		got := fmt.Sprint(key)
		if key != b.keys[i] || got != fmt.Sprint(b.keys[i]) || !safe.MatchString(got) || seen[got] {
			t.Errorf("unexpected segment key at %d: %q", i, got)
		}
		seen[got] = true
	}
}
