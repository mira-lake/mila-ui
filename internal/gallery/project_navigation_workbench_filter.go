package gallery

import (
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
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
			d.Projects[pi].Sessions[si].Status.Unread = false
		}
		for wi := range d.Projects[pi].Worktrees {
			for si := range d.Projects[pi].Worktrees[wi].Sessions {
				d.Projects[pi].Worktrees[wi].Sessions[si].Status.Unread = false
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
		if !s.Exiting && (s.Status.Tone == status.SessionRunning || s.Status.Tone == status.SessionInterrupting) {
			n++
		}
	}
	return n
}
