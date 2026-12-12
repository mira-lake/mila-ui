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
