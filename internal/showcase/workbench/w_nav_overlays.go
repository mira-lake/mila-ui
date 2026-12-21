package workbench

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func mountNavMenu[K comparable](menus map[K]*menu.ActionMenuState, id K) *menu.ActionMenuState {
	state := menu.NewActionMenuState()
	menus[id] = state
	ui.OnCleanup(func() {
		if menus[id] == state {
			delete(menus, id)
		}
	})
	return state
}

// Keep the anchor and warm handoff alive. The detail subtree only exists
// while the card is shown, and reads the current row instead of its first copy.
func (d *navState) rowHover(row ui.Element, id string, state *menu.ActionMenuState, maxHeight float32, disabled func() bool, content func()) {
	hovercard.HoverCard(row, hovercard.Options{
		ID: id, Scope: &d.hoverScope, Placement: hovercard.EndStart,
		OpenDelay: hovercard.SlowOpenDelay, WarmDelay: hovercard.SlowWarmDelay,
		Width: 352, MaxHeight: maxHeight,
		Disabled: func() bool {
			return disabled() || !d.prefs.HoverEnabled() || state.IsContextOpen() || state.IsOpen()
		},
	}, content)
}

func (s *State) worktreeRow(row ui.Element, list ui.Reader[*navListing], key navParentKey) {
	d := &s.nav
	pid, id := key.projectID, key.worktreeID
	state := mountNavMenu(d.worktreeMenus, key)
	disabled := func() bool {
		e := list.Get().parent(pid, id)
		return e.disabled() || e.wt == nil || d.worktreeMenus[key] != state
	}
	d.rowHover(row, id, state, 0, disabled, func() {
		ui.Dynamic(func() {
			wt := list.Get().parent(pid, id).wt
			if wt == nil {
				return
			}
			meta := d.ensureWorktreeMeta(pid, *wt)
			changes := wbText(d.locale, "干净", "Clean")
			if len(meta.changes) > 0 {
				changes = fmt.Sprintf(wbText(d.locale, "%d 处未提交改动", "%d uncommitted"), len(meta.changes))
			}
			sidebar.WorktreeHoverCardContent(sidebar.WorktreeHoverCardOptions{
				Branch: prop.Str(wt.Branch), SyncSummary: prop.Str(fmt.Sprintf("↑%d · ↓%d · %s", meta.ahead, meta.behind, meta.baseRef)),
				ChangeSummary: prop.Str(changes), Clean: prop.Flag(len(meta.changes) == 0),
				SessionCount: func() int { return len(wt.Sessions) }, RunningCount: func() int { return worktreeRunningCount(*wt) },
				ActiveShells: func() []string { return meta.activeShells }, Node: prop.Str(meta.node), Path: prop.Str(meta.path),
			})
		})
	})
	opts := ui.NewMemo(func() *sidebar.WorktreeMenuOptions {
		wt := list.Get().parent(pid, id).wt
		if wt == nil {
			return &sidebar.WorktreeMenuOptions{ObjectID: id}
		}
		meta := d.ensureWorktreeMeta(pid, *wt)
		return &sidebar.WorktreeMenuOptions{
			ObjectID: id, Branch: prop.Str(wt.Branch), BaseBranch: prop.Str(meta.baseRef), Primary: prop.Flag(wt.Primary),
			Ahead: func() int { return meta.ahead }, Behind: func() int { return meta.behind }, DirtyFiles: func() int { return len(meta.changes) },
			UnmergedCommits: func() int { return meta.unmergedCommits }, RunningSessions: func() int { return worktreeRunningCount(*wt) },
			HasRemote: prop.Flag(meta.hasRemote), HasUpstream: prop.Flag(meta.hasUpstream), PullRequestLabel: prop.Str(meta.prURL),
			Locked: prop.Flag(meta.locked), ContextOnly: true,
			OnAction: func(objectID string, action sidebar.WorktreeMenuActionID) {
				if objectID == id && !ui.Untrack(disabled) {
					s.handleWorktreeAction(key, action)
				}
			},
		}
	})
	menu.ActionMenu(state, menu.ActionMenuOptions{
		ObjectID: prop.Str(id), HeaderIcon: icons.GitBranch, ContextOnly: true,
		Disabled: disabled,
		Title: func() string {
			if b := opts.Get().Branch; b != nil {
				return b()
			}
			return ""
		},
		Detail: func() string { return sidebar.WorktreeMenuHeaderDetail(*opts.Get()) },
		Actions: func() []menu.ActionItem {
			if !state.IsContextOpen() {
				return nil
			}
			items := sidebar.WorktreeMenuItems(*opts.Get())
			for i := range items {
				switch sidebar.WorktreeMenuActionID(items[i].ID) {
				case sidebar.WorktreeActionRemove:
					if !items[i].Disabled {
						items[i].Reason = s.checkouts[key].detachReason(d.locale)
						items[i].Disabled = items[i].Reason != ""
					}
				case sidebar.WorktreeActionOpenTerminal,
					sidebar.WorktreeActionPullRequest, sidebar.WorktreeActionAskAI, sidebar.WorktreeActionRenameBranch:
					label := items[i].Label
					items[i].OnInvoke = func(objectID string) {
						if objectID == id && !s.closed && !ui.Untrack(disabled) {
							d.menuFeedback(label, list.Peek().parent(pid, id).wt.Branch)
						}
					}
				}
			}
			return items
		},
	}, row)
}

func (d *navState) sessionRow(row ui.Element, list ui.Reader[*navListing], pid, wtID, id string, invoke func(sidebar.WorkspaceSession, sidebar.SessionMenuActionID)) {
	ref := navSessionRef{projectID: pid, worktreeID: wtID, id: id}
	state := mountNavMenu(d.sessionMenus, id)
	current := func() navEntry {
		e := ref.entry(list.Get())
		if d.sessionMenus[id] != state {
			return navEntry{}
		}
		return e
	}
	disabled := func() bool { return current().disabled() }
	d.rowHover(row, id, state, 420, disabled, func() {
		ui.Dynamic(func() {
			e := current()
			sess := e.session
			if sess == nil {
				return
			}
			meta := d.ensureSessionMeta(d.locale, *sess, e.wt)
			opts := sidebar.SessionHoverCardOptions{
				Program: prop.Str(meta.program), ProgramIcon: func() *ui.SVG { return sess.ProviderIcon }, Title: prop.Str(sess.Title),
				Runtime: func() session.RuntimeKind { return sess.Runtime }, Status: func() sidebar.SessionStatus { return sess.Status }, ActiveWorkers: func() int { return sess.ActiveWorkers },
				Fields: func() []sidebar.SessionHoverField { return meta.fields }, Workers: func() []sidebar.SessionHoverWorker { return meta.workers }, FamilyWorkers: func() int { return meta.familyWorkers },
			}
			if e.wt != nil {
				opts.WorktreeBranch = prop.Str(e.wt.Branch)
			}
			sidebar.SessionHoverCardContent(opts)
		})
	})
	dispatch := func(objectID string, action sidebar.SessionMenuActionID) {
		if e := ui.Untrack(current); objectID == id && e.session != nil && !e.disabled() {
			invoke(*e.session, action)
		}
	}
	row.OnShortcut(0, ui.KeyF2, func() { dispatch(id, sidebar.SessionActionRename) })
	row.OnShortcut(ui.Alt, ui.KeyE, func() { dispatch(id, sidebar.SessionActionExport) })
	sidebar.SessionActionMenu(state, sidebar.SessionMenuOptions{
		ObjectID: id, CommandMode: true, ContextOnly: true,
		Title: func() string {
			if sess := current().session; sess != nil {
				return sess.Title
			}
			return ""
		},
		HeaderIcon: func() *ui.SVG {
			if sess := current().session; sess != nil {
				return sess.ProviderIcon
			}
			return nil
		},
		QueueCommand: func() string {
			if sess := current().session; sess != nil && sess.ProviderIcon == brands.OpenAI() {
				return "codex queue"
			}
			return "/queue"
		},
		Detail: func() string {
			e := current()
			if e.session == nil {
				return ""
			}
			return d.ensureSessionMeta(d.locale, *e.session, e.wt).program + " · " + e.project.Label
		},
		OnAction: dispatch,
	}, row).Disabled(disabled)
}

func (d *navState) menuFeedback(label, target string) {
	d.notices.Show(notification.Notice{ID: "nav-command", Title: label, Description: target})
}
