package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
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

func (d *navWorkbenchDemo) worktreeOverlays(row ui.Element, objects ui.Reader[*navObjects], pid, id string) {
	c := ui.Current()
	m := d.worktreeMenuState(id)
	worktreeMeta := ui.NewMemo(func() *navWorkbenchWorktreeMeta {
		if w := objects.Get().worktrees[id]; w != nil {
			return d.ensureWorktreeMeta(*w)
		}
		return nil
	})
	sidebar.WorktreeActionMenu(m, sidebar.WorktreeMenuOptions{
		ObjectID: id,
		Branch: func() string {
			if w := objects.Get().worktrees[id]; w != nil {
				return w.Branch
			}
			return ""
		},
		BaseBranch: func() string {
			if meta := worktreeMeta.Get(); meta != nil {
				return meta.BaseRef
			}
			return ""
		},
		Primary: func() bool {
			if w := objects.Get().worktrees[id]; w != nil {
				return w.Primary
			}
			return false
		},
		Ahead: func() int {
			if meta := worktreeMeta.Get(); meta != nil {
				return meta.Ahead
			}
			return 0
		},
		Behind: func() int {
			if meta := worktreeMeta.Get(); meta != nil {
				return meta.Behind
			}
			return 0
		},
		DirtyFiles: func() int {
			if meta := worktreeMeta.Get(); meta != nil {
				return meta.DirtyFiles
			}
			return 0
		},
		UnmergedCommits: func() int {
			if meta := worktreeMeta.Get(); meta != nil {
				return meta.UnmergedCommits
			}
			return 0
		},
		RunningSessions: func() int {
			if w := objects.Get().worktrees[id]; w != nil {
				return workbenchWorktreeRunningCount(*w)
			}
			return 0
		},
		HasRemote: func() bool {
			if meta := worktreeMeta.Get(); meta != nil {
				return meta.HasRemote
			}
			return false
		},
		HasUpstream: func() bool {
			if meta := worktreeMeta.Get(); meta != nil {
				return meta.HasUpstream
			}
			return false
		},
		PullRequestLabel: func() string {
			if meta := worktreeMeta.Get(); meta != nil {
				return meta.PRURL
			}
			return ""
		},
		Locked: func() bool {
			if meta := worktreeMeta.Get(); meta != nil {
				return meta.Locked
			}
			return false
		},
		ContextOnly: true,
		OnAction: func(_ string, action sidebar.WorktreeMenuActionID) {
			if w := objects.Peek().worktrees[id]; row.Valid() && d.WorktreeMenus[id] == m && w != nil && !w.Disabled {
				d.handleWorktreeAction(c.Locale(), pid, *w, action)
			}
		},
	}, row).Disabled(func() bool {
		w := objects.Get().worktrees[id]
		return w == nil || w.Disabled
	})
	galleryWithReducedOverlay(d.Reduced, func() {
		ui.DynamicOn(d.hoverWarmDelay, func(warm time.Duration) {
			hovercard.HoverCard(row, hovercard.Options{
				ID: id, Scope: &d.HoverScope, Placement: hovercard.EndStart, Width: 352,
				OpenDelay: hovercard.SlowOpenDelay, WarmDelay: warm,
				Disabled: func() bool {
					w := objects.Get().worktrees[id]
					return w == nil || w.Disabled || d.hoverDisabled() || d.Filter.ViewMenuOpen || m.IsOpen() || m.IsContextOpen()
				},
			}, func() {
				type summary struct {
					branch, sync, changes string
					count, running        int
					clean                 bool
				}
				mount.KeyedAny(func() any {
					w := objects.Get().worktrees[id]
					if w == nil {
						return summary{}
					}
					meta := d.ensureWorktreeMeta(*w)
					locale := c.Locale()
					changes := navWorkbenchCopy(locale, "HoverCleanTree")
					if meta.DirtyFiles > 0 {
						changes = fmt.Sprintf("%d %s", meta.DirtyFiles, navWorkbenchCopy(locale, "HoverDirtySuffix"))
					}
					return summary{w.Branch, fmt.Sprintf("↑%d · ↓%d · %s", meta.Ahead, meta.Behind, meta.BaseRef), changes, len(w.Sessions), workbenchWorktreeRunningCount(*w), meta.DirtyFiles == 0}
				}, func(raw any) {
					s, _ := raw.(summary)
					meta := d.WorktreeMeta[id]
					if meta == nil {
						return
					}
					sidebar.WorktreeHoverCardContent(sidebar.WorktreeHoverCardOptions{
						Branch: prop.Str(s.branch), SyncSummary: prop.Str(s.sync), ChangeSummary: prop.Str(s.changes), Clean: prop.Flag(s.clean),
						SessionCount: func() int { return s.count }, RunningCount: func() int { return s.running }, ActiveShells: func() []string { return meta.ActiveShellNames }, Node: prop.Str(meta.Node), Path: prop.Str(meta.Path),
					})
				})
			})
		})
	})
}

func (d *navWorkbenchDemo) sessionOverlays(row ui.Element, objects ui.Reader[*navObjects], pid, wid, id string) {
	c := ui.Current()
	m := d.sessionMenuState(id)
	current := func() *sidebar.WorkspaceSession {
		s := objects.Peek().sessions[id]
		if !row.Valid() || d.SessionMenus[id] != m || s == nil || s.Disabled || s.Exiting {
			return nil
		}
		return s
	}
	invoke := func(objectID string, action sidebar.SessionMenuActionID) {
		if s := current(); objectID == id && s != nil {
			d.handleSessionAction(c.Locale(), pid, wid, *s, action)
		}
	}
	row.OnShortcut(0, ui.KeyF2, func() { invoke(id, sidebar.SessionActionRename) })
	row.OnShortcut(ui.Alt, ui.KeyE, func() { invoke(id, sidebar.SessionActionExport) })
	sidebar.SessionActionMenu(m, sidebar.SessionMenuOptions{
		CommandMode: true,
		ObjectID:    id,
		Title: func() string {
			if s := objects.Get().sessions[id]; s != nil {
				return s.Title
			}
			return ""
		},
		HeaderIcon: func() *ui.SVG {
			if s := objects.Get().sessions[id]; s != nil {
				return s.ProviderIcon
			}
			return nil
		},
		QueueCommand: func() string {
			if s := objects.Get().sessions[id]; s != nil && s.ProviderIcon == brands.OpenAI() {
				return "codex queue"
			}
			return "/queue"
		},
		Detail: func() string {
			idx := objects.Get()
			s := idx.sessions[id]
			if s == nil {
				return ""
			}
			program := d.ensureSessionMeta(*s, idx.worktrees[wid]).Program
			for i := range d.Projects {
				if d.Projects[i].ID == pid {
					return program + " · " + d.Projects[i].Label
				}
			}
			return program
		},
		ContextOnly: true,
		OnAction:    invoke,
	}, row).Disabled(func() bool {
		s := objects.Get().sessions[id]
		return s == nil || s.Disabled || s.Exiting
	})
	galleryWithReducedOverlay(d.Reduced, func() {
		ui.DynamicOn(d.hoverWarmDelay, func(warm time.Duration) {
			hovercard.HoverCard(row, hovercard.Options{
				ID: id, Scope: &d.HoverScope, Placement: hovercard.EndStart, Width: 352, MaxHeight: 576, Interactive: true,
				OpenDelay: hovercard.SlowOpenDelay, WarmDelay: warm,
				Label: func() string {
					if s := objects.Get().sessions[id]; s != nil {
						return s.Title
					}
					return ""
				},
				Disabled: func() bool {
					s := objects.Get().sessions[id]
					return s == nil || s.Exiting || s.Disabled || d.hoverDisabled() || d.Filter.ViewMenuOpen || m.IsOpen() || m.IsContextOpen()
				},
			}, func() {
				type summary struct {
					locale, title, branch   string
					icon                    *ui.SVG
					runtime                 session.RuntimeKind
					tone                    session.Tone
					unread, paused, reduced bool
					active                  int
					semantics               session.DotSemantics
					saturation              session.DotSaturation
					fields                  navFieldSet
				}
				mount.KeyedAny(func() any {
					idx := objects.Get()
					s := idx.sessions[id]
					if s == nil || s.Exiting {
						return summary{}
					}
					branch := ""
					if w := idx.worktrees[wid]; w != nil {
						branch = w.Branch
					}
					return summary{c.Locale(), s.Title, branch, s.ProviderIcon, s.Runtime, s.Status.Tone, s.Status.Unread, s.Status.QueuePaused, d.Reduced.Get(), s.ActiveWorkers, d.dotSemantics(), d.dotSaturation(), *d.HoverFields.Get()}
				}, func(raw any) {
					v, _ := raw.(summary)
					s := current()
					if s == nil {
						return
					}
					meta := d.ensureSessionMeta(*s, objects.Peek().worktrees[wid])
					dot := s.Status
					dot.Semantics, dot.Saturation = v.semantics, v.saturation
					sidebar.SessionHoverCardContent(sidebar.SessionHoverCardOptions{
						ID: id, Scope: &d.HoverScope, Title: prop.Str(v.title), ProgramIcon: func() *ui.SVG { return v.icon }, Program: prop.Str(meta.Program), Runtime: func() session.RuntimeKind { return v.runtime },
						Status: func() sidebar.SessionStatus { return dot }, WorktreeBranch: prop.Str(v.branch), ActiveWorkers: func() int { return v.active },
						Fields: func() []sidebar.SessionHoverField { return buildSessionHoverFields(v.locale, v.fields, meta.Values) }, Workers: func() []sidebar.SessionHoverWorker { return meta.Workers }, FamilyWorkers: func() int { return meta.FamilyWorkers },
						OnOpenFamily: func() {
							if s := current(); s != nil {
								d.LastEvent.Set(fmt.Sprintf("%s · %s", navHoverCopy(c.Locale(), "FamilyOpenedPrefix"), s.Title))
							}
						},
					})
				})
			})
		})
	})
}
