package readers

import "github.com/egoist/mygo/ui"

// Pair adapts distinct tracked and untracked getters to ui.Reader.
type Pair[T any] struct {
	Read   func() T
	Sample func() T
}

// Get tracks the current value.
func (p Pair[T]) Get() T { return p.Read() }

// Peek samples without subscribing.
func (p Pair[T]) Peek() T { return p.Sample() }

// Writable reports whether a control can commit a change to the source.
func Writable[T any](r ui.Reader[T]) bool {
	sig, ok := r.(*ui.Signal[T])
	return ok && sig != nil
}

// Flag reads an optional boolean flag, defaulting to false when absent.
func Flag(r ui.Reader[bool]) bool {
	return !IsNil(r) && r.Get()
}

// Func exposes a live getter as a reader without allocating a memo.
type Func[T any] func() T

// Get tracks dependencies of the getter.
func (f Func[T]) Get() T { return f() }

// Peek samples the getter without subscribing.
func (f Func[T]) Peek() T { return UntrackValue(f) }
