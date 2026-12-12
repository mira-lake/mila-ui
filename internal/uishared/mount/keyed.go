package mount

import "github.com/egoist/mygo/ui"

// Keyed shares DynamicOn across concrete, comparable view keys. A change
// flips a bit so the memo doesn't need to box a large key on every read.
// MyGo still owns the branch, including its focus and cleanup.
func Keyed[K comparable](key func() K, build func(K)) {
	var current K
	var revision bool
	ui.DynamicOn(func() any {
		next := key()
		if next != current {
			current = next
			revision = !revision
			if next != next {
				// MyGo compares keys containing NaN by their printed value.
				return next
			}
		}
		return revision
	}, func(any) { build(current) })
}
