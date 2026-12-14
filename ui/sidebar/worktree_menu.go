package sidebar

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
)

// DefaultWorktreeRemoveHoldDuration is the continuous hold duration required to
// confirm destructive worktree removal when HoldDuration is left zero.
const DefaultWorktreeRemoveHoldDuration = overlay.HoldConfirmDuration

// WorktreeMenuActionID identifies a canonical action emitted by
// [WorktreeActionMenu].
type WorktreeMenuActionID string

const (
	// WorktreeActionOpenWorkspace enters the worktree workspace view.
	WorktreeActionOpenWorkspace WorktreeMenuActionID = "open-workspace"
	// WorktreeActionNewSession creates a new session inside this worktree.
	WorktreeActionNewSession WorktreeMenuActionID = "new-session"
	// WorktreeActionViewDiff opens the Git diff view for this worktree.
	WorktreeActionViewDiff WorktreeMenuActionID = "view-diff"
	// WorktreeActionOpenTerminal opens an interactive shell in this worktree.
	WorktreeActionOpenTerminal WorktreeMenuActionID = "open-terminal"
	// WorktreeActionCopyPath copies the worktree filesystem path.
	WorktreeActionCopyPath WorktreeMenuActionID = "copy-path"
	// WorktreeActionOpenExternal identifies the optional "Open in" submenu.
	// Choosing an app calls OnOpenExternal only.
	WorktreeActionOpenExternal WorktreeMenuActionID = "open-external"

	// WorktreeActionCommit commits uncommitted working tree changes.
	WorktreeActionCommit WorktreeMenuActionID = "commit"
	// WorktreeActionMergeToBase merges a standalone worktree branch into its base.
	WorktreeActionMergeToBase WorktreeMenuActionID = "merge"
	// WorktreeActionSyncBase updates the worktree branch with its base branch.
	WorktreeActionSyncBase WorktreeMenuActionID = "sync-base"
	// WorktreeActionPublishBranch publishes a local branch to configure upstream.
	WorktreeActionPublishBranch WorktreeMenuActionID = "publish-branch"
	// WorktreeActionPush pushes local commits to the configured upstream branch.
	WorktreeActionPush WorktreeMenuActionID = "push"
	// WorktreeActionPullRequest creates or opens a pull request for the branch.
	WorktreeActionPullRequest WorktreeMenuActionID = "pull-request"
	// WorktreeActionAskAI hands wrapping up or conflict resolution to an AI session.
	WorktreeActionAskAI WorktreeMenuActionID = "ask-ai"

	// WorktreeActionRenameBranch renames the standalone worktree branch.
	WorktreeActionRenameBranch WorktreeMenuActionID = "rename-branch"
	// WorktreeActionRemove removes the standalone worktree after hold confirmation.
	WorktreeActionRemove WorktreeMenuActionID = "remove"
)

// WorktreeExternalApp describes a host-supplied external target rendered inside
// the optional "Open in" submenu of [WorktreeActionMenu].
type WorktreeExternalApp struct {
	ID    string
	Label string
	Icon  *ui.SVG
}

// WorktreeMenuOptions describes host-measured Git worktree status and action
// callbacks for [WorktreeActionMenu]. Zero-value flags describe a clean,
// standalone local worktree without a configured remote.
type WorktreeMenuOptions struct {
	// ObjectID identifies this worktree across rebuilds and is passed unchanged
	// to OnAction and OnOpenExternal.
	ObjectID string
	// Branch is the checked-out branch name (defaults to "HEAD" when empty).
	Branch string
	// BaseBranch is the comparison base branch shown in the header detail.
	BaseBranch string
	// Primary marks the repository's primary checkout (such as main). Primary
	// worktrees omit merge-to-base, rename-branch, and remove actions.
	Primary bool
	// Ahead and Behind report commit counts relative to BaseBranch.
	Ahead, Behind int
	// DirtyFiles is the number of uncommitted modified or untracked paths.
	DirtyFiles int
	// UnmergedCommits reports local commits not yet merged into BaseBranch.
	UnmergedCommits int
	// RunningSessions reports active sessions currently running in this worktree.
	RunningSessions int
	// Locked reports whether git worktree lock protects this checkout.
	Locked bool
	// HasRemote reports whether a remote repository is configured. When false,
	// remote-only publish/push and pull-request actions are omitted.
	HasRemote bool
	// HasUpstream reports whether the current branch tracks a remote upstream.
	// When HasRemote is true and HasUpstream is false, the menu offers Publish
	// branch (git push -u) and guards Pull Request until published.
	HasUpstream bool
	// PullRequestLabel optionally overrides the localized PR label (for example
	// "View PR #142").
	PullRequestLabel string
	// SyncCommand overrides the monospace command subtitle for syncing with
	// BaseBranch (default "git rebase").
	SyncCommand string
	// Detail optionally overrides the localized header summary line.
	Detail string
	// TriggerLabel optionally overrides the accessible menu trigger label.
	TriggerLabel string
	// Outcome optionally displays a host-reported status message in the menu.
	Outcome string
	// ContextOnly omits the inline ⋯ trigger when contextTarget is valid.
	ContextOnly bool
	// Disabled disables both the inline trigger and the row context menu.
	Disabled bool
	// MaxHeight optionally caps the menu popup height in DIPs.
	MaxHeight float32
	// HoldDuration overrides [DefaultWorktreeRemoveHoldDuration] (600ms) for
	// WorktreeActionRemove.
	HoldDuration time.Duration
	// ExternalApps populates an optional "Open in" submenu in section 0.
	ExternalApps []WorktreeExternalApp
	// ExtraActions optionally appends additional caller actions into their
	// declared menu sections.
	ExtraActions []menu.ActionItem
	// OnAction handles canonical worktree menu actions with the original ObjectID.
	OnAction func(objectID string, action WorktreeMenuActionID)
	// OnOpenExternal handles clicks in the optional "Open in" submenu with the
	// original ObjectID and WorktreeExternalApp.ID.
	OnOpenExternal func(objectID, appID string)
}

// WorktreeMenuHeaderDetail builds the concise localized header subtitle line
// summarizing primary status, comparison base, ahead/behind counts, upstream
// presence, working tree cleanliness, and lock state.
func WorktreeMenuHeaderDetail(o WorktreeMenuOptions) string {
	return worktreeMenuHeaderDetailIn(ui.Current(), o)
}

func worktreeMenuHeaderDetailIn(c *ui.Context, o WorktreeMenuOptions) string {
	if s := strings.TrimSpace(o.Detail); s != "" {
		return s
	}
	loc := i18n.ResolveLocaleIn(c)
	parts := make([]string, 0, 5)
	if o.Primary {
		parts = append(parts, i18n.TextFor(loc, "worktreeMenuDetailPrimary", nil))
	}
	if base := strings.TrimSpace(o.BaseBranch); base != "" {
		parts = append(parts, i18n.TextFor(loc, "worktreeMenuDetailBase", map[string]any{"base": base}))
	}
	if o.Ahead > 0 || o.Behind > 0 {
		var sync []string
		if o.Ahead > 0 {
			sync = append(sync, fmt.Sprintf("↑%d", o.Ahead))
		}
		if o.Behind > 0 {
			sync = append(sync, fmt.Sprintf("↓%d", o.Behind))
		}
		parts = append(parts, strings.Join(sync, " "))
	}
	if o.HasRemote && !o.HasUpstream {
		parts = append(parts, i18n.TextFor(loc, "worktreeMenuDetailNoUpstream", nil))
	}
	if o.DirtyFiles > 0 {
		parts = append(parts, i18n.TextFor(loc, "worktreeMenuDetailDirty", map[string]any{"count": o.DirtyFiles}))
	} else {
		parts = append(parts, i18n.TextFor(loc, "worktreeMenuDetailClean", nil))
	}
	if o.Locked {
		parts = append(parts, i18n.TextFor(loc, "worktreeMenuDetailLocked", nil))
	}
	return strings.Join(parts, " · ")
}

// WorktreeMenuItems builds the canonical, localized, guardrailed action list
// for a Git worktree menu so hosts can either pass options directly to
// [WorktreeActionMenu] or inspect and extend the structured items.
func WorktreeMenuItems(o WorktreeMenuOptions) []menu.ActionItem {
	return worktreeMenuItemsIn(ui.Current(), o)
}

func worktreeMenuItemsIn(c *ui.Context, o WorktreeMenuOptions) []menu.ActionItem {
	loc := i18n.ResolveLocaleIn(c)
	invoke := func(action WorktreeMenuActionID) func(string) {
		if o.OnAction == nil {
			return nil
		}
		return func(id string) { o.OnAction(id, action) }
	}
	syncCmd := strings.TrimSpace(o.SyncCommand)
	if syncCmd == "" {
		syncCmd = "git rebase"
	}
	holdDur := o.HoldDuration
	if holdDur <= 0 {
		holdDur = DefaultWorktreeRemoveHoldDuration
	}

	items := make([]menu.ActionItem, 0, 14+len(o.ExtraActions))

	// Section 0: Workspace and daily work entry points.
	items = append(items,
		menu.ActionItem{
			ID:       string(WorktreeActionOpenWorkspace),
			Label:    i18n.TextFor(loc, "worktreeMenuOpenWorkspace", nil),
			Section:  0,
			Icon:     icons.AppWindow(),
			OnInvoke: invoke(WorktreeActionOpenWorkspace),
		},
		menu.ActionItem{
			ID:       string(WorktreeActionNewSession),
			Label:    i18n.TextFor(loc, "worktreeMenuNewSession", nil),
			Section:  0,
			Icon:     icons.MessageSquarePlus(),
			OnInvoke: invoke(WorktreeActionNewSession),
		},
		menu.ActionItem{
			ID:       string(WorktreeActionViewDiff),
			Label:    i18n.TextFor(loc, "worktreeMenuViewDiff", nil),
			Command:  "git diff",
			Section:  0,
			Icon:     icons.FileDiff(),
			OnInvoke: invoke(WorktreeActionViewDiff),
		},
		menu.ActionItem{
			ID:       string(WorktreeActionOpenTerminal),
			Label:    i18n.TextFor(loc, "worktreeMenuOpenTerminal", nil),
			Section:  0,
			Icon:     icons.Terminal(),
			OnInvoke: invoke(WorktreeActionOpenTerminal),
		},
		menu.ActionItem{
			ID:       string(WorktreeActionCopyPath),
			Label:    i18n.TextFor(loc, "worktreeMenuCopyPath", nil),
			Section:  0,
			Icon:     icons.Copy(),
			OnInvoke: invoke(WorktreeActionCopyPath),
		},
	)
	if len(o.ExternalApps) > 0 {
		children := make([]menu.ActionItem, 0, len(o.ExternalApps))
		for _, app := range o.ExternalApps {
			appID := app.ID
			var fn func(string)
			if o.OnOpenExternal != nil {
				fn = func(objID string) { o.OnOpenExternal(objID, appID) }
			}
			children = append(children, menu.ActionItem{
				ID:       "ext:" + appID,
				Label:    app.Label,
				Icon:     app.Icon,
				OnInvoke: fn,
			})
		}
		items = append(items, menu.ActionItem{
			ID:       string(WorktreeActionOpenExternal),
			Label:    i18n.TextFor(loc, "worktreeMenuOpenExternal", nil),
			Section:  0,
			Icon:     icons.ExternalLink(),
			Children: children,
		})
	}

	// Section 1: Branch sync, upstream publishing, delivery, and AI wrap-up.
	if o.DirtyFiles > 0 {
		items = append(items, menu.ActionItem{
			ID:       string(WorktreeActionCommit),
			Label:    i18n.TextFor(loc, "worktreeMenuCommit", nil),
			Command:  "git commit",
			Section:  1,
			Icon:     icons.GitCommitHorizontal(),
			OnInvoke: invoke(WorktreeActionCommit),
		})
	}
	if !o.Primary {
		merge := menu.ActionItem{
			ID:       string(WorktreeActionMergeToBase),
			Label:    i18n.TextFor(loc, "worktreeMenuMerge", nil),
			Command:  "git merge",
			Section:  1,
			Icon:     icons.GitMerge(),
			OnInvoke: invoke(WorktreeActionMergeToBase),
		}
		if o.DirtyFiles > 0 {
			merge.Disabled = true
			merge.Reason = i18n.TextFor(loc, "worktreeMenuMergeDirtyReason", nil)
		}
		items = append(items, merge)
	}
	syncItem := menu.ActionItem{
		ID:       string(WorktreeActionSyncBase),
		Label:    i18n.TextFor(loc, "worktreeMenuSync", nil),
		Command:  syncCmd,
		Section:  1,
		Icon:     icons.RefreshCw(),
		OnInvoke: invoke(WorktreeActionSyncBase),
	}
	if o.DirtyFiles > 0 {
		syncItem.Disabled = true
		syncItem.Reason = i18n.TextFor(loc, "worktreeMenuSyncDirtyReason", nil)
	}
	items = append(items, syncItem)

	if o.HasRemote {
		prLabel := strings.TrimSpace(o.PullRequestLabel)
		if prLabel == "" {
			prLabel = i18n.TextFor(loc, "worktreeMenuPR", nil)
		}
		if !o.HasUpstream {
			items = append(items,
				menu.ActionItem{
					ID:       string(WorktreeActionPublishBranch),
					Label:    i18n.TextFor(loc, "worktreeMenuPublish", nil),
					Command:  "git push -u",
					Section:  1,
					Icon:     icons.Upload(),
					OnInvoke: invoke(WorktreeActionPublishBranch),
				},
				menu.ActionItem{
					ID:       string(WorktreeActionPullRequest),
					Label:    prLabel,
					Section:  1,
					Disabled: true,
					Reason:   i18n.TextFor(loc, "worktreeMenuPRNoUpstreamReason", nil),
					Icon:     icons.GitPullRequest(),
					OnInvoke: invoke(WorktreeActionPullRequest),
				},
			)
		} else {
			items = append(items,
				menu.ActionItem{
					ID:       string(WorktreeActionPush),
					Label:    i18n.TextFor(loc, "worktreeMenuPush", nil),
					Command:  "git push",
					Section:  1,
					Icon:     icons.Upload(),
					OnInvoke: invoke(WorktreeActionPush),
				},
				menu.ActionItem{
					ID:       string(WorktreeActionPullRequest),
					Label:    prLabel,
					Section:  1,
					Icon:     icons.GitPullRequest(),
					OnInvoke: invoke(WorktreeActionPullRequest),
				},
			)
		}
	}

	items = append(items, menu.ActionItem{
		ID:       string(WorktreeActionAskAI),
		Label:    i18n.TextFor(loc, "worktreeMenuAskAI", nil),
		Section:  1,
		Icon:     icons.Sparkles(),
		OnInvoke: invoke(WorktreeActionAskAI),
	})

	// Section 2: Standalone branch lifecycle & guarded hold-to-remove.
	if !o.Primary {
		items = append(items, menu.ActionItem{
			ID:       string(WorktreeActionRenameBranch),
			Label:    i18n.TextFor(loc, "worktreeMenuRename", nil),
			Command:  "git branch -m",
			Section:  2,
			Icon:     icons.Pencil(),
			OnInvoke: invoke(WorktreeActionRenameBranch),
		})
		remove := menu.ActionItem{
			ID:           string(WorktreeActionRemove),
			Label:        i18n.TextFor(loc, "worktreeMenuRemove", nil),
			Command:      "git worktree remove",
			Section:      2,
			Danger:       true,
			HoldDuration: holdDur,
			Icon:         icons.Trash2(),
			OnInvoke:     invoke(WorktreeActionRemove),
		}
		switch {
		case o.Locked:
			remove.Disabled = true
			remove.Reason = i18n.TextFor(loc, "worktreeMenuRemoveLockedReason", nil)
		case o.RunningSessions > 0:
			remove.Disabled = true
			remove.Reason = i18n.TextFor(loc, "worktreeMenuRemoveRunningReason", map[string]any{"count": o.RunningSessions})
		case o.DirtyFiles > 0:
			remove.Disabled = true
			remove.Reason = i18n.TextFor(loc, "worktreeMenuRemoveDirtyReason", map[string]any{"count": o.DirtyFiles})
		case o.UnmergedCommits > 0:
			remove.Disabled = true
			remove.Reason = i18n.TextFor(loc, "worktreeMenuRemoveUnmergedReason", map[string]any{"count": o.UnmergedCommits})
		}
		items = append(items, remove)
	}

	if len(o.ExtraActions) > 0 {
		items = append(items, o.ExtraActions...)
	}
	return items
}

// WorktreeActionMenu attaches a Git worktree action menu to an inline trigger
// button and/or a row contextTarget using [menu.ActionMenu].
// Callers retain one *menu.ActionMenuState per original worktree ID and window.
// Opening the menu never selects contextTarget, and callbacks always receive
// the original ObjectID.
func WorktreeActionMenu(s *menu.ActionMenuState, o WorktreeMenuOptions, contextTarget ui.Element) ui.Element {
	return WorktreeActionMenuFunc(s, func() WorktreeMenuOptions { return o }, contextTarget)
}

// WorktreeActionMenuFunc updates a mounted menu from the host's reactive source.
func WorktreeActionMenuFunc(state *menu.ActionMenuState, source func() WorktreeMenuOptions, contextTarget ui.Element) ui.Element {
	c := ui.Current()
	read := ui.NewMemo(func() *WorktreeMenuOptions { o := source(); return &o })
	branch := func() string {
		if t := strings.TrimSpace(read.Get().Branch); t != "" {
			return t
		}
		return "HEAD"
	}
	trigger := func() string {
		if t := strings.TrimSpace(read.Get().TriggerLabel); t != "" {
			return t
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "worktreeMenuTrigger", map[string]any{"branch": branch()})
	}
	init := read.Peek()
	return menu.ActionMenu(state, menu.ActionMenuOptions{
		ObjectID:     func() string { return read.Get().ObjectID },
		TriggerLabel: trigger,
		Outcome:      func() string { return read.Get().Outcome },
		ContextOnly:  init.ContextOnly,
		Disabled:     func() bool { return read.Get().Disabled },
		MaxHeight:    init.MaxHeight,
		Actions:      func() []menu.ActionItem { return worktreeMenuItemsIn(c, *read.Get()) },
		Title:        branch,
		Detail:       func() string { return worktreeMenuHeaderDetailIn(c, *read.Get()) },
		HeaderIcon:   func() *ui.SVG { return icons.GitBranch() },
	}, contextTarget)
}
