package annotation

import (
	"regexp"
	"strings"
	"testing"
)

func TestParagraphCollectionKeys(t *testing.T) {
	id := strings.Repeat("paragraph\x00\n", 128)
	ids := []string{id, id, "short"}
	lookup := func(i int) string { return ids[i] }
	valid := regexp.MustCompile(`^annotation-(paragraph|diff)-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool)
	for _, prefix := range []string{"annotation-paragraph-", "annotation-diff-"} {
		rows := indexParagraphs(len(ids), prefix, lookup)
		repeat := indexParagraphs(len(ids), prefix, lookup)
		if len(rows.keys) != len(ids) || len(rows.positions) != len(ids) {
			t.Fatalf("wrong number of %s keys or positions", prefix)
		}
		for i, key := range rows.keys {
			pos, ok := rows.positions[key]
			if !valid.MatchString(key) || key != repeat.keys[i] || seen[key] || !ok || pos != i {
				t.Errorf("invalid or repeated key %q at position %d", key, i)
			}
			seen[key] = true
		}
	}
}
