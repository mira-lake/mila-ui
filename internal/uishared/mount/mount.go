// Package mount ties caller-owned state and deferred actions to mounted
// element lifetimes.
package mount

import (
	"reflect"
	"runtime"
	"sync"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type windowOwners struct {
	byType         map[reflect.Type]any
	inputObservers map[ui.Element]*inputObserverChain
	cleanup        runtime.Cleanup
}

type inputObserverEntry struct {
	id uint64
	fn func(ui.InputEvent)
}

type inputObserverChain struct {
	nextID  uint64
	entries []inputObserverEntry
}

func (ch *inputObserverChain) dispatch(ev ui.InputEvent) {
	if ch == nil || len(ch.entries) == 0 {
		return
	}
	if len(ch.entries) == 1 {
		ch.entries[0].fn(ev)
		return
	}
	snapshot := make([]inputObserverEntry, len(ch.entries))
	copy(snapshot, ch.entries)
	for _, entry := range snapshot {
		entry.fn(ev)
	}
}

func getOrCreateWindowOwnersLocked(c *ui.Context, wp weak.Pointer[ui.Context]) *windowOwners {
	wo := windows[wp]
	if wo == nil {
		wo = &windowOwners{byType: make(map[reflect.Type]any)}
		wo.cleanup = runtime.AddCleanup(c, deleteWindowOwners, windowCleanupTarget{wp: wp, wo: wo})
		windows[wp] = wo
	}
	return wo
}

func observeInput(c *ui.Context, el ui.Element, fn func(ui.InputEvent)) {
	if c == nil || !el.Valid() || fn == nil {
		return
	}
	wp := weak.Make(c)
	windowsMu.Lock()
	wo := getOrCreateWindowOwnersLocked(c, wp)
	if wo.inputObservers == nil {
		wo.inputObservers = make(map[ui.Element]*inputObserverChain)
	}
	ch := wo.inputObservers[el]
	first := ch == nil
	if first {
		ch = &inputObserverChain{}
		wo.inputObservers[el] = ch
	}
	ch.nextID++
	id := ch.nextID
	ch.entries = append(ch.entries, inputObserverEntry{id: id, fn: fn})
	windowsMu.Unlock()

	if first {
		el.ObserveInput(ch.dispatch)
	}
	ui.OnCleanup(func() {
		var cleanup runtime.Cleanup
		windowsMu.Lock()
		if wo := windows[wp]; wo != nil {
			if cur := wo.inputObservers[el]; cur == ch {
				for i, entry := range ch.entries {
					if entry.id == id {
						ch.entries = append(ch.entries[:i], ch.entries[i+1:]...)
						break
					}
				}
				if len(ch.entries) == 0 {
					delete(wo.inputObservers, el)
				}
			}
			if len(wo.byType) == 0 && len(wo.inputObservers) == 0 {
				cleanup = wo.cleanup
				delete(windows, wp)
			}
		}
		windowsMu.Unlock()
		cleanup.Stop()
	})
}

type windowCleanupTarget struct {
	wp weak.Pointer[ui.Context]
	wo *windowOwners
}

var (
	windowsMu sync.Mutex
	windows   = map[weak.Pointer[ui.Context]]*windowOwners{}
)

func deleteWindowOwners(target windowCleanupTarget) {
	windowsMu.Lock()
	if windows[target.wp] == target.wo {
		delete(windows, target.wp)
	}
	windowsMu.Unlock()
}

func activeOwnersByWeak[T comparable](wp weak.Pointer[ui.Context]) map[T]*Binding[T] {
	if wp == (weak.Pointer[ui.Context]{}) {
		return nil
	}
	typ := reflect.TypeFor[T]()
	windowsMu.Lock()
	defer windowsMu.Unlock()
	wo := windows[wp]
	if wo == nil {
		return nil
	}
	if raw, ok := wo.byType[typ]; ok {
		return raw.(map[T]*Binding[T])
	}
	return nil
}

func activeOwners[T comparable](c *ui.Context, create bool) map[T]*Binding[T] {
	if c == nil {
		return nil
	}
	wp := weak.Make(c)
	typ := reflect.TypeFor[T]()
	windowsMu.Lock()
	defer windowsMu.Unlock()
	wo := windows[wp]
	if wo == nil {
		if !create {
			return nil
		}
		wo = getOrCreateWindowOwnersLocked(c, wp)
	}
	if raw, ok := wo.byType[typ]; ok {
		return raw.(map[T]*Binding[T])
	}
	if !create {
		return nil
	}
	active := make(map[T]*Binding[T])
	wo.byType[typ] = active
	return active
}

func pruneEmptyOwners[T comparable](wp weak.Pointer[ui.Context], active map[T]*Binding[T]) {
	if wp == (weak.Pointer[ui.Context]{}) || len(active) != 0 {
		return
	}
	typ := reflect.TypeFor[T]()
	var cleanup runtime.Cleanup
	windowsMu.Lock()
	if wo := windows[wp]; wo != nil {
		if cur, ok := wo.byType[typ].(map[T]*Binding[T]); ok && len(cur) == 0 {
			delete(wo.byType, typ)
		}
		if len(wo.byType) == 0 && len(wo.inputObservers) == 0 {
			cleanup = wo.cleanup
			delete(windows, wp)
		}
	}
	windowsMu.Unlock()
	cleanup.Stop()
}

func windowRegistryCount() int {
	windowsMu.Lock()
	n := len(windows)
	windowsMu.Unlock()
	return n
}

// Binding tracks one mounted owner registration within its window and retires
// the active owner on replacement or unmount unless superseded by a newer
// mount for the same owner.
type Binding[T comparable] struct {
	wp       weak.Pointer[ui.Context]
	owner    T
	retire   func(T)
	attached bool
	disposed bool
	gen      uint64
}

func newBinding[T comparable](c *ui.Context) *Binding[T] {
	var wp weak.Pointer[ui.Context]
	if c != nil {
		wp = weak.Make(c)
	}
	b := &Binding[T]{wp: wp}
	ui.OnCleanup(b.Close)
	return b
}

// Bind attaches owner to the active reactive owner's lifetime in the current
// window. On unmount, retire runs with owner unless a newer mount in the same
// window has already superseded owner. A zero owner starts detached. Use one
// active mount per owner in a window.
func Bind[T comparable](owner T, retire func(T)) *Binding[T] {
	b := newBinding[T](ui.Current())
	b.Set(owner, retire)
	return b
}

// BindReader tracks a reactive owner reader for the active reactive owner's
// lifetime. Replacing the owner retires the previous owner, a zero owner
// detaches the current binding, and unmounting retires the active owner unless
// superseded. A nil or typed-nil reader starts detached without creating a
// watch.
func BindReader[T comparable](owner ui.Reader[T], retire func(T)) *Binding[T] {
	b := newBinding[T](ui.Current())
	if readers.IsNil(owner) {
		return b
	}
	readers.WatchSnapshot(owner.Get, func(next, _ T) {
		b.Set(next, retire)
	})
	return b
}

// BindFunc tracks a reactive owner getter for the active reactive owner's
// lifetime. The owner function must read at least one reactive signal; use
// Bind for static owners. A nil getter starts detached without creating a
// watch.
func BindFunc[T comparable](owner func() T, retire func(T)) *Binding[T] {
	b := newBinding[T](ui.Current())
	if owner == nil {
		return b
	}
	readers.WatchSnapshot(owner, func(next, _ T) {
		b.Set(next, retire)
	})
	return b
}

// Set replaces the bound owner, retiring the previous owner if it differs and
// has not been superseded. A zero owner detaches the current binding. Calling
// Set with the already-bound owner updates its retirement callback without
// reclaiming ownership if a newer binding has superseded b. If the retirement
// callback re-entrantly calls Set or Close on b, that newer state is preserved.
func (b *Binding[T]) Set(owner T, retire func(T)) {
	if b == nil || b.disposed {
		return
	}
	var zero T
	if b.attached && b.owner == owner {
		b.retire = retire
		return
	}
	b.gen++
	myGen := b.gen
	if b.attached {
		b.detach()
		// Retirement can install a newer binding or close b re-entrantly.
		if b.disposed || b.gen != myGen {
			return
		}
	}
	if owner == zero {
		return
	}
	c := b.wp.Value()
	active := activeOwners[T](c, true)
	if active == nil {
		return
	}
	b.owner = owner
	b.retire = retire
	b.attached = true
	active[owner] = b
}

// Owner returns the currently attached owner, or the zero value of T when
// detached or closed.
func (b *Binding[T]) Owner() T {
	var zero T
	if b == nil || !b.attached {
		return zero
	}
	return b.owner
}

func (b *Binding[T]) detach() {
	owner, retire := b.owner, b.retire
	var zero T
	b.owner, b.retire, b.attached = zero, nil, false
	// An exiting mount's cleanup can run after its owner has been remounted.
	active := activeOwnersByWeak[T](b.wp)
	if active != nil && active[owner] == b {
		delete(active, owner)
		pruneEmptyOwners(b.wp, active)
		if retire != nil {
			retire(owner)
		}
	}
}

// Close detaches and retires the currently bound owner (unless superseded) and
// permanently disposes b. Calling Close more than once is a no-op.
func (b *Binding[T]) Close() {
	if b == nil || b.disposed {
		return
	}
	b.disposed = true
	b.gen++
	if b.attached {
		b.detach()
	}
	b.wp = weak.Pointer[ui.Context]{}
}
