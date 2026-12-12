package annotation

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestParagraphCollectionKeys(t *testing.T) {
	id := strings.Repeat("paragraph\x00\n", 128)
	keys := []fmt.Stringer{
		paraItem{id, 0}, paraItem{id, 1}, paraItem{"short", 0},
		diffRowKey{id, 0}, diffRowKey{id, 1}, diffRowKey{"short", 0},
	}
	valid := regexp.MustCompile(`^annotation-(paragraph|diff)-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool)
	for _, k := range keys {
		got := fmt.Sprint(k)
		if !valid.MatchString(got) || got != fmt.Sprint(k) || seen[got] {
			t.Errorf("invalid or repeated %T key %q", k, got)
		}
		seen[got] = true
	}
}
