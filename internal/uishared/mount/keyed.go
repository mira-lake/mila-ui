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

// Session mounts at most one keyed child. Unlike a positional replacement,
// a different session starts without the retiring child's focus or editor.
// A missing key removes the child. The key must be non-nil and comparable.
func Session[K comparable](read func() (K, bool), build func(K)) {
	// Keep the original key for exit reversal and automation. Only one
	// value crosses this boundary, regardless of the number of children.
	var current any
	active := ui.NewMemo(func() any {
		key, ok := read()
		if !ok {
			current = nil
		} else if current == nil || current.(K) != key {
			current = key
		}
		return current
	})
	ui.For(func() []any {
		if k := active.Get(); k != nil {
			return []any{k}
		}
		return nil
	}, func(k any) any { return k }, func(k any) { build(k.(K)) })
}
