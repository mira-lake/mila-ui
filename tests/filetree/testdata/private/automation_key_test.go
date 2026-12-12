package filetree

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestHoverAutomationKey(t *testing.T) {
	item := Item{ID: "file", Ref: FileRef{Path: "\x00\n" + strings.Repeat("dir/", 1024)}}
	other := item
	other.Ref.Session = "other"
	valid := regexp.MustCompile(`^filetree-hover-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool)
	for i, row := range []hoverCandidate{
		{}, {key: item}, {key: other}, {key: Item{ID: item.ID}}, {key: Item{Ref: item.Ref}},
		{key: item, ver: 1}, {key: item, gen: 1}, {key: item, guardVer: 1},
	} {
		got := fmt.Sprint(row)
		if !valid.MatchString(got) || seen[got] || got != fmt.Sprint(row) {
			t.Errorf("candidate %d has an unsafe, repeated or unstable automation key", i)
		}
		seen[got] = true
	}
}
