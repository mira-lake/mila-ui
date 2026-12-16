package mount

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestStateChildrenKeepsOneSubtreePerOwner(t *testing.T) {
	a, b := new(int), new(int)
	src := ui.NewSignal[*int](nil)
	var owners []*int
	var retired []uint64
	view := newTester(t, func() {
		stateChildren(ui.Column(), src.Get, func(st *int, id uint64) {
			owners = append(owners, st)
			if id != uint64(len(owners)) {
				t.Errorf("mount %d has key %d", len(owners), id)
			}
			ui.OnCleanup(func() { retired = append(retired, id) })
			ui.Text("body")
		})
	})
	for _, next := range []*int{nil, a, a, b, nil, nil, a} {
		src.Set(next)
		src.Notify()
		view.Frame()
	}
	if !slices.Equal(owners, []*int{nil, a, b, nil, a}) || !slices.Equal(retired, []uint64{1, 2, 3, 4}) {
		t.Fatalf("mounted %v, retired %v", owners, retired)
	}
}
