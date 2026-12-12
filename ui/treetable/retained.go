package treetable

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	viewmount "github.com/mira-lake/mila-ui/internal/uishared/mount"
)

type mountedRowSlot struct {
	key   treeTableKey
	el    ui.Element
	arrow ui.Element
}

func (slot *mountedRowSlot) place(st *State) {
	if slot.key.Row.ID == "" {
		return
	}
	pos, size := st.siblingPlace(slot.key)
	if size > 0 {
		slot.el.PositionInSet(pos, size)
		if slot.arrow.Valid() {
			slot.arrow.PositionInSet(pos, size)
		}
	}
}

// Only the indent and disclosure depend on the row's shape. Keep the
// checkbox and host controls mounted when a row moves or gains children.
func (slot *mountedRowSlot) mountPrefix(st *State, retain bool, disclosure func(depth int) ui.Element) {
	n := slot.key.Row
	mount := func(depth int) {
		slot.el.Level(depth + 1)
		if depth > 0 {
			ui.Box().Style(s.Width(float32(depth)*treeIndentDIP), s.Height(s.Fill), s.NoShrink(true)).AccessHidden(true)
		}
		slot.arrow = disclosure(depth)
		slot.place(st)
	}
	if !retain {
		mount(n.Depth)
		return
	}
	type prefix struct {
		depth            int
		branch, disabled bool
	}
	viewmount.Keyed(func() prefix {
		st.trackStruct()
		return prefix{n.Depth, st.tree.Branch(n.ID), n.Disabled}
	}, func(p prefix) {
		if n.ID != "" {
			mount(p.depth)
		}
	})
}
