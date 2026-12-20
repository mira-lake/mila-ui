package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func (s *State) renderB1Workspace(locale string, canvasBg style.Color, reduced bool) {
	switch s.activeSurface() {
	case wbSurfaceProjects:
		renderProjectsManagerView(&s.projectMgr, &s.projectRecords, s.nodes, locale, reduced, projectManagerActions{
			ExternalDialog: true,
			Trailing:       func() { s.renderExpandToolButton(locale, reduced) },
			OnClose: func() {
				s.leaveProjectsManager()
				s.workspaceChanged()
			},
			OnSaved: func(rec projectRecord) {
				s.syncSavedProject(locale, rec)
				s.workspaceChanged()
			},
			OnToggleHidden: func(_ string, _ bool) {
				s.syncHiddenProjects()
				s.workspaceChanged()
			},
			OnRemoved: func(id string) {
				s.syncRemovedProject(id)
				s.workspaceChanged()
			},
		}).Key("wb-projects-manager")
	case wbSurfaceArchived:
		entries := ui.NewMemoFunc(func() *[]sidebar.ArchivedSession {
			s.observeWorkspace()
			return new(s.nav.archivedEntries())
		}, func(a, b *[]sidebar.ArchivedSession) bool {
			la, lb := *a, *b
			if len(la) != len(lb) {
				return false
			}
			for i := range la {
				if la[i] != lb[i] {
					return false
				}
			}
			return true
		})
		wbWithReduced(reduced, func() {
			sidebar.ArchivedSessionsView(&s.archivedView, func() []sidebar.ArchivedSession { return *entries.Get() }, sidebar.ArchivedSessionsOptions{
				OnRestore: func(ids []string) {
					s.restoreArchivedSessions(locale, ids)
				},
				OnDelete: func(ids []string) {
					s.nav.deleteArchivedSessions(ids)
					for _, id := range ids {
						s.retireB1Session(id)
					}
					s.workspaceChanged()
				},
				OnClose: func() {
					s.showArchived = false
					s.workspaceChanged()
				},
			}).Key("wb-workspace-archived").Style(style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0))
		}, style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0))
	case wbSurfaceNewSession:
		s.renderNewSessionView(locale, canvasBg, reduced)
	default:
		s.renderB1WorkspaceTabs(locale, canvasBg, reduced)
	}
}

// A deck belongs to one sidebar view. It keeps the content function of each
// surviving tab so renames and reorders leave the editor and its focus intact.
type workspaceDeck struct {
	ctx       b1ViewContext
	panels    *c1PanelsState
	projected []*b1Tab
	selected  *ui.Signal[string]
	items     *ui.Signal[*[]tabs.Item]
	recent    *ui.Signal[*[]tabs.TabSearchEntry]
}

func (s *State) renderB1WorkspaceTabs(locale string, canvasBg style.Color, reduced bool) {
	if s.closed {
		return
	}
	tokens := theme.TokensOf()
	background := style.Background(canvasBg)
	if canvasBg == tokens.Peek().Surface.Canvas {
		background = style.Background(func() style.Color { return tokens.Get().Surface.Canvas })
	}
	// The shell passes the initial window preference. Leave subsequent
	// preference changes to the controls' live motion bindings.
	reduced = reduced && !motion.Reduced().Peek()
	ui.Column().Style(style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0),
		background).
		Label(wbText(locale, "主 Workspace", "Main Workspace")).Children(func() {
		var current *ui.Signal[*workspaceDeck]
		// Resolve navigation and retire transients in the untracked apply step.
		// Only a change of view replaces the strip and its keyboard scope.
		wbWatchChange(s.observeWorkspace, func() {
			if s.closed {
				return
			}
			projected, ctx, activeID := s.syncB1View(locale)
			if prev := s.b1.lastRenderedActiveTabID; prev != "" && (ctx.key != s.b1.lastRenderedViewKey || prev != activeID) {
				s.closeB1ImageViewer(prev)
				if tab := s.findB1Tab(prev); tab != nil {
					tab.sessionView.dismissTransient()
				}
			}
			s.b1.lastRenderedViewKey, s.b1.lastRenderedActiveTabID = ctx.key, activeID
			var deck *workspaceDeck
			if current != nil {
				deck = current.Peek()
			}
			// Rebinding a project can move a session without changing its ID.
			if panels := s.panels(); deck == nil || deck.ctx.key != ctx.key || deck.panels != panels {
				deck = &workspaceDeck{panels: panels}
			}
			deck.update(s, locale, ctx, projected, activeID, reduced)
			if current == nil {
				current = ui.NewSignal(deck)
			} else if current.Peek() != deck {
				current.Set(deck)
			}
		})
		s.b1.deck = current
		ui.OnCleanup(func() {
			if s.b1.deck == current {
				s.b1.deck = nil
			}
		})
		ui.DynamicOn(current.Get, func(deck *workspaceDeck) {
			if deck != nil {
				s.renderWorkspaceDeck(deck, locale, reduced)
			}
		})
	})
}

func (d *workspaceDeck) update(s *State, locale string, ctx b1ViewContext, projected []*b1Tab, activeID string, reduced bool) {
	titles := make(map[string]string, len(ctx.sessions))
	for _, sess := range ctx.sessions {
		titles[sess.ID] = sess.Title
	}
	changed := len(d.projected) != len(projected)
	if !changed {
		for i := range d.projected {
			if d.projected[i] != projected[i] {
				changed = true
				break
			}
		}
	}
	var previous map[*b1Tab]func()
	if changed && d.items != nil {
		previous = make(map[*b1Tab]func(), len(d.projected))
		for i, tab := range d.projected {
			previous[tab] = (*d.items.Peek())[i].Content
		}
	}
	sameOrder := !changed
	d.ctx, d.projected = ctx, projected
	items := make([]tabs.Item, len(projected))
	for i, tab := range projected {
		content := previous[tab]
		if sameOrder {
			content = (*d.items.Peek())[i].Content
		}
		if content == nil {
			content = func() { s.renderB1TabContent(locale, d.ctx, tab, reduced) }
		}
		icon := b1KindIcon(tab.kind, tab.filePath)
		if tab.cliViewport {
			icon = icons.Terminal()
		}
		items[i] = tabs.Item{
			ID: tab.id, Label: tab.label, Icon: icon, Closable: tab.closable, Content: content,
			Subtitle: b1ItemSubtitle(tab.kind, tab.sessionID != "", tab.label, titles[tab.ownerSessionID], tab.filePath, ctx.isWorktree),
		}
		if !changed {
			old := (*d.items.Peek())[i]
			changed = old.Label != tab.label || old.Subtitle != items[i].Subtitle || old.Icon != icon || old.Closable != tab.closable
		}
	}
	recent := s.recentlyClosedEntries(ctx, titles)
	if d.items == nil {
		d.items = ui.NewSignal(new(items))
		d.recent = ui.NewSignalFunc(new(recent), func(a, b *[]tabs.TabSearchEntry) bool {
			la, lb := *a, *b
			if len(la) != len(lb) {
				return false
			}
			for i := range la {
				if la[i] != lb[i] {
					return false
				}
			}
			return true
		})
		d.selected = ui.NewSignal(activeID)
		return
	}
	if changed {
		d.items.Set(new(items))
	}
	d.recent.Set(new(recent))
	d.selected.Set(activeID)
}

func (s *State) isCurrentB1View(key string) bool {
	if s.closed || s.activeRailID == railIDSettings || s.b1.activeViewKey != key ||
		s.b1.lastNavSelectedID != s.nav.selectedID || s.b1.lastNavSelectGen != s.nav.selectGen {
		return false
	}
	surface := s.activeSurface()
	return (surface == wbSurfaceSession || surface == wbSurfaceNewSession && s.newSession.active) &&
		s.activeB1Target().viewKey() == key
}

func (s *State) isActiveB1Tab(key string, tab *b1Tab) bool {
	return tab != nil && s.b1.viewActiveTab[key] == tab.id && s.findB1Tab(tab.id) == tab &&
		s.isCurrentB1View(key) && (tab.ownerSessionID == "" || s.isLiveSession(tab.ownerSessionID))
}

func (s *State) renderWorkspaceDeck(d *workspaceDeck, locale string, reduced bool) {
	alive := true
	ui.OnCleanup(func() { alive = false })
	current := func() bool { return alive && s.isActivePanels(d.panels) && s.isCurrentB1View(d.ctx.key) }
	var reorder func(string, int)
	if !d.ctx.isWorktree && d.ctx.sessionID != "" {
		reorder = func(id string, toIndex int) {
			if current() {
				s.moveB1SessionTab(s.b1.sessions[d.ctx.sessionID], id, toIndex)
				s.workspaceChanged()
			}
		}
	}
	showRestore := func() bool {
		id := d.selected.Get()
		s.observeWorkspace()
		tab, _ := findProjectedTab(d.projected, id)
		return s.hideSessionEnvFooter && !s.showArchived && tab != nil && tab.kind == b1TabSession && !tab.cliViewport
	}
	trailing := func() {
		ui.Show(showRestore, func() { s.renderRestoreEnvFooterButton(locale, reduced) })
		s.renderExpandToolButton(locale, reduced)
	}
	wbWithReduced(reduced, func() {
		tabs.Tabs(d.selected, func() []tabs.Item { return *d.items.Get() }, tabs.Options{
			Label:   wbProp(locale, "Workspace 标签页", "Workspace tabs"),
			Variant: tabs.Deck, Overflow: tabs.TabOverflowCompress,
			Compact: true, FillContent: true, MountActiveOnly: true,
			MaxTabWidth: b1CompressMaxTabW,
			Search: &tabs.TabSearchOptions{
				EnableShortcut: true,
				ShortcutHint:   prop.Str(wbShortcutHint("⇧⌘A", "Ctrl+Shift+A")),
				RecentlyClosed: func() []tabs.TabSearchEntry { return *d.recent.Get() },
				OnRestoreClosed: func(id string) {
					if current() {
						s.restoreClosedB1Tab(locale, d.ctx, id)
						s.workspaceChanged()
					}
				},
			},
			OnSelect: func(id string) {
				if current() {
					s.onB1TabSelected(d.ctx, d.projected, id)
					s.workspaceChanged()
				}
			},
			OnClose: func(id string) {
				if current() {
					s.closeB1Tab(d.ctx, d.projected, id)
					s.workspaceChanged()
				}
			},
			OnAdd: func() {
				if current() {
					s.addB1Tab(locale, d.ctx)
					s.workspaceChanged()
				}
			},
			OnReorder: reorder,
			Trailing: func() {
				ui.Show(func() bool {
					return showRestore() || s.layoutPrefs.ToolClosed
				}, trailing)
			},
		}).Key("wb-b1-tabs-" + d.ctx.key)
	}, style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0))
}

func (s *State) renderB1TabContent(locale string, ctx b1ViewContext, tab *b1Tab, reduced bool) {
	ui.DynamicOn(func() b1TabKind {
		s.observeWorkspace()
		return tab.kind
	}, func(kind b1TabKind) {
		switch kind {
		case b1TabNew:
			s.renderB1NewTabPage(locale, ctx, tab, reduced)
		case b1TabShell:
			s.renderB1ShellTab(locale, tab, reduced)
		case b1TabFile:
			s.renderB1FileTab(locale, tab, reduced)
		case b1TabDiff:
			s.renderB1DiffTab(locale, tab, reduced)
		case b1TabArtifact:
			s.renderB1ArtifactTab(locale, tab, reduced)
		default:
			s.renderB1SessionTab(locale, ctx, tab, reduced)
		}
	})
}
