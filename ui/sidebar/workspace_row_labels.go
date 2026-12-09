package sidebar

import (
	mygoi18n "github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/status"
)

// workspaceLabelTemplates resolves parameterized i18n message identities at most
// once per WorkspaceTree build so row label caches immediately reflect runtime
// i18n.Register overrides without reformatting every row on warm frames.
type workspaceLabelTemplates struct {
	locale            string
	shellCount        *mygoi18n.Message
	shellCountSet     bool
	workersActive     *mygoi18n.Message
	workersActiveSet  bool
	runningCount      *mygoi18n.Message
	runningCountSet   bool
	worktreeBranch    *mygoi18n.Message
	worktreeBranchSet bool
	withUnread        *mygoi18n.Message
	withUnreadSet     bool
	withPaused        *mygoi18n.Message
	withPausedSet     bool
}

func (t *workspaceLabelTemplates) resolve(key string, cached **mygoi18n.Message, set *bool) *mygoi18n.Message {
	if !*set {
		lang := i18n.NormalizeLocale(t.locale)
		m, _, _ := i18n.Catalog.Message(lang, key)
		*cached = m
		*set = true
	}
	return *cached
}

type worktreeLabelKey struct {
	locale           string
	branch           string
	node             string
	activeShells     int
	showFoldedStats  bool
	hideWorkerBadges bool
	workers          int
	running          int
	shellMsg         *mygoi18n.Message
	workersMsg       *mygoi18n.Message
	runningMsg       *mygoi18n.Message
}

type worktreeLabelCache struct {
	ready bool
	key   worktreeLabelKey
	label string
}

type sessionLabelKey struct {
	locale           string
	title            string
	branch           string
	hideWorkerBadges bool
	activeWorkers    int
	statusText       string
	unread           bool
	queuePaused      bool
	branchMsg        *mygoi18n.Message
	workersMsg       *mygoi18n.Message
	unreadMsg        *mygoi18n.Message
	pausedMsg        *mygoi18n.Message
}

type sessionLabelCache struct {
	ready bool
	key   sessionLabelKey
	label string
}

func workspaceWorktreeLabel(c *ui.Context, row ui.Element, t *workspaceLabelTemplates, branch, node string, activeShells int, showFoldedStats, hideWorkerBadges bool, workers, running int) string {
	key := worktreeLabelKey{
		locale:           t.locale,
		branch:           branch,
		node:             node,
		activeShells:     activeShells,
		showFoldedStats:  showFoldedStats,
		hideWorkerBadges: hideWorkerBadges,
		workers:          workers,
		running:          running,
	}
	if activeShells > 0 {
		key.shellMsg = t.resolve("sessionShellCount", &t.shellCount, &t.shellCountSet)
	}
	if showFoldedStats {
		if !hideWorkerBadges && workers > 0 {
			key.workersMsg = t.resolve("sessionWorkersActive", &t.workersActive, &t.workersActiveSet)
		}
		if running > 0 {
			key.runningMsg = t.resolve("sessionRunningCount", &t.runningCount, &t.runningCountSet)
		}
	}
	cache := ui.Local(row, "wt-label", func() worktreeLabelCache { return worktreeLabelCache{} })
	if cache.ready && cache.key == key {
		return cache.label
	}
	label := key.branch
	if key.node != "" {
		label += " · " + key.node
	}
	if key.activeShells > 0 {
		label += " · " + i18n.Text(c, "sessionShellCount", map[string]any{"count": key.activeShells})
	}
	if key.showFoldedStats {
		if !key.hideWorkerBadges && key.workers > 0 {
			label += " · " + i18n.Text(c, "sessionWorkersActive", map[string]any{"count": key.workers})
		}
		if key.running > 0 {
			label += " · " + i18n.Text(c, "sessionRunningCount", map[string]any{"count": key.running})
		}
	}
	cache.ready = true
	cache.key = key
	cache.label = label
	return label
}

func workspaceSessionLabel(c *ui.Context, row ui.Element, t *workspaceLabelTemplates, title, branch string, hideWorkerBadges bool, activeWorkers int, tone status.SessionTone, unread, queuePaused bool) string {
	wrapUnread := unread && tone != status.SessionUnread
	key := sessionLabelKey{
		locale:           t.locale,
		title:            title,
		branch:           branch,
		hideWorkerBadges: hideWorkerBadges,
		activeWorkers:    activeWorkers,
		statusText:       status.SessionStatusText(c, tone),
		unread:           wrapUnread,
		queuePaused:      queuePaused,
	}
	if branch != "" {
		key.branchMsg = t.resolve("sessionWorktreeBranch", &t.worktreeBranch, &t.worktreeBranchSet)
	}
	if !hideWorkerBadges && activeWorkers > 0 {
		key.workersMsg = t.resolve("sessionWorkersActive", &t.workersActive, &t.workersActiveSet)
	}
	if wrapUnread {
		key.unreadMsg = t.resolve("sessionWithUnread", &t.withUnread, &t.withUnreadSet)
	}
	if queuePaused {
		key.pausedMsg = t.resolve("sessionWithQueuePaused", &t.withPaused, &t.withPausedSet)
	}
	cache := ui.Local(row, "sess-label", func() sessionLabelCache { return sessionLabelCache{} })
	if cache.ready && cache.key == key {
		return cache.label
	}
	label := key.title
	if key.branch != "" {
		label += " · " + i18n.Text(c, "sessionWorktreeBranch", map[string]any{"branch": key.branch})
	}
	if !key.hideWorkerBadges && key.activeWorkers > 0 {
		label += " · " + i18n.Text(c, "sessionWorkersActive", map[string]any{"count": key.activeWorkers})
	}
	statusText := key.statusText
	if key.unread {
		statusText = i18n.Text(c, "sessionWithUnread", map[string]any{"status": statusText})
	}
	if key.queuePaused {
		statusText = i18n.Text(c, "sessionWithQueuePaused", map[string]any{"status": statusText})
	}
	label += " · " + statusText
	cache.ready = true
	cache.key = key
	cache.label = label
	return label
}
