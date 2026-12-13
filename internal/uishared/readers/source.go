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

// Source reads an option struct accepted by a component's public type
// constraint. A function is sampled on demand and shared across consumers.
func Source[T any](value any) (func() T, bool, T) {
	return source(value, func(read func() T) ui.Reader[T] {
		return MemoFunc(read, nil)
	})
}

// ComparableSource skips equal publications from a function input.
func ComparableSource[T comparable](value any) (func() T, bool, T) {
	return source(value, Memo[T])
}

// LiveSource samples a function at each read, including at event time.
func LiveSource[T any](value any) (func() T, bool, T) {
	return source[T](value, nil)
}

func source[T any](value any, cache func(func() T) ui.Reader[T]) (func() T, bool, T) {
	static, live := split[T](value)
	if live == nil {
		return Fixed(static), false, static
	}
	if r, ok := value.(ui.Reader[T]); ok {
		return live, true, r.Peek()
	}
	if cache == nil {
		return live, true, UntrackValue(live)
	}
	m := cache(live)
	return m.Get, true, m.Peek()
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

// Pointer snapshots the pointed-to options, including callback fields.
func Pointer[T any](value *T, override func() *T) (func() *T, bool) {
	copyOf := func(p *T) *T {
		if p == nil {
			return nil
		}
		v := *p
		return &v
	}
	if override == nil {
		return Fixed(copyOf(value)), false
	}
	return Replace(nil, func() *T { return copyOf(override()) })
}

// Optional compares both presence and value for nullable data.
func Optional[T comparable](value *T, override func() *T) (func() (T, bool), bool) {
	if override == nil {
		if value == nil {
			var zero T
			return func() (T, bool) { return zero, false }, false
		}
		v := *value
		return func() (T, bool) { return v, true }, false
	}
	var cur T
	var curOK, has bool
	var ver uint64
	m := ui.NewMemo(func() uint64 {
		p := override()
		var next T
		nextOK := p != nil
		if nextOK {
			next = *p
		}
		if !has || nextOK != curOK || next != cur {
			cur, curOK, has = next, nextOK, true
			ver++
		}
		return ver
	})
	return func() (T, bool) {
		m.Get()
		return cur, curOK
	}, true
}

// Slot pairs a builder with its publication number. Closures from the
// same function can capture different content.
type Slot struct {
	Build   func()
	Version uint64
}

// SlotSource keeps an empty slot stable until a builder becomes available.
func SlotSource(value func(), override func() func()) (func() Slot, bool) {
	var revision uint64
	sample := func(fn func()) Slot {
		if fn == nil {
			return Slot{}
		}
		revision++
		return Slot{fn, revision}
	}
	if override == nil {
		return Fixed(sample(value)), false
	}
	m := MemoFunc(func() Slot { return sample(override()) }, func(a, b Slot) bool {
		return a.Build == nil && b.Build == nil
	})
	return m.Get, true
}
