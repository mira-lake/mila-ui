package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
)

// Filter results can omit siblings and copy rows. Resolve actions and counts
// against the current originals, including after a slice has grown or moved.
type navObjects struct {
	worktrees map[string]*sidebar.WorkspaceWorktree
	sessions  map[string]*sidebar.WorkspaceSession
}

// Only edits that move or replace the original rows change the pointer index.
// The filter also publishes in-place edits, including read receipts.
func (d *navWorkbenchDemo) structureChanged() {
	d.structure.Notify()
	d.Filter.Invalidate()
}

func (d *navWorkbenchDemo) navObjects() *navObjects {
	d.structure.Get()
	index := &navObjects{make(map[string]*sidebar.WorkspaceWorktree), make(map[string]*sidebar.WorkspaceSession)}
	add := func(rows []sidebar.WorkspaceSession) {
		for i := range rows {
			index.sessions[rows[i].ID] = &rows[i]
		}
	}
	for i := range d.Projects {
		p := &d.Projects[i]
		add(p.Sessions)
		for j := range p.Worktrees {
			w := &p.Worktrees[j]
			index.worktrees[w.ID] = w
			add(w.Sessions)
		}
	}
	return index
}

func (d *navWorkbenchDemo) worktreeOverlays(row ui.Element, objects ui.Reader[*navObjects], pid, id, locale string) {
	m := d.worktreeMenuState(id)
	sidebar.WorktreeActionMenuFunc(m, func() sidebar.WorktreeMenuOptions {
		w := objects.Get().worktrees[id]
		if w == nil {
			return sidebar.WorktreeMenuOptions{ObjectID: id, ContextOnly: true, Disabled: true}
		}
		meta := d.ensureWorktreeMeta(*w)
		return sidebar.WorktreeMenuOptions{
			ObjectID: id, Branch: w.Branch, BaseBranch: meta.BaseRef, Primary: w.Primary,
			Ahead: meta.Ahead, Behind: meta.Behind, DirtyFiles: meta.DirtyFiles, UnmergedCommits: meta.UnmergedCommits,
			RunningSessions: workbenchWorktreeRunningCount(*w), HasRemote: meta.HasRemote, HasUpstream: meta.HasUpstream,
			PullRequestLabel: meta.PRURL, Locked: meta.Locked, ContextOnly: true, Disabled: w.Disabled,
			OnAction: func(_ string, action sidebar.WorktreeMenuActionID) {
				if w := objects.Peek().worktrees[id]; row.Valid() && d.WorktreeMenus[id] == m && w != nil && !w.Disabled {
					d.handleWorktreeAction(locale, pid, *w, action)
				}
			},
		}
	}, row)
	galleryWithReducedOverlay(d.Reduced, func() {
		ui.DynamicOn(d.hoverWarmDelay, func(warm time.Duration) {
			hovercard.HoverCard(row, hovercard.Options{
				ID: id, Scope: &d.HoverScope, Placement: hovercard.EndStart, Width: 352,
				OpenDelay: hovercard.SlowOpenDelay, WarmDelay: warm,
				Disabled: func() bool {
					w := objects.Get().worktrees[id]
					return w == nil || w.Disabled || d.hoverDisabled() || m.IsOpen() || m.IsContextOpen()
				},
			}, func() {
				type summary struct {
					branch, sync, changes string
					count, running        int
					clean                 bool
				}
				mount.Keyed(func() summary {
					w := objects.Get().worktrees[id]
					if w == nil {
						return summary{}
					}
					meta := d.ensureWorktreeMeta(*w)
					changes := navWorkbenchCopy(locale, "HoverCleanTree")
					if meta.DirtyFiles > 0 {
						changes = fmt.Sprintf("%d %s", meta.DirtyFiles, navWorkbenchCopy(locale, "HoverDirtySuffix"))
					}
					return summary{w.Branch, fmt.Sprintf("↑%d · ↓%d · %s", meta.Ahead, meta.Behind, meta.BaseRef), changes, len(w.Sessions), workbenchWorktreeRunningCount(*w), meta.DirtyFiles == 0}
				}, func(s summary) {
					meta := d.WorktreeMeta[id]
					if meta == nil {
						return
					}
					sidebar.WorktreeHoverCardContent(sidebar.WorktreeHoverCardOptions{
						Branch: s.branch, SyncSummary: s.sync, ChangeSummary: s.changes, Clean: s.clean,
						SessionCount: s.count, RunningCount: s.running, ActiveShells: meta.ActiveShellNames, Node: meta.Node, Path: meta.Path,
					})
				})
			})
		})
	})
}

func (d *navWorkbenchDemo) sessionOverlays(row ui.Element, objects ui.Reader[*navObjects], pid, wid, id, locale string) {
	m := d.sessionMenuState(id)
	current := func() *sidebar.WorkspaceSession {
		s := objects.Peek().sessions[id]
		if !row.Valid() || d.SessionMenus[id] != m || s == nil || s.Disabled || s.Exiting {
			return nil
		}
		return s
	}
	sidebar.SessionActionMenuFunc(m, func() sidebar.SessionMenuOptions {
		s := objects.Get().sessions[id]
		if s == nil {
			return sidebar.SessionMenuOptions{ObjectID: id, ContextOnly: true, Disabled: true}
		}
		return sidebar.SessionMenuOptions{
			ObjectID: id, Title: s.Title, HeaderIcon: s.ProviderIcon, Tone: s.Status.Tone, Unread: s.Status.Unread,
			ContextOnly: true, Disabled: s.Disabled || s.Exiting,
			OnAction: func(_ string, action sidebar.SessionMenuActionID) {
				if s := current(); s != nil {
					d.handleSessionAction(locale, pid, wid, *s, action)
				}
			},
		}
	}, row)
	galleryWithReducedOverlay(d.Reduced, func() {
		ui.DynamicOn(d.hoverWarmDelay, func(warm time.Duration) {
			hovercard.HoverCard(row, hovercard.Options{
				ID: id, Scope: &d.HoverScope, Placement: hovercard.EndStart, Width: 352, MaxHeight: 420, Interactive: true,
				OpenDelay: hovercard.SlowOpenDelay, WarmDelay: warm,
				Label: func() string {
					if s := objects.Get().sessions[id]; s != nil {
						return s.Title
					}
					return ""
				},
				Disabled: func() bool {
					s := objects.Get().sessions[id]
					return s == nil || s.Exiting || s.Disabled || d.hoverDisabled() || m.IsOpen() || m.IsContextOpen()
				},
			}, func() {
				type summary struct {
					title, branch           string
					icon                    *ui.SVG
					runtime                 status.SessionRuntimeKind
					tone                    status.SessionTone
					unread, paused, reduced bool
					active                  int
					semantics               status.SessionDotSemantics
					saturation              status.SessionDotSaturation
					fields                  navFieldSet
				}
				mount.Keyed(func() summary {
					idx := objects.Get()
					s := idx.sessions[id]
					if s == nil || s.Exiting {
						return summary{}
					}
					branch := ""
					if w := idx.worktrees[wid]; w != nil {
						branch = w.Branch
					}
					return summary{s.Title, branch, s.ProviderIcon, s.Runtime, s.Status.Tone, s.Status.Unread, s.Status.QueuePaused, d.Reduced.Get(), s.ActiveWorkers, d.dotSemantics(), d.dotSaturation(), *d.HoverFields.Get()}
				}, func(v summary) {
					s := current()
					if s == nil {
						return
					}
					meta := d.ensureSessionMeta(*s, objects.Peek().worktrees[wid])
					dot := s.Status
					dot.Semantics, dot.Saturation = v.semantics, v.saturation
					sidebar.SessionHoverCardContent(sidebar.SessionHoverCardOptions{
						ID: id, Scope: &d.HoverScope, Title: v.title, ProgramIcon: v.icon, Program: meta.Program, Runtime: v.runtime,
						Status: dot, WorktreeBranch: v.branch, ActiveWorkers: v.active, ReduceMotion: v.reduced,
						Fields: buildSessionHoverFields(locale, v.fields, meta.Values), Workers: meta.Workers, FamilyWorkers: meta.FamilyWorkers,
						OnOpenFamily: func() {
							if s := current(); s != nil {
								d.LastEvent.Set(fmt.Sprintf("%s · %s", navHoverCopy(locale, "FamilyOpenedPrefix"), s.Title))
							}
						},
					})
				})
			})
		})
	})
}
