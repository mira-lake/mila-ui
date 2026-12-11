package filetree

func (m *fileTreeModel) suspend(keepRename bool) bool {
	if m == nil {
		return false
	}
	changed := m.available || m.drag != nil || m.hover != (Item{}) || m.hoverCancel != nil
	m.drag = nil
	m.clearPointerInput()
	m.available = false
	m.clearHover()
	m.clearHoverTrailing()
	m.clearRevealSweep()
	if !keepRename && m.Edit != (Item{}) {
		m.clearEdit()
		m.errorText = ""
		changed = true
	}
	m.focusEdit = false
	return changed
}

func (m *fileTreeModel) retireMount(trFirstVisible Item) {
	if m == nil {
		return
	}
	m.suspend(false)
	m.restore = m.projectedCursor()
	if trFirstVisible != (Item{}) {
		m.resumeTop = trFirstVisible
	}
	m.cursor = Item{}
}
