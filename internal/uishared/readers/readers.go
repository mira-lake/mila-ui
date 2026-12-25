// Package readers adapts optional values and reactive sources for components.
package readers

import (
	"reflect"

	"github.com/egoist/mygo/ui"
)

// IsNil reports whether r is absent, including a typed nil inside an interface.
// It does not read the value or subscribe the caller to changes.
func IsNil(r any) bool {
	return r == nil || nilValue(r)
}

func nilValue(r any) bool {
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

// Same treats absent readers as equivalent. For live readers it uses Go
// equality only when the values, including nested interfaces, support it.
func Same(a, b any) bool {
	missingA, missingB := IsNil(a), IsNil(b)
	if missingA || missingB {
		return missingA && missingB
	}
	return reflect.ValueOf(a).Comparable() && reflect.ValueOf(b).Comparable() && a == b
}

// Untrack runs fn without subscribing to reactive reads, sharing one MyGo
// Untrack instantiation across callers.
func Untrack(fn func()) {
	ui.Untrack(func() struct{} {
		fn()
		return struct{}{}
	})
}

// UntrackValue samples fn without subscribing using the shared Untrack call.
func UntrackValue[T any](fn func() T) T {
	var out T
	Untrack(func() { out = fn() })
	return out
}

// VersionMemo wraps a stateful change detector on a single shared
// ui.Memo[uint64], advancing the version whenever update reports a change.
func VersionMemo(update func() bool) *ui.Memo[uint64] {
	var ver uint64
	return ui.NewMemo(func() uint64 {
		if update() {
			ver++
		}
		return ver
	})
}

func equalComparable[T comparable](a, b T) bool { return a == b }

type memoCell[T any] struct {
	m   *ui.Memo[uint64]
	cur T
	has bool
}

func (c *memoCell[T]) Get() T {
	c.m.Get()
	return c.cur
}

func (c *memoCell[T]) Peek() T {
	c.m.Peek()
	return c.cur
}

// Memo caches a comparable computed value on a single shared ui.Memo[uint64]
// so distinct struct or slice types do not stencil reactive.Memo[T].
func Memo[T comparable](fn func() T) ui.Reader[T] {
	return MemoFunc(fn, equalComparable[T])
}

// MemoFunc caches a computed value with an optional equality predicate on a
// single shared ui.Memo[uint64]. A nil equal notifies on every recomputation.
func MemoFunc[T any](fn func() T, equal func(a, b T) bool) ui.Reader[T] {
	c := &memoCell[T]{}
	c.m = VersionMemo(func() bool {
		next := fn()
		if !c.has || equal == nil || !equal(c.cur, next) {
			c.cur = next
			c.has = true
			return true
		}
		return false
	})
	return c
}
