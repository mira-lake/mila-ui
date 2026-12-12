package checklist

import "strconv"

func uniqueItemKeys[T any](items []T, idOf func(T) string) ([]string, map[string]T) {
	if len(items) == 0 {
		return nil, nil
	}
	keys := make([]string, len(items))
	byKey := make(map[string]T, len(items))
	counts := make(map[string]int, len(items))
	for i, it := range items {
		id := idOf(it)
		n := counts[id]
		counts[id] = n + 1
		key := id
		if key == "" || n > 0 {
			key = id + "\x00" + strconv.Itoa(n)
		}
		keys[i] = key
		byKey[key] = it
	}
	return keys, byKey
}
