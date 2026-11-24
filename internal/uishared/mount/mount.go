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
	if b.active != nil && b.owner != owner {
		b.Close()
		// Retirement can install a newer binding on the same element.
		if b.active != nil {
			return
		}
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
	owner, retire, active := b.owner, b.retire, b.active
	var zero T
	b.owner, b.retire, b.active = zero, nil, nil
	// An exiting element's Local may close after its owner has been remounted.
	if active != nil && active[owner] == b {
		delete(active, owner)
		if retire != nil {
			retire(owner)
		}
	}
	return nil
}
