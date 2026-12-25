// Package mount ties caller-owned state and deferred actions to mounted
// element lifetimes.
package mount

import (
	"reflect"
	"runtime"
	"slices"
	"sync"
	"weak"

	"github.com/egoist/mygo/ui"
)

type windowOwners struct {
	byType         map[reflect.Type]map[any]*rawBinding
	inputObservers map[ui.Element]*inputObserverChain
	pressObservers map[ui.Element]*pressObserverChain
	releaseLeaves  map[ui.Element]ui.Element
	cleanup        runtime.Cleanup
}

type observer[T any] struct {
	active bool
	fn     func(T)
}

type observerChain[T any] struct {
	entries []*observer[T]
}

func (ch *observerChain[T]) add(fn func(T)) *observer[T] {
	entry := &observer[T]{active: true, fn: fn}
	ch.entries = append(ch.entries, entry)
	return entry
}

func (ch *observerChain[T]) remove(entry *observer[T]) {
	entry.active = false
	if i := slices.Index(ch.entries, entry); i >= 0 {
		ch.entries = slices.Delete(ch.entries, i, i+1)
	}
}

func (ch *observerChain[T]) dispatch(ev T) {
	// Cleanup can retire a later listener during this dispatch.
	var local [8]*observer[T]
	for _, entry := range append(local[:0], ch.entries...) {
		if entry.active {
			entry.fn(ev)
		}
	}
}

type pressObserverChain = observerChain[bool]
type inputObserverChain struct {
	observerChain[ui.InputEvent]
	releaseHost ui.Element
}

func getOrCreateWindowOwnersLocked(c *ui.Context, wp weak.Pointer[ui.Context]) *windowOwners {
	wo := windows[wp]
	if wo == nil {
		wo = &windowOwners{byType: make(map[reflect.Type]map[any]*rawBinding)}
		wo.cleanup = runtime.AddCleanup(c, deleteWindowOwners, windowCleanupTarget{wp: wp, wo: wo})
		windows[wp] = wo
	}
	return wo
}

// ObserveInput adds a passive input listener to el for the current UI scope.
// Each registration receives events once, in registration order, and is
// removed independently on cleanup. Use ObserveInput for all listeners on
// the same element because ui.Element.ObserveInput replaces the single slot.
func ObserveInput(el ui.Element, fn func(ui.InputEvent)) {
	observeInputForHost(ui.Current(), el, ui.Element{}, fn)
}

func observeInputForHost(c *ui.Context, el, releaseHost ui.Element, fn func(ui.InputEvent)) {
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
	if ch == nil {
		ch = &inputObserverChain{releaseHost: releaseHost}
		wo.inputObservers[el] = ch
	} else if !ch.releaseHost.Valid() && releaseHost.Valid() {
		ch.releaseHost = releaseHost
	}
	entry := ch.add(fn)
	windowsMu.Unlock()

	// ObserveInput replaces one handler but counts observers per owner.
	// Each mount keeps the dispatcher live independently of earlier mounts.
	el.ObserveInput(func(ev ui.InputEvent) { ch.dispatch(ev) })
	ui.OnCleanup(func() {
		var removeLeaf bool
		var cleanup runtime.Cleanup
		windowsMu.Lock()
		if wo := windows[wp]; wo != nil {
			if cur := wo.inputObservers[el]; cur == ch {
				ch.remove(entry)
				if len(ch.entries) == 0 {
					delete(wo.inputObservers, el)
					// A detached host is still a map key. Match the leaf so
					// an old cleanup cannot remove its replacement.
					if wo.releaseLeaves[ch.releaseHost] == el {
						delete(wo.releaseLeaves, ch.releaseHost)
						removeLeaf = true
					}
				}
			}
			if len(wo.byType) == 0 && len(wo.inputObservers) == 0 && len(wo.pressObservers) == 0 && len(wo.releaseLeaves) == 0 {
				cleanup = wo.cleanup
				delete(windows, wp)
			}
		}
		windowsMu.Unlock()
		cleanup.Stop()
		if removeLeaf && el.Valid() {
			el.Remove()
		}
	})
}

// ObservePress chains an OnPress listener on el without overwriting earlier
// listeners registered through ObservePress or mount click guards.
func ObservePress(el ui.Element, fn func(bool)) {
	observePress(ui.Current(), el, fn)
}

func observePress(c *ui.Context, el ui.Element, fn func(bool)) {
	if c == nil || !el.Valid() || fn == nil {
		return
	}
	wp := weak.Make(c)
	windowsMu.Lock()
	wo := getOrCreateWindowOwnersLocked(c, wp)
	if wo.pressObservers == nil {
		wo.pressObservers = make(map[ui.Element]*pressObserverChain)
	}
	ch := wo.pressObservers[el]
	first := ch == nil
	if first {
		ch = &pressObserverChain{}
		wo.pressObservers[el] = ch
	}
	entry := ch.add(fn)
	windowsMu.Unlock()

	if first {
		el.OnPress(func(down bool) { ch.dispatch(down) })
	}
	ui.OnCleanup(func() {
		var cleanup runtime.Cleanup
		windowsMu.Lock()
		if wo := windows[wp]; wo != nil {
			if cur := wo.pressObservers[el]; cur == ch {
				ch.remove(entry)
				if len(ch.entries) == 0 {
					delete(wo.pressObservers, el)
				}
			}
			if len(wo.byType) == 0 && len(wo.inputObservers) == 0 && len(wo.pressObservers) == 0 && len(wo.releaseLeaves) == 0 {
				cleanup = wo.cleanup
				delete(windows, wp)
			}
		}
		windowsMu.Unlock()
		cleanup.Stop()
	})
}

func observeReleaseLeaf(c *ui.Context, host ui.Element, makeLeaf func(ui.Element) (ui.Element, bool), fn func(ui.InputEvent)) (ui.Element, bool) {
	if c == nil || !host.Valid() || fn == nil {
		return ui.Element{}, false
	}
	wp := weak.Make(c)
	windowsMu.Lock()
	var leaf ui.Element
	if wo := windows[wp]; wo != nil && wo.releaseLeaves != nil {
		if existing, ok := wo.releaseLeaves[host]; ok && existing.Valid() {
			leaf = existing
		}
	}
	windowsMu.Unlock()

	if !leaf.Valid() {
		created, ok := makeLeaf(host)
		if !ok {
			return ui.Element{}, false
		}
		leaf = created
		windowsMu.Lock()
		wo := getOrCreateWindowOwnersLocked(c, wp)
		if wo.releaseLeaves == nil {
			wo.releaseLeaves = make(map[ui.Element]ui.Element)
		}
		wo.releaseLeaves[host] = leaf
		windowsMu.Unlock()
	}

	observeInputForHost(c, leaf, host, fn)
	return leaf, true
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

func activeOwnersByWeakRaw(wp weak.Pointer[ui.Context], typ reflect.Type) map[any]*rawBinding {
	if wp == (weak.Pointer[ui.Context]{}) {
		return nil
	}
	windowsMu.Lock()
	defer windowsMu.Unlock()
	wo := windows[wp]
	if wo == nil {
		return nil
	}
	return wo.byType[typ]
}

func activeOwnersRaw(c *ui.Context, typ reflect.Type, create bool) map[any]*rawBinding {
	if c == nil {
		return nil
	}
	wp := weak.Make(c)
	windowsMu.Lock()
	defer windowsMu.Unlock()
	wo := windows[wp]
	if wo == nil {
		if !create {
			return nil
		}
		wo = getOrCreateWindowOwnersLocked(c, wp)
	}
	if active := wo.byType[typ]; active != nil {
		return active
	}
	if !create {
		return nil
	}
	active := make(map[any]*rawBinding)
	wo.byType[typ] = active
	return active
}

func pruneEmptyOwnersRaw(wp weak.Pointer[ui.Context], typ reflect.Type, active map[any]*rawBinding) {
	if wp == (weak.Pointer[ui.Context]{}) || len(active) != 0 {
		return
	}
	var cleanup runtime.Cleanup
	windowsMu.Lock()
	if wo := windows[wp]; wo != nil {
		if cur := wo.byType[typ]; cur != nil && len(cur) == 0 {
			delete(wo.byType, typ)
		}
		if len(wo.byType) == 0 && len(wo.inputObservers) == 0 && len(wo.pressObservers) == 0 && len(wo.releaseLeaves) == 0 {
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

type rawBinding struct {
	wp       weak.Pointer[ui.Context]
	typ      reflect.Type
	owner    any
	retire   func(any)
	attached bool
	disposed bool
	gen      uint64
}

func initRawBinding(r *rawBinding, c *ui.Context, typ reflect.Type) {
	if c != nil {
		r.wp = weak.Make(c)
	}
	r.typ = typ
	ui.OnCleanup(func() { r.close() })
}

func (r *rawBinding) set(owner any, hasOwner bool, retire func(any)) {
	if r == nil || r.disposed {
		return
	}
	if r.attached && hasOwner && r.owner == owner {
		r.retire = retire
		return
	}
	r.gen++
	myGen := r.gen
	if r.attached {
		r.detach()
		if r.disposed || r.gen != myGen {
			return
		}
	}
	if !hasOwner {
		return
	}
	c := r.wp.Value()
	active := activeOwnersRaw(c, r.typ, true)
	if active == nil {
		return
	}
	r.owner = owner
	r.retire = retire
	r.attached = true
	active[owner] = r
}

func (r *rawBinding) detach() {
	owner, retire := r.owner, r.retire
	r.owner, r.retire, r.attached = nil, nil, false
	active := activeOwnersByWeakRaw(r.wp, r.typ)
	if active != nil && active[owner] == r {
		delete(active, owner)
		pruneEmptyOwnersRaw(r.wp, r.typ, active)
		if retire != nil {
			retire(owner)
		}
	}
}

func (r *rawBinding) close() {
	if r == nil || r.disposed {
		return
	}
	r.disposed = true
	r.gen++
	if r.attached {
		r.detach()
	}
	r.wp = weak.Pointer[ui.Context]{}
}

// Binding tracks one mounted owner registration within its window and retires
// the active owner on replacement or unmount unless superseded by a newer
// mount for the same owner.
type Binding[T comparable] struct {
	raw rawBinding
}

func newBinding[T comparable](c *ui.Context) *Binding[T] {
	b := &Binding[T]{}
	initRawBinding(&b.raw, c, reflect.TypeFor[T]())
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

// Set replaces the bound owner, retiring the previous owner if it differs and
// has not been superseded. A zero owner detaches the current binding. Calling
// Set with the already-bound owner updates its retirement callback without
// reclaiming ownership if a newer binding has superseded b. If the retirement
// callback re-entrantly calls Set or Close on b, that newer state is preserved.
func (b *Binding[T]) Set(owner T, retire func(T)) {
	if b == nil {
		return
	}
	var zero T
	var rawRetire func(any)
	if retire != nil {
		rawRetire = func(v any) { retire(v.(T)) }
	}
	b.raw.set(owner, owner != zero, rawRetire)
}

// Owner returns the currently attached owner, or the zero value of T when
// detached or closed.
func (b *Binding[T]) Owner() T {
	var zero T
	if b == nil || !b.raw.attached {
		return zero
	}
	return b.raw.owner.(T)
}

// Close detaches and retires the currently bound owner (unless superseded) and
// permanently disposes b. Calling Close more than once is a no-op.
func (b *Binding[T]) Close() {
	if b != nil {
		b.raw.close()
	}
}
