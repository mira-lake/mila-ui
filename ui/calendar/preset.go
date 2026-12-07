package calendar

import (
	"hash/fnv"
	"strconv"
)

type presetOccurrences map[string]int

func safePresetID(raw string) string {
	clean := len(raw) <= 40 && raw != "editor"
	if clean {
		for i := 0; i < len(raw); i++ {
			if raw[i] < 0x20 || raw[i] == 0x7f {
				clean = false
				break
			}
		}
	}
	if clean {
		return raw
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(raw))
	return "id-" + strconv.FormatUint(h.Sum64(), 16)
}

// key identifies an anonymous slot by its absolute index and a named preset
// by its ID and occurrence among siblings. Each preset row starts a new count.
func (seen presetOccurrences) key(id string, index int) string {
	if id == "" {
		return "preset-idx-" + strconv.Itoa(index)
	}
	n := seen[id]
	seen[id] = n + 1
	base := safePresetID(id)
	if n == 0 {
		return "preset-" + base
	}
	return "preset-" + base + "-" + strconv.Itoa(n)
}
