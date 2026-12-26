package treetable

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/treetablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

type mountedRowSlot struct {
	key          string
	el           ui.Element
	arrow        ui.Element
	depth        int
	staticIndent bool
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
func (slot *mountedRowSlot) mountPrefix(st *State, retain bool, readMaxDepth, peekMaxDepth func() int, disclosure func(depth int) ui.Element) {
	rowID := treetablecore.KeyRowID(slot.key)
	render := func(depth, visDepth int, reactiveIndent bool) {
		slot.depth = depth
		slot.staticIndent = !retain && !reactiveIndent
		slot.el.Level(depth + 1)
		if reactiveIndent && depth > 0 {
			ui.Box().Style(
				s.Width(func() float32 {
					return float32(clampTreeDepth(depth, readMaxDepth())) * treeIndentDIP
				}),
				s.Height(s.Fill),
				s.NoShrink(true),
			).AccessHidden(true)
		} else if visDepth > 0 {
			ui.Box().Style(
				s.Width(float32(visDepth)*treeIndentDIP),
				s.Height(s.Fill),
				s.NoShrink(true),
			).AccessHidden(true)
		}
		slot.arrow = disclosure(depth)
		slot.place(st)
	}
	if !retain {
		if n := st.tree.Node(rowID); n != nil {
			maxD := peekMaxDepth()
			visDepth := clampTreeDepth(n.Depth, maxD)
			render(n.Depth, visDepth, maxD >= 0 && n.Depth > maxD)
		}
		return
	}
	mount.KeyedUint64(func() uint64 {
		st.trackStruct()
		n := st.tree.Node(rowID)
		if n == nil {
			return 1
		}
		visDepth := clampTreeDepth(n.Depth, readMaxDepth())
		bits := (uint64(n.Depth) << 24) | (uint64(visDepth) << 3)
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
		depth := int(bits >> 24)
		visDepth := int((bits >> 3) & ((1 << 21) - 1))
		render(depth, visDepth, false)
	})
}
