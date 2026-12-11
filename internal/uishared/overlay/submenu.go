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

// SubmenuSourceFor returns the trigger's SubmenuSource slot for the active
// window. Slots are keyed by trigger.ID() and group type, and are cleaned up
// automatically when the creating reactive owner unmounts. Passing an invalid
// trigger returns a detached non-nil slot.
func SubmenuSourceFor[G any](trigger ui.Element) *SubmenuSource[G] {
	if !trigger.Valid() {
		var zero SubmenuSource[G]
		return &zero
	}
	c := ui.Current()
	wp := weak.Make(c)
	key := submenuSlotKey{id: trigger.ID(), typ: reflect.TypeFor[G]()}

	winMu.Lock()
	tbl := getOrCreateWinTableLocked(c, wp)
	if tbl.submenus == nil {
		tbl.submenus = map[submenuSlotKey]any{}
	}
	if existing, ok := tbl.submenus[key]; ok {
		winMu.Unlock()
		return existing.(*SubmenuSource[G])
	}
	slot := new(SubmenuSource[G])
	tbl.submenus[key] = slot
	winMu.Unlock()

	ui.OnCleanup(func() {
		var stop runtime.Cleanup
		winMu.Lock()
		if cur := lookupWinTableLocked(wp); cur == tbl && cur.submenus[key] == slot {
			delete(cur.submenus, key)
			stop = pruneWinTableLocked(wp, cur)
		}
		winMu.Unlock()
		stop.Stop()
	})
	return slot
}

// WithSubmenuSource installs source on trigger for the duration of fn and
// restores the previous slot value before returning.
func WithSubmenuSource[G any](trigger ui.Element, source SubmenuSource[G], fn func()) {
	if fn == nil {
		return
	}
	slot := SubmenuSourceFor[G](trigger)
	prev := *slot
	*slot = source
	defer func() { *slot = prev }()
	fn()
}

func submenuWindowCount() int {
	winMu.Lock()
	n := 0
	for _, wt := range winTables {
		if tbl := wt.Value(); tbl != nil && len(tbl.submenus) > 0 {
			n++
		}
	}
	winMu.Unlock()
	return n
}
