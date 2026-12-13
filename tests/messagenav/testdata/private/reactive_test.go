package messagenav

import "testing"

func TestEntrySnapshotTracksKeysAcrossEdits(t *testing.T) {
	entries := []Entry{{ID: "", Label: "first"}, {ID: "two", Label: "second"}}
	at := func(i int) Entry { return entries[i] }
	before := snapshotEntries(nil, len(entries), at)
	entries[0], entries[1] = entries[1], entries[0]
	entries[1].Label = "changed"
	after := snapshotEntries(before, len(entries), at)
	for i, e := range entries {
		key := before.keys[1-i]
		if idx, ok := after.byKey[key]; !ok || idx != i || after.keys[i] != key || after.items[idx] != e {
			t.Fatalf("wrong entry for key %q after reorder", key)
		}
	}
	if before.items[0].Label != "first" || snapshotEntries(after, len(entries), at) != after {
		t.Fatal("published snapshots must be immutable and reusable")
	}
}
