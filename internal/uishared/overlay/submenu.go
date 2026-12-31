package overlay

import (
	"reflect"
	"runtime"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

// SubmenuSource supplies the groups of an opened row and the source for its
// own submenus. Indices refer to the parent level in the current build.
type SubmenuSource[G any] func(group, row int) ([]G, SubmenuSource[G])

type submenuSlot[G any] struct {
	Drag       *MenuDrag
	Source     SubmenuSource[G]
	Measure    func(groups []G) (width, prefix float32)
	ReadTarget func(entryID string) any

	// TakeFocusFirst consumes a keyboard request for this opening only.
	TakeFocusFirst func() bool
}

// MenuDrag follows one trigger press across the open panel chain.
type MenuDrag struct {
	triggerID uint64
	press     *menuPress
}

type menuPress struct{ origin *MenuDrag }

// BindMenuDrag observes the press before the native popup takes capture.
func BindMenuDrag(trigger ui.Element, button bool) *MenuDrag {
	drag := MenuDrag{triggerID: trigger.ID()}
	begin := func() { drag.press = &menuPress{origin: &drag} }
	// ObservePress reaches nested buttons, but would make a context catcher intercept clicks.
	if button {
		mount.ObservePress(trigger, func(down bool) {
			if down && drag.press == nil {
				begin()
			}
		})
	}
	mount.ObserveInput(trigger, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if !button || ev.Button == 0 {
				begin()
			}
		case ui.InputPointerUp:
			drag.Cancel()
		}
	})
	return &drag
}

// Cancel prevents a native release from selecting in a later opening.
func (d *MenuDrag) Cancel() { d.press = nil }

// Reject reports whether a release without a row press has lost its owner.
func (d *MenuDrag) Reject() bool { return d != nil && d.press == nil }

// TakeFrom transfers an opening press across sibling triggers on hover.
func (d *MenuDrag) TakeFrom(from *MenuDrag) {
	d.press = from.press
	from.Cancel()
}

// OnPeerRelease handles a leaf only when another popup owns the native
// release. Returning to the original menu leaves selection to that popup.
func (d *MenuDrag) OnPeerRelease(item ui.Element, selectItem func()) {
	press := d.press
	if press == nil || press.origin == d {
		return
	}
	mount.ObserveInput(item, func(ev ui.InputEvent) {
		if ev.Kind != ui.InputPointerUp || d.press != press {
			return
		}
		d.Cancel()
		if !ev.Canceled && ev.Button == 0 && ev.Pointer == ui.PointerMouse {
			selectItem()
		}
	})
}

// BoundTo distinguishes the outer trigger from a folded toolbar row
// that builds its own popup using the same press.
func (d *MenuDrag) BoundTo(trigger ui.Element) bool { return d.triggerID == trigger.ID() }

// Panel ends ownership when the whole menu closes.
func (d *MenuDrag) Panel(panel ui.Element) {
	ui.OnCleanup(d.Cancel)
	d.ChildPanel(panel)
	if d.press != nil {
		// Attached panels and the page have separate capture paths.
		d.ChildPanel(ui.Current().Root())
	}
}

// ChildPanel keeps the drag alive when hover closes only a submenu.
func (d *MenuDrag) ChildPanel(panel ui.Element) {
	mount.ObserveInput(panel, func(ev ui.InputEvent) {
		if d.press == nil {
			return
		}
		switch {
		case ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEscape:
			d.Cancel()
		case ev.Kind == ui.InputPointerUp:
			// Capture precedes the leaf's release. Retire only this press
			// even if another one arrives before the posted work runs.
			press := d.press
			ui.Current().Post(func() {
				if d.press == press {
					d.Cancel()
				}
			})
		}
	})
}

type submenuEntry struct {
	slot any
	refs int
}

func submenuSourceSlot(trigger ui.Element, typ reflect.Type, alloc func() any) (any, func()) {
	if !trigger.Valid() {
		return alloc(), func() {}
	}
	c := ui.Current()
	wp := weak.Make(c)
	key := submenuSlotKey{id: trigger.ID(), typ: typ}

	winMu.Lock()
	tbl := getOrCreateWinTableLocked(c, wp)
	if tbl.submenus == nil {
		tbl.submenus = map[submenuSlotKey]*submenuEntry{}
	}
	entry := tbl.submenus[key]
	if entry == nil {
		entry = &submenuEntry{slot: alloc()}
		tbl.submenus[key] = entry
	}
	entry.refs++
	winMu.Unlock()
	return entry.slot, func() {
		var stop runtime.Cleanup
		winMu.Lock()
		entry.refs--
		if entry.refs == 0 && tbl.submenus[key] == entry {
			delete(tbl.submenus, key)
			stop = pruneWinTableLocked(wp, tbl)
		}
		winMu.Unlock()
		stop.Stop()
	}
}

func acquireSubmenu[G any](trigger ui.Element) (*submenuSlot[G], func()) {
	slot, release := submenuSourceSlot(trigger, reflect.TypeFor[G](), func() any { return new(submenuSlot[G]) })
	return slot.(*submenuSlot[G]), release
}

// SubmenuSourceFor returns the trigger's source and natural sizing hook for the active
// window. Slots are keyed by trigger.ID() and group type, and are cleaned up
// automatically when the last reactive owner unmounts. Passing an invalid
// trigger returns a detached non-nil slot.
func SubmenuSourceFor[G any](trigger ui.Element) *submenuSlot[G] {
	slot, release := acquireSubmenu[G](trigger)
	ui.OnCleanup(release)
	return slot
}

// WithSubmenuSource installs source on trigger for the duration of fn and
// restores the previous slot value before returning. An optional measure
// supplies the natural panel width and aligned prefix column in DIP.
func WithSubmenuSource[G any](trigger ui.Element, source SubmenuSource[G], fn func(), measure ...func([]G) (width, prefix float32)) {
	WithSubmenuSourceAndTarget(trigger, source, nil, fn, measure...)
}

// WithSubmenuSourceAndTarget also supplies a reactive, comparable target for
// submenu actions whose destination can change while their row ID stays fixed.
func WithSubmenuSourceAndTarget[G any](trigger ui.Element, source SubmenuSource[G], readTarget func(entryID string) any, fn func(), measure ...func([]G) (width, prefix float32)) {
	if fn == nil {
		return
	}
	slot, release := acquireSubmenu[G](trigger)
	defer release()
	prev := *slot
	*slot = submenuSlot[G]{Source: source, ReadTarget: readTarget}
	if len(measure) != 0 {
		slot.Measure = measure[0]
	}
	defer func() { *slot = prev }()
	fn()
}
