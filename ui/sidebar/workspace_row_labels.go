package sidebar

import (
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/status"
)

func (r *workspaceRow) label() string {
	d := r.data.Get()
	switch r.id.Kind {
	case sidebarcore.NodeProject:
		return d.project.Label
	case sidebarcore.NodeWorktree:
		w := d.wt
		needShell, needWorkers, needRunning := sidebarcore.WorktreeLabelFlags(w.ActiveShells, d.stats, d.o.HideWorkerBadges, d.workers, d.running)
		parts := sidebarcore.WorktreeLabelParts{Branch: w.Branch, Node: d.node}
		if needShell {
			parts.ShellText = i18n.TextFor(r.v.ctx.Locale(), "sessionShellCount", map[string]any{"count": w.ActiveShells})
		}
		if needWorkers {
			parts.WorkersText = i18n.TextFor(r.v.ctx.Locale(), "sessionWorkersActive", map[string]any{"count": d.workers})
		}
		if needRunning {
			parts.RunningText = i18n.TextFor(r.v.ctx.Locale(), "sessionRunningCount", map[string]any{"count": d.running})
		}
		return sidebarcore.FormatWorktreeLabel(parts)
	}
	sess := d.session
	branch := ""
	if !d.o.ShowWorktrees && d.wt != nil && !d.wt.Primary {
		branch = d.wt.Branch
	}
	needBranch, needWorkers, wrapUnread, needPaused := sidebarcore.SessionLabelFlags(branch, d.o.HideWorkerBadges, sess.ActiveWorkers, sidebarcore.SessionTone(sess.Status.Tone), d.unread, sess.Status.QueuePaused)
	parts := sidebarcore.SessionLabelParts{Title: sess.Title, StatusText: status.SessionStatusTextIn(r.v.ctx, sess.Status.Tone)}
	if needBranch {
		parts.BranchText = i18n.TextFor(r.v.ctx.Locale(), "sessionWorktreeBranch", map[string]any{"branch": branch})
	}
	if needWorkers {
		parts.WorkersText = i18n.TextFor(r.v.ctx.Locale(), "sessionWorkersActive", map[string]any{"count": sess.ActiveWorkers})
	}
	if wrapUnread {
		parts.StatusText = i18n.TextFor(r.v.ctx.Locale(), "sessionWithUnread", map[string]any{"status": parts.StatusText})
	}
	if needPaused {
		parts.StatusText = i18n.TextFor(r.v.ctx.Locale(), "sessionWithQueuePaused", map[string]any{"status": parts.StatusText})
	}
	return sidebarcore.FormatSessionLabel(parts)
}
