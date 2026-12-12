package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
)

func (v *workspaceView) focusMounted() {
	if r := v.rows[v.pendingFocus]; r != nil && r.el.Valid() {
		v.pendingFocus = sidebarcore.NodeID{}
		r.el.Focus(ui.FocusOptions{PreventScroll: true})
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
	if ui.Current().Direction() == ui.RightToLeft {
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
	model := v.model.Peek()
	o := model.src.o
	key, moved, toggled := sidebarcore.ApplyVirtualNavMove(model.src.projects, o.Disabled, o.ShowWorktrees, id, move)
	if toggled {
		v.notifyToggle(o, key, move == sidebarcore.NavForth)
	} else if moved {
		v.pendingFocus = key
		v.focused.Set(key)
		loc := v.focusLocation.Peek()
		if loc.FocusFound {
			v.lastIndex = loc.FocusRowIdx
			v.scrollNearest(model, loc.FocusY, loc.FocusBottom)
		}
		v.focusMounted()
	}
	return true
}

func (v *workspaceView) notifyToggle(o WorkspaceTreeOptions, key sidebarcore.NodeID, open bool) {
	v.changed.Notify()
	if key.Kind == sidebarcore.NodeProject {
		if o.OnProjectToggle != nil {
			o.OnProjectToggle(key.ProjectID, open)
		}
	} else if o.OnWorktreeToggle != nil {
		o.OnWorktreeToggle(key.ProjectID, key.WorktreeID, open)
	}
}
