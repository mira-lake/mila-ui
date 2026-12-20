package overlay

import (
	"reflect"
	"runtime"
	"sync"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// --- Unified per-window weak-keyed, weak-valued registry ---
//
// Global winTables holds only weak pointers to both *ui.Context and *winTable.
// Active window-owned cleanups and element callbacks keep *winTable alive while
// the window is reachable; dropping a window reference without explicit unmount
// or Close lets Go GC collect both *ui.Context and *winTable and clear the key.

type submenuSlotKey struct {
	id  uint64
	typ reflect.Type
}

type winTable struct {
	rowHovers  map[uint64]*ui.Signal[bool]
	probes     map[uint64]*anchorProbe
	keyHubs    map[uint64]weak.Pointer[scopeKeyHub]
	lifecycles map[uint64]*ui.Signal[bool]
	submenus   map[submenuSlotKey]any
	cleanup    runtime.Cleanup
}

func (t *winTable) sweepKeyHubsLocked() {
	for id, wp := range t.keyHubs {
		if wp.Value() == nil {
			delete(t.keyHubs, id)
		}
	}
}

func (t *winTable) empty() bool {
	t.sweepKeyHubsLocked()
	return len(t.rowHovers) == 0 && len(t.probes) == 0 && len(t.keyHubs) == 0 && len(t.lifecycles) == 0 && len(t.submenus) == 0
}

type winCleanupKey struct {
	wp weak.Pointer[ui.Context]
	wt weak.Pointer[winTable]
}

var (
	winMu     sync.Mutex
	winTables = map[weak.Pointer[ui.Context]]weak.Pointer[winTable]{}
)

func deleteWinTable(k winCleanupKey) {
	winMu.Lock()
	if cur, ok := winTables[k.wp]; ok && cur == k.wt {
		delete(winTables, k.wp)
	}
	winMu.Unlock()
}

func lookupWinTableLocked(wp weak.Pointer[ui.Context]) *winTable {
	wt, ok := winTables[wp]
	if !ok {
		return nil
	}
	tbl := wt.Value()
	if tbl == nil {
		delete(winTables, wp)
		return nil
	}
	return tbl
}

func getOrCreateWinTableLocked(c *ui.Context, wp weak.Pointer[ui.Context]) *winTable {
	if tbl := lookupWinTableLocked(wp); tbl != nil {
		return tbl
	}
	tbl := &winTable{}
	wt := weak.Make(tbl)
	tbl.cleanup = runtime.AddCleanup(c, deleteWinTable, winCleanupKey{wp: wp, wt: wt})
	winTables[wp] = wt
	return tbl
}

func pruneWinTableLocked(wp weak.Pointer[ui.Context], tbl *winTable) runtime.Cleanup {
	if tbl == nil || !tbl.empty() {
		return runtime.Cleanup{}
	}
	if cur, ok := winTables[wp]; ok && cur.Value() == tbl {
		delete(winTables, wp)
	}
	return tbl.cleanup
}

func winTableCount() int {
	winMu.Lock()
	n := len(winTables)
	winMu.Unlock()
	return n
}

// --- Non-clobbering InputHub ---

type inputObserverEntry struct {
	active bool
	fn     func(ui.InputEvent)
}

// InputHub multiplexes ui.InputEvent observations without overwriting native
// ObserveInput slots on caller elements. Mount a dedicated bubble-path wrapper
// via Wrap (recommended when mixing native and shared observers on the same
// container in any order), or wire Dispatch explicitly onto a host element that
// owns its single ObserveInput slot.
type InputHub struct {
	entries []*inputObserverEntry
}

// NewInputHub creates a reusable input observer multiplexer.
func NewInputHub() *InputHub {
	return &InputHub{}
}

// Wrap mounts a tracker-owned pass-through container that exclusively owns its
// own ObserveInput slot on the bubble path around build. Caller elements inside
// or around Wrap remain free to install native ObserveInput callbacks in any
// order without clobbering h.
func (h *InputHub) Wrap(build func()) ui.Element {
	box := ui.Box().PassThrough(true)
	if h != nil {
		box.ObserveInput(func(ev ui.InputEvent) { h.Dispatch(ev) })
	}
	if build != nil {
		box.Children(build)
	}
	return box
}

// Dispatch delivers ev to all currently active observers in registration order.
// An observer unregistered during dispatch is skipped immediately; an observer
// registered during dispatch starts receiving events on the next Dispatch call.
func (h *InputHub) Dispatch(ev ui.InputEvent) {
	if h == nil || len(h.entries) == 0 {
		return
	}
	var buf [8]*inputObserverEntry
	entries := append(buf[:0], h.entries...)
	for _, entry := range entries {
		if entry != nil && entry.active && entry.fn != nil {
			entry.fn(ev)
		}
	}
}

// Observe registers fn on h and automatically removes it when the active
// reactive owner unmounts or when the returned unregister callback is called.
func (h *InputHub) Observe(fn func(ui.InputEvent)) (unregister func()) {
	if h == nil || fn == nil {
		return func() {}
	}
	entry := &inputObserverEntry{active: true, fn: fn}
	h.entries = append(h.entries, entry)

	var once sync.Once
	remove := func() {
		once.Do(func() {
			entry.active = false
			entry.fn = nil
			for i, cur := range h.entries {
				if cur == entry {
					copy(h.entries[i:], h.entries[i+1:])
					h.entries[len(h.entries)-1] = nil
					h.entries = h.entries[:len(h.entries)-1]
					break
				}
			}
			if len(h.entries) == 0 {
				h.entries = nil
			}
		})
	}
	ui.OnCleanup(remove)
	return remove
}

// --- Non-clobbering HoverHub ---

// ShareRowHover exposes a row's native hover signal to its inline controls.
// The row owns the registration, so actions can come and go independently.
func ShareRowHover(row ui.Element, hovered *ui.Signal[bool]) {
	if !row.Valid() || hovered == nil {
		return
	}
	c, id := ui.Current(), row.ID()
	wp := weak.Make(c)
	winMu.Lock()
	tbl := getOrCreateWinTableLocked(c, wp)
	if tbl.rowHovers == nil {
		tbl.rowHovers = make(map[uint64]*ui.Signal[bool])
	}
	tbl.rowHovers[id] = hovered
	winMu.Unlock()
	ui.OnCleanup(func() {
		var stop runtime.Cleanup
		winMu.Lock()
		if tbl.rowHovers[id] == hovered {
			delete(tbl.rowHovers, id)
			stop = pruneWinTableLocked(wp, tbl)
		}
		winMu.Unlock()
		stop.Stop()
	})
}

// RowHover returns the hover source shared by this row, if any.
func RowHover(row ui.Element) ui.Reader[bool] {
	if !row.Valid() {
		return nil
	}
	wp, id := weak.Make(ui.Current()), row.ID()
	winMu.Lock()
	defer winMu.Unlock()
	if tbl := lookupWinTableLocked(wp); tbl != nil {
		if hovered := tbl.rowHovers[id]; hovered != nil {
			return hovered
		}
	}
	return nil
}

type hoverObserverEntry struct {
	active bool
	fn     func(bool)
}

// HoverHub multiplexes pointer hover transitions without overwriting native
// OnHover slots on caller elements. Wire Dispatch explicitly onto a host
// element that owns its single OnHover slot.
type HoverHub struct {
	entries    []*hoverObserverEntry
	hovered    bool
	hoveredSig *ui.Signal[bool]
}

// NewHoverHub creates a reusable hover state multiplexer.
func NewHoverHub() *HoverHub {
	return &HoverHub{hoveredSig: ui.NewSignal(false)}
}

// wrap mounts a tracker-owned container that exclusively owns its own OnHover
// slot around build. Child host elements inside wrap remain free to install
// native OnHover callbacks in any order without clobbering h.
func (h *HoverHub) wrap(build func()) ui.Element {
	box := ui.Box()
	if h != nil {
		box.OnHover(func(in bool) { h.Dispatch(in) })
	}
	if build != nil {
		box.Children(build)
	}
	return box
}

// Dispatch updates the hub's hover state and notifies all currently active
// subscribers in registration order. A subscriber removed during dispatch is
// skipped immediately; a subscriber added during dispatch waits for the next
// transition.
func (h *HoverHub) Dispatch(in bool) {
	if h == nil {
		return
	}
	h.hovered = in
	if h.hoveredSig != nil && h.hoveredSig.Peek() != in {
		h.hoveredSig.Set(in)
	}
	if len(h.entries) == 0 {
		return
	}
	var buf [8]*hoverObserverEntry
	entries := append(buf[:0], h.entries...)
	for _, entry := range entries {
		if entry != nil && entry.active && entry.fn != nil {
			entry.fn(in)
		}
	}
}

// Hovered returns a reactive reader of the hub's current hover state.
func (h *HoverHub) Hovered() ui.Reader[bool] {
	if h == nil {
		return ui.NewSignal(false)
	}
	if h.hoveredSig == nil {
		h.hoveredSig = ui.NewSignal(h.hovered)
	}
	return h.hoveredSig
}

// Subscribe registers fn on h, returning the current hover state and an
// unregister callback. Subscriptions are also removed automatically on
// ui.OnCleanup.
func (h *HoverHub) Subscribe(fn func(bool)) (initial bool, unregister func()) {
	if h == nil || fn == nil {
		return false, func() {}
	}
	entry := &hoverObserverEntry{active: true, fn: fn}
	h.entries = append(h.entries, entry)
	initial = h.hovered

	var once sync.Once
	remove := func() {
		once.Do(func() {
			entry.active = false
			entry.fn = nil
			for i, cur := range h.entries {
				if cur == entry {
					copy(h.entries[i:], h.entries[i+1:])
					h.entries[len(h.entries)-1] = nil
					h.entries = h.entries[:len(h.entries)-1]
					break
				}
			}
			if len(h.entries) == 0 {
				h.entries = nil
			}
		})
	}
	ui.OnCleanup(remove)
	return initial, remove
}

// --- Shared per-scope OnKey multiplexer (prevents beforeKey chain growth) ---

type keyEntry struct {
	active bool
	fn     func(ui.KeyEvent) bool
}

type scopeKeyHub struct {
	entries []*keyEntry
}

func (h *scopeKeyHub) dispatch(k ui.KeyEvent) bool {
	if h == nil || len(h.entries) == 0 {
		return false
	}
	var buf [8]*keyEntry
	entries := append(buf[:0], h.entries...)
	// Iterate LIFO to preserve native OnKey (beforeKey) precedence.
	for i := len(entries) - 1; i >= 0; i-- {
		entry := entries[i]
		if entry != nil && entry.active && entry.fn != nil && entry.fn(k) {
			return true
		}
	}
	return false
}

func registerScopeKey(c *ui.Context, scope ui.Element, fn func(ui.KeyEvent) bool) (unregister func()) {
	if c == nil || !scope.Valid() || fn == nil {
		return func() {}
	}
	wp := weak.Make(c)
	id := scope.ID()
	entry := &keyEntry{active: true, fn: fn}

	winMu.Lock()
	tbl := getOrCreateWinTableLocked(c, wp)
	tbl.sweepKeyHubsLocked()
	if tbl.keyHubs == nil {
		tbl.keyHubs = map[uint64]weak.Pointer[scopeKeyHub]{}
	}
	var hub *scopeKeyHub
	if existing, ok := tbl.keyHubs[id]; ok {
		hub = existing.Value()
	}
	first := hub == nil
	if first {
		hub = &scopeKeyHub{}
		tbl.keyHubs[id] = weak.Make(hub)
	}
	hub.entries = append(hub.entries, entry)
	winMu.Unlock()

	if first {
		// Install ONE forwarding handler on scope (SDK OnKey chains via
		// beforeKey, so native scope.OnKey handlers stay intact in both orders).
		// Keep hub strongly reachable only through scope's own OnKey slot.
		scope.OnKey(func(k ui.KeyEvent) bool { return hub.dispatch(k) })
	}

	var once sync.Once
	remove := func() {
		once.Do(func() {
			entry.active = false
			entry.fn = nil
			var stop runtime.Cleanup
			winMu.Lock()
			for i, cur := range hub.entries {
				if cur == entry {
					copy(hub.entries[i:], hub.entries[i+1:])
					hub.entries[len(hub.entries)-1] = nil
					hub.entries = hub.entries[:len(hub.entries)-1]
					break
				}
			}
			if len(hub.entries) == 0 {
				hub.entries = nil
				if !scope.Valid() {
					if curTbl := lookupWinTableLocked(wp); curTbl == tbl {
						delete(curTbl.keyHubs, id)
						stop = pruneWinTableLocked(wp, curTbl)
					}
				}
			}
			winMu.Unlock()
			stop.Stop()
		})
	}
	ui.OnCleanup(remove)
	return remove
}

func scopeKeyEntryCount(c *ui.Context, scope ui.Element) int {
	if c == nil || !scope.Valid() {
		return 0
	}
	wp := weak.Make(c)
	id := scope.ID()
	winMu.Lock()
	var n int
	if tbl := lookupWinTableLocked(wp); tbl != nil {
		if kh, ok := tbl.keyHubs[id]; ok {
			if hub := kh.Value(); hub != nil {
				n = len(hub.entries)
			}
		}
	}
	winMu.Unlock()
	return n
}

// --- Anchor branch lifecycle notification & AnchorSlot ---

// BindAnchorLifecycle binds el's branch disposal to the active reactive owner
// (such as a ui.Show branch) so window-scoped WatchAnchor, WatchAnchorLayout,
// and HoverDwell observers retire immediately when el unmounts without needing
// a manual guard call. Returns el for chaining.
func BindAnchorLifecycle(el ui.Element) ui.Element {
	if !el.Valid() {
		return el
	}
	c := ui.Current()
	wp := weak.Make(c)
	id := el.ID()

	winMu.Lock()
	tbl := getOrCreateWinTableLocked(c, wp)
	if tbl.lifecycles == nil {
		tbl.lifecycles = map[uint64]*ui.Signal[bool]{}
	}
	sig := tbl.lifecycles[id]
	if sig == nil {
		sig = ui.NewSignal(true)
		tbl.lifecycles[id] = sig
	}
	winMu.Unlock()

	ui.OnCleanup(func() {
		var stop runtime.Cleanup
		winMu.Lock()
		if curTbl := lookupWinTableLocked(wp); curTbl == tbl {
			if curTbl.lifecycles[id] == sig {
				delete(curTbl.lifecycles, id)
			}
			if kh, ok := curTbl.keyHubs[id]; ok {
				if hub := kh.Value(); hub == nil || len(hub.entries) == 0 {
					delete(curTbl.keyHubs, id)
				}
			}
			stop = pruneWinTableLocked(wp, curTbl)
		}
		winMu.Unlock()
		stop.Stop()
		if sig.Peek() {
			sig.Set(false)
		}
	})
	return el
}

func lookupAnchorLifecycle(c *ui.Context, el ui.Element) ui.Reader[bool] {
	if c == nil || !el.Valid() {
		return nil
	}
	wp := weak.Make(c)
	id := el.ID()
	winMu.Lock()
	var sig *ui.Signal[bool]
	if tbl := lookupWinTableLocked(wp); tbl != nil {
		sig = tbl.lifecycles[id]
	}
	winMu.Unlock()
	if sig == nil {
		return nil
	}
	return sig
}

// AnchorSlot tracks a mounted anchor ui.Element across ui.Show / ui.Dynamic
// mount and unmount cycles and implements ui.Reader[ui.Element]. Call Bind
// inside the anchor's own reactive branch; when that branch unmounts, the slot
// clears back to the zero ui.Element automatically so longer-lived WatchAnchor
// and WatchAnchorLayout observers retire with zero manual guard calls.
type AnchorSlot struct {
	cur ui.Element
	sig *ui.Signal[ui.Element]
}

// NewAnchorSlot creates an empty AnchorSlot ready to bind inside a view branch.
func NewAnchorSlot() *AnchorSlot {
	return &AnchorSlot{}
}

func (s *AnchorSlot) ensureSig() *ui.Signal[ui.Element] {
	if s.sig == nil {
		s.sig = ui.NewSignal(s.cur)
	}
	return s.sig
}

// Get reads the currently mounted anchor element and subscribes the active
// reactive computation.
func (s *AnchorSlot) Get() ui.Element {
	if s == nil {
		return ui.Element{}
	}
	return s.ensureSig().Get()
}

// Peek reads the currently mounted anchor element without subscribing.
func (s *AnchorSlot) Peek() ui.Element {
	if s == nil {
		return ui.Element{}
	}
	if s.sig != nil {
		return s.sig.Peek()
	}
	return s.cur
}

// Bind associates el with s for the active reactive owner's lifetime and
// registers el's branch lifecycle cleanup. When the branch unmounts, s clears
// back to the zero ui.Element if el is still the bound element.
func (s *AnchorSlot) Bind(el ui.Element) ui.Element {
	if s == nil || !el.Valid() {
		return el
	}
	BindAnchorLifecycle(el)
	c := ui.Current()
	s.cur = el
	if s.sig != nil && s.sig.Peek() != el {
		// Defer signal write off the mount body so OwnedWrites stays zero when
		// an observer mounted before the anchor's branch.
		c.Post(func() {
			if s.cur == el && s.sig != nil && s.sig.Peek() != el {
				s.sig.Set(el)
			}
		})
	}
	ui.OnCleanup(func() {
		if s.cur == el {
			s.cur = ui.Element{}
			if s.sig != nil && s.sig.Peek() == el {
				s.sig.Set(ui.Element{})
			}
		}
	})
	return el
}

// --- Shared per-anchor inert paint/disabled probe ---

type probeBox struct {
	el ui.Element
}

type probeListener struct {
	active bool
	fn     func(disabled bool)
}

type anchorProbe struct {
	wp          weak.Pointer[ui.Context]
	tbl         *winTable
	id          uint64
	box         weak.Pointer[probeBox]
	paintSeq    uint64
	painted     bool
	disabled    bool
	dispatching bool
	listeners   []*probeListener
}

func (p *anchorProbe) repaint() bool {
	if p == nil {
		return false
	}
	b := p.box.Value()
	if b == nil || !b.el.Valid() {
		return false
	}
	b.el.Repaint()
	return true
}

func (p *anchorProbe) notify(disabled bool) {
	p.paintSeq++
	p.painted = true
	p.disabled = disabled
	if len(p.listeners) == 0 {
		return
	}
	prev := p.dispatching
	p.dispatching = true
	var buf [8]*probeListener
	list := append(buf[:0], p.listeners...)
	for _, l := range list {
		if l != nil && l.active && l.fn != nil {
			l.fn(disabled)
		}
	}
	p.dispatching = prev
}

// ensureAnchorProbe mounts at most one inert, full-bleed child probe inside
// anchor to observe paint execution and ancestor Disabled state without
// touching anchor's Draw or DrawOver slots. Returns nil if anchor is invalid or
// cannot host child nodes (for example a plain Text leaf).
func ensureAnchorProbe(c *ui.Context, anchor ui.Element) *anchorProbe {
	if c == nil || !anchor.Valid() {
		return nil
	}
	wp := weak.Make(c)
	id := anchor.ID()

	var staleStop runtime.Cleanup
	winMu.Lock()
	if tbl := lookupWinTableLocked(wp); tbl != nil {
		if existing := tbl.probes[id]; existing != nil {
			if b := existing.box.Value(); b != nil && b.el.Valid() {
				winMu.Unlock()
				return existing
			}
			delete(tbl.probes, id)
			staleStop = pruneWinTableLocked(wp, tbl)
		}
	}
	winMu.Unlock()
	staleStop.Stop()

	var box *probeBox
	probe := &anchorProbe{wp: wp, id: id}
	mounted := false
	func() {
		defer func() {
			// Leaf text elements reject child boxes; return nil so callers fail
			// closed unless an explicit Disabled reader is supplied.
			_ = recover()
		}()
		anchor.Children(func() {
			// Keep the paint probe out of deep hit testing so nested controls
			// still observe releases and context clicks. A hit predicate also
			// avoids refreshing the anchor's tooltip while it is mounting.
			el := ui.Box().
				Style(
					s.Position(s.Absolute),
					s.Insets(0),
					s.MinWidth(1),
					s.MinHeight(1),
				).
				HitTest(func(float32, float32, ui.Rect) bool { return false }).
				AccessHidden(true).
				DimDisabled(false)
			box = &probeBox{el: el}
			el.Draw(func(p *ui.Painter, _ ui.Rect) {
				if box == nil || !box.el.Valid() {
					return
				}
				probe.notify(p.Disabled())
			})
			mounted = el.Valid()
		})
	}()
	if !mounted || box == nil {
		return nil
	}
	probe.box = weak.Make(box)

	winMu.Lock()
	tbl := getOrCreateWinTableLocked(c, wp)
	if tbl.probes == nil {
		tbl.probes = map[uint64]*anchorProbe{}
	}
	probe.tbl = tbl
	tbl.probes[id] = probe
	winMu.Unlock()
	return probe
}

func (p *anchorProbe) listen(c *ui.Context, fn func(disabled bool)) (unregister func()) {
	if p == nil || fn == nil {
		return func() {}
	}
	l := &probeListener{active: true, fn: fn}
	p.listeners = append(p.listeners, l)
	// Keep tbl strongly reachable through this active listener's cleanup (not globally).
	tbl := p.tbl
	var once sync.Once
	return func() {
		once.Do(func() {
			l.active = false
			l.fn = nil
			for i, cur := range p.listeners {
				if cur == l {
					copy(p.listeners[i:], p.listeners[i+1:])
					p.listeners[len(p.listeners)-1] = nil
					p.listeners = p.listeners[:len(p.listeners)-1]
					break
				}
			}
			if len(p.listeners) > 0 {
				return
			}
			p.listeners = nil
			var stop runtime.Cleanup
			winMu.Lock()
			if curTbl := lookupWinTableLocked(p.wp); curTbl == tbl && curTbl.probes[p.id] == p {
				delete(curTbl.probes, p.id)
				stop = pruneWinTableLocked(p.wp, curTbl)
			}
			winMu.Unlock()
			stop.Stop()

			// Remove the self-owned probe node immediately so long-lived hosts
			// never accumulate inert probe children or stale map entries.
			if b := p.box.Value(); b != nil && b.el.Valid() {
				if p.dispatching && c != nil {
					el := b.el
					c.Post(func() {
						if el.Valid() {
							el.Remove()
						}
					})
				} else {
					b.el.Remove()
				}
			}
		})
	}
}

func probeWindowCount() int {
	winMu.Lock()
	n := 0
	for _, wt := range winTables {
		if tbl := wt.Value(); tbl != nil && len(tbl.probes) > 0 {
			n++
		}
	}
	winMu.Unlock()
	return n
}

func probeCountFor(c *ui.Context) int {
	if c == nil {
		return 0
	}
	wp := weak.Make(c)
	winMu.Lock()
	var n int
	if tbl := lookupWinTableLocked(wp); tbl != nil {
		n = len(tbl.probes)
	}
	winMu.Unlock()
	return n
}
