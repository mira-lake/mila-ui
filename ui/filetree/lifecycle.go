package filetree

import (
	"slices"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The model can outlive every window displaying it. Only the last view
// leaves a bookmark, and only its own window can consume it.
type treeMounts struct {
	views  []weak.Pointer[treeRuntime]
	window weak.Pointer[ui.Context]
	top    Item
}

func (m *fileTreeModel) attach(rt *treeRuntime) {
	rt.resumeTop = Item{}
	rt.scrollRequested = false
	rt.receivedViewport = false
	if m.window.Value() == rt.c {
		rt.resumeTop = m.top
	}
	m.top = Item{}
	m.window = weak.Pointer[ui.Context]{}
	m.views = append(m.views, weak.Make(rt))
}

func (rt *treeRuntime) clearRevealSweep() {
	rt.revealSweep.Clear()
	rt.revealSweepKey = Item{}
	rt.revealSweepActive = Item{}
	rt.revealSweepArmed = false
}

// Each outline receives an outside press when a sibling is pressed. Only
// the view handling the gesture can cancel its pending press or its payload.
func (m *fileTreeModel) cancelPress(rt *treeRuntime) {
	if m.dirPress != nil && m.dirPress.owner == rt {
		m.dirPress = nil
	}
	if d := m.drag; d != nil && d.rt == rt {
		d.active, d.pressed = false, false
	}
}

func (m *fileTreeModel) releaseGesture(rt *treeRuntime) {
	m.cancelPress(rt)
	if m.drag != nil && m.drag.rt == rt {
		m.drag = nil
	}
}

func (m *fileTreeModel) suspend(rt *treeRuntime, keepRename bool) bool {
	if m == nil {
		return false
	}
	changed := m.drag != nil && m.drag.rt == rt
	m.releaseGesture(rt)
	rt.clearHover()
	rt.clearRevealSweep()
	for _, ref := range m.views {
		if other := ref.Value(); other != nil && other != rt && other.alive && other.availableMemo.Peek() {
			return changed
		}
	}
	m.enterSubmitted = false
	m.clearHoverTrailing()
	if !keepRename && m.Edit != (Item{}) {
		m.clearEdit()
		m.errorText = ""
		changed = true
	}
	m.focusEdit = false
	return changed
}

func (m *fileTreeModel) retireMount(rt *treeRuntime) {
	m.views = slices.DeleteFunc(m.views, func(ref weak.Pointer[treeRuntime]) bool {
		view := ref.Value()
		return view == nil || view == rt
	})
	if len(m.views) == 0 {
		m.suspend(rt, false)
		m.restore = m.projectedCursor()
		m.cursor = Item{}
		m.top = rt.firstVisibleItem()
		m.window = weak.Make(rt.c)
		return
	}
	m.releaseGesture(rt)
	rt.clearHover()

	// DynamicOn constructs replacements before the outgoing owner runs its
	// cleanups in reverse order. Pair only fresh lists in that window. The
	// old and new list share the projection, so no row scan is necessary.
	if rt.alive || rt.tr == nil || !rt.tr.Valid() {
		return
	}
	first, last := rt.tr.Visible()
	if first < 0 || last <= first {
		return
	}
	for _, ref := range slices.Backward(m.views) {
		next := ref.Value()
		if next == nil || next.c != rt.c || next.receivedViewport || next.tr == nil || !next.tr.Valid() {
			continue
		}
		if _, shown := next.tr.Visible(); shown != 0 || next.inViewSeen.Peek() {
			continue
		}
		next.receivedViewport = true
		if !next.scrollRequested {
			next.tr.ScrollTo(first, s.Start)
		}
		return
	}
}
