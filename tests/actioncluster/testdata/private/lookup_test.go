package actioncluster

import (
	"fmt"
	"testing"
)

func TestPrepareItemsBuildsO1IndexMap(t *testing.T) {
	for _, n := range []int{16, 64, 256} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			raw := make([]Item, n)
			for i := range n {
				id := fmt.Sprintf("item-%d", i)
				if i%7 == 0 {
					id = "dup"
				}
				raw[i] = Item{ID: id, Label: id}
			}
			resolved, ids, idx := prepareItems(raw)
			p := preparedItems{items: resolved, ids: ids, index: idx}
			if len(idx) != n || len(ids) != n || len(resolved) != n {
				t.Fatalf("sizes mismatch: items=%d ids=%d idx=%d want %d", len(resolved), len(ids), len(idx), n)
			}
			for i, key := range ids {
				gotIdx, gotItem, ok := p.lookup(key)
				if !ok || gotIdx != i || gotItem.key != key {
					t.Fatalf("lookup(%q) = (%d, %q, %v), want (%d, %q, true)", key, gotIdx, gotItem.key, ok, i, key)
				}
			}
			if gotIdx, _, ok := p.lookup("missing-key"); ok || gotIdx != -1 {
				t.Fatalf("lookup(missing) = (%d, %v), want (-1, false)", gotIdx, ok)
			}
		})
	}
}
