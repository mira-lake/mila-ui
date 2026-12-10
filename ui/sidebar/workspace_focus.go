package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

type workspaceFocusSlot struct {
	handle    *ui.Handle
	key       sidebarcore.NodeID
	parentKey sidebarcore.NodeID
	rowIdx    int
}

type workspaceFocusState struct {
	pool            *handlepool.Pool
	slots           []workspaceFocusSlot
	boundCount      int
	key             sidebarcore.NodeID
	parentKey       sidebarcore.NodeID
	lastRowIdx      int
	inChildAction   bool
	hadFocusWithin  bool
	keyboardVisible bool
	// pendingKey bridges multi-pass builds within one frame: a newly mounted
	// row focused in pass 1 does not yet have its committed parent pointer in
	// pass 2, so treeRoot.FocusWithin() transiently reports false until commit.
	pendingKey    sidebarcore.NodeID
	pendingReveal bool
}

// Close returns pooled row handles when the workspace tree unmounts.
func (f *workspaceFocusState) Close() error {
	for i := range f.slots {
		if f.slots[i].handle != nil {
			f.pool.Put(*f.slots[i].handle)
		}
	}
	clear(f.slots)
	f.slots = nil
	f.boundCount = 0
	return nil
}

func (f *workspaceFocusState) syncFromPreviousFrame(c *ui.Context, treeFocusWithin bool) {
	if !treeFocusWithin {
		f.inChildAction = false
		f.boundCount = 0
		return
	}
	for i := 0; i < f.boundCount; i++ {
		s := &f.slots[i]
		if s.handle == nil {
			continue
		}
		if s.handle.Focused(c) {
			f.key = s.key
			f.parentKey = s.parentKey
			f.lastRowIdx = s.rowIdx
			f.inChildAction = false
			break
		}
		if s.handle.FocusWithin(c) {
			f.key = s.key
			f.parentKey = s.parentKey
			f.lastRowIdx = s.rowIdx
			f.inChildAction = true
			break
		}
	}
	f.boundCount = 0
}

func (f *workspaceFocusState) bind(c *ui.Context, row ui.Element, key, parentKey sidebarcore.NodeID, rowIdx int) {
	idx := f.boundCount
	if idx == len(f.slots) {
		h := handlepool.For(c).Take()
		f.slots = append(f.slots, workspaceFocusSlot{handle: &h})
	}
	s := &f.slots[idx]
	s.key = key
	s.parentKey = parentKey
	s.rowIdx = rowIdx
	row.Bind(s.handle)
	f.boundCount = idx + 1
}

type workspaceRowBuild struct {
	virtual              bool
	navPos               int
	totalNavigable       int
	rowIdx               int
	projectIdx           int
	worktreeIdx          int
	sessionIdx           int
	staticY              float32
	parentKey            sidebarcore.NodeID
	wantFocusKey         sidebarcore.NodeID
	wantFocusReveal      bool
	focus                *workspaceFocusState
	navMove              sidebarcore.NavMove
	prevFocusKey         sidebarcore.NodeID
	hadFocusWithin       bool
	pendingRowFocused    *bool
	drag                 *workspaceDragFrame
	recordProjectToggle  func(projectID string, expanded bool)
	recordWorktreeToggle func(projectID, worktreeID string, expanded bool)
}

func workspaceSessionInteractive(parentDisabled bool, sess *WorkspaceSession) bool {
	return !parentDisabled && !sess.Disabled && !sess.Exiting
}

func attachWorkspaceNavigableRow(
	c *ui.Context,
	tree ui.TreeParts,
	rb *workspaceRowBuild,
	nodeID sidebarcore.NodeID,
	rowKey string,
	open *bool,
	isBranch bool,
) (part ui.TreeItemParts, row ui.Element, focusVisible bool) {
	c.Key(rowKey)
	if rb.virtual {
		row = ui.ButtonBase(c).Role(ui.RoleTreeItem).Justify(ui.Start)
		if isBranch && open != nil {
			row.Expanded(*open)
		}
		if rb.navPos > 0 && rb.totalNavigable > 0 {
			row.PositionInSet(rb.navPos, rb.totalNavigable)
		}
	} else {
		part = tree.Item(open)
		row = part.Row
	}
	if rb.focus != nil {
		rb.focus.bind(c, row, nodeID, rb.parentKey, rb.rowIdx)
		if rb.wantFocusKey == nodeID {
			if rb.wantFocusReveal {
				row.Focus()
			} else {
				row.Focus(ui.FocusOptions{PreventScroll: true})
			}
		}
		if row.Focused() {
			rb.focus.key = nodeID
			rb.focus.parentKey = rb.parentKey
			rb.focus.lastRowIdx = rb.rowIdx
			rb.focus.inChildAction = false
			if rb.pendingRowFocused != nil && rb.focus.pendingKey == nodeID {
				*rb.pendingRowFocused = true
			}
			switch {
			case rb.navMove != sidebarcore.NavNone || row.FocusVisible():
				rb.focus.keyboardVisible = true
			case row.Pressed() || !rb.hadFocusWithin || rb.prevFocusKey != nodeID:
				rb.focus.keyboardVisible = false
			}
		}
		focusVisible = row.FocusVisible() || (row.Focused() && rb.focus.keyboardVisible)
	} else {
		focusVisible = row.FocusVisible()
	}
	return part, row, focusVisible
}

func workspacePollVirtualNavMove(treeRoot ui.Element, rtl, disabled bool) sidebarcore.NavMove {
	if disabled {
		return sidebarcore.NavNone
	}
	backKey, forthKey := ui.KeyLeft, ui.KeyRight
	if rtl {
		backKey, forthKey = ui.KeyRight, ui.KeyLeft
	}
	// Register every shortcut unconditionally so no frame ever drops a
	// registration when another key fired in the same build.
	hitDown := treeRoot.Shortcut(0, ui.KeyDown)
	hitUp := treeRoot.Shortcut(0, ui.KeyUp)
	hitHome := treeRoot.Shortcut(0, ui.KeyHome)
	hitEnd := treeRoot.Shortcut(0, ui.KeyEnd)
	hitForth := treeRoot.Shortcut(0, forthKey)
	hitBack := treeRoot.Shortcut(0, backKey)
	switch {
	case hitDown:
		return sidebarcore.NavNext
	case hitUp:
		return sidebarcore.NavPrev
	case hitHome:
		return sidebarcore.NavFirst
	case hitEnd:
		return sidebarcore.NavLast
	case hitForth:
		return sidebarcore.NavForth
	case hitBack:
		return sidebarcore.NavBack
	default:
		return sidebarcore.NavNone
	}
}
