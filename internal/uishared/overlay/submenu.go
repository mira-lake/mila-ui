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

// MenuDrag belongs to one trigger press and its entire open panel chain.
type MenuDrag struct{ origin *MenuDrag }

// BindMenuDrag observes the press before the native popup takes capture.
func BindMenuDrag(trigger ui.Element, button bool) *MenuDrag {
	var drag MenuDrag
	// ObservePress reaches nested buttons, but would make a context catcher intercept clicks.
	if button {
		mount.ObservePress(trigger, func(down bool) {
			if down {
				drag.origin = &drag
			}
		})
	}
	mount.ObserveInput(trigger, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if !button || ev.Button == 0 {
				drag.origin = &drag
			}
		case ui.InputPointerUp:
			drag.Cancel()
		}
	})
	return &drag
}

// Cancel prevents a native release from selecting in a later opening.
func (d *MenuDrag) Cancel() { d.origin = nil }

// Reject reports whether a release without a row press has lost its owner.
func (d *MenuDrag) Reject() bool { return d != nil && d.origin == nil }

// TakeFrom transfers an opening press across sibling triggers on hover.
func (d *MenuDrag) TakeFrom(from *MenuDrag) {
	d.origin = from.origin
	from.Cancel()
}

// TakePeerRelease consumes a release that the original native popup cannot
// select because another top-level menu is now showing.
func (d *MenuDrag) TakePeerRelease(ev ui.InputEvent) bool {
	if d == nil || d.origin == nil || d.origin == d || ev.Kind != ui.InputPointerUp {
		return false
	}
	d.Cancel()
	return !ev.Canceled && ev.Button == 0 && ev.Pointer == ui.PointerMouse
}

// Panel ends ownership when the whole menu closes.
func (d *MenuDrag) Panel(panel ui.Element) {
	ui.OnCleanup(d.Cancel)
	d.ChildPanel(panel)
}

// ChildPanel keeps the drag alive when hover closes only a submenu.
func (d *MenuDrag) ChildPanel(panel ui.Element) {
	mount.ObserveInput(panel, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEscape || ev.Kind == ui.InputPointerDown {
			d.Cancel()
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
