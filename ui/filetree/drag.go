package filetree

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/filedrag"
)

// A source issues at most one payload. Starting a new gesture retires
// that payload without retaining the old model or its node index.
type rowDragSource struct {
	owner   *State
	ref     FileRef
	rt      *treeRuntime
	pressed bool
	active  bool
	issued  bool
}

func (d *rowDragSource) current() bool {
	if d == nil || d.owner == nil || d.rt == nil {
		return false
	}
	m := d.owner.view
	return m != nil && m.drag == d && d.owner.Ref == d.ref && d.rt.canActFor(d.owner, m)
}

// A move uses the originating tree's private row identities. Exporting
// those rows to another target requires a separate, live grant.
type rowDrag struct {
	source *rowDragSource
	items  []Item
}

func (d *rowDrag) valid() bool {
	if !d.source.current() {
		return false
	}
	m := d.source.owner.view
	if m.dirty {
		d.source.owner.prepare(m.compact)
	}
	for _, item := range d.items {
		if m.Nodes[item] == nil {
			return false
		}
	}
	return true
}

func (rt *treeRuntime) liveAllowExternalDrag() bool {
	if rt.o.AllowExternalDragFunc != nil {
		return ui.Untrack(rt.o.AllowExternalDragFunc)
	}
	return rt.o.AllowExternalDrag
}

func (rt *treeRuntime) ensureDragSource(s *State, m *fileTreeModel) *rowDragSource {
	if s == nil || m == nil {
		return nil
	}
	allowExt := rt.liveAllowExternalDrag()
	readOnly := rt.liveReadOnly()
	if !rt.isAvailableNow() || (!allowExt && (rt.o.OnAction == nil || readOnly)) {
		m.drag = nil
		return nil
	}
	if m.drag == nil || m.drag.issued || m.drag.owner != s || m.drag.ref != m.ref || m.drag.rt != rt {
		m.drag = &rowDragSource{owner: s, ref: m.ref, rt: rt}
	}
	return m.drag
}

func (rt *treeRuntime) dragPayload(rows []int) any {
	s, m := rt.boundState, rt.boundModel
	if s == nil || m == nil || len(rows) == 0 {
		return nil
	}
	d := m.drag
	if d == nil || d.rt != rt || d.issued || !d.pressed || !d.current() {
		return nil
	}
	allowExt := rt.liveAllowExternalDrag()
	readOnly := rt.liveReadOnly()
	if !allowExt && (rt.o.OnAction == nil || readOnly) {
		return nil
	}
	m.dirPress = nil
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
	d.issued = true
	rt.dragActiveSig.Set(true)
	drag := &rowDrag{source: d, items: top}
	return filedrag.Payload{
		Owner: d.owner, Internal: drag, Ref: filedrag.SourceRef(d.ref), Items: entries,
		Valid: func() bool {
			return allowExt && drag.valid() && rt.liveAllowExternalDrag()
		},
	}
}

func (m *fileTreeModel) clearHover() {
	for _, view := range m.views {
		if rt := view.Value(); rt != nil {
			rt.clearHover()
		}
	}
}

func (rt *treeRuntime) clearHover() {
	if rt.hoverCancel != nil {
		cancel := rt.hoverCancel
		rt.hoverCancel = nil
		cancel()
	}
	rt.hover = Item{}
}

// A matching State alone is insufficient: separate views of it can have
// different write permissions. Only the issuing tree can use the move.
func (rt *treeRuntime) moveSource(p filedrag.Payload) *rowDrag {
	drag, ok := p.Internal.(*rowDrag)
	if !ok || drag.source.rt != rt || len(p.Items) == 0 ||
		p.Owner != drag.source.owner || FileRef(p.Ref) != drag.source.ref || !drag.valid() {
		return nil
	}
	return drag
}

func (rt *treeRuntime) movableItems(p filedrag.Payload, target Item) []Item {
	check := func() []Item {
		drag := rt.moveSource(p)
		if drag == nil || rt.o.OnAction == nil || rt.liveReadOnly() || !drag.source.owner.CanMove(drag.items, target) {
			return nil
		}
		return drag.items
	}
	items := check()
	if items == nil || rt.o.CanMove == nil {
		return items
	}
	// The host may publish a different snapshot or revoke write permissions
	// while checking the move.
	if !rt.o.CanMove(items, target) {
		return nil
	}
	return check()
}

func (rt *treeRuntime) clearDropHover() {
	rt.clearHover()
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
	valid := rt.movableItems(payload, key) != nil
	syncSignal(rt.dragOverKeySig, key)
	syncSignal(rt.dragOverValidSig, valid)
	rt.scheduleHoverExpand(s, m, key, payload, valid)
}

func (rt *treeRuntime) scheduleHoverExpand(s *State, m *fileTreeModel, key Item, payload filedrag.Payload, valid bool) {
	if !valid || m.open.Has(key) {
		if rt.hover == key {
			rt.clearHover()
		}
		return
	}
	if rt.hover == key && rt.hoverCancel != nil {
		return
	}
	rt.clearHover()
	rt.hover = key
	gen := rt.ownerGen.Peek()
	rt.hoverCancel = rt.c.After(600*time.Millisecond, func() {
		if !rt.alive || rt.ownerGen.Peek() != gen || rt.boundState != s || rt.boundModel != m {
			return
		}
		if rt.hover != key {
			return
		}
		rt.hover = Item{}
		rt.hoverCancel = nil
		if !rt.canActFor(s, m) || rt.o.OnAction == nil || rt.liveReadOnly() {
			return
		}
		if rt.dragOverKeySig.Peek() != key {
			return
		}
		if rt.movableItems(payload, key) == nil {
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

// DragRows cancels the row press when dragging starts. A later press can
// take capture while the SDK still delivers the original drop.
func (rt *treeRuntime) cancelIssuedDrag() {
	m := rt.boundModel
	if m != nil && m.drag != nil && m.drag.rt == rt && m.drag.issued {
		m.drag = nil
		rt.clearDropHover()
		syncSignal(rt.dragActiveSig, false)
	}
}

func (rt *treeRuntime) recheckActiveDragHover() {
	if rt.viewTick.Peek() == 0 {
		// Register once in the tree's initial synchronization scope.
		rt.body.OnPressInside(rt.cancelIssuedDrag).OnPressOutside(rt.cancelIssuedDrag)
	}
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
	if rt.moveSource(payload) == nil {
		rt.clearDropHover()
		return
	}
	valid := rt.movableItems(payload, key) != nil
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
	if items := rt.movableItems(payload, key); items != nil {
		if !rt.canActFor(s, m) || rt.o.OnAction == nil || rt.liveReadOnly() {
			return
		}
		if q, ok := s.Request(FileTreeMove, key, items, ""); ok {
			rt.o.OnAction(q)
		}
	}
}
