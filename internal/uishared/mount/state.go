package mount

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// StateChildren mounts one subtree per run of the same state pointer.
// Returning to a previous state gets a fresh key, so an exiting subtree
// cannot reclaim focus or bindings from the new one. A nil state is also
// a run, and the caller decides whether it needs a local fallback.
func StateChildren[T any](parent ui.Element, read func() *T, build func(*T, uint64)) {
	var current *T
	var keys []uint64
	owners := ui.NewMemoFunc(func() []uint64 {
		next := read()
		if keys == nil {
			keys = []uint64{1}
		} else if current != next {
			keys = []uint64{keys[0] + 1}
		}
		current = next
		return keys
	}, slices.Equal)
	parent.Children(func() {
		// For keeps focus with the old owner. DynamicOn would restore it by position.
		ui.For(owners, func(id uint64) uint64 { return id }, func(id uint64) {
			build(current, id)
		})
	})
}
