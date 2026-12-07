package calendar

import (
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"
)

type presetOccurrences map[string]int

func encodePresetID(raw string) string {
	clean := len(raw) > 0 && len(raw) <= 40 && !strings.ContainsAny(raw, "\x00\r\n{}")
	if clean {
		for i := 0; i < len(raw); i++ {
			if raw[i] < 0x20 || raw[i] == 0x7f {
				clean = false
				break
			}
		}
	}
	if clean {
		return "k-" + raw
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(raw))
	return fmt.Sprintf("h-%016x", h.Sum64())
}

// key identifies an anonymous slot by its absolute index and a named preset
// by its occurrence and encoded ID among siblings using strictly disjoint
// prefixes so anonymous, named, repeated, and hashed keys never collide.
func (seen presetOccurrences) key(id string, index int) string {
	if id == "" {
		return "preset-anon-" + strconv.Itoa(index)
	}
	n := seen[id]
	seen[id] = n + 1
	return "preset-id-" + strconv.Itoa(n) + "-" + encodePresetID(id)
}
