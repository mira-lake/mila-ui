package gallery

import (
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func (d *navWorkbenchDemo) expandAllWorktrees(locale string) {
	for pi := range d.Projects {
		d.Projects[pi].Expanded = true
		for wi := range d.Projects[pi].Worktrees {
			d.Projects[pi].Worktrees[wi].Expanded = true
		}
	}
	d.Filter.ExpandAllOverrides()
	d.LastEvent.Set(navWorkbenchCopy(locale, "EventExpandedAll"))
}

func (d *navWorkbenchDemo) markAllSessionsRead(locale string) {
	defer d.Filter.Invalidate()
	for pi := range d.Projects {
		for si := range d.Projects[pi].Sessions {
			clearSessionUnread(&d.Projects[pi].Sessions[si].Status)
		}
		for wi := range d.Projects[pi].Worktrees {
			for si := range d.Projects[pi].Worktrees[wi].Sessions {
				clearSessionUnread(&d.Projects[pi].Worktrees[wi].Sessions[si].Status)
			}
		}
	}
	d.LastEvent.Set(navWorkbenchCopy(locale, "EventMarkedAllRead"))
}

func (d *navWorkbenchDemo) findWorktreeByID(wtID string) *sidebar.WorkspaceWorktree {
	for pi := range d.Projects {
		for wi := range d.Projects[pi].Worktrees {
			if d.Projects[pi].Worktrees[wi].ID == wtID {
				return &d.Projects[pi].Worktrees[wi]
			}
		}
	}
	return nil
}

func (d *navWorkbenchDemo) findSessionByID(sessionID string) *sidebar.WorkspaceSession {
	for pi := range d.Projects {
		p := &d.Projects[pi]
		for si := range p.Sessions {
			if p.Sessions[si].ID == sessionID {
				return &p.Sessions[si]
			}
		}
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			for si := range w.Sessions {
				if w.Sessions[si].ID == sessionID {
					return &w.Sessions[si]
				}
			}
		}
	}
	return nil
}

func (d *navWorkbenchDemo) canSafelyRemoveWorktree(wt *sidebar.WorkspaceWorktree, meta *navWorkbenchWorktreeMeta) bool {
	if wt == nil || wt.Primary {
		return false
	}
	if meta != nil && (meta.Locked || meta.DirtyFiles > 0 || meta.UnmergedCommits > 0) {
		return false
	}
	return workbenchWorktreeRunningCount(*wt) == 0
}

func workbenchWorktreeRunningCount(wt sidebar.WorkspaceWorktree) int {
	n := 0
	for _, s := range wt.Sessions {
		if !s.Exiting && (s.Status.Tone == session.Running || s.Status.Tone == session.Interrupting) {
			n++
		}
	}
	return n
}
