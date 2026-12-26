package calendar

import (
	"strconv"

	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
)

type presetOccurrences map[string]int

// key identifies an anonymous slot by its absolute index and a named preset
// by its occurrence and encoded ID among siblings using strictly disjoint
// prefixes so anonymous, named, repeated, and hashed encoding categories never
// cross-collide.
func (seen presetOccurrences) key(id string, index int) string {
	if id == "" {
		return "preset-anon-" + strconv.Itoa(index)
	}
	n := seen[id]
	seen[id] = n + 1
	return keyutil.SafeKeyMax("preset-id-"+strconv.Itoa(n)+"-", id, 40)
}
