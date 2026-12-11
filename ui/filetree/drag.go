package filetree

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/filedrag"
)

// Each enabled snapshot issues its own drag source. Payloads can test it
// after a remount without retaining the old model or its node index.
type rowDragSource struct {
	owner   *State
	ref     FileRef
	rt      *treeRuntime
	pressed bool
	active  bool
}

func (d *rowDragSource) current() bool {
	if d == nil || d.owner == nil || d.rt == nil {
		return false
	}
	return d.rt.alive &&
		d.rt.liveState() == d.owner &&
		d.owner.Ref == d.ref &&
		d.owner.view != nil &&
		d.owner.view.drag == d &&
		d.rt.isAvailableNow()
}

func (rt *treeRuntime) ensureDragSource(s *State, m *fileTreeModel) *rowDragSource {
	if s == nil || m == nil {
		return nil
	}
	allowExt := ui.Untrack(rt.readAllowExternalDrag)
	readOnly := rt.liveReadOnly()
	if !rt.isAvailableNow() || (!allowExt && (rt.o.OnAction == nil || readOnly)) {
		m.drag = nil
		return nil
	}
	if m.drag == nil || m.drag.owner != s || m.drag.ref != m.ref || m.drag.rt != rt {
		m.drag = &rowDragSource{owner: s, ref: m.ref, rt: rt}
	}
	return m.drag
}

func (rt *treeRuntime) dragPayload(rows []int) any {
	s, m := rt.boundState, rt.boundModel
	if s == nil || m == nil || !rt.canActFor(s, m) || len(rows) == 0 {
		return nil
	}
	d := m.drag
	if d == nil || !d.current() || !d.pressed {
		return nil
	}
	allowExt := ui.Untrack(rt.readAllowExternalDrag)
	readOnly := rt.liveReadOnly()
	if !allowExt && (rt.o.OnAction == nil || readOnly) {
		return nil
	}
	if m.dirPress != nil {
		m.dirPress.dragged = true
		m.dirPress = nil
	}
	flat := flatRowList(m.flatItems())
	filtered := make([]int, 0, len(rows))
	for _, idx := range rows {
		if idx >= 0 && idx < len(flat) {
			filtered = append(filtered, idx)
		}
	}
	top := m.DragItems(flat, filtered)
	if len(top) == 0 {
		return nil
	}
	entries := make([]filedrag.Entry, len(top))
	for i, item := range top {
		n := m.Nodes[item]
		name := ""
		dir := false
		if n != nil {
			name = n.Name
			dir = n.Directory
		}
		if name == "" {
			name = pathcore.LiteralBase(item.Ref.Path)
		}
		entries[i] = filedrag.Entry{ID: item.ID, Name: name, Directory: dir, Ref: filedrag.SourceRef(item.Ref)}
	}
	d.active = true
	rt.dragActiveSig.Set(true)
	return filedrag.Payload{
		Owner: d.owner, Internal: top, Ref: filedrag.SourceRef(d.ref), Items: entries,
		Valid: func() bool {
			if !d.current() {
				return false
			}
			curM := d.owner.view
			if curM == nil {
				return false
			}
			if curM.dirty {
				d.owner.prepare(curM.compact)
			}
			for _, item := range top {
				if curM.Nodes[item] == nil {
					return false
				}
			}
			return true
		},
	}
}

func (m *fileTreeModel) clearHover() {
	if m == nil {
		return
	}
	if m.hoverCancel != nil {
		cancel := m.hoverCancel
		m.hoverCancel = nil
		cancel()
	}
	m.hover = Item{}
}

func (rt *treeRuntime) movableItems(s *State, m *fileTreeModel, d filedrag.Payload, target Item) []Item {
	if s == nil || m == nil || d.Owner != s || !rt.canActFor(s, m) || FileRef(d.Ref) != s.Ref || !d.IsValid() {
		return nil
	}
	if rt.o.OnAction == nil || rt.liveReadOnly() {
		return nil
	}
	items, ok := d.Internal.([]Item)
	if !ok {
		items = make([]Item, len(d.Items))
		for i, e := range d.Items {
			items[i] = Item{Ref: FileRef(e.Ref), ID: e.ID}
		}
	}
	if !s.CanMove(items, target) {
		return nil
	}
	if rt.o.CanMove != nil {
		// The host may publish a different snapshot or revoke write permissions
		// while checking the move.
		if !rt.o.CanMove(items, target) {
			return nil
		}
		if !rt.canActFor(s, m) || rt.o.OnAction == nil || rt.liveReadOnly() || FileRef(d.Ref) != s.Ref || !d.IsValid() || !s.CanMove(items, target) {
			return nil
		}
	}
	return items
}

func (rt *treeRuntime) clearDropHover() {
	if m := rt.boundModel; m != nil {
		m.clearHover()
	}
	rt.dragOverPayload = nil
	syncSignal(rt.dragOverKeySig, Item{})
	syncSignal(rt.dragOverValidSig, false)
}

func (rt *treeRuntime) handleDragOver(key Item, payload filedrag.Payload, over bool) {
	s, m := rt.boundState, rt.boundModel
	if !over {
		if rt.dragOverKeySig.Peek() == key {
			rt.clearDropHover()
		}
		return
	}
	if s == nil || m == nil || !rt.canActFor(s, m) || rt.o.OnAction == nil || rt.liveReadOnly() {
		rt.clearDropHover()
		return
	}
	n := m.Nodes[key]
	if n == nil || !n.Directory {
		rt.clearDropHover()
		return
	}
	cp := payload
	rt.dragOverPayload = &cp
	valid := rt.movableItems(s, m, payload, key) != nil
	syncSignal(rt.dragOverKeySig, key)
	syncSignal(rt.dragOverValidSig, valid)
	rt.scheduleHoverExpand(s, m, key, payload, valid)
}

func (rt *treeRuntime) scheduleHoverExpand(s *State, m *fileTreeModel, key Item, payload filedrag.Payload, valid bool) {
	if !valid || m.open.Has(key) {
		if m.hover == key {
			m.clearHover()
		}
		return
	}
	if m.hover == key && m.hoverCancel != nil {
		return
	}
	m.clearHover()
	m.hover = key
	gen := rt.ownerGen.Peek()
	m.hoverCancel = rt.c.After(600*time.Millisecond, func() {
		if !rt.alive || rt.ownerGen.Peek() != gen || rt.boundState != s || rt.boundModel != m {
			return
		}
		if m.hover != key {
			return
		}
		m.hover = Item{}
		m.hoverCancel = nil
		if !rt.canActFor(s, m) || rt.o.OnAction == nil || rt.liveReadOnly() {
			return
		}
		if rt.dragOverKeySig.Peek() != key {
			return
		}
		if rt.movableItems(s, m, payload, key) == nil {
			syncSignal(rt.dragOverValidSig, false)
			return
		}
		if !m.open.Has(key) {
			m.open.Add(key)
			if m.query == "" {
				m.RememberOpen(&m.open)
				if read := rt.applyDirectoryOpen(s, m, key, true); read.Request != 0 && rt.canActFor(s, m) && s.reads[read.Request] == read {
					rt.o.Read(read)
				}
			}
			s.bumpRev()
		}
	})
}

func (rt *treeRuntime) recheckActiveDragHover() {
	key := rt.dragOverKeySig.Peek()
	if key == (Item{}) || rt.dragOverPayload == nil {
		return
	}
	s, m := rt.boundState, rt.boundModel
	if s == nil || m == nil || !rt.canActFor(s, m) || rt.o.OnAction == nil || rt.liveReadOnly() {
		rt.clearDropHover()
		return
	}
	payload := *rt.dragOverPayload
	if !payload.IsValid() {
		rt.clearDropHover()
		return
	}
	valid := rt.movableItems(s, m, payload, key) != nil
	syncSignal(rt.dragOverValidSig, valid)
	rt.scheduleHoverExpand(s, m, key, payload, valid)
}

func (rt *treeRuntime) handleDrop(key Item, payload filedrag.Payload) {
	s, m := rt.boundState, rt.boundModel
	rt.clearDropHover()
	if s == nil || m == nil || !rt.canActFor(s, m) || rt.o.OnAction == nil || rt.liveReadOnly() {
		return
	}
	if m.drag != nil {
		m.drag.active = false
		m.drag.pressed = false
	}
	syncSignal(rt.dragActiveSig, false)
	if items := rt.movableItems(s, m, payload, key); items != nil {
		if !rt.canActFor(s, m) || rt.o.OnAction == nil || rt.liveReadOnly() {
			return
		}
		if q, ok := s.Request(FileTreeMove, key, items, ""); ok {
			rt.o.OnAction(q)
		}
	}
}
