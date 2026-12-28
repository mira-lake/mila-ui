package sidebar

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	// ID uniquely identifies the external target passed to OnOpenExternal.
	ID string
	// Label is the localized display name shown in the "Open in" submenu.
	Label string
	// Icon optionally renders an application glyph beside Label.
	Icon *ui.SVG
}

// WorktreeMenuOptions describes host-measured Git worktree status and action
// callbacks for [WorktreeActionMenu]. Zero-value flags describe a clean,
// standalone local worktree without a configured remote. Chain
// Element.Disabled on the returned element to disable both the inline trigger
// and row context menu.
type WorktreeMenuOptions struct {
	// ObjectID identifies this worktree for the lifetime of the mount and is
	// passed unchanged to OnAction and OnOpenExternal.
	ObjectID string
	// Branch is the checked-out branch name (defaults to "HEAD" when empty).
	Branch prop.Text
	// BaseBranch is the comparison base branch shown in the header detail.
	BaseBranch prop.Text
	// Primary marks the repository's primary checkout (such as main). Primary
	// worktrees omit merge-to-base, rename-branch, and remove actions.
	Primary prop.Bool
	// Ahead reports the number of local commits ahead of BaseBranch.
	Ahead prop.Int
	// Behind reports the number of commits behind BaseBranch.
	Behind prop.Int
	// DirtyFiles is the number of uncommitted modified or untracked paths.
	DirtyFiles prop.Int
	// UnmergedCommits reports local commits not yet merged into BaseBranch.
	UnmergedCommits prop.Int
	// RunningSessions reports active sessions currently running in this worktree.
	RunningSessions prop.Int
	// Locked reports whether git worktree lock protects this checkout.
	Locked prop.Bool
	// HasRemote reports whether a remote repository is configured. When false,
	// remote-only publish/push and pull-request actions are omitted.
	HasRemote prop.Bool
	// HasUpstream reports whether the current branch tracks a remote upstream.
	// When HasRemote is true and HasUpstream is false, the menu offers Publish
	// branch (git push -u) and guards Pull Request until published.
	HasUpstream prop.Bool
	// PullRequestLabel optionally overrides the localized PR label (for example
	// "View PR #142").
	PullRequestLabel prop.Text
	// SyncCommand overrides the monospace command subtitle for syncing with
	// BaseBranch. Defaults to "git pull" for a primary checkout tracking a
	// remote branch, and "git rebase" otherwise.
	SyncCommand prop.Text
	// Detail optionally overrides the localized header summary line.
	Detail prop.Text
	// TriggerLabel optionally overrides the accessible menu trigger label.
	TriggerLabel prop.Text
	// Outcome optionally displays a host-reported status message in the menu.
	Outcome prop.Text
	// ContextOnly omits the inline trigger when contextTarget is valid.
	ContextOnly bool
	// MaxHeight optionally caps the menu popup height in DIPs.
	MaxHeight float32
	// HoldDuration overrides [DefaultWorktreeRemoveHoldDuration] (600ms) for
	// WorktreeActionRemove.
	HoldDuration time.Duration
	// ExternalApps populates an optional "Open in" submenu in section 0.
	ExternalApps func() []WorktreeExternalApp
	// ExtraActions optionally appends additional caller actions into their
	// declared menu sections.
	ExtraActions func() []menu.ActionItem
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
	return worktreeMenuHeaderDetailIn(mount.CurrentOrNil(), o)
}

func worktreeMenuHeaderDetailIn(c *ui.Context, o WorktreeMenuOptions) string {
	if s := strings.TrimSpace(prop.ReadText(o.Detail)); s != "" {
		return s
	}
	loc := i18n.ResolveLocaleIn(c)
	parts := make([]string, 0, 5)
	primary := prop.ReadBool(o.Primary)
	if primary {
		parts = append(parts, i18n.TextFor(loc, "worktreeMenuDetailPrimary", nil))
	}
	if base := strings.TrimSpace(prop.ReadText(o.BaseBranch)); base != "" {
		if !primary {
			base = i18n.TextFor(loc, "worktreeMenuDetailBase", map[string]any{"base": base})
		}
		parts = append(parts, base)
	}
	ahead, behind := prop.ReadInt(o.Ahead), prop.ReadInt(o.Behind)
	if ahead > 0 || behind > 0 {
		var sync []string
		if ahead > 0 {
			sync = append(sync, fmt.Sprintf("↑%d", ahead))
		}
		if behind > 0 {
			sync = append(sync, fmt.Sprintf("↓%d", behind))
		}
		parts = append(parts, strings.Join(sync, " "))
	}
	if prop.ReadBool(o.HasRemote) && !prop.ReadBool(o.HasUpstream) {
		parts = append(parts, i18n.TextFor(loc, "worktreeMenuDetailNoUpstream", nil))
	}
	if dirty := prop.ReadInt(o.DirtyFiles); dirty > 0 {
		parts = append(parts, i18n.TextFor(loc, "worktreeMenuDetailDirty", map[string]any{"count": dirty}))
	} else {
		parts = append(parts, i18n.TextFor(loc, "worktreeMenuDetailClean", nil))
	}
	if prop.ReadBool(o.Locked) {
		parts = append(parts, i18n.TextFor(loc, "worktreeMenuDetailLocked", nil))
	}
	return strings.Join(parts, " · ")
}

// WorktreeMenuItems builds the canonical, localized, guardrailed action list
// for a Git worktree menu so hosts can either pass options directly to
// [WorktreeActionMenu] or inspect and extend the structured items.
func WorktreeMenuItems(o WorktreeMenuOptions) []menu.ActionItem {
	return worktreeMenuItemsIn(mount.CurrentOrNil(), o)
}

func worktreeMenuItemsIn(c *ui.Context, o WorktreeMenuOptions) []menu.ActionItem {
	loc := i18n.ResolveLocaleIn(c)
	invoke := func(action WorktreeMenuActionID) func(string) {
		if o.OnAction == nil {
			return nil
		}
		return func(id string) { o.OnAction(id, action) }
	}
	var extra []menu.ActionItem
	if o.ExtraActions != nil {
		extra = o.ExtraActions()
	}
	items := make([]menu.ActionItem, 0, 14+len(extra))
	items = appendWorktreeEntryItems(items, loc, o, invoke)
	remote, upstream := prop.ReadBool(o.HasRemote), prop.ReadBool(o.HasUpstream)
	items = appendWorktreeGitItems(items, loc, o, invoke, remote, upstream)
	items = appendWorktreeCollaborationItems(items, loc, o, invoke, remote, upstream)
	items = appendWorktreeLifecycleItems(items, loc, o, invoke)
	// Built-in command rows describe Git actions. The other leaves belong
	// to the host. Submenus use this slot for their disclosure indicator.
	for i := range items {
		switch {
		case items[i].Command != "":
			items[i].TrailingIcon = icons.GitBranch()
		case len(items[i].Children) == 0:
			items[i].TrailingIcon = icons.AppWindow()
		}
	}
	if len(extra) > 0 {
		items = append(items, extra...)
	}
	return items
}

func appendWorktreeEntryItems(items []menu.ActionItem, loc string, o WorktreeMenuOptions, invoke func(WorktreeMenuActionID) func(string)) []menu.ActionItem {
	items = append(items,
		menu.ActionItem{
			ID:       string(WorktreeActionOpenWorkspace),
			Label:    i18n.TextFor(loc, "worktreeMenuOpenWorkspace", nil),
			Section:  0,
			Icon:     icons.PanelsTopLeft(),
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
	var extApps []WorktreeExternalApp
	if o.ExternalApps != nil {
		extApps = o.ExternalApps()
	}
	if len(extApps) > 0 {
		children := make([]menu.ActionItem, 0, len(extApps))
		for _, app := range extApps {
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
	return items
}

func appendWorktreeGitItems(items []menu.ActionItem, loc string, o WorktreeMenuOptions, invoke func(WorktreeMenuActionID) func(string), remote, upstream bool) []menu.ActionItem {
	dirty := prop.ReadInt(o.DirtyFiles)
	primary := prop.ReadBool(o.Primary)
	syncCmd := strings.TrimSpace(prop.ReadText(o.SyncCommand))
	if syncCmd == "" {
		syncCmd = "git rebase"
		if primary && remote && upstream {
			syncCmd = "git pull"
		}
	}

	items = append(items, menu.ActionItem{
		ID:       string(WorktreeActionViewDiff),
		Label:    i18n.TextFor(loc, "worktreeMenuViewDiff", nil),
		Command:  "git diff",
		Section:  1,
		Icon:     icons.FileDiff(),
		OnInvoke: invoke(WorktreeActionViewDiff),
	})
	if dirty > 0 {
		items = append(items, menu.ActionItem{
			ID:       string(WorktreeActionCommit),
			Label:    i18n.TextFor(loc, "worktreeMenuCommit", nil),
			Command:  "git commit",
			Section:  1,
			Icon:     icons.GitCommitHorizontal(),
			OnInvoke: invoke(WorktreeActionCommit),
		})
	}
	if !primary {
		merge := menu.ActionItem{
			ID:       string(WorktreeActionMergeToBase),
			Label:    i18n.TextFor(loc, "worktreeMenuMerge", nil),
			Command:  "git merge",
			Section:  1,
			Icon:     icons.GitMerge(),
			OnInvoke: invoke(WorktreeActionMergeToBase),
		}
		if dirty > 0 {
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
	if dirty > 0 {
		syncItem.Disabled = true
		syncItem.Reason = i18n.TextFor(loc, "worktreeMenuSyncDirtyReason", nil)
	}
	items = append(items, syncItem)

	if remote {
		action, key, command := WorktreeActionPush, "worktreeMenuPush", "git push"
		if !upstream {
			action, key, command = WorktreeActionPublishBranch, "worktreeMenuPublish", "git push -u"
		}
		items = append(items, menu.ActionItem{
			ID:       string(action),
			Label:    i18n.TextFor(loc, key, nil),
			Command:  command,
			Section:  1,
			Icon:     icons.Upload(),
			OnInvoke: invoke(action),
		})
	}
	return items
}

func appendWorktreeCollaborationItems(items []menu.ActionItem, loc string, o WorktreeMenuOptions, invoke func(WorktreeMenuActionID) func(string), remote, upstream bool) []menu.ActionItem {
	if remote {
		pr := menu.ActionItem{
			ID:       string(WorktreeActionPullRequest),
			Label:    strings.TrimSpace(prop.ReadText(o.PullRequestLabel)),
			Section:  2,
			Icon:     icons.GitPullRequest(),
			OnInvoke: invoke(WorktreeActionPullRequest),
		}
		if pr.Label == "" {
			pr.Label = i18n.TextFor(loc, "worktreeMenuPR", nil)
		}
		if !upstream {
			pr.Disabled = true
			pr.Reason = i18n.TextFor(loc, "worktreeMenuPRNoUpstreamReason", nil)
		}
		items = append(items, pr)
	}
	return append(items, menu.ActionItem{
		ID:       string(WorktreeActionAskAI),
		Label:    i18n.TextFor(loc, "worktreeMenuAskAI", nil),
		Section:  2,
		Icon:     icons.Sparkles(),
		OnInvoke: invoke(WorktreeActionAskAI),
	})
}

func appendWorktreeLifecycleItems(items []menu.ActionItem, loc string, o WorktreeMenuOptions, invoke func(WorktreeMenuActionID) func(string)) []menu.ActionItem {
	if prop.ReadBool(o.Primary) {
		return items
	}
	holdDur := o.HoldDuration
	if holdDur <= 0 {
		holdDur = DefaultWorktreeRemoveHoldDuration
	}
	locked := prop.ReadBool(o.Locked)
	running := prop.ReadInt(o.RunningSessions)
	dirty := prop.ReadInt(o.DirtyFiles)
	unmerged := prop.ReadInt(o.UnmergedCommits)

	items = append(items, menu.ActionItem{
		ID:       string(WorktreeActionRenameBranch),
		Label:    i18n.TextFor(loc, "worktreeMenuRename", nil),
		Command:  "git branch -m",
		Section:  3,
		Icon:     icons.Pencil(),
		OnInvoke: invoke(WorktreeActionRenameBranch),
	})
	remove := menu.ActionItem{
		ID:           string(WorktreeActionRemove),
		Label:        i18n.TextFor(loc, "worktreeMenuRemove", nil),
		Command:      "git worktree remove",
		Section:      3,
		Danger:       true,
		HoldDuration: holdDur,
		Icon:         icons.Trash2(),
		OnInvoke:     invoke(WorktreeActionRemove),
	}
	switch {
	case locked:
		remove.Disabled = true
		remove.Reason = i18n.TextFor(loc, "worktreeMenuRemoveLockedReason", nil)
	case running > 0:
		remove.Disabled = true
		remove.Reason = i18n.TextFor(loc, "worktreeMenuRemoveRunningReason", map[string]any{"count": running})
	case dirty > 0:
		remove.Disabled = true
		remove.Reason = i18n.TextFor(loc, "worktreeMenuRemoveDirtyReason", map[string]any{"count": dirty})
	case unmerged > 0:
		remove.Disabled = true
		remove.Reason = i18n.TextFor(loc, "worktreeMenuRemoveUnmergedReason", map[string]any{"count": unmerged})
	}
	return append(items, remove)
}

// WorktreeActionMenu attaches a Git worktree action menu to an inline trigger
// button and/or a row contextTarget using [menu.ActionMenu].
// Callers retain one *menu.ActionMenuState per original worktree ID and window.
// A nil state returns a zero element without attaching a menu.
// Opening the menu never selects contextTarget, and callbacks always receive
// the original ObjectID. With a non-nil state, even ContextOnly returns a
// valid chainable host element so chaining Element.Disabled disables both the
// inline trigger and row context menu.
func WorktreeActionMenu(state *menu.ActionMenuState, o WorktreeMenuOptions, contextTarget ui.Element) ui.Element {
	c := ui.Current()
	branch := func() string {
		if t := strings.TrimSpace(prop.ReadText(o.Branch)); t != "" {
			return t
		}
		return "HEAD"
	}
	trigger := func() string {
		if t := strings.TrimSpace(prop.ReadText(o.TriggerLabel)); t != "" {
			return t
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "worktreeMenuTrigger", map[string]any{"branch": branch()})
	}
	return mountActionMenuHost(state, menu.ActionMenuOptions{
		ObjectID:     prop.Str(o.ObjectID),
		TriggerLabel: trigger,
		Outcome:      o.Outcome,
		ContextOnly:  o.ContextOnly,
		MaxHeight:    o.MaxHeight,
		Actions: func() []menu.ActionItem {
			if !state.IsOpen() && !state.IsContextOpen() {
				return nil
			}
			return worktreeMenuItemsIn(c, o)
		},
		Title:      branch,
		Detail:     func() string { return worktreeMenuHeaderDetailIn(c, o) },
		HeaderIcon: func() *ui.SVG { return icons.GitBranch() },
	}, contextTarget)
}
