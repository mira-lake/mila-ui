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

type pressObserverChain struct {
	observerChain[bool]
	owner *windowOwners
}

type inputObserverChain struct {
	observerChain[ui.InputEvent]
	owner       *windowOwners
	releaseHost ui.Element
}

func lookupWindowOwnersLocked(wp weak.Pointer[ui.Context]) *windowOwners {
	wt, ok := windows[wp]
	if !ok {
		return nil
	}
	wo := wt.Value()
	if wo == nil {
		delete(windows, wp)
		return nil
	}
	return wo
}

func getOrCreateWindowOwnersLocked(c *ui.Context, wp weak.Pointer[ui.Context]) *windowOwners {
	if wo := lookupWindowOwnersLocked(wp); wo != nil {
		return wo
	}
	wo := &windowOwners{byType: make(map[reflect.Type]map[any]*rawBinding)}
	wt := weak.Make(wo)
	wo.cleanup = runtime.AddCleanup(c, deleteWindowOwners, windowCleanupTarget{wp: wp, wt: wt})
	windows[wp] = wt
	return wo
}

func (wo *windowOwners) empty() bool {
	return len(wo.byType) == 0 && len(wo.inputObservers) == 0 && len(wo.pressObservers) == 0 && len(wo.releaseLeaves) == 0
}

func pruneWindowOwnersLocked(wp weak.Pointer[ui.Context], wo *windowOwners) runtime.Cleanup {
	if wo == nil || !wo.empty() {
		return runtime.Cleanup{}
	}
	if cur, ok := windows[wp]; ok && cur.Value() == wo {
		delete(windows, wp)
	}
	cleanup := wo.cleanup
	wo.cleanup = runtime.Cleanup{}
	return cleanup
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
		ch = &inputObserverChain{owner: wo, releaseHost: releaseHost}
		wo.inputObservers[el] = ch
	} else if !ch.releaseHost.Valid() && releaseHost.Valid() {
		ch.releaseHost = releaseHost
	}
	if releaseHost.Valid() {
		if wo.releaseLeaves == nil {
			wo.releaseLeaves = make(map[ui.Element]ui.Element)
		}
		wo.releaseLeaves[releaseHost] = el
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
		if cur := lookupWindowOwnersLocked(wp); cur == wo {
			if curCh := wo.inputObservers[el]; curCh == ch {
				ch.remove(entry)
				if len(ch.entries) == 0 {
					ch.owner = nil
					delete(wo.inputObservers, el)
					// A detached host is still a map key. Match the leaf so
					// an old cleanup cannot remove its replacement.
					if wo.releaseLeaves[ch.releaseHost] == el {
						delete(wo.releaseLeaves, ch.releaseHost)
						removeLeaf = true
					}
					ch.releaseHost = ui.Element{}
				}
			}
			cleanup = pruneWindowOwnersLocked(wp, wo)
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
		ch = &pressObserverChain{owner: wo}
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
		if cur := lookupWindowOwnersLocked(wp); cur == wo {
			if curCh := wo.pressObservers[el]; curCh == ch {
				ch.remove(entry)
				if len(ch.entries) == 0 {
					ch.owner = nil
					delete(wo.pressObservers, el)
				}
			}
			cleanup = pruneWindowOwnersLocked(wp, wo)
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
	if wo := lookupWindowOwnersLocked(wp); wo != nil && wo.releaseLeaves != nil {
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
	}

	observeInputForHost(c, leaf, host, fn)
	return leaf, true
}

type windowCleanupTarget struct {
	wp weak.Pointer[ui.Context]
	wt weak.Pointer[windowOwners]
}

var (
	windowsMu sync.Mutex
	// Weak-keyed and weak-valued so dropping an unclosed window never pins
	// *ui.Context. Active OnCleanup callbacks and bindings retain *windowOwners.
	windows = map[weak.Pointer[ui.Context]]weak.Pointer[windowOwners]{}
)

func deleteWindowOwners(target windowCleanupTarget) {
	windowsMu.Lock()
	if cur, ok := windows[target.wp]; ok && cur == target.wt {
		delete(windows, target.wp)
	}
	windowsMu.Unlock()
}

func activeOwnersRaw(c *ui.Context, typ reflect.Type, create bool) (*windowOwners, map[any]*rawBinding) {
	if c == nil {
		return nil, nil
	}
	wp := weak.Make(c)
	windowsMu.Lock()
	defer windowsMu.Unlock()
	var wo *windowOwners
	if create {
		wo = getOrCreateWindowOwnersLocked(c, wp)
	} else {
		wo = lookupWindowOwnersLocked(wp)
	}
	if wo == nil {
		return nil, nil
	}
	if active := wo.byType[typ]; active != nil {
		return wo, active
	}
	if !create {
		return wo, nil
	}
	active := make(map[any]*rawBinding)
	wo.byType[typ] = active
	return wo, active
}

func windowRegistryCount() int {
	windowsMu.Lock()
	n := len(windows)
	windowsMu.Unlock()
	return n
}

type rawBinding struct {
	wp       weak.Pointer[ui.Context]
	wo       *windowOwners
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
	if hasOwner && (!reflect.ValueOf(owner).Comparable() || owner != owner) {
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
	wo, active := activeOwnersRaw(c, r.typ, true)
	if active == nil {
		return
	}
	r.wo = wo
	r.owner = owner
	r.retire = retire
	r.attached = true
	active[owner] = r
}

func (r *rawBinding) detach() {
	wo, owner, retire := r.wo, r.owner, r.retire
	r.wo, r.owner, r.retire, r.attached = nil, nil, nil, false
	if wo == nil {
		return
	}
	var cleanup runtime.Cleanup
	var shouldRetire bool
	windowsMu.Lock()
	if cur := lookupWindowOwnersLocked(r.wp); cur == wo {
		if active := wo.byType[r.typ]; active != nil && active[owner] == r {
			delete(active, owner)
			if len(active) == 0 {
				delete(wo.byType, r.typ)
			}
			cleanup = pruneWindowOwnersLocked(r.wp, wo)
			shouldRetire = true
		}
	}
	windowsMu.Unlock()
	cleanup.Stop()
	if shouldRetire && retire != nil {
		retire(owner)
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
// active mount per owner in a window. Keys that cannot be compared or do
// not equal themselves are ignored.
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
