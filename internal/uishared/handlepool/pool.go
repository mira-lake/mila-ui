// Package handlepool tracks retained native element slots with automatic
// unmount cleanup and cancellable focus delivery.
package handlepool

import (
	"runtime"
	"sync"
	"weak"

	"github.com/egoist/mygo/ui"
)

type heldFocusRecord struct {
	ticket  uint64
	cleanup runtime.Cleanup
}

var (
	heldFocusMu    sync.Mutex
	heldFocusSeq   uint64
	heldFocusByWin = map[weak.Pointer[ui.Context]]*heldFocusRecord{}
)

func deleteHeldFocusWin(wp weak.Pointer[ui.Context]) {
	heldFocusMu.Lock()
	delete(heldFocusByWin, wp)
	heldFocusMu.Unlock()
}

func claimHeldFocus(c *ui.Context) uint64 {
	if c == nil {
		return 0
	}
	wp := weak.Make(c)
	heldFocusMu.Lock()
	heldFocusSeq++
	ticket := heldFocusSeq
	rec := heldFocusByWin[wp]
	if rec == nil {
		rec = &heldFocusRecord{}
		rec.cleanup = runtime.AddCleanup(c, deleteHeldFocusWin, wp)
		heldFocusByWin[wp] = rec
	}
	rec.ticket = ticket
	heldFocusMu.Unlock()
	return ticket
}

func clearWindowHeldFocus(c *ui.Context) {
	if c == nil {
		return
	}
	wp := weak.Make(c)
	var cleanup runtime.Cleanup
	heldFocusMu.Lock()
	if rec := heldFocusByWin[wp]; rec != nil {
		cleanup = rec.cleanup
		delete(heldFocusByWin, wp)
	}
	heldFocusMu.Unlock()
	cleanup.Stop()
}

func consumeHeldFocusTicket(wp weak.Pointer[ui.Context], ticket uint64) bool {
	if ticket == 0 || wp == (weak.Pointer[ui.Context]{}) {
		return false
	}
	var cleanup runtime.Cleanup
	matched := false
	heldFocusMu.Lock()
	if rec := heldFocusByWin[wp]; rec != nil && rec.ticket == ticket {
		matched = true
		cleanup = rec.cleanup
		delete(heldFocusByWin, wp)
	}
	heldFocusMu.Unlock()
	if matched {
		cleanup.Stop()
	}
	return matched
}

// disarmHeldFocus cancels an engine-deferred AfterExits focus targeting el
// without disturbing whatever element currently holds focus. When el (or an
// ancestor) is still held waiting for exiting siblings, focusing a hidden,
// disabled child replaces the engine's pending AfterExits target with that
// child, which is rejected when exits finish. When el is not held, Focus
// rejects the hidden, disabled child before touching focus or any other
// pending AfterExits target.
func disarmHeldFocus(el ui.Element, cache *ui.Element) {
	if !el.Valid() || ui.Untrack(el.Focused) {
		return
	}
	if !cache.Valid() {
		*cache = createDisarmChild(el)
	}
	if cache.Valid() {
		cache.Focus()
	}
}

func createDisarmChild(parent ui.Element) (child ui.Element) {
	defer func() {
		// Plain leaf text elements reject child boxes; nothing to disarm there
		// if a child cannot be attached.
		if recover() != nil {
			child = ui.Element{}
		}
	}()
	parent.Children(func() {
		child = ui.Box().
			Disabled(true).
			Hidden(true).
			AccessHidden(true).
			IgnoreInput(true)
	})
	return child
}

func cloneFocusOptions(opts []ui.FocusOptions, name string) []ui.FocusOptions {
	if len(opts) > 1 {
		panic("handlepool: " + name + " takes at most one ui.FocusOptions")
	}
	if len(opts) == 0 {
		return nil
	}
	return []ui.FocusOptions{opts[0]}
}

// Slot holds a single retained ui.Element reference for its mounted lifetime
// and coordinates cancellable one-shot focus delivery across mount boundaries,
// including elements held back by Transition.AfterExits. Clearing on unmount or
// Release prevents long-lived state from pinning a window context. For
// persistent desired-focus signals, prefer ui.Element.FocusBind. Its zero value
// is ready to use on the UI thread.
type Slot struct {
	el           ui.Element
	c            *ui.Context
	disarmEl     ui.Element
	heldEl       ui.Element
	heldWin      weak.Pointer[ui.Context]
	heldTicket   uint64
	focusGen     uint64
	pendingFocus bool
	pendingOpts  []ui.FocusOptions
}

func (s *Slot) disarmPendingHeld() {
	if s.heldTicket == 0 {
		return
	}
	el, wp, ticket := s.heldEl, s.heldWin, s.heldTicket
	s.heldEl = ui.Element{}
	s.heldWin = weak.Pointer[ui.Context]{}
	s.heldTicket = 0
	if !consumeHeldFocusTicket(wp, ticket) || !el.Valid() {
		return
	}
	var cache *ui.Element
	var local ui.Element
	if s.el == el {
		cache = &s.disarmEl
	} else {
		cache = &local
	}
	disarmHeldFocus(el, cache)
}

func (s *Slot) deliverFocus(c *ui.Context, el ui.Element, opts []ui.FocusOptions) bool {
	el.Focus(opts...)
	if ui.Untrack(el.Focused) {
		s.heldEl = ui.Element{}
		s.heldWin = weak.Pointer[ui.Context]{}
		s.heldTicket = 0
		clearWindowHeldFocus(c)
		return true
	}
	if c != nil && el.Valid() {
		s.heldEl = el
		s.heldWin = weak.Make(c)
		s.heldTicket = claimHeldFocus(c)
	}
	return false
}

// Bind attaches el to s for the active reactive owner's lifetime and returns
// el. On unmount, s drops its reference only if el is still the bound element,
// so delayed exit cleanup cannot clear a replacement mount. Any pending
// RequestFocus on s is delivered once after the current build settles unless
// canceled or superseded.
func (s *Slot) Bind(el ui.Element) ui.Element {
	if s == nil || !el.Valid() {
		return el
	}
	c := ui.Current()
	if s.el != el {
		if s.heldTicket != 0 && s.heldEl != el {
			s.disarmPendingHeld()
		}
		s.el = el
		s.c = c
		s.disarmEl = ui.Element{}
		ui.OnCleanup(func() {
			if s.el == el {
				s.el = ui.Element{}
				s.c = nil
				s.disarmEl = ui.Element{}
			}
			if s.heldEl == el {
				s.disarmPendingHeld()
			}
		})
	} else {
		s.c = c
	}
	if s.pendingFocus {
		gen := s.focusGen
		opts := s.pendingOpts
		s.pendingFocus = false
		s.pendingOpts = nil
		c.Post(func() {
			if s.focusGen == gen {
				if cur := s.Element(); cur.Valid() {
					s.deliverFocus(s.c, cur, opts)
				}
			}
		})
	}
	return el
}

// Element returns the currently mounted element if still valid, or the zero
// ui.Element after clearing any stale reference.
func (s *Slot) Element() ui.Element {
	if s == nil {
		return ui.Element{}
	}
	if s.el.Valid() {
		return s.el
	}
	if s.el != (ui.Element{}) || s.c != nil {
		s.el = ui.Element{}
		s.c = nil
		s.disarmEl = ui.Element{}
	}
	return ui.Element{}
}

// Valid reports whether s currently holds a mounted element.
func (s *Slot) Valid() bool {
	return s.Element().Valid()
}

// Bounds returns the visual window bounds of the bound element, or the zero
// rect when unbound.
func (s *Slot) Bounds() ui.Rect {
	return s.Element().Bounds()
}

// layoutBounds returns the layout bounds of the bound element, or the zero
// rect when unbound.
func (s *Slot) layoutBounds() ui.Rect {
	return s.Element().LayoutBounds()
}

// Focused reports whether the bound element has keyboard focus. When called
// inside a binding, memo, or effect while bound, it subscribes to focus
// changes.
func (s *Slot) Focused() bool {
	return s.Element().Focused()
}

// focusWithin reports whether the bound element or a descendant has keyboard
// focus. When called inside a binding, memo, or effect while bound, it
// subscribes to focus changes.
func (s *Slot) focusWithin() bool {
	return s.Element().FocusWithin()
}

// Focus cancels any pending deferred focus request and immediately focuses the
// bound element if valid. It reports whether the element holds focus afterward.
// If the element is held back by Transition.AfterExits, Focus returns false and
// the pending handoff remains cancellable via CancelFocus or Release until the
// exit transition finishes.
func (s *Slot) Focus(opts ...ui.FocusOptions) bool {
	if len(opts) > 1 {
		panic("handlepool: Focus takes at most one ui.FocusOptions")
	}
	if s == nil {
		return false
	}
	s.CancelFocus()
	el := s.Element()
	if !el.Valid() {
		return false
	}
	return s.deliverFocus(s.c, el, opts)
}

// RequestFocus schedules keyboard focus for s once its current build or batch
// settles, or upon its next Bind if not currently mounted. Calling CancelFocus,
// Release, Focus, or another RequestFocus supersedes the pending request,
// including an AfterExits handoff whose sibling exits have not finished yet.
func (s *Slot) RequestFocus(opts ...ui.FocusOptions) {
	copied := cloneFocusOptions(opts, "RequestFocus")
	if s == nil {
		return
	}
	s.disarmPendingHeld()
	s.focusGen++
	gen := s.focusGen
	if el := s.Element(); el.Valid() && s.c != nil {
		s.pendingFocus = false
		s.pendingOpts = nil
		c := s.c
		c.Post(func() {
			if s.focusGen == gen {
				if cur := s.Element(); cur.Valid() {
					s.deliverFocus(s.c, cur, copied)
				}
			}
		})
		return
	}
	s.pendingFocus = true
	s.pendingOpts = copied
}

// CancelFocus discards any pending, posted, or AfterExits-held focus request
// on s.
func (s *Slot) CancelFocus() {
	if s == nil {
		return
	}
	s.focusGen++
	s.pendingFocus = false
	s.pendingOpts = nil
	s.disarmPendingHeld()
}

// Release cancels any pending focus request and detaches the currently bound
// element so s retains no window context and cannot transfer focus to a later
// occupant.
func (s *Slot) Release() {
	if s == nil {
		return
	}
	s.CancelFocus()
	s.el = ui.Element{}
	s.c = nil
	s.disarmEl = ui.Element{}
}

type slotEntry struct {
	el       ui.Element
	c        *ui.Context
	disarmEl ui.Element
}

// Slots tracks a keyed collection of retained ui.Element references with
// automatic unmount cleanup and cancellable focus delivery, including elements
// held back by Transition.AfterExits. Clearing, pruning, or delivering focus
// drops stale references and keys so dynamic item turnover never leaks memory
// or pins a window context. Its zero value is ready to use on the UI thread.
type Slots[K comparable] struct {
	entries        map[K]slotEntry
	focusGen       uint64
	hasFocusTarget bool
	focusKey       K
	pendingFocus   bool
	pendingOpts    []ui.FocusOptions
	hasHeldKey     bool
	heldKey        K
	heldEl         ui.Element
	heldWin        weak.Pointer[ui.Context]
	heldTicket     uint64
}

func (s *Slots[K]) clearFocusTarget(gen uint64) {
	if s.focusGen != gen {
		return
	}
	var zero K
	s.hasFocusTarget = false
	s.focusKey = zero
	s.pendingFocus = false
	s.pendingOpts = nil
}

func (s *Slots[K]) disarmPendingHeld() {
	if s.heldTicket == 0 {
		return
	}
	var zero K
	key, hasKey := s.heldKey, s.hasHeldKey
	el, wp, ticket := s.heldEl, s.heldWin, s.heldTicket
	s.hasHeldKey = false
	s.heldKey = zero
	s.heldEl = ui.Element{}
	s.heldWin = weak.Pointer[ui.Context]{}
	s.heldTicket = 0
	if !consumeHeldFocusTicket(wp, ticket) || !el.Valid() {
		return
	}
	if hasKey {
		if entry, ok := s.entries[key]; ok && entry.el == el {
			disarmHeldFocus(el, &entry.disarmEl)
			s.entries[key] = entry
			return
		}
	}
	var local ui.Element
	disarmHeldFocus(el, &local)
}

func (s *Slots[K]) deliverFocus(key K, c *ui.Context, el ui.Element, opts []ui.FocusOptions) bool {
	el.Focus(opts...)
	if ui.Untrack(el.Focused) {
		var zero K
		s.hasHeldKey = false
		s.heldKey = zero
		s.heldEl = ui.Element{}
		s.heldWin = weak.Pointer[ui.Context]{}
		s.heldTicket = 0
		clearWindowHeldFocus(c)
		return true
	}
	if c != nil && el.Valid() {
		s.hasHeldKey = true
		s.heldKey = key
		s.heldEl = el
		s.heldWin = weak.Make(c)
		s.heldTicket = claimHeldFocus(c)
	}
	return false
}

// Bind associates key with el for the active reactive owner's lifetime and
// returns el. On unmount, key is removed only if el is still the bound element
// for key. Any pending RequestFocus targeting key is delivered once after the
// current build settles unless canceled or superseded.
func (s *Slots[K]) Bind(key K, el ui.Element) ui.Element {
	if s == nil || !el.Valid() {
		return el
	}
	c := ui.Current()
	if s.entries == nil {
		s.entries = make(map[K]slotEntry)
	}
	prev, exists := s.entries[key]
	if exists && prev.el == el {
		prev.c = c
		s.entries[key] = prev
	} else {
		if s.heldTicket != 0 && s.hasHeldKey && s.heldKey == key && s.heldEl != el {
			s.disarmPendingHeld()
		}
		s.entries[key] = slotEntry{el: el, c: c}
		ui.OnCleanup(func() {
			if cur, ok := s.entries[key]; ok && cur.el == el {
				delete(s.entries, key)
				if len(s.entries) == 0 {
					s.entries = nil
				}
				// Drop any non-pending target reference to an unmounted key while
				// preserving an explicit RequestFocus waiting for a remount.
				if s.hasFocusTarget && !s.pendingFocus && s.focusKey == key {
					var zero K
					s.hasFocusTarget = false
					s.focusKey = zero
				}
			}
			if s.heldTicket != 0 && s.heldEl == el {
				s.disarmPendingHeld()
			}
		})
	}
	if s.pendingFocus && s.hasFocusTarget && s.focusKey == key {
		gen := s.focusGen
		opts := s.pendingOpts
		s.pendingFocus = false
		s.pendingOpts = nil
		c.Post(func() {
			if s.focusGen != gen {
				return
			}
			if cur, ok := s.Get(key); ok {
				entry := s.entries[key]
				s.deliverFocus(key, entry.c, cur, opts)
			}
			s.clearFocusTarget(gen)
		})
	}
	return el
}

// Get returns the currently mounted element for key if valid, lazily pruning
// any stale entry.
func (s *Slots[K]) Get(key K) (ui.Element, bool) {
	if s == nil || len(s.entries) == 0 {
		return ui.Element{}, false
	}
	entry, ok := s.entries[key]
	if !ok {
		return ui.Element{}, false
	}
	if !entry.el.Valid() {
		delete(s.entries, key)
		if len(s.entries) == 0 {
			s.entries = nil
		}
		if s.hasHeldKey && s.heldKey == key && s.heldEl == entry.el {
			s.disarmPendingHeld()
		}
		return ui.Element{}, false
	}
	return entry.el, true
}

// bounds returns the visual window bounds of the element bound to key, or the
// zero rect when unbound.
func (s *Slots[K]) bounds(key K) ui.Rect {
	el, _ := s.Get(key)
	return el.Bounds()
}

// layoutBounds returns the layout bounds of the element bound to key, or the
// zero rect when unbound.
func (s *Slots[K]) layoutBounds(key K) ui.Rect {
	el, _ := s.Get(key)
	return el.LayoutBounds()
}

// Focused reports whether the element bound to key has keyboard focus. When
// called inside a binding, memo, or effect while bound, it subscribes to focus
// changes.
func (s *Slots[K]) Focused(key K) bool {
	el, _ := s.Get(key)
	return el.Focused()
}

// focusWithin reports whether the element bound to key or a descendant has
// keyboard focus. When called inside a binding, memo, or effect while bound,
// it subscribes to focus changes.
func (s *Slots[K]) focusWithin(key K) bool {
	el, _ := s.Get(key)
	return el.FocusWithin()
}

// Focus cancels any pending deferred focus request and immediately focuses the
// element bound to key if valid. It reports whether the element holds focus
// afterward. If the element is held back by Transition.AfterExits, Focus
// returns false and the pending handoff remains cancellable via CancelFocus,
// Delete, Prune, or Clear until the exit transition finishes.
func (s *Slots[K]) Focus(key K, opts ...ui.FocusOptions) bool {
	if len(opts) > 1 {
		panic("handlepool: Focus takes at most one ui.FocusOptions")
	}
	if s == nil {
		return false
	}
	s.CancelFocus()
	el, ok := s.Get(key)
	if !ok {
		return false
	}
	entry := s.entries[key]
	return s.deliverFocus(key, entry.c, el, opts)
}

// RequestFocus schedules keyboard focus for key once the current build or
// batch settles, or upon the next Bind for key if not currently mounted. Any
// earlier pending, posted, or AfterExits-held focus request on s is superseded.
func (s *Slots[K]) RequestFocus(key K, opts ...ui.FocusOptions) {
	copied := cloneFocusOptions(opts, "RequestFocus")
	if s == nil {
		return
	}
	s.disarmPendingHeld()
	s.focusGen++
	gen := s.focusGen
	s.hasFocusTarget = true
	s.focusKey = key
	if entry, ok := s.entries[key]; ok {
		if entry.el.Valid() && entry.c != nil {
			s.pendingFocus = false
			s.pendingOpts = nil
			entry.c.Post(func() {
				if s.focusGen != gen {
					return
				}
				if cur, ok := s.Get(key); ok {
					curEntry := s.entries[key]
					s.deliverFocus(key, curEntry.c, cur, copied)
				}
				s.clearFocusTarget(gen)
			})
			return
		}
		delete(s.entries, key)
		if len(s.entries) == 0 {
			s.entries = nil
		}
	}
	s.pendingFocus = true
	s.pendingOpts = copied
}

// CancelFocus discards any pending, posted, or AfterExits-held focus request
// on s.
func (s *Slots[K]) CancelFocus() {
	if s == nil {
		return
	}
	var zero K
	s.focusGen++
	s.hasFocusTarget = false
	s.focusKey = zero
	s.pendingFocus = false
	s.pendingOpts = nil
	s.disarmPendingHeld()
}

// deleteKey detaches key and cancels any pending or AfterExits-held focus request
// targeting key.
func (s *Slots[K]) deleteKey(key K) {
	if s == nil {
		return
	}
	if s.hasFocusTarget && s.focusKey == key {
		s.CancelFocus()
	} else if s.heldTicket != 0 && s.hasHeldKey && s.heldKey == key {
		s.disarmPendingHeld()
	}
	if len(s.entries) == 0 {
		return
	}
	delete(s.entries, key)
	if len(s.entries) == 0 {
		s.entries = nil
	}
}

// prune removes every entry that is no longer valid or for which keep returns
// false, canceling any pending or AfterExits-held focus targeting a removed
// key. If keep is nil, only invalid entries are removed.
func (s *Slots[K]) prune(keep func(K) bool) {
	if s == nil {
		return
	}
	if s.hasFocusTarget && keep != nil && !keep(s.focusKey) {
		s.CancelFocus()
	}
	if s.heldTicket != 0 && s.hasHeldKey && (!s.heldEl.Valid() || (keep != nil && !keep(s.heldKey))) {
		s.disarmPendingHeld()
	}
	for k, entry := range s.entries {
		if !entry.el.Valid() || (keep != nil && !keep(k)) {
			if s.hasFocusTarget && s.focusKey == k {
				s.CancelFocus()
			}
			delete(s.entries, k)
		}
	}
	if len(s.entries) == 0 {
		s.entries = nil
	}
}

// Clear cancels any pending focus request and removes all bound entries so s
// retains no window contexts or stale keys.
func (s *Slots[K]) Clear() {
	if s == nil {
		return
	}
	s.CancelFocus()
	s.entries = nil
}

// lenSlots returns the number of currently valid bound entries, pruning stale
// entries first.
func (s *Slots[K]) lenSlots() int {
	if s == nil {
		return 0
	}
	s.prune(nil)
	return len(s.entries)
}
