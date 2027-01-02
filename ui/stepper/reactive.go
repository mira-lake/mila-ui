package stepper

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/ui/status"
)

type stepEntry struct {
	item     StepItem
	index    int
	total    int
	previous status.State
}

// A row keeps its own copy of the entry and subscribes to changes by version.
type stepBinding struct {
	key     string
	value   stepEntry
	version *ui.Memo[uint64]
}

func (b *stepBinding) get() stepEntry {
	b.version.Get()
	return b.value
}

func (b *stepBinding) peek() stepEntry {
	b.version.Peek()
	return b.value
}

type stepSnapshot struct {
	items []StepItem
	keys  []string
	byKey map[string]int
}

func (s *stepSnapshot) entry(key string) stepEntry {
	if s == nil {
		return stepEntry{}
	}
	slot, ok := s.byKey[key]
	if !ok || slot < 0 || slot >= len(s.items) {
		return stepEntry{}
	}
	entry := stepEntry{item: s.items[slot], index: slot, total: len(s.items)}
	if slot > 0 {
		entry.previous = s.items[slot-1].State
	}
	return entry
}

func buildStepSnapshot(raw []StepItem) *stepSnapshot {
	items := slices.Clone(raw)
	n := len(items)
	if n == 0 {
		return &stepSnapshot{}
	}
	keys := make([]string, n)
	byKey := make(map[string]int, n)
	counts := make(keyutil.Occurrences, n)
	for i, it := range items {
		key := counts.Next(it.ID).Label("stepper-step-")
		keys[i] = key
		byKey[key] = i
	}
	return &stepSnapshot{items: items, keys: keys, byKey: byKey}
}

func nextStepSnapshot(prev *stepSnapshot, raw []StepItem) *stepSnapshot {
	if prev == nil || len(prev.items) != len(raw) {
		return buildStepSnapshot(raw)
	}
	// Only the memo owns this buffer. Rows keep their entries by value.
	changed := false
	for i := range raw {
		if raw[i].ID != prev.items[i].ID {
			return buildStepSnapshot(raw)
		}
		if raw[i] != prev.items[i] {
			prev.items[i] = raw[i]
			changed = true
		}
	}
	if !changed {
		return prev
	}
	return &stepSnapshot{items: prev.items, keys: prev.keys, byKey: prev.byKey}
}

func sameKeys(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}
	return &a[0] == &b[0] || slices.Equal(a, b)
}
