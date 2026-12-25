package messagenav

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestEntryRowKeyIncludesEmptyID(t *testing.T) {
	var none entryRowKey
	if none == makeRowKey("") || fmt.Sprint(none) != "message-entry-none" {
		t.Fatal("missing selection must be distinct from an empty entry ID")
	}
	valid := regexp.MustCompile(`^message-entry-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool)
	for _, id := range []string{"", "private", strings.Repeat("{entry}\x00\n", 64)} {
		k := makeRowKey(id)
		got := fmt.Sprint(k)
		if k != makeRowKey(id) || !valid.MatchString(got) || seen[got] || got != fmt.Sprint(makeRowKey(id)) {
			t.Errorf("invalid, repeated or unstable entry key %q", got)
		}
		seen[got] = true
	}
}
