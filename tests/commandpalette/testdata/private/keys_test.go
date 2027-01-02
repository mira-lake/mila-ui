package commandpalette

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestResultKeysSeparateHeadingsAndOptions(t *testing.T) {
	id := strings.Repeat("private\x00\n", 64)
	items := []Item{{ID: id, Group: "section"}, {ID: id, Group: "ignored"}, {ID: "other"}}
	rows := project(items, "", "", false).rows
	if len(rows) != 3 || rows[0] != (row{id: id, heading: "section"}) || rows[1] != (row{id: id}) {
		t.Fatal("expected one heading and the first option for each ID")
	}
	valid := regexp.MustCompile(`^palette-row-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool)
	for _, r := range append(rows, row{id: id, heading: "renamed"}) {
		got := fmt.Sprint(r)
		if !valid.MatchString(got) || seen[got] || got != fmt.Sprint(r) {
			t.Errorf("invalid, repeated or unstable result key %q", got)
		}
		seen[got] = true
	}
}

func TestScopeKeysUseStablePrefixedHashes(t *testing.T) {
	valid := regexp.MustCompile(`^palette-scope-h-[0-9a-f]{16}$`)
	ids := []string{"", "appearance", "actions", strings.Repeat("scope\x00\n", 32)}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		got := scopeKey(id)
		if !valid.MatchString(got) || got == "" || got == id || seen[got] || got != scopeKey(id) {
			t.Errorf("invalid, colliding, or unstable scope key for %q: %q", id, got)
		}
		seen[got] = true
	}
}
