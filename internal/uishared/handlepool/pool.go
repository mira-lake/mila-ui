// Package handlepool tracks retained native element slots with automatic
// unmount cleanup and cancellable focus delivery.
package handlepool

import (
	"runtime"
	"strings"
	"sync"
	"weak"

	s "github.com/egoist/mygo/style"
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

// A failed Focus can mean either a rejected request (disabled, hidden
// or inert) or an AfterExits handoff. The engine exposes neither the
// distinction nor its pending target. Give each delayed request a removable
// child target. A rejected child changes nothing, and canceling a held one
// never issues another Focus that could displace a newer handoff.
type heldFocus struct {
	target, child ui.Element
	win           weak.Pointer[ui.Context]
	ticket        uint64
	onDone        func()
}

// A plain Text rejects children. Bind it alongside its relay host so
// both share the same AfterExits ancestor. Probe once while building:
// MyGo exposes neither the element kind nor the pending focus target.
func textRelayHost(el ui.Element) (host ui.Element) {
	defer func() {
		if r := recover(); r != nil {
			if msg, ok := r.(string); !ok || !strings.HasPrefix(msg, "ui: elements go inside a RichText, not a Text:") {
				panic(r)
			}
			// Subscribe before the first frame so a transition on the
			// text itself can be distinguished from one on its parent.
			el.Transitioning()
			host = relayBox()
		}
	}()
	el.Children(func() { ui.Box().Remove() })
	return ui.Element{}
}

func relayBox() ui.Element {
	return ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(1)).
		AccessHidden(true).FocusRing(false).HitTest(func(float32, float32, ui.Rect) bool { return false })
}

func (h *heldFocus) reset() {
	done := h.onDone
	*h = heldFocus{}
	if done != nil {
		done()
	}
}

func (h *heldFocus) cancel() {
	if h.child == (ui.Element{}) {
		return
	}
	consumeHeldFocusTicket(h.win, h.ticket)
	child := h.child
	h.reset()
	child.Remove()
}

// A held subtree is laid out but does not paint until the engine has
// attempted the handoff. A relay that paints without receiving focus was
// rejected or superseded. A hidden subtree never lays out the relay.
func (h *heldFocus) retireUnused(c *ui.Context, child ui.Element) {
	retire := func() {
		if h.child == child && h.ticket == 0 {
			h.cancel()
		}
	}
	child.Draw(func(*ui.Painter, ui.Rect) {
		if h.ticket == 0 {
			c.Post(retire)
		}
	})
	c.Post(func() {
		if h.child != child || h.ticket != 0 || !child.LayoutBounds().Empty() {
			return
		}
		// Scope the layout check to a single frame, even in an event handler.
		checked := ui.NewSignal(false)
		ui.Watch(checked.Get, func(done, _ bool) {
			if !done {
				ui.AfterFrame(func() {
					checked.Set(true)
					if child.LayoutBounds().Empty() {
						retire()
					}
				})
			}
		})
	})
}

func (h *heldFocus) deliver(entry slotEntry, opts []ui.FocusOptions) bool {
	c, el := entry.c, entry.el
	if entry.textHost.Valid() && el.Transitioning().Peek() {
		// A sibling cannot cancel a handoff held by the text itself.
		return false
	}
	el.Focus(opts...)
	focused := ui.Untrack(el.Focused)
	if focused || ui.Untrack(el.FocusWithin) {
		// OnFocus may have handed focus to a nested editor synchronously.
		clearWindowHeldFocus(c)
		return focused
	}
	if c == nil || !el.Valid() {
		return false
	}
	host := el
	if entry.textHost.Valid() {
		host = entry.textHost
	}
	var child ui.Element
	host.Children(func() { child = relayBox() })
	*h = heldFocus{target: el, child: child}
	options := cloneFocusOptions(opts, "Focus")
	child.OnFocus(func(focused bool) {
		if !focused || h.child != child {
			return
		}
		// Claim only the accepted handoff. Let the engine finish its
		// focus-within update before transferring to the original target.
		ticket := claimHeldFocus(c)
		h.win, h.ticket = weak.Make(c), ticket
		c.Post(func() {
			if h.ticket != ticket {
				return
			}
			current := consumeHeldFocusTicket(h.win, ticket)
			h.reset()
			if current && ui.Untrack(child.Focused) && el.Valid() {
				el.Focus(options...)
			}
			child.Remove()
		})
	})
	// A synchronous redirect may also have focused a sibling. The engine
	// queues held requests before checking IgnoreInput, so only a deferred
	// handoff can ever focus this relay.
	child.IgnoreInput(true)
	child.Focus(ui.FocusOptions{PreventScroll: true})
	child.IgnoreInput(false)
	h.retireUnused(c, child)
	return false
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
	slotEntry
	held         heldFocus
	focusGen     uint64
	pendingFocus bool
	pendingOpts  []ui.FocusOptions
}

// Bind attaches el to s for the active reactive owner's lifetime and returns
// el. On unmount, s drops its reference only if el is still the bound element,
// so delayed exit cleanup cannot clear a replacement mount. Any pending
// RequestFocus on s is delivered once after the current build settles unless
// canceled or superseded. Bind plain text in its parent’s build scope and
// apply AfterExits to the container so the relay shares its transition.
// Focus requests while the text itself is transitioning are rejected.
func (s *Slot) Bind(el ui.Element) ui.Element {
	if s == nil || !el.Valid() {
		return el
	}
	c := ui.Current()
	if s.el != el {
		s.held.cancel()
		s.textHost.Remove()
		s.slotEntry = slotEntry{el: el, c: c, textHost: textRelayHost(el)}
		ui.OnCleanup(func() {
			if s.el == el {
				s.slotEntry = slotEntry{}
			}
			if s.held.target == el {
				s.held.cancel()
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
				s.deliverFocus(opts)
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
		s.held.cancel()
		s.textHost.Remove()
		s.slotEntry = slotEntry{}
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

// Focused reports whether the bound element has keyboard focus. When called
// inside a binding, memo, or effect while bound, it subscribes to focus
// changes.
func (s *Slot) Focused() bool {
	return s.Element().Focused()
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
	return s.deliverFocus(opts)
}

func (s *Slot) deliverFocus(opts []ui.FocusOptions) bool {
	el := s.Element()
	if !el.Valid() {
		return false
	}
	return s.held.deliver(s.slotEntry, opts)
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
	s.held.cancel()
	s.focusGen++
	gen := s.focusGen
	if el := s.Element(); el.Valid() && s.c != nil {
		s.pendingFocus = false
		s.pendingOpts = nil
		c := s.c
		c.Post(func() {
			if s.focusGen == gen {
				s.deliverFocus(copied)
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
	s.held.cancel()
}

// Release cancels any pending focus request and detaches the currently bound
// element so s retains no window context and cannot transfer focus to a later
// occupant.
func (s *Slot) Release() {
	if s == nil {
		return
	}
	s.CancelFocus()
	s.textHost.Remove()
	s.slotEntry = slotEntry{}
}

type slotEntry struct {
	el       ui.Element
	c        *ui.Context
	textHost ui.Element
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
	held           heldFocus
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

func (s *Slots[K]) deliverFocus(key K, opts []ui.FocusOptions) bool {
	if _, ok := s.Get(key); !ok {
		return false
	}
	focused := s.held.deliver(s.entries[key], opts)
	if s.held.child.Valid() {
		s.hasHeldKey = true
		s.heldKey = key
		s.held.onDone = func() {
			var zero K
			s.hasHeldKey = false
			s.heldKey = zero
		}
	}
	return focused
}

// Bind associates key with el for the active reactive owner's lifetime and
// returns el. On unmount, key is removed only if el is still the bound element
// for key. Any pending RequestFocus targeting key is delivered once after the
// current build settles unless canceled or superseded. Bind plain text as
// described by Slot.Bind.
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
		if s.hasHeldKey && s.heldKey == key {
			s.held.cancel()
		}
		prev.textHost.Remove()
		s.entries[key] = slotEntry{el: el, c: c, textHost: textRelayHost(el)}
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
				if s.hasHeldKey && s.heldKey == key {
					s.held.cancel()
				}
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
			s.deliverFocus(key, opts)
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
		entry.textHost.Remove()
		delete(s.entries, key)
		if len(s.entries) == 0 {
			s.entries = nil
		}
		if s.hasHeldKey && s.heldKey == key {
			s.held.cancel()
		}
		return ui.Element{}, false
	}
	return entry.el, true
}

// Focused reports whether the element bound to key has keyboard focus. When
// called inside a binding, memo, or effect while bound, it subscribes to focus
// changes.
func (s *Slots[K]) Focused(key K) bool {
	el, _ := s.Get(key)
	return el.Focused()
}

// Focus cancels any pending deferred focus request and immediately focuses the
// element bound to key if valid. It reports whether the element holds focus
// afterward. If the element is held back by Transition.AfterExits, Focus
// returns false and the pending handoff remains cancellable via CancelFocus or
// Clear until the exit transition finishes.
func (s *Slots[K]) Focus(key K, opts ...ui.FocusOptions) bool {
	if len(opts) > 1 {
		panic("handlepool: Focus takes at most one ui.FocusOptions")
	}
	if s == nil {
		return false
	}
	s.CancelFocus()
	return s.deliverFocus(key, opts)
}

// RequestFocus schedules keyboard focus for key once the current build or
// batch settles, or upon the next Bind for key if not currently mounted. Any
// earlier pending, posted, or AfterExits-held focus request on s is superseded.
func (s *Slots[K]) RequestFocus(key K, opts ...ui.FocusOptions) {
	copied := cloneFocusOptions(opts, "RequestFocus")
	if s == nil {
		return
	}
	s.held.cancel()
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
				s.deliverFocus(key, copied)
				s.clearFocusTarget(gen)
			})
			return
		}
		entry.textHost.Remove()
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
	s.held.cancel()
}

// Clear cancels any pending focus request and removes all bound entries so s
// retains no window contexts or stale keys.
func (s *Slots[K]) Clear() {
	if s == nil {
		return
	}
	s.CancelFocus()
	for _, entry := range s.entries {
		entry.textHost.Remove()
	}
	s.entries = nil
}
