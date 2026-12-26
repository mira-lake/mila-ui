package actioncluster

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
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

func TestNonFiniteBoundsSanitizedAndRejectedByAnchor(t *testing.T) {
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

	// Verify clusterAnchor.changedBounds rejects non-finite trigger bounds and
	// preserves the previously recorded valid bounds.
	ui.TakeTurn(t)
	badX := ui.NewSignal(float32(0))
	var anchor clusterAnchor
	tt := ui.NewTester(func() {
		anchor = newClusterAnchor()
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Dynamic(func() s.Attr {
				if x := badX.Get(); x != 0 {
					return s.Translate(x, 0)
				}
				return s.Of()
			}),
		).Children(func() {
			anchor.trigger = ui.Box().Style(s.Size(44))
		})
	}, 200, 200)
	defer tt.Close()
	tt.Frame()

	first, changed := anchor.changedBounds()
	if !changed || !validRect(first) {
		t.Fatalf("initial changedBounds = (%+v, %v), want valid changed rect", first, changed)
	}
	anchor.setBounds(first)

	badX.Set(inf)
	tt.Frame()
	if b, changed := anchor.changedBounds(); changed {
		t.Fatalf("changedBounds accepted non-finite trigger bounds: %+v", b)
	}
	if got := anchor.peekBounds(); got != first {
		t.Fatalf("anchor bounds overwritten after Inf transform: got %+v, want %+v", got, first)
	}
}
