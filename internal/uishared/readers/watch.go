package readers

import "github.com/egoist/mygo/ui"

// watchDriver runs a single shared ui.WatchFunc[struct{}] for all typed
// snapshot and custom-equality watchers, avoiding per-type closure expansion.
func watchDriver(sample func() bool, apply func()) {
	var equal bool
	ui.WatchFunc(func() struct{} {
		equal = sample()
		return struct{}{}
	}, func(_, _ struct{}) {
		apply()
	}, func(_, _ struct{}) bool {
		return equal
	})
}

// WatchAny tracks any comparable value boxed as any on one non-generic watcher.
func WatchAny(read func() any, apply func(next, prev any)) {
	var next, previous any
	watchDriver(func() bool {
		next = read()
		return previous == next
	}, func() {
		apply(next, previous)
		previous = next
	})
}

// WatchChange runs apply whenever read produces a different comparable value.
func WatchChange(read func() any, apply func()) {
	var next, previous any
	watchDriver(func() bool {
		next = read()
		return previous == next
	}, func() {
		apply()
		previous = next
	})
}

// WatchSnapshot shares MyGo's watcher across component-specific snapshot types.
// The two values stay typed here so a refresh never has to box the snapshot.
// MyGo tracks reads, decides when to compare, and owns apply and its cleanup.
func WatchSnapshot[T comparable](read func() T, apply func(T, T)) {
	var next, previous T
	watchDriver(func() bool {
		next = read()
		return previous == next
	}, func() {
		apply(next, previous)
		// Commit only after apply succeeds. A failed apply keeps its predecessor.
		previous = next
	})
}

// WatchFunc shares MyGo's watcher across component-specific types with custom
// equality (or nil equal to apply on every publication).
func WatchFunc[T any](read func() T, apply func(T, T), equal func(a, b T) bool) {
	var next, previous T
	watchDriver(func() bool {
		next = read()
		return equal != nil && equal(previous, next)
	}, func() {
		apply(next, previous)
		previous = next
	})
}
