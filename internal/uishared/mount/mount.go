// Package mount ties a caller-owned state to a native element's lifetime.
package mount

import "github.com/egoist/mygo/ui"

type ownersKey[T comparable] struct{}

type binding[T comparable] struct {
	owner  T
	retire func(T)
	active map[T]*binding[T]
}

// Bind retires the previous owner on replacement and the current owner on
// unmount. A zero owner detaches the current binding. Use one mounted element
// per owner in a window.
func Bind[T comparable](c *ui.Context, e ui.Element, key any, owner T, retire func(T)) {
	b := ui.Local(e, key, func() binding[T] { return binding[T]{} })
	if b.retire != nil && b.owner != owner {
		b.Close()
	}
	var zero T
	if owner == zero {
		return
	}
	active := ui.Local(c.Root(), ownersKey[T]{}, func() map[T]*binding[T] {
		return make(map[T]*binding[T])
	})
	b.owner, b.retire, b.active = owner, retire, *active
	(*active)[owner] = b
}

func (b *binding[T]) Close() error {
	// An exiting element's Local may close after its owner has been remounted.
	if b.active[b.owner] == b {
		delete(b.active, b.owner)
		b.retire(b.owner)
	}
	var zero T
	b.owner, b.retire, b.active = zero, nil, nil
	return nil
}
