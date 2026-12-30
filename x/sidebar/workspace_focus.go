package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

func (v *workspaceView) focusMounted() {
	if r := v.rows[v.pendingFocus]; r != nil && r.el.Valid() {
		vis := v.pendingFocusVisible
		v.pendingFocus = sidebarcore.NodeID{}
		v.pendingFocusVisible = false
		r.el.Focus(ui.FocusOptions{PreventScroll: true, FocusVisible: vis})
	}
}

func (v *workspaceView) navigate(id sidebarcore.NodeID, k ui.KeyEvent) bool {
	if k.Mods != 0 || v.blocked() {
		return false
	}
	if k.Key == ui.KeyEscape && v.drag.active() {
		v.cancelDrag(true)
		return true
	}
	back, forth := ui.KeyLeft, ui.KeyRight
	if v.rtl.Peek() {
		back, forth = forth, back
	}
	var move sidebarcore.NavMove
	switch k.Key {
	case ui.KeyDown:
		move = sidebarcore.NavNext
	case ui.KeyUp:
		move = sidebarcore.NavPrev
	case ui.KeyHome:
		move = sidebarcore.NavFirst
	case ui.KeyEnd:
		move = sidebarcore.NavLast
	case back:
		move = sidebarcore.NavBack
	case forth:
		move = sidebarcore.NavForth
	default:
		return false
	}
	if v.drag.active() {
		return true
	}
	model := v.model.Peek()
	key, moved, toggled := v.applyNavMove(model, id, move)
	if toggled {
		v.notifyToggle(key, move == sidebarcore.NavForth)
	} else if moved || (move == sidebarcore.NavFirst || move == sidebarcore.NavLast) && key == v.focused.Peek() {
		v.focusRow(model, key, moved)
	}
	return true
}

func (v *workspaceView) focusRow(model *workspaceModel, key sidebarcore.NodeID, moved bool) {
	if moved {
		v.pendingFocus = key
		v.pendingFocusVisible = true
		v.focused.Set(key)
	}
	loc := v.focusLocation.Peek()
	if loc.FocusFound {
		v.lastIndex = loc.FocusRowIdx
		v.scrollNearest(model, loc.FocusY, loc.FocusBottom)
	}
	if moved {
		v.focusMounted()
	}
}

func (v *workspaceView) handleSearchKey(k ui.KeyEvent) bool {
	if v.unavailable() || v.blocked() {
		return false
	}
	if mount.RepeatEnter(k) {
		return true
	}
	live := ui.Untrack(v.source.Get).projects
	var key sidebarcore.NodeID
	if plan := sidebarcore.InspectVirtualTree(live, false, v.o.ShowWorktrees, workspaceLayoutMetrics, nil, sidebarcore.NodeID{}, sidebarcore.NodeID{}, sidebarcore.NodeID{}); plan.JumpCount > 0 {
		t, loc := plan.JumpTargets[0], plan.JumpLocs[0]
		key = sidebarcore.SessionNodeID(t.ProjectID, t.WorktreeID, loc.WI >= 0, t.SessionID)
	} else if k.Key == ui.KeyDown {
		key, _ = sidebarcore.FirstNavigableKey(live, false)
	}
	if k.Key == ui.KeyDown && key.Valid() {
		v.focusRow(v.model.Peek(), key, true)
		return true
	}
	if k.Key == ui.KeyEnter && key.Kind == sidebarcore.NodeSession && v.o.OnSelectSession != nil {
		v.o.OnSelectSession(key.ProjectID, key.WorktreeID, key.ItemID)
		return true
	}
	return false
}

func (v *workspaceView) notifyToggle(key sidebarcore.NodeID, open bool) {
	bumpRev(v.changed)
	if key.Kind == sidebarcore.NodeProject {
		if v.o.OnProjectToggle != nil {
			v.o.OnProjectToggle(key.ProjectID, open)
		}
	} else if v.o.OnWorktreeToggle != nil {
		v.o.OnWorktreeToggle(key.ProjectID, key.WorktreeID, open)
	}
}
