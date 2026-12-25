package speechbubble

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestInlineTagKeysHideTextAndKeepOccurrences(t *testing.T) {
	text := "ab ab ab ab ab ab cd"
	id := strings.Repeat("private\x00\n", 64)
	tags := []InlineTag{
		{Start: 0, End: 2, ID: id},
		{Start: 3, End: 5, ID: id},
		{Start: 6, End: 8},
		{Start: 9, End: 11},
		{Start: 12, End: 14, Label: "private"},
		{Start: 15, End: 17, Kind: TagSkill},
		{Start: 18, End: 20, Label: "ab"},
	}
	m := message{Options: Options{InlineTags: tags}, text: ui.NewSignal(text)}
	p := m.paragraph()
	if len(p.runs) != 7 || p.keys[1] != (inlineTagKey{explicit: true, id: id, occurrence: 1}).String() || p.keys[3] != (inlineTagKey{raw: "ab", display: "ab", occurrence: 1}).String() {
		t.Fatal("explicit and anonymous duplicates must retain separate occurrences")
	}
	valid := regexp.MustCompile(`^inline-tag-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool)
	for _, k := range p.keys {
		got := fmt.Sprint(k)
		if !valid.MatchString(got) || seen[got] || got != fmt.Sprint(k) {
			t.Errorf("invalid, repeated or unstable inline tag key %q", got)
		}
		seen[got] = true
	}
}
