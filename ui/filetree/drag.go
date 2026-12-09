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
	pressed bool
	active  bool
}

func (d *rowDragSource) observe(ev ui.InputEvent) {
	if ev.Button == 0 {
		switch ev.Kind {
		case ui.InputPointerDown:
			d.pressed = true
			d.active = false
		case ui.InputPointerUp:
			d.pressed = false
			d.active = false
		}
	}
}

func (d *rowDragSource) current() bool {
	return d.owner.Ref == d.ref && d.owner.view != nil && d.owner.view.drag == d
}

func (v *treeView) configureDrag() {
	m := v.m
	if !m.available || (!v.o.AllowExternalDrag && (v.o.OnAction == nil || v.o.ReadOnly)) {
		m.drag = nil
		m.Outline.List.DragRows = nil
		return
	}
	if m.drag == nil {
		m.drag = &rowDragSource{owner: v.s, ref: m.ref}
		m.Outline.List.DragRows = m.drag.payload
	}
}

func (d *rowDragSource) payload(rows []int) any {
	if !d.current() || !d.pressed || len(rows) == 0 {
		return nil
	}
	m := d.owner.view
	if m.dirPress != nil {
		m.dirPress.dragged = true
		m.dirPress = nil
	}
	m.dirRelease = nil
	items := make([]Item, 0, len(rows))
	for _, i := range rows {
		if i < 0 || i >= m.Outline.Rows() {
			return nil
		}
		key := m.Outline.Item(i)
		if m.index[key] == nil {
			return nil
		}
		items = append(items, key)
	}
	top := m.topItems(items)
	entries := make([]filedrag.Entry, len(top))
	for i, item := range top {
		n := m.index[item]
		name := n.Name
		if name == "" {
			name = pathcore.LiteralBase(item.Ref.Path)
		}
		entries[i] = filedrag.Entry{ID: item.ID, Name: name, Directory: n.Directory, Ref: filedrag.SourceRef(item.Ref)}
	}
	d.active = true
	return filedrag.Payload{
		Owner: d.owner, Internal: top, Ref: filedrag.SourceRef(d.ref), Items: entries,
		Valid: func() bool {
			if !d.current() {
				return false
			}
			m := d.owner.view
			if m.dirty {
				d.owner.prepare(m.compact)
			}
			for _, item := range top {
				if m.index[item] == nil {
					return false
				}
			}
			return true
		},
	}
}

func (m *fileTreeModel) clearHover() {
	m.hover, m.hoverDue = Item{}, time.Time{}
}

func (v *treeView) movableItems(d filedrag.Payload, target Item) []Item {
	s := v.s
	if d.Owner != s || !v.canAct() || FileRef(d.Ref) != s.Ref || !d.IsValid() {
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
	if v.o.CanMove != nil {
		// The host may publish a different snapshot while checking the move.
		if !v.o.CanMove(items, target) || !d.IsValid() || !s.CanMove(items, target) {
			return nil
		}
	}
	return items
}

func (v *treeView) dropTarget(c *ui.Context, content ui.Element, key Item) ui.Color {
	m := v.m
	if content.IsDisabled() || !content.InView() {
		if m.hover == key {
			m.clearHover()
		}
		return ui.Color{}
	}
	var ring ui.Color
	drag, over := ui.DragOver[filedrag.Payload](content)
	if over && v.movableItems(drag, key) != nil {
		ring = v.tok.Action.Primary
		if !m.Outline.Open.Has(key) {
			v.hoverSeen = true
			if m.hover != key {
				m.hover, m.hoverDue = key, c.Now().Add(600*time.Millisecond)
			}
			if !m.hoverDue.IsZero() && c.Now().Before(m.hoverDue) {
				c.After(m.hoverDue.Sub(c.Now()))
			} else if !m.hoverDue.IsZero() {
				m.hoverDue = time.Time{}
				v.queueInput(func(live *treeView) {
					if m.hover != key || !m.hoverDue.IsZero() {
						return
					}
					m.clearHover()
					if !live.o.ReadOnly && live.o.OnAction != nil && live.movableItems(drag, key) != nil {
						m.Outline.Open.Add(key)
					}
				})
			}
		}
	} else {
		if m.hover == key {
			m.clearHover()
		}
		if over {
			content.Cursor(ui.CursorNotAllowed)
			ring = v.tok.Status.Danger.Text
		}
	}
	if drag, dropped := ui.Drop[filedrag.Payload](content); dropped {
		v.queueInput(func(live *treeView) {
			if live.o.OnAction == nil || live.o.ReadOnly {
				return
			}
			if items := live.movableItems(drag, key); items != nil {
				if q, ok := live.s.Request(FileTreeMove, key, items, ""); ok {
					live.o.OnAction(q)
				}
			}
		})
	}
	return ring
}
