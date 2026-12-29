package sidebar

import (
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/x/session"
)

func (r *workspaceRow) label() string {
	d := r.data.Get()
	c := r.v.ctx.Value()
	loc := i18n.ResolveLocaleIn(c)
	switch r.id.Kind {
	case sidebarcore.NodeProject:
		switch d.projectTone {
		case session.Waiting:
			return d.project.Label + " · " + i18n.TextFor(loc, "filterNeedsAttention", nil)
		case session.Running:
			return d.project.Label + " · " + i18n.TextFor(loc, "workspaceNavStatusRunning", nil)
		case session.Unread:
			return i18n.TextFor(loc, "sessionWithUnread", map[string]any{"status": d.project.Label})
		}
		return d.project.Label
	case sidebarcore.NodeWorktree:
		w := d.wt
		needShell, needWorkers, needRunning := sidebarcore.WorktreeLabelFlags(w.ActiveShells, d.stats, r.v.o.HideWorkerBadges, d.workers, d.running)
		parts := sidebarcore.WorktreeLabelParts{Branch: w.Branch, Node: d.node}
		if needShell {
			parts.ShellText = i18n.TextFor(loc, "sessionShellCount", map[string]any{"count": w.ActiveShells})
		}
		if needWorkers {
			parts.WorkersText = i18n.TextFor(loc, "sessionWorkersActive", map[string]any{"count": d.workers})
		}
		if needRunning {
			parts.RunningText = i18n.TextFor(loc, "sessionRunningCount", map[string]any{"count": d.running})
		}
		label := sidebarcore.FormatWorktreeLabel(parts)
		if d.unread {
			label = i18n.TextFor(loc, "sessionWithUnread", map[string]any{"status": label})
		}
		return label
	}
	sess := d.session
	branch := ""
	if !r.v.o.ShowWorktrees && d.wt != nil && !d.wt.Primary {
		branch = d.wt.Branch
	}
	needBranch, needWorkers, wrapUnread, needPaused := sidebarcore.SessionLabelFlags(branch, r.v.o.HideWorkerBadges, sess.ActiveWorkers, sidebarcore.SessionTone(sess.Status.Tone), d.unread, sess.Status.QueuePaused)
	parts := sidebarcore.SessionLabelParts{Title: sess.Title, StatusText: sess.Status.Label}
	if parts.StatusText == "" {
		parts.StatusText = i18n.SessionStatusTextFor(loc, string(sess.Status.Tone))
	} else {
		wrapUnread = d.unread
	}
	if needBranch {
		parts.BranchText = i18n.TextFor(loc, "sessionWorktreeBranch", map[string]any{"branch": branch})
	}
	if needWorkers {
		parts.WorkersText = i18n.TextFor(loc, "sessionWorkersActive", map[string]any{"count": sess.ActiveWorkers})
	}
	if wrapUnread {
		parts.StatusText = i18n.TextFor(loc, "sessionWithUnread", map[string]any{"status": parts.StatusText})
	}
	if needPaused {
		parts.StatusText = i18n.TextFor(loc, "sessionWithQueuePaused", map[string]any{"status": parts.StatusText})
	}
	return sidebarcore.FormatSessionLabel(parts)
}
