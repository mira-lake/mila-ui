package composer

import "github.com/mira-lake/mila-ui/internal/uikernel/composercore"

// A provider may drop or reorder equal IDs before Composer sees its results.
// The displayed choice and insertion token distinguish those rows. Identical
// choices use their relative order within the returned slice.
type queryChoice struct {
	id, label, token, category string
	trigger                    TriggerKind
	occurrence                 int
}

type queryCatalog struct {
	rows    map[queryChoice]composercore.ItemKey
	last    composercore.ItemOccurrences
	showing bool
}

// keys reconciles the current provider results with the previous snapshot.
// A unique host ID keeps its key across edits. Once it has peers, its slots
// are distinct until their rows and remembered variants both leave the catalog.
func (q *queryCatalog) keys(items []CompletionItem, variants, cycled map[composercore.ItemKey]string) []composercore.ItemKey {
	if len(items) == 0 && !q.showing {
		return nil
	}
	q.showing = len(items) > 0
	counts := make(map[string]int, len(items))
	for _, item := range items {
		counts[item.ID]++
	}
	if q.last == nil {
		q.last = make(composercore.ItemOccurrences)
	}
	next := make(map[queryChoice]composercore.ItemKey, len(items))
	seen := make(map[queryChoice]int)
	usedVariants := make(map[composercore.ItemKey]bool)
	keys := make([]composercore.ItemKey, len(items))
	for i, item := range items {
		row := queryChoice{id: item.ID, label: item.Label, token: item.ShortToken, category: item.Category, trigger: item.Trigger}
		if counts[item.ID] > 1 {
			n := seen[row]
			seen[row] = n + 1
			row.occurrence = n
		}
		key, found := q.rows[row]
		if !found {
			if counts[item.ID] == 1 && q.last[item.ID] == 1 {
				key = composercore.ItemKey{ID: item.ID, Occurrence: 1}
			} else {
				key = q.last.Next(item.ID)
			}
		}
		next[row], keys[i] = key, key
		if variants[key] != "" || cycled[key] != "" {
			usedVariants[key] = true
		}
	}
	for key := range cycled {
		if !usedVariants[key] {
			delete(cycled, key)
		}
	}
	for row, key := range q.rows {
		if variants[key] != "" && !usedVariants[key] {
			next[row] = key
			counts[key.ID]++
		}
	}
	for id := range q.last {
		if counts[id] == 0 {
			delete(q.last, id)
		}
	}
	if len(next) == 0 {
		*q = queryCatalog{}
	} else {
		q.rows = next
	}
	return keys
}
