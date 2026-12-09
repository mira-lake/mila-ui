package filetree

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

func (v *treeView) bind(c *ui.Context, root ui.Element) {
	m := v.m
	mount.Bind(c, root, "filetree-mount", m, (*fileTreeModel).retireMount)
	if m.pool == nil {
		m.pool = handlepool.For(c)
		m.Outline.List.Handle = m.pool.Take()
	}
	if (v.o.ReadOnly || v.o.OnAction == nil) && m.Edit != (Item{}) {
		m.clearEdit()
		m.errorText = ""
	}
	if c.WindowHidden() || root.IsDisabled() {
		m.suspend(false)
	}
	ref := handlepool.Local(c, root, "tree-root")
	root.Bind(ref)
	services := c.Services()
	// Layout commits after input actions. Observe it even when a hidden
	// ancestor prevents this subtree from drawing.
	overlay.Owner(c, "ft-layout-"+strconv.FormatUint(root.ID(), 16)).AccessHidden(true).DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		target := c.Resolve(*ref)
		enabled := target.Valid() && !target.IsDisabled() && !c.WindowHidden()
		if !enabled || !target.InView() {
			// Keep a displayed rename input keyed in the mounted tree for native undo.
			if m.suspend(enabled && m.editAction == FileTreeRename && m.visibleDraft == m.editGen) {
				services.Invalidate()
			}
			return
		}
		needsFocus := false
		if v.builtDraft != 0 && v.builtDraft == m.editGen && m.visibleDraft != m.editGen {
			if editor := c.Resolve(*v.editor); editor.Valid() && editor.InView() {
				m.visibleDraft = v.builtDraft
				needsFocus = m.focusEdit
			}
		}
		if !m.available || len(m.afterLayout) != 0 || needsFocus {
			m.available = true
			m.readyInput = append(m.readyInput, m.afterLayout...)
			m.afterLayout = nil
			services.Invalidate()
		}
	})
}

func (m *fileTreeModel) suspend(keepRename bool) bool {
	changed := m.available || len(m.afterLayout) != 0 || len(m.readyInput) != 0
	m.afterLayout, m.readyInput = nil, nil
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

func (m *fileTreeModel) retireMount() {
	m.suspend(false)
	m.restore = m.projectedCursor()
	first, _ := m.Outline.List.Visible()
	if first >= 0 && first < m.Outline.Rows() {
		m.resumeTop = m.Outline.Item(first)
	}
	m.cursor = -1
	m.pool.Put(m.Outline.List.Handle)
	m.pool = nil
	// List retains the last frame's row builder, window and callbacks.
	// Keep the expansion and stable cursor independently of that frame.
	m.Outline = &ui.OutlineState[Item]{Open: m.Outline.Open, Generation: m.Outline.Generation}
}

// Queue only user gestures whose permission depends on the current layout.
// Host callbacks run on a subsequent build using its current options.
func (v *treeView) queueInput(action func(*treeView)) {
	if v.canAct() {
		v.m.afterLayout = append(v.m.afterLayout, action)
	}
}

func (v *treeView) deliverInput(c *ui.Context) {
	actions := v.m.readyInput
	if len(actions) == 0 {
		return
	}
	v.m.readyInput = nil
	for _, action := range actions {
		if v.canAct() {
			action(v)
		}
	}
	c.Invalidate()
}
