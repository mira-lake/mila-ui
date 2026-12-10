package sidebarcore

import "strings"

const labelSep = " · "

// NormalizeNodeLabel trims surrounding whitespace from a worktree host/node
// identifier.
func NormalizeNodeLabel(node string) string {
	return strings.TrimSpace(node)
}

// NeedsUnreadWrap reports whether a session status label should be wrapped with
// an explicit unread qualifier (omitted when tone is already ToneUnread).
func NeedsUnreadWrap(tone SessionTone, unread bool) bool {
	return unread && tone != ToneUnread
}

// WorktreeLabelFlags reports which parameterized fragments are required to
// format an accessible worktree row label.
func WorktreeLabelFlags(activeShells int, showFoldedStats, hideWorkerBadges bool, workers, running int) (needShell, needWorkers, needRunning bool) {
	needShell = activeShells > 0
	if showFoldedStats {
		needWorkers = !hideWorkerBadges && workers > 0
		needRunning = running > 0
	}
	return needShell, needWorkers, needRunning
}

// SessionLabelFlags reports which parameterized fragments are required to
// format an accessible session row label.
func SessionLabelFlags(branch string, hideWorkerBadges bool, activeWorkers int, tone SessionTone, unread, queuePaused bool) (needBranch, needWorkers, needUnread, needPaused bool) {
	needBranch = branch != ""
	needWorkers = !hideWorkerBadges && activeWorkers > 0
	needUnread = NeedsUnreadWrap(tone, unread)
	needPaused = queuePaused
	return needBranch, needWorkers, needUnread, needPaused
}

// WorktreeLabelParts holds pre-localized fragments assembled into a worktree
// accessible label.
type WorktreeLabelParts struct {
	Branch      string
	Node        string
	ShellText   string
	WorkersText string
	RunningText string
}

// FormatWorktreeLabel joins branch and any non-empty worktree summary parts
// with " · " in a single allocation when extra parts exist, or returns Branch
// unchanged with zero allocations when no suffixes apply.
func FormatWorktreeLabel(p WorktreeLabelParts) string {
	extra := 0
	if p.Node != "" {
		extra += len(labelSep) + len(p.Node)
	}
	if p.ShellText != "" {
		extra += len(labelSep) + len(p.ShellText)
	}
	if p.WorkersText != "" {
		extra += len(labelSep) + len(p.WorkersText)
	}
	if p.RunningText != "" {
		extra += len(labelSep) + len(p.RunningText)
	}
	if extra == 0 {
		return p.Branch
	}
	var b strings.Builder
	b.Grow(len(p.Branch) + extra)
	b.WriteString(p.Branch)
	if p.Node != "" {
		b.WriteString(labelSep)
		b.WriteString(p.Node)
	}
	if p.ShellText != "" {
		b.WriteString(labelSep)
		b.WriteString(p.ShellText)
	}
	if p.WorkersText != "" {
		b.WriteString(labelSep)
		b.WriteString(p.WorkersText)
	}
	if p.RunningText != "" {
		b.WriteString(labelSep)
		b.WriteString(p.RunningText)
	}
	return b.String()
}

// SessionLabelParts holds pre-localized fragments assembled into a session
// accessible label.
type SessionLabelParts struct {
	Title       string
	BranchText  string
	WorkersText string
	StatusText  string
}

// FormatSessionLabel joins Title, optional BranchText and WorkersText, and
// StatusText with " · " in a single allocation.
func FormatSessionLabel(p SessionLabelParts) string {
	size := len(p.Title) + len(labelSep) + len(p.StatusText)
	if p.BranchText != "" {
		size += len(labelSep) + len(p.BranchText)
	}
	if p.WorkersText != "" {
		size += len(labelSep) + len(p.WorkersText)
	}
	var b strings.Builder
	b.Grow(size)
	b.WriteString(p.Title)
	if p.BranchText != "" {
		b.WriteString(labelSep)
		b.WriteString(p.BranchText)
	}
	if p.WorkersText != "" {
		b.WriteString(labelSep)
		b.WriteString(p.WorkersText)
	}
	b.WriteString(labelSep)
	b.WriteString(p.StatusText)
	return b.String()
}
