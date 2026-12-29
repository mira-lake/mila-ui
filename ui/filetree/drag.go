package filetree

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/filedrag"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	return d.rt.winActive.Peek() && m != nil && m.drag == d && d.owner.Ref == d.ref && d.rt.canActFor(d.owner, m)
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
		d.source.owner.prepare()
	}
	for _, item := range d.items {
		if m.nodeForItem(item) == nil {
			return false
		}
	}
	return true
}

func (rt *treeRuntime) ensureDragSource(s *State, m *fileTreeModel) *rowDragSource {
	if s == nil || m == nil {
		return nil
	}
	allowExt := readers.PeekBool(rt.o.AllowExternalDrag)
	if !rt.isAvailableNow() || (!allowExt && !rt.canWrite()) {
		m.drag = nil
		return nil
	}
	if m.drag == nil || m.drag.issued || m.drag.owner != s || m.drag.ref != m.ref || m.drag.rt != rt {
		m.drag = &rowDragSource{owner: s, ref: m.ref, rt: rt}
	}
	return m.drag
}

func (rt *treeRuntime) dragPayload(rows []int) any {
	s, m := rt.st, rt.boundModel
	if s == nil || m == nil || len(rows) == 0 {
		return nil
	}
	d := m.drag
	if d == nil || d.rt != rt || d.issued || !d.pressed || !d.current() {
		return nil
	}
	allowExt := readers.PeekBool(rt.o.AllowExternalDrag)
	if !allowExt && !rt.canWrite() {
		return nil
	}
	m.dirPress = nil
	flat := flatRowList(m.flatKeys())
	filtered := make([]int, 0, len(rows))
	for _, idx := range rows {
		if idx >= 0 && idx < len(flat) {
			filtered = append(filtered, idx)
		}
	}
	topKeys := m.DragItems(flat, filtered)
	if len(topKeys) == 0 {
		return nil
	}
	topItems := make([]Item, len(topKeys))
	entries := make([]filedrag.Entry, len(topKeys))
	for i, k := range topKeys {
		item := m.keys.item(k)
		topItems[i] = item
		n := m.node(k)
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
	drag := &rowDrag{source: d, items: topItems}
	return filedrag.Payload{
		Owner: d.owner, Internal: drag, Ref: filedrag.SourceRef(d.ref), Items: entries,
		Valid: func() bool {
			return allowExt && drag.valid() && readers.PeekBool(rt.o.AllowExternalDrag)
		},
	}
}

func (m *fileTreeModel) clearDrag() {
	oldDrag := m.drag
	m.drag = nil
	for _, view := range m.views {
		if view == nil {
			continue
		}
		view.dragActiveSig.Set(false)
		if oldDrag != nil && view.dragOverPayload != nil {
			if drag, ok := view.dragOverPayload.Internal.(*rowDrag); ok && drag.source == oldDrag {
				view.clearDropHover()
			}
		}
	}
}

func (m *fileTreeModel) clearHover() {
	for _, view := range m.views {
		if view != nil {
			view.clearHover()
		}
	}
}

func (rt *treeRuntime) clearHover() {
	if rt.hoverCancel != nil {
		cancel := rt.hoverCancel
		rt.hoverCancel = nil
		cancel()
	}
	rt.hoverKey = ""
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
		if drag == nil || !rt.canWrite() || !drag.source.owner.CanMove(drag.items, target) {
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
	if !rt.o.CanMove(copyItems(items), target) {
		return nil
	}
	return check()
}

func (rt *treeRuntime) clearDropHover() {
	rt.clearHover()
	rt.dragOverPayload = nil
	rt.dragOverKeySig.Set("")
	rt.dragOverValidSig.Set(false)
}

func (rt *treeRuntime) canMoveFor(s *State, m *fileTreeModel) bool {
	return rt.canActFor(s, m) && rt.canWrite()
}

func (rt *treeRuntime) handleDragOver(key string, payload filedrag.Payload, over bool) {
	s, m := rt.st, rt.boundModel
	if !over {
		if rt.dragOverKeySig.Peek() == key {
			rt.clearDropHover()
		}
		return
	}
	if !rt.canMoveFor(s, m) {
		rt.clearDropHover()
		return
	}
	n := m.node(key)
	if n == nil || !n.Directory {
		rt.clearDropHover()
		return
	}
	// A synchronous listener may change policy and flush the entire
	// revision before this hover is installed. Recheck at most once.
	target := m.keys.item(key)
	rev := s.ensureRev().Peek()
	valid := rt.movableItems(payload, target) != nil
	if s.ensureRev().Peek() != rev {
		valid = rt.movableItems(payload, target) != nil
	}
	rt.dragOverRev = s.ensureRev().Peek()
	rt.dragOverPayload = &payload
	rt.dragOverKeySig.Set(key)
	rt.dragOverValidSig.Set(valid)
	rt.scheduleHoverExpand(s, m, key, payload, valid)
}

func (rt *treeRuntime) scheduleHoverExpand(s *State, m *fileTreeModel, key string, payload filedrag.Payload, valid bool) {
	row, ok := m.Rows[key]
	if !valid || !ok || row.Children == nil || m.open.Has(key) {
		if rt.hoverKey == key {
			rt.clearHover()
		}
		return
	}
	if rt.hoverKey == key && rt.hoverCancel != nil {
		return
	}
	rt.clearHover()
	rt.hoverKey = key
	rt.hoverCancel = rt.c.After(600*time.Millisecond, func() {
		if !rt.alive || rt.st != s || rt.boundModel != m {
			return
		}
		if rt.hoverKey != key {
			return
		}
		rt.hoverKey = ""
		rt.hoverCancel = nil
		if !rt.canMoveFor(s, m) {
			return
		}
		if rt.dragOverKeySig.Peek() != key {
			return
		}
		if rt.movableItems(payload, m.keys.item(key)) == nil {
			rt.dragOverValidSig.Set(false)
			return
		}
		if row, ok := m.Rows[key]; !ok || row.Children == nil {
			return
		}
		if !m.open.Has(key) {
			m.open.Add(key)
			if m.query == "" {
				m.RememberOpen(&m.open)
				var reads []FileTreeRead
				if read := rt.applyDirectoryOpen(s, m, key, true); read.Request != 0 {
					reads = append(reads, read)
				}
				if m.compact {
					reads = rt.applyExpandedCompactDescendants(s, m, key, reads)
				}
				rt.dispatchReads(s, m, reads)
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
		rt.dragActiveSig.Set(false)
	}
}

func (rt *treeRuntime) recheckActiveDragHover() {
	key := rt.dragOverKeySig.Peek()
	if key == "" || rt.dragOverPayload == nil {
		return
	}
	s, m := rt.st, rt.boundModel
	if !rt.canMoveFor(s, m) {
		rt.clearDropHover()
		return
	}
	if n := m.node(key); n == nil || !n.Directory {
		rt.clearDropHover()
		return
	}
	payload := *rt.dragOverPayload
	if drag, ok := payload.Internal.(*rowDrag); ok {
		if !drag.valid() {
			rt.clearDropHover()
			return
		}
	} else if payload.Valid != nil && !payload.Valid() {
		rt.clearDropHover()
		return
	}
	// A host validation can publish status through Invalidate. That
	// revision was already checked before movableItems returned.
	if rt.dragOverRev == s.ensureRev().Peek() {
		return
	}
	valid := rt.movableItems(payload, m.keys.item(key)) != nil
	rt.dragOverRev = s.ensureRev().Peek()
	rt.dragOverValidSig.Set(valid)
	rt.scheduleHoverExpand(s, m, key, payload, valid)
}

func (rt *treeRuntime) handleDrop(key string, payload filedrag.Payload, at ui.Point) {
	s, m := rt.st, rt.boundModel
	rt.clearDropHover()
	if !rt.canMoveFor(s, m) {
		return
	}
	if m.drag != nil {
		m.drag.active = false
		m.drag.pressed = false
	}
	rt.dragActiveSig.Set(false)
	target := m.keys.item(key)
	if items := rt.movableItems(payload, target); items != nil {
		if !rt.canMoveFor(s, m) {
			return
		}
		if q, ok := s.Request(FileTreeMove, target, items, ""); ok {
			// Revealing moved entries can put a new row under a stationary pointer.
			rt.pathDropPoint.Set(&at)
			rt.o.OnAction(q)
		}
	}
}
