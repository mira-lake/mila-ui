package actioncluster

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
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
			p := prepareItems(raw)
			if len(p.index) != n || len(p.ids) != n || len(p.items) != n {
				t.Fatalf("sizes mismatch: items=%d ids=%d idx=%d want %d", len(p.items), len(p.ids), len(p.index), n)
			}
			for i, key := range p.ids {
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

func TestNonFiniteBoundsSanitized(t *testing.T) {
	inf := float32(math.Inf(1))
	ninf := float32(math.Inf(-1))
	nan := float32(math.NaN())
	for _, r := range []ui.Rect{
		{X: inf, Y: 10, W: 44, H: 44},
		{X: 10, Y: ninf, W: 44, H: 44},
		{X: 10, Y: 10, W: inf, H: 44},
		{X: 10, Y: 10, W: 44, H: nan},
	} {
		if validRect(r) {
			t.Fatalf("validRect(%+v) = true, want false", r)
		}
		nr := normRect(r)
		if !isFinite32(nr.X) || !isFinite32(nr.Y) || !isFinite32(nr.W) || !isFinite32(nr.H) {
			t.Fatalf("normRect(%+v) left non-finite value: %+v", r, nr)
		}
	}
}
