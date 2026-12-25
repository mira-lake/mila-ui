package messagenav

import (
	"strconv"
	"testing"
)

func TestEntrySnapshotTracksKeysAcrossEdits(t *testing.T) {
	entries := []Entry{{ID: "", Label: "first"}, {ID: "two", Label: "second"}}
	at := func(i int) Entry { return entries[i] }
	before := snapshotEntries(nil, len(entries), at)
	entries[0], entries[1] = entries[1], entries[0]
	entries[1].Label = "changed"
	after := snapshotEntries(before, len(entries), at)
	for i, e := range entries {
		key := before.keys[1-i]
		if idx, ok := after.indexOfKey(key); !ok || idx != i || after.keys[i] != key || after.items[idx] != e {
			t.Fatalf("wrong entry for key %d after reorder", key)
		}
	}
	if before.items[0].Label != "first" || snapshotEntries(after, len(entries), at) != after {
		t.Fatal("published snapshots must be immutable and reusable")
	}
}

func TestEntrySnapshotAvoidsPerEntryFormatting(t *testing.T) {
	entries := make([]Entry, 4096)
	for i := range entries {
		entries[i] = Entry{ID: strconv.Itoa(i), Label: "Repeated label"}
	}
	at := func(i int) Entry { return entries[i] }
	var rows *entrySnapshot
	allocs := testing.AllocsPerRun(5, func() { rows = snapshotEntries(nil, len(entries), at) })
	// The catalog and its ID map allocate in bulk. Only a mounted row
	// needs a formatted automation key.
	if allocs >= float64(len(entries)) || len(rows.items) != len(entries) || rows.moved != nil {
		t.Fatalf("snapshot took %.0f allocations for %d entries", allocs, len(entries))
	}
}

func TestEntrySnapshotRetiresRemovedKeys(t *testing.T) {
	entries := []Entry{{ID: "a"}, {ID: ""}, {ID: "c"}}
	at := func(i int) Entry { return entries[i] }
	first := snapshotEntries(nil, len(entries), at)
	entries = []Entry{{ID: "c"}, {ID: "d"}, {ID: "a"}}
	next := snapshotEntries(first, len(entries), at)
	if _, ok := next.indexOfKey(first.keys[1]); ok {
		t.Fatal("removed empty ID still resolves in the new order")
	}
	if next.keys[0] != first.keys[2] || next.keys[2] != first.keys[0] {
		t.Fatal("reordering changed surviving identities")
	}
	entries = append(entries, Entry{ID: ""})
	last := snapshotEntries(next, len(entries), at)
	if last.keys[3] == first.keys[1] {
		t.Fatal("reappearing ID inherited an obsolete gesture")
	}
	for i, k := range last.keys {
		if j, ok := last.indexOfKey(k); !ok || i != j {
			t.Fatalf("row %d moved to %d, present=%t", i, j, ok)
		}
	}
}
