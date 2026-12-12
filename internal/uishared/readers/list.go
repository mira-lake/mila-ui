package readers

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// List separates static items from a live source without sampling it.
type List[T any] struct {
	Static []T
	Live   func() []T
}

// SplitList borrows a static slice. The reader case covers Signal, Memo and
// Async. A typed nil in any dynamic form is an empty, static list.
func SplitList[T any, V ui.ListValue[T]](value V) List[T] {
	switch x := any(value).(type) {
	case []T:
		return List[T]{Static: x}
	case func() []T:
		return List[T]{Live: x}
	default:
		r := x.(ui.Reader[[]T])
		if !IsNil(r) {
			return List[T]{Live: r.Get}
		}
		return List[T]{}
	}
}

// ListOf isolates static items at mount. Dynamic items belong to the source
// until the consumer snapshots them.
func ListOf[T any, V ui.ListValue[T]](value V) List[T] {
	l := SplitList[T](value)
	l.Static = slices.Clone(l.Static)
	return l
}

// Getter leaves the timing and ownership of dynamic samples to the consumer.
func (l List[T]) Getter() func() []T { return Live(l.Static, l.Live) }

// Snapshot returns one shallow copy per source notification.
func (l List[T]) Snapshot() func() []T {
	if l.Live == nil {
		return Fixed(l.Static)
	}
	read, _ := Slice(nil, l.Live)
	return read
}

// InitialList caches a function input. Direct slices remain borrowed.
func InitialList[T any, V ui.ListValue[T]](v V) (func() []T, bool, []T) {
	if fn, ok := any(v).(func() []T); ok && fn != nil {
		m := ui.NewMemoFunc(fn, nil)
		return m.Get, true, m.Peek()
	}
	return firstSample[T](v, SplitList[T](v))
}

// LiveList samples functions directly and snapshots static inputs.
func LiveList[T any, V ui.ListValue[T]](v V) (func() []T, bool, []T) {
	return firstSample[T](v, ListOf[T](v))
}

func firstSample[T any, V ui.ListValue[T]](v V, l List[T]) (func() []T, bool, []T) {
	if l.Live == nil {
		return Fixed(l.Static), false, l.Static
	}
	// Peek does not suspend mounting when an Async is still pending.
	if r, ok := any(v).(ui.Reader[[]T]); ok {
		return l.Live, true, r.Peek()
	}
	return l.Live, true, ui.Untrack(l.Live)
}
