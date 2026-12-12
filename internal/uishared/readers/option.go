package readers

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// Fixed supplies a static value where a binding expects a getter.
func Fixed[T any](value T) func() T {
	return func() T { return value }
}

// Value caches a dynamic override for the lifetime of the current mount.
// Building the getter does not sample the override.
func Value[T comparable](value T, override func() T) func() T {
	if override == nil {
		return Fixed(value)
	}
	return ui.NewMemo(override).Get
}

// Option also reports whether consumers need to follow changes.
func Option[T comparable](value T, override func() T) (func() T, bool) {
	return Value(value, override), override != nil
}

// Initial takes the first sample without subscribing the enclosing component.
func Initial[T comparable](value T, override func() T) (func() T, bool, T) {
	if override == nil {
		return Fixed(value), false, value
	}
	m := ui.NewMemo(override)
	return m.Get, true, m.Peek()
}

// Replace follows every publication, including changes to callback captures
// and updates that reuse a pointer.
func Replace[T any](value T, override func() T) (func() T, bool) {
	return Replacement(value, override), override != nil
}

// Replacement returns only the getter for a replaceable option.
func Replacement[T any](value T, override func() T) func() T {
	if override == nil {
		return Fixed(value)
	}
	return ui.NewMemoFunc(override, nil).Get
}

// Slice snapshots the caller's slice once per publication.
func Slice[T any](value []T, override func() []T) (func() []T, bool) {
	if override == nil {
		return Fixed(slices.Clone(value)), false
	}
	return Replace(nil, func() []T { return slices.Clone(override()) })
}

// Live returns the override itself for values sampled at event time.
func Live[T any](value T, override func() T) func() T {
	if override != nil {
		return override
	}
	return Fixed(value)
}
