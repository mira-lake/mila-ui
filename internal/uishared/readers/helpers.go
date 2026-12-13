package readers

// Not returns a getter inverting fn.
func Not(fn func() bool) func() bool {
	return func() bool { return !fn() }
}

// Or returns a getter reporting a() || b() while reading both sources so
// reactive subscriptions stay live regardless of short-circuit state.
func Or(a, b func() bool) func() bool {
	return func() bool {
		x, y := a(), b()
		return x || y
	}
}

// And returns a getter reporting a() && b() while reading both sources.
func And(a, b func() bool) func() bool {
	return func() bool {
		x, y := a(), b()
		return x && y
	}
}

// NonEmpty returns a getter reporting fn() != "".
func NonEmpty(fn func() string) func() bool {
	return func() bool { return fn() != "" }
}

// WatchBool tracks a bool on the shared non-generic watcher.
func WatchBool(read func() bool, apply func(next, prev bool)) {
	var next, previous bool
	watchDriver(func() bool {
		next = read()
		return previous == next
	}, func() {
		apply(next, previous)
		previous = next
	})
}

// WatchString tracks a string on the shared non-generic watcher.
func WatchString(read func() string, apply func(next, prev string)) {
	var next, previous string
	watchDriver(func() bool {
		next = read()
		return previous == next
	}, func() {
		apply(next, previous)
		previous = next
	})
}

// WatchInt tracks an int on the shared non-generic watcher.
func WatchInt(read func() int, apply func(next, prev int)) {
	var next, previous int
	watchDriver(func() bool {
		next = read()
		return previous == next
	}, func() {
		apply(next, previous)
		previous = next
	})
}

// WatchUint64 tracks a uint64 on the shared non-generic watcher.
func WatchUint64(read func() uint64, apply func(next, prev uint64)) {
	var next, previous uint64
	watchDriver(func() bool {
		next = read()
		return previous == next
	}, func() {
		apply(next, previous)
		previous = next
	})
}

// WatchFloat32 tracks a float32 on the shared non-generic watcher.
func WatchFloat32(read func() float32, apply func(next, prev float32)) {
	var next, previous float32
	watchDriver(func() bool {
		next = read()
		return previous == next
	}, func() {
		apply(next, previous)
		previous = next
	})
}
