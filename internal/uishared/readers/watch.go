package readers

import "github.com/egoist/mygo/ui"

// WatchSnapshot shares MyGo's watcher across component-specific snapshot types.
// The two values stay typed here so a refresh never has to box the snapshot.
// MyGo tracks reads, decides when to compare, and owns apply and its cleanup.
func WatchSnapshot[T comparable](read func() T, apply func(T, T)) {
	var next, previous T
	ui.WatchFunc(func() struct{} {
		next = read()
		return struct{}{}
	}, func(_, _ struct{}) {
		apply(next, previous)
		// Commit only after apply succeeds. A failed apply keeps its predecessor.
		previous = next
	}, func(_, _ struct{}) bool {
		return previous == next
	})
}

// WatchFunc shares MyGo's watcher across component-specific types with custom
// equality (or nil equal to apply on every publication).
func WatchFunc[T any](read func() T, apply func(T, T), equal func(a, b T) bool) {
	var next, previous T
	ui.WatchFunc(func() struct{} {
		next = read()
		return struct{}{}
	}, func(_, _ struct{}) {
		apply(next, previous)
		previous = next
	}, func(_, _ struct{}) bool {
		return equal != nil && equal(previous, next)
	})
}
