package taginput

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestTagAutomationKeys(t *testing.T) {
	long := strings.Repeat("x", 512) + "\x00\r\n"
	values := []string{"", "sample", "sample", long, long + "x"}
	safe := regexp.MustCompile("^tag-input-h-[0-9a-f]{16}-[0-9]+$")
	seen := make(map[string]bool)
	for i := range values {
		key := tagAt(values, i)
		got := fmt.Sprint(key)
		if key.index(values) != i || got != fmt.Sprint(tagAt(values, i)) || !safe.MatchString(got) || seen[got] {
			t.Errorf("unexpected tag key at %d: %q", i, got)
		}
		seen[got] = true
	}
}
