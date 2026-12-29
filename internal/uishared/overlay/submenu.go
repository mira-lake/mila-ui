package overlay

import (
	"reflect"
	"runtime"
	"weak"

	"github.com/egoist/mygo/ui"
)

// SubmenuSource supplies the groups of an opened row and the source for its
// own submenus. Indices refer to the parent level in the current build.
type SubmenuSource[G any] func(group, row int) ([]G, SubmenuSource[G])

type submenuSlot[G any] struct {
	Source     SubmenuSource[G]
	Measure    func(groups []G) (width, prefix float32)
	ReadTarget func(entryID string) any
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
