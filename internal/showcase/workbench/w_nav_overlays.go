package workbench

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func (e navEntry) worktreeID() string {
	if e.wt == nil {
		return ""
	}
	return e.wt.ID
}

func mountNavMenu(menus map[string]*menu.ActionMenuState, id string) *menu.ActionMenuState {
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
func (d *navState) rowHover(row ui.Element, id string, state *menu.ActionMenuState, reduced bool, maxHeight float32, disabled func() bool, content func()) {
	wbWithReducedOverlay(reduced, func() {
		hovercard.HoverCard(row, hovercard.Options{
			ID: id, Scope: &d.hoverScope, Placement: hovercard.EndStart,
			OpenDelay: hovercard.SlowOpenDelay, WarmDelay: hovercard.SlowWarmDelay,
			Width: 352, MaxHeight: maxHeight,
			Disabled: func() bool {
				return disabled() || !d.prefs.HoverEnabled() || state.IsContextOpen() || state.IsOpen()
			},
		}, content)
	})
}

func (d *navState) worktreeRow(row ui.Element, list ui.Reader[*navListing], pid, id string, reduced bool, invoke func(sidebar.WorktreeMenuActionID)) {
	state := mountNavMenu(d.worktreeMenus, id)
	disabled := func() bool {
		e := list.Get().parents[id]
		return e.disabled() || e.wt == nil || e.project.ID != pid || d.worktreeMenus[id] != state
	}
	d.rowHover(row, id, state, reduced, 0, disabled, func() {
		ui.Dynamic(func() {
			wt := list.Get().parents[id].wt
			if wt == nil {
				return
			}
			meta := d.ensureWorktreeMeta(*wt)
			changes := wbText(d.locale, "干净", "Clean")
			if meta.dirtyFiles > 0 {
				changes = fmt.Sprintf(wbText(d.locale, "%d 处未提交改动", "%d uncommitted"), meta.dirtyFiles)
			}
			sidebar.WorktreeHoverCardContent(sidebar.WorktreeHoverCardOptions{
				Branch: prop.Str(wt.Branch), SyncSummary: prop.Str(fmt.Sprintf("↑%d · ↓%d · %s", meta.ahead, meta.behind, meta.baseRef)),
				ChangeSummary: prop.Str(changes), Clean: prop.Flag(meta.dirtyFiles == 0),
				SessionCount: func() int { return len(wt.Sessions) }, RunningCount: func() int { return worktreeRunningCount(*wt) },
				ActiveShells: func() []string { return meta.activeShells }, Node: prop.Str(meta.node), Path: prop.Str(meta.path),
			})
		})
	})
	opts := ui.NewMemo(func() *sidebar.WorktreeMenuOptions {
		wt := list.Get().parents[id].wt
		if wt == nil {
			return &sidebar.WorktreeMenuOptions{ObjectID: id}
		}
		meta := d.ensureWorktreeMeta(*wt)
		return &sidebar.WorktreeMenuOptions{
			ObjectID: id, Branch: prop.Str(wt.Branch), BaseBranch: prop.Str(meta.baseRef), Primary: prop.Flag(wt.Primary),
			Ahead: func() int { return meta.ahead }, Behind: func() int { return meta.behind }, DirtyFiles: func() int { return meta.dirtyFiles },
			UnmergedCommits: func() int { return meta.unmergedCommits }, RunningSessions: func() int { return worktreeRunningCount(*wt) },
			HasRemote: prop.Flag(meta.hasRemote), HasUpstream: prop.Flag(meta.hasUpstream), PullRequestLabel: prop.Str(meta.prURL),
			Locked: prop.Flag(meta.locked), ContextOnly: true,
			OnAction: func(objectID string, action sidebar.WorktreeMenuActionID) {
				if objectID == id && !ui.Untrack(disabled) {
					invoke(action)
				}
			},
		}
	})
	wbWithReducedOverlay(reduced, func() {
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
					case sidebar.WorktreeActionViewDiff, sidebar.WorktreeActionOpenTerminal,
						sidebar.WorktreeActionPullRequest, sidebar.WorktreeActionAskAI, sidebar.WorktreeActionRenameBranch:
						if !items[i].Disabled {
							items[i].Disabled = true
							items[i].Reason = wbText(d.locale, "暂未开放", "Unavailable in this view")
						}
					}
				}
				return items
			},
		}, row)
	})
}

func (d *navState) sessionRow(row ui.Element, list ui.Reader[*navListing], pid, wtID, id string, reduced bool, invoke func(sidebar.WorkspaceSession, sidebar.SessionMenuActionID)) {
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
	d.rowHover(row, id, state, reduced, 420, disabled, func() {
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
	type sessionInfo struct {
		title            string
		icon             *ui.SVG
		tone             session.Tone
		unread, disabled bool
	}
	info := ui.NewMemoFunc(func() *sessionInfo {
		e := current()
		if sess := e.session; sess != nil {
			return &sessionInfo{sess.Title, sess.ProviderIcon, sess.Status.Tone, sess.Status.Unread, e.disabled()}
		}
		return &sessionInfo{disabled: true}
	}, func(a, b *sessionInfo) bool { return *a == *b })
	wbWithReducedOverlay(reduced, func() {
		sidebar.SessionActionMenu(state, sidebar.SessionMenuOptions{
			ObjectID:    id,
			Title:       func() string { return info.Get().title },
			HeaderIcon:  func() *ui.SVG { return info.Get().icon },
			Tone:        func() session.Tone { return info.Get().tone },
			Unread:      func() bool { return info.Get().unread },
			ContextOnly: true,
			OnAction: func(objectID string, action sidebar.SessionMenuActionID) {
				if e := ui.Untrack(current); objectID == id && e.session != nil && !e.disabled() {
					invoke(*e.session, action)
				}
			},
		}, row).Disabled(func() bool { return info.Get().disabled })
	})
}
