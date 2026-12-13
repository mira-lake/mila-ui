package stepper

import (
	"slices"

	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
)

type stepEntry struct {
	item  StepItem
	index int
	total int
}

type stepSnapshot struct {
	items []StepItem
	keys  []string
	byKey map[string]stepEntry
}

func buildStepSnapshot(raw []StepItem) *stepSnapshot {
	items := slices.Clone(raw)
	n := len(items)
	if n == 0 {
		return &stepSnapshot{}
	}
	keys := make([]string, n)
	byKey := make(map[string]stepEntry, n)
	counts := make(keyutil.Occurrences, n)
	for i, it := range items {
		key := counts.Next(it.ID).Label("stepper-step-")
		keys[i] = key
		byKey[key] = stepEntry{item: it, index: i, total: n}
	}
	return &stepSnapshot{items: items, keys: keys, byKey: byKey}
}

func stepSnapshotsEqual(a, b *stepSnapshot) bool {
	return slices.Equal(a.items, b.items)
}
