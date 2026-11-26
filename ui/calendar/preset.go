package calendar

type presetOccurrences map[string]int

type repeatedPreset struct {
	id         string
	occurrence int
}

// key identifies an anonymous slot by its absolute index and a named preset
// by its ID and occurrence among siblings. Each preset row starts a new count.
func (seen presetOccurrences) key(id string, index int) any {
	if id == "" {
		return index
	}
	n := seen[id]
	seen[id] = n + 1
	if n == 0 {
		return id
	}
	return repeatedPreset{id: id, occurrence: n}
}
