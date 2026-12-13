package checklist

import "strconv"

func itemKey(counts map[string]int, id string) string {
	n := counts[id]
	counts[id] = n + 1
	if id == "" || n > 0 {
		return id + "\x00" + strconv.Itoa(n)
	}
	return id
}
