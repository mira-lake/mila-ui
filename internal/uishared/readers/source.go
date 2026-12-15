package readers

import "github.com/egoist/mygo/ui"

// split separates a fixed value from a getter without sampling live inputs.
// The caller's type constraint determines the accepted forms.
func split[T any](value any) (T, func() T) {
	var zero T
	switch v := value.(type) {
	case T:
		return v, nil
	case func() T:
		return zero, v
	case ui.Reader[T]:
		if !IsNil(v) {
			return zero, v.Get
		}
	}
	return zero, nil
}

// CloneSource isolates static input immediately and live input on each read.
// Consumers choose how to cache and compare the snapshots.
func CloneSource[T any](value any, clone func(T) T) (func() T, bool) {
	static, live := split[T](value)
	if live == nil {
		return Fixed(clone(static)), false
	}
	return func() T { return clone(live()) }, true
}

// LiveSource samples a function at each read, including at event time.
func LiveSource[T any](value any) (func() T, bool, T) {
	static, live := split[T](value)
	if live == nil {
		return Fixed(static), false, static
	}
	if r, ok := value.(ui.Reader[T]); ok {
		return live, true, r.Peek()
	}
	return live, true, UntrackValue(live)
}

// Resolve samples an optional override at the point of use.
func Resolve[T any](value T, override func() T) T {
	if override != nil {
		return override()
	}
	return value
}

// InitialSlice supplies one isolated snapshot for the initial render and
// one per subsequent notification.
func InitialSlice[T any](value []T, override func() []T) (func() []T, bool, []T) {
	read, dynamic := Slice(value, override)
	return read, dynamic, UntrackValue(read)
}
