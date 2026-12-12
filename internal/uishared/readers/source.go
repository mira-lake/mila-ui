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
	return source(value, func(read func() T) *ui.Memo[T] {
		return ui.NewMemoFunc(read, nil)
	})
}

// ComparableSource skips equal publications from a function input.
func ComparableSource[T comparable](value any) (func() T, bool, T) {
	return source(value, ui.NewMemo[T])
}

// LiveSource samples a function at each read, including at event time.
func LiveSource[T any](value any) (func() T, bool, T) {
	return source[T](value, nil)
}

func source[T any](value any, cache func(func() T) *ui.Memo[T]) (func() T, bool, T) {
	static, live := split[T](value)
	if live == nil {
		return Fixed(static), false, static
	}
	if r, ok := value.(ui.Reader[T]); ok {
		return live, true, r.Peek()
	}
	if cache == nil {
		return live, true, ui.Untrack(live)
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
	return read, dynamic, ui.Untrack(read)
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
	type sample struct {
		value T
		ok    bool
	}
	take := func(p *T) sample {
		if p == nil {
			return sample{}
		}
		return sample{*p, true}
	}
	if override == nil {
		v := take(value)
		return func() (T, bool) { return v.value, v.ok }, false
	}
	m := ui.NewMemo(func() sample { return take(override()) })
	return func() (T, bool) {
		v := m.Get()
		return v.value, v.ok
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
	m := ui.NewMemoFunc(func() Slot { return sample(override()) }, func(a, b Slot) bool {
		return a.Build == nil && b.Build == nil
	})
	return m.Get, true
}
