package treetable

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/treetablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

type mountedRowSlot struct {
	key   string
	el    ui.Element
	arrow ui.Element
}

func (slot *mountedRowSlot) place(st *State) {
	if slot.key == "" {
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
	rowID := treetablecore.KeyRowID(slot.key)
	render := func(depth int) {
		slot.el.Level(depth + 1)
		if depth > 0 {
			ui.Box().Style(s.Width(float32(depth)*treeIndentDIP), s.Height(s.Fill), s.NoShrink(true)).AccessHidden(true)
		}
		slot.arrow = disclosure(depth)
		slot.place(st)
	}
	if !retain {
		if n := st.tree.Node(rowID); n != nil {
			render(n.Depth)
		}
		return
	}
	mount.KeyedUint64(func() uint64 {
		st.trackStruct()
		n := st.tree.Node(rowID)
		if n == nil {
			return 1
		}
		bits := uint64(n.Depth) << 3
		if st.tree.Branch(rowID) {
			bits |= 2
		}
		if n.Disabled {
			bits |= 4
		}
		return bits
	}, func(bits uint64) {
		if bits&1 != 0 {
			return
		}
		render(int(bits >> 3))
	})
}
