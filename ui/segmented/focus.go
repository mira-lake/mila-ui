package segmented

import (
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type segOptSnap struct {
	disabled bool
	menuOpen weak.Pointer[ui.Signal[bool]]
}

type segTableSnap struct {
	order []string
	byID  map[string]segOptSnap
}

func snapshotOptionTable(tbl *optionLookup) *segTableSnap {
	if tbl == nil {
		return &segTableSnap{}
	}
	order := make([]string, len(tbl.order))
	copy(order, tbl.order)
	byID := make(map[string]segOptSnap, len(tbl.list))
	for _, opt := range tbl.list {
		var mo weak.Pointer[ui.Signal[bool]]
		if opt.hasMenu() {
			mo = weak.Make(opt.MenuOpen)
		}
		byID[opt.ID] = segOptSnap{disabled: opt.Disabled, menuOpen: mo}
	}
	return &segTableSnap{order: order, byID: byID}
}

type segFocusHandoff struct {
	order             []string
	oldID             string
	oldEl             ui.Element
	preferTrigger     bool
	waitSourceKeyedID string
	waitKeyedID       string
	waitEnableID      string
	confirmed         bool
}

type segFocusTracker struct {
	c               *ui.Context
	alive           *bool
	group           ui.Element
	writable        bool
	st              *segState
	avail           *overlay.AvailabilityGate
	radios          map[string]ui.Element
	triggers        map[string]ui.Element
	mountedKey      map[string]weak.Pointer[ui.Signal[bool]]
	mountedEnabled  map[string]bool
	prevSnap        *segTableSnap
	curSnap         *segTableSnap
	pending         *segFocusHandoff
	openMenuPending *segFocusHandoff
}

func newSegFocusTracker(
	c *ui.Context,
	alive *bool,
	group ui.Element,
	writable bool,
	st *segState,
	avail *overlay.AvailabilityGate,
	radios, triggers map[string]ui.Element,
) *segFocusTracker {
	initSnap := snapshotOptionTable(st.peekTable())
	return &segFocusTracker{
		c:              c,
		alive:          alive,
		group:          group,
		writable:       writable,
		st:             st,
		avail:          avail,
		radios:         radios,
		triggers:       triggers,
		mountedKey:     make(map[string]weak.Pointer[ui.Signal[bool]]),
		mountedEnabled: make(map[string]bool),
		prevSnap:       initSnap,
		curSnap:        initSnap,
	}
}

func (f *segFocusTracker) canHandoff() bool {
	if !f.writable || !*f.alive || !f.group.Valid() {
		return false
	}
	a := f.avail.Peek()
	if a.Disabled || a.Hidden {
		return false
	}
	return f.c.WindowActive().Peek()
}

func (f *segFocusTracker) targetWait(prev, cur *segTableSnap, id string) (waitKeyed, waitEnable bool) {
	if prev == nil || cur == nil {
		return false, false
	}
	prevOpt, existed := prev.byID[id]
	curOpt, ok := cur.byID[id]
	if !existed || !ok {
		return false, false
	}
	if prevOpt.menuOpen != curOpt.menuOpen {
		if f.mountedKey[id] != curOpt.menuOpen || !f.radios[id].Valid() {
			return true, false
		}
		return false, false
	}
	if prevOpt.disabled && !curOpt.disabled && !f.mountedEnabled[id] {
		return false, true
	}
	return false, false
}

func (f *segFocusTracker) disabledOrder(id string) ([]string, *segTableSnap, *segTableSnap) {
	cur := f.curSnap
	prev := f.prevSnap
	if cur == nil {
		cur = snapshotOptionTable(f.st.peekTable())
	}
	if prev == nil {
		prev = cur
	}
	oldIdx := -1
	for i, pid := range prev.order {
		if pid == id {
			oldIdx = i
			break
		}
	}
	if oldIdx < 0 {
		for i, cid := range cur.order {
			if cid == id {
				oldIdx = i
				break
			}
		}
	}
	order := choiceface.NearestEnabledOrder(
		prev.order,
		cur.order,
		oldIdx,
		id,
		false,
		func(cid string) bool {
			opt, ok := cur.byID[cid]
			return ok && !opt.disabled
		},
	)
	return order, prev, cur
}

func (f *segFocusTracker) beforeUpdate() {
	prev := f.curSnap
	cur := snapshotOptionTable(f.st.peekTable())
	f.prevSnap = prev
	f.curSnap = cur
	f.pending = nil
	f.openMenuPending = nil
	if prev == nil || cur == nil || !f.canHandoff() {
		return
	}

	var focusedID string
	var focusedEl ui.Element
	focusedIdx := -1
	wasTrigger := false

	if ui.Untrack(f.group.FocusWithin) {
		for i, id := range prev.order {
			if trig := f.triggers[id]; trig.Valid() && ui.Untrack(trig.Focused) {
				focusedID = id
				focusedIdx = i
				focusedEl = trig
				wasTrigger = true
				break
			}
			if rad := f.radios[id]; rad.Valid() && ui.Untrack(rad.Focused) {
				focusedID = id
				focusedIdx = i
				focusedEl = rad
				break
			}
		}
	} else if f.c.FocusInOverlay() {
		for i, id := range prev.order {
			prevOpt, ok := prev.byID[id]
			if !ok {
				continue
			}
			mo := prevOpt.menuOpen.Value()
			if mo == nil || !mo.Peek() {
				continue
			}
			curOpt, exists := cur.byID[id]
			// Removal or menu key swap runs here; in-place disable is confirmed
			// right before the popup layer tears down.
			if !exists || curOpt.menuOpen != prevOpt.menuOpen {
				focusedID = id
				focusedIdx = i
				wasTrigger = true
				break
			}
		}
	}
	if focusedIdx < 0 {
		return
	}

	prevOpt := prev.byID[focusedID]
	curOpt, exists := cur.byID[focusedID]
	if exists && prevOpt.menuOpen == curOpt.menuOpen {
		// In-place disable is confirmed right before native Disabled clears
		// focus, after depth-D host watches.
		return
	}

	order := choiceface.NearestEnabledOrder(
		prev.order,
		cur.order,
		focusedIdx,
		focusedID,
		exists && !curOpt.disabled,
		func(id string) bool {
			opt, ok := cur.byID[id]
			return ok && !opt.disabled
		},
	)
	if len(order) == 0 {
		return
	}
	req := &segFocusHandoff{
		order:         order,
		oldID:         focusedID,
		oldEl:         focusedEl,
		preferTrigger: exists && !curOpt.disabled && wasTrigger && curOpt.menuOpen != (weak.Pointer[ui.Signal[bool]]{}),
	}
	if exists {
		req.waitSourceKeyedID = focusedID
	}
	waitKeyed, waitEnable := f.targetWait(prev, cur, order[0])
	if waitKeyed {
		req.waitKeyedID = order[0]
	} else if waitEnable {
		req.waitEnableID = order[0]
	}
	f.pending = req
}

// confirmKeyedRetire runs at row depth right before mount.KeyedAny tears down
// the old menu/plain branch, after depth-D host watches (such as ctx.Blur()).
func (f *segFocusTracker) confirmKeyedRetire(id string, prevKey *ui.Signal[bool]) {
	if f.pending == nil || f.pending.oldID != id {
		return
	}
	rad := f.radios[id]
	trig := f.triggers[id]
	stillOwns := (rad.Valid() && ui.Untrack(rad.Focused)) ||
		(trig.Valid() && ui.Untrack(trig.Focused)) ||
		(prevKey != nil && prevKey.Peek() && f.c.FocusInOverlay())
	if !stillOwns {
		f.pending = nil
	}
}

func (f *segFocusTracker) tryCompletePending() {
	req := f.pending
	if req == nil || req.waitSourceKeyedID != "" || req.waitKeyedID != "" || req.waitEnableID != "" {
		return
	}
	f.pending = nil
	f.execute(req, false)
}

func (f *segFocusTracker) afterFor() {
	f.tryCompletePending()
}

func (f *segFocusTracker) afterKeyed(id string) {
	req := f.pending
	if req == nil {
		return
	}
	changed := false
	if req.waitSourceKeyedID == id {
		req.waitSourceKeyedID = ""
		changed = true
	}
	if req.waitKeyedID == id {
		req.waitKeyedID = ""
		changed = true
	}
	if changed {
		f.tryCompletePending()
	}
}

func (f *segFocusTracker) onOptionDisabling(id string, radioEl, triggerEl ui.Element) {
	f.mountedEnabled[id] = false
	if !f.canHandoff() {
		return
	}
	var focusedEl ui.Element
	wasTrigger := false
	if triggerEl.Valid() && ui.Untrack(triggerEl.Focused) {
		focusedEl = triggerEl
		wasTrigger = true
	} else if radioEl.Valid() && ui.Untrack(radioEl.Focused) {
		focusedEl = radioEl
	} else {
		return
	}

	order, prev, cur := f.disabledOrder(id)
	if len(order) == 0 {
		return
	}
	req := &segFocusHandoff{
		order: order,
		oldID: id,
		oldEl: focusedEl,
	}
	waitKeyed, waitEnable := f.targetWait(prev, cur, order[0])
	if waitKeyed {
		req.waitKeyedID = order[0]
		f.pending = req
		return
	}
	if waitEnable {
		req.waitEnableID = order[0]
		f.pending = req
		return
	}
	if !wasTrigger {
		topID := order[0]
		choiceface.HandoffDisabledRadio(prev.order, f.radios, func(cid string) bool {
			return cid != topID
		})
		if !ui.Untrack(focusedEl.Focused) {
			return
		}
	}
	f.focusOrder(req, true)
}

func (f *segFocusTracker) onOptionEnabled(id string) {
	f.mountedEnabled[id] = true
	req := f.pending
	if req == nil || req.waitEnableID != id {
		return
	}
	req.waitEnableID = ""
	f.tryCompletePending()
}

func (f *segFocusTracker) armOpenMenuDisable(id string, slot ui.Element) {
	if !f.canHandoff() {
		return
	}
	if !f.c.FocusInOverlay() && !(slot.Valid() && ui.Untrack(slot.FocusWithin)) {
		return
	}
	order, prev, cur := f.disabledOrder(id)
	if len(order) == 0 {
		return
	}
	req := &segFocusHandoff{
		order: order,
		oldID: id,
	}
	waitKeyed, waitEnable := f.targetWait(prev, cur, order[0])
	if waitKeyed {
		req.waitKeyedID = order[0]
	} else if waitEnable {
		req.waitEnableID = order[0]
	}
	f.openMenuPending = req
}

// confirmOpenMenuClosing runs after host watches on MenuOpen (e.g. ctx.Blur())
// and immediately before the popup layer tears down.
func (f *segFocusTracker) confirmOpenMenuClosing(id string, slot ui.Element) {
	if f.openMenuPending == nil || f.openMenuPending.oldID != id {
		return
	}
	if !f.canHandoff() || (!f.c.FocusInOverlay() && !(slot.Valid() && ui.Untrack(slot.FocusWithin))) {
		f.openMenuPending = nil
		return
	}
	f.openMenuPending.confirmed = true
}

func (f *segFocusTracker) finishOpenMenuClosed(id string) {
	req := f.openMenuPending
	if req == nil || req.oldID != id {
		return
	}
	if !req.confirmed || !f.canHandoff() {
		f.openMenuPending = nil
		return
	}
	// If the popup layer closes at a deeper scope, keep the confirmed request
	// until that scope tears it down.
	if f.c.FocusInOverlay() {
		return
	}
	f.openMenuPending = nil
	if ui.Untrack(f.c.Root().FocusWithin) {
		return
	}
	if req.waitKeyedID != "" && f.curSnap != nil {
		if opt, ok := f.curSnap.byID[req.waitKeyedID]; ok && (f.mountedKey[req.waitKeyedID] != opt.menuOpen || !f.radios[req.waitKeyedID].Valid()) {
			f.pending = req
			return
		}
	}
	if req.waitEnableID != "" && !f.mountedEnabled[req.waitEnableID] {
		f.pending = req
		return
	}
	f.focusOrder(req, false)
}

func (f *segFocusTracker) execute(req *segFocusHandoff, stillOnOld bool) {
	if !f.canHandoff() {
		return
	}
	if !stillOnOld {
		stillOnOld = req.oldEl.Valid() && ui.Untrack(req.oldEl.Focused)
	}
	if !stillOnOld && (f.c.FocusInOverlay() || ui.Untrack(f.c.Root().FocusWithin)) {
		return
	}
	f.focusOrder(req, stillOnOld)
}

func (f *segFocusTracker) focusOrder(req *segFocusHandoff, stillOnOld bool) bool {
	if req.preferTrigger && len(req.order) > 0 && req.order[0] == req.oldID {
		if trig := f.triggers[req.oldID]; trig.Valid() && trig != req.oldEl {
			trig.Focus(ui.FocusOptions{PreventScroll: true})
			if ui.Untrack(trig.Focused) || (stillOnOld && !ui.Untrack(req.oldEl.Focused)) {
				return true
			}
		}
	}
	for _, id := range req.order {
		peer := f.radios[id]
		if !peer.Valid() || peer == req.oldEl {
			continue
		}
		peer.Focus(ui.FocusOptions{PreventScroll: true})
		if ui.Untrack(peer.Focused) || (stillOnOld && !ui.Untrack(req.oldEl.Focused)) {
			return true
		}
	}
	return false
}

type segEscapeGuardKey uint64

type segEscapeGuard struct {
	c       *ui.Context
	alive   *bool
	escape  mount.EscapePress
	holdGen *ui.Signal[uint64]
}

func newSegEscapeGuard(c *ui.Context, alive *bool, group ui.Element, st *segState) *segEscapeGuard {
	g := &segEscapeGuard{
		c:       c,
		alive:   alive,
		holdGen: ui.NewSignal(uint64(0)).OwnedWrite(),
	}
	ui.OnCleanup(func() {
		g.holdGen.Set(0)
		g.escape = mount.EscapePress{}
	})
	readers.WatchBool(func() bool {
		return g.holdGen.Get() > 0 && (!c.KeyDown(ui.KeyEscape) || !c.WindowActive().Get() || c.WindowHidden().Get())
	}, func(release, _ bool) {
		if release {
			g.holdGen.Set(0)
			g.escape = mount.EscapePress{}
		}
	})
	g.escape.Trigger(group, func() bool {
		tbl := st.peekTable()
		if tbl == nil {
			return false
		}
		for _, opt := range tbl.list {
			if opt.hasMenu() && opt.MenuOpen.Peek() {
				return true
			}
		}
		return false
	})
	return g
}

func (g *segEscapeGuard) ensureKeyTracking() {
	ui.Untrack(func() bool { return g.c.KeyDown(ui.KeyEscape) })
}

func (g *segEscapeGuard) bumpHold() {
	if !*g.alive {
		return
	}
	g.holdGen.Set(g.holdGen.Peek() + 1)
}

func (g *segEscapeGuard) onMenuClosed() {
	if *g.alive && ui.Untrack(func() bool { return g.c.KeyDown(ui.KeyEscape) }) {
		g.escape.Take()
		g.bumpHold()
	}
}

func (g *segEscapeGuard) onMenuOpened() {
	if *g.alive && ui.Untrack(func() bool { return g.c.KeyDown(ui.KeyEscape) }) {
		g.escape.Take()
		g.bumpHold()
	}
}

func (g *segEscapeGuard) mountOverlay(group ui.Element) {
	mount.KeyedAny(func() any { return g.holdGen.Get() }, func(raw any) {
		gen, _ := raw.(uint64)
		if gen == 0 {
			return
		}
		overlay.Owner(segEscapeGuardKey(group.ID()), func(layer ui.Element) {
			layer.AccessHidden(true).OverlayShortcut(0, ui.KeyEscape, func() {
				if !ui.Untrack(func() bool { return g.c.KeyDown(ui.KeyEscape) }) || !g.c.ShortcutRepeated() {
					g.holdGen.Set(0)
					g.escape = mount.EscapePress{}
				}
			})
		})
	})
}
