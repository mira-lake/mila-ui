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

type stepIndex struct {
	index int
}

type stepSnapshot struct {
	items []StepItem
	keys  []string
	byKey map[string]stepIndex
}

func (s *stepSnapshot) entry(key string) stepEntry {
	if s == nil {
		return stepEntry{}
	}
	slot, ok := s.byKey[key]
	if !ok || slot.index < 0 || slot.index >= len(s.items) {
		return stepEntry{}
	}
	return stepEntry{item: s.items[slot.index], index: slot.index, total: len(s.items)}
}

func sameStepIDs(a, b []StepItem) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID {
			return false
		}
	}
	return true
}

func buildStepSnapshot(raw []StepItem) *stepSnapshot {
	items := slices.Clone(raw)
	n := len(items)
	if n == 0 {
		return &stepSnapshot{}
	}
	keys := make([]string, n)
	byKey := make(map[string]stepIndex, n)
	counts := make(keyutil.Occurrences, n)
	for i, it := range items {
		key := counts.Next(it.ID).Label("stepper-step-")
		keys[i] = key
		byKey[key] = stepIndex{index: i}
	}
	return &stepSnapshot{items: items, keys: keys, byKey: byKey}
}

func nextStepSnapshot(prev *stepSnapshot, raw []StepItem) *stepSnapshot {
	if prev != nil {
		if slices.Equal(prev.items, raw) {
			return prev
		}
		if sameStepIDs(prev.items, raw) {
			return &stepSnapshot{
				items: slices.Clone(raw),
				keys:  prev.keys,
				byKey: prev.byKey,
			}
		}
	}
	return buildStepSnapshot(raw)
}

func stepSnapshotsEqual(a, b *stepSnapshot) bool {
	return a == b || slices.Equal(a.items, b.items)
}

func sameStringSliceHeader(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}
	return &a[0] == &b[0] || slices.Equal(a, b)
}
