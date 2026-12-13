package mount

import "github.com/egoist/mygo/ui"

// StateChildren mounts one subtree per run of the same state pointer.
// Returning to a previous state gets a fresh key, so an exiting subtree
// cannot reclaim focus or bindings from the new one. A nil state is also
// a run, and the caller decides whether it needs a local fallback.
func StateChildren[T any](parent ui.Element, read func() *T, build func(*T, uint64)) {
	var current *T
	var gen uint64
	var keys []int
	token := ui.NewMemo(func() uint64 {
		next := read()
		if gen == 0 {
			gen = 1
			keys = []int{1}
		} else if current != next {
			gen++
			keys = []int{int(gen)}
		}
		current = next
		return gen
	})
	parent.Children(func() {
		// For keeps focus with the old owner. DynamicOn would restore it by position.
		ui.For[int, int](func() []int {
			token.Get()
			return keys
		}, func(id int) int { return id }, func(id int) {
			build(current, uint64(id))
		})
	})
}
