package workbench

import (
	"fmt"
	"math"
	"path"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

type b1TabKind uint8

const (
	b1TabSession b1TabKind = iota
	b1TabFile
	b1TabDiff
	b1TabArtifact
)

const (
	b1SubHeaderHeight float32 = 32
	b1DefaultBodyH    float32 = 520
	b1MinBodyH        float32 = 120
	b1DiffSplitMinW   float32 = 720
)

type b1ScopeContext struct {
	key          string
	isWorktree   bool
	projectID    string
	projectLabel string
	worktreeID   string
	branch       string
	sessionID    string
	sessions     []sidebar.WorkspaceSession
}

type b1Tab struct {
	id         string
	kind       b1TabKind
	label      string
	closable   bool
	sessionID  string // bound A2 nav session ID, empty for local tabs added via '+'
	localSeq   int
	filePath   string
	diffScope  threadpanel.ChangeScope
	diffSHA    string
	artifactID string

	// Per-tab retained UI states (cleaned up on close and workbench Close).
	previewMode bool
	previewInit bool
	md          markdowneditor.State
	mdRev       int
	hasMDRev    bool
	code        editor.State
	codeRev     int
	hasCodeRev  bool
	imageViewer imageviewer.State
	diff        editor.DiffState
	diffSig     string
	artMarkdown markdown.State
	artCode     codeblock.State
	scroll      ui.ScrollState
	bodyHandle  ui.Handle
	lastBodyH   float32
	lastBodyW   float32
}

func (t *b1Tab) close() {
	if t == nil {
		return
	}
	t.md.Close()
	t.imageViewer.Close()
}

type b1TabScope struct {
	key                     string
	activeTabID             string
	lastRenderedActiveTabID string
	tabs                    []*b1Tab
	nextSeq                 int
	seeded                  bool
}

func (sc *b1TabScope) close() {
	if sc == nil {
		return
	}
	for _, tab := range sc.tabs {
		tab.close()
	}
	sc.tabs = nil
}

func (sc *b1TabScope) findTab(id string) (*b1Tab, int) {
	for i, t := range sc.tabs {
		if t.id == id {
			return t, i
		}
	}
	return nil, -1
}

type b1TabsState struct {
	scopes            map[string]*b1TabScope
	activeScopeKey    string
	lastNavSelectedID string
	lastNavSelectGen  uint64
	lastLocale        string
}

func (b *b1TabsState) close() {
	if b == nil {
		return
	}
	for _, sc := range b.scopes {
		sc.close()
	}
	clear(b.scopes)
	b.activeScopeKey = ""
	b.lastNavSelectedID = ""
	b.lastNavSelectGen = 0
}

func setActiveB1Tab(sc *b1TabScope, nextID string) {
	if sc == nil || sc.activeTabID == nextID {
		return
	}
	if prev, idx := sc.findTab(sc.activeTabID); idx >= 0 {
		prev.imageViewer.Close()
	}
	sc.activeTabID = nextID
}

func (s *State) retireB1Scope(key string) {
	if s == nil || key == "" || s.b1.scopes == nil {
		return
	}
	if sc := s.b1.scopes[key]; sc != nil {
		sc.close()
		delete(s.b1.scopes, key)
	}
	if s.b1.activeScopeKey == key {
		s.b1.activeScopeKey = ""
	}
}

func makeEmptyB1Tab(locale string, ctx b1ScopeContext) *b1Tab {
	label := ctx.branch
	if label == "" {
		label = wbText(locale, "工作区", "Workspace")
	}
	return &b1Tab{
		id:       "sess-empty:" + ctx.key,
		kind:     b1TabSession,
		label:    label,
		closable: false,
	}
}

func (s *State) resolveActiveB1Scope() b1ScopeContext {
	d := &s.nav
	sel := d.selectedID

	var firstFallback *b1ScopeContext
	for pi := range d.projects {
		proj := &d.projects[pi]
		for wi := range proj.Worktrees {
			wt := &proj.Worktrees[wi]
			live := liveWorktreeSessions(wt.Sessions, d.archived)
			if firstFallback == nil && len(live) > 0 {
				fb := makeScopeContext(proj, wt, live[0].ID, live)
				firstFallback = &fb
			}
			if wt.ID == sel {
				if !wt.Primary {
					sid := ""
					if len(live) > 0 {
						sid = live[0].ID
					}
					return makeScopeContext(proj, wt, sid, live)
				}
				if len(live) > 0 {
					return makeScopeContext(proj, wt, live[0].ID, live)
				}
				return b1ScopeContext{
					key:          "wt:" + wt.ID,
					projectID:    proj.ID,
					projectLabel: proj.Label,
					worktreeID:   wt.ID,
					branch:       wt.Branch,
				}
			}
			for _, sess := range live {
				if sess.ID == sel {
					return makeScopeContext(proj, wt, sess.ID, live)
				}
			}
		}
		liveProj := liveWorktreeSessions(proj.Sessions, d.archived)
		if firstFallback == nil && len(liveProj) > 0 {
			fb := makeScopeContext(proj, nil, liveProj[0].ID, liveProj)
			firstFallback = &fb
		}
		for _, sess := range liveProj {
			if sess.ID == sel {
				return makeScopeContext(proj, nil, sess.ID, liveProj)
			}
		}
	}
	if firstFallback != nil {
		return *firstFallback
	}
	return b1ScopeContext{key: "session:default"}
}

func liveWorktreeSessions(in []sidebar.WorkspaceSession, archived map[string]bool) []sidebar.WorkspaceSession {
	out := make([]sidebar.WorkspaceSession, 0, len(in))
	for _, sess := range in {
		if !sess.Exiting && !archived[sess.ID] {
			out = append(out, sess)
		}
	}
	return out
}

func makeScopeContext(proj *sidebar.WorkspaceProject, wt *sidebar.WorkspaceWorktree, sessionID string, live []sidebar.WorkspaceSession) b1ScopeContext {
	ctx := b1ScopeContext{
		projectID:    proj.ID,
		projectLabel: proj.Label,
		sessionID:    sessionID,
	}
	if wt != nil {
		ctx.worktreeID = wt.ID
		ctx.branch = wt.Branch
		if !wt.Primary {
			// Independent worktrees share one B1 tab strip across all sibling sessions.
			ctx.key = "wt:" + wt.ID
			ctx.isWorktree = true
			ctx.sessions = live
			return ctx
		}
	}
	// Main checkout and non-git project sessions each keep an isolated B1 tab strip.
	ctx.key = "session:" + sessionID
	for _, sess := range live {
		if sess.ID == sessionID {
			ctx.sessions = []sidebar.WorkspaceSession{sess}
			break
		}
	}
	return ctx
}

func (s *State) syncB1Scope(locale string) (*b1TabScope, b1ScopeContext) {
	ctx := s.resolveActiveB1Scope()
	if s.b1.scopes == nil {
		s.b1.scopes = make(map[string]*b1TabScope)
	}
	if s.b1.activeScopeKey != "" && s.b1.activeScopeKey != ctx.key {
		if prevScope := s.b1.scopes[s.b1.activeScopeKey]; prevScope != nil {
			if prevTab, idx := prevScope.findTab(prevScope.activeTabID); idx >= 0 {
				prevTab.imageViewer.Close()
			}
		}
	}
	sc := s.b1.scopes[ctx.key]
	if sc == nil {
		sc = &b1TabScope{key: ctx.key}
		s.b1.scopes[ctx.key] = sc
	}
	if !sc.seeded {
		sc.seeded = true
		if len(ctx.sessions) > 0 {
			for i, sess := range ctx.sessions {
				sc.tabs = append(sc.tabs, &b1Tab{
					id:        "sess:" + sess.ID,
					kind:      b1TabSession,
					label:     sess.Title,
					closable:  i > 0,
					sessionID: sess.ID,
				})
			}
		} else {
			sc.tabs = append(sc.tabs, makeEmptyB1Tab(locale, ctx))
		}
		if ctx.sessionID != "" {
			sc.activeTabID = "sess:" + ctx.sessionID
		} else if len(sc.tabs) > 0 {
			sc.activeTabID = sc.tabs[0].id
		}
	}

	// Reconcile bound session tabs against live sessions and retire empty placeholders once real sessions arrive.
	liveSet := make(map[string]bool, len(ctx.sessions))
	titleBySess := make(map[string]string, len(ctx.sessions))
	for _, sess := range ctx.sessions {
		liveSet[sess.ID] = true
		titleBySess[sess.ID] = sess.Title
	}
	hasLiveSessions := len(ctx.sessions) > 0
	droppedEmpty := false
	kept := sc.tabs[:0]
	for _, tab := range sc.tabs {
		if tab.kind == b1TabSession && tab.sessionID != "" && !liveSet[tab.sessionID] {
			tab.close()
			continue
		}
		if hasLiveSessions && strings.HasPrefix(tab.id, "sess-empty:") {
			tab.close()
			droppedEmpty = true
			continue
		}
		kept = append(kept, tab)
	}
	clear(sc.tabs[len(kept):])
	sc.tabs = kept

	// Keep bound session titles synced with nav renames and locale toggles.
	for _, tab := range sc.tabs {
		if tab.kind == b1TabSession && tab.sessionID != "" {
			if title, ok := titleBySess[tab.sessionID]; ok {
				tab.label = title
			}
		} else if strings.HasPrefix(tab.id, "sess-empty:") && ctx.branch == "" && s.b1.lastLocale != locale {
			tab.label = wbText(locale, "工作区", "Workspace")
		} else if tab.kind == b1TabSession && tab.localSeq > 0 && s.b1.lastLocale != locale {
			tab.label = fmt.Sprintf(wbText(locale, "新标签 %d", "New tab %d"), tab.localSeq)
		} else if tab.kind == b1TabArtifact && s.b1.lastLocale != locale {
			if art, ok := s.c1.findArtifact(locale, tab.artifactID); ok && art.Title != "" {
				tab.label = art.Title
			}
		} else if memberID, ok := strings.CutPrefix(tab.id, "collab:"); ok && s.b1.lastLocale != locale {
			for _, m := range s.collaborationData(locale).Members {
				if m.ID == memberID && m.Title != "" {
					tab.label = m.Title
					break
				}
			}
		}
	}

	// Ensure newly selected, re-selected, or newly created A2 sessions appear and activate cleanly.
	navChanged := s.nav.selectedID != s.b1.lastNavSelectedID || s.nav.selectGen != s.b1.lastNavSelectGen
	if ctx.sessionID != "" {
		wantID := "sess:" + ctx.sessionID
		if _, idx := sc.findTab(wantID); idx < 0 {
			if navChanged || len(sc.tabs) == 0 || droppedEmpty {
				title := titleBySess[ctx.sessionID]
				if title == "" {
					title = ctx.sessionID
				}
				sc.tabs = append(sc.tabs, &b1Tab{
					id:        wantID,
					kind:      b1TabSession,
					label:     title,
					closable:  len(sc.tabs) > 0,
					sessionID: ctx.sessionID,
				})
			}
		}
		if navChanged {
			setActiveB1Tab(sc, wantID)
		}
	}

	if len(sc.tabs) == 0 {
		emptyTab := makeEmptyB1Tab(locale, ctx)
		sc.tabs = append(sc.tabs, emptyTab)
		sc.activeTabID = emptyTab.id
	} else if _, idx := sc.findTab(sc.activeTabID); idx < 0 {
		nextID := sc.tabs[0].id
		if ctx.sessionID != "" {
			if _, sidx := sc.findTab("sess:" + ctx.sessionID); sidx >= 0 {
				nextID = "sess:" + ctx.sessionID
			}
		}
		setActiveB1Tab(sc, nextID)
	}
	ensurePrimarySessionProtected(sc)

	s.b1.activeScopeKey = ctx.key
	s.b1.lastNavSelectedID = s.nav.selectedID
	s.b1.lastNavSelectGen = s.nav.selectGen
	s.b1.lastLocale = locale
	return sc, ctx
}

func ensurePrimarySessionProtected(sc *b1TabScope) {
	sessionIndices := 0
	onlyIdx := -1
	for i, t := range sc.tabs {
		if t.kind == b1TabSession {
			sessionIndices++
			onlyIdx = i
		}
	}
	if sessionIndices == 1 && onlyIdx >= 0 {
		sc.tabs[onlyIdx].closable = false
	}
}

func (s *State) sameScopeSiblingSessions(ctx b1ScopeContext) []sidebar.WorkspaceSession {
	for pi := range s.nav.projects {
		proj := &s.nav.projects[pi]
		if proj.ID != ctx.projectID {
			continue
		}
		var pool []sidebar.WorkspaceSession
		if ctx.worktreeID != "" {
			for wi := range proj.Worktrees {
				if proj.Worktrees[wi].ID == ctx.worktreeID {
					pool = liveWorktreeSessions(proj.Worktrees[wi].Sessions, s.nav.archived)
					break
				}
			}
		} else {
			pool = liveWorktreeSessions(proj.Sessions, s.nav.archived)
		}
		var out []sidebar.WorkspaceSession
		for _, sess := range pool {
			if sess.ID != ctx.sessionID {
				out = append(out, sess)
			}
		}
		return out
	}
	return nil
}

func (s *State) openCollabMemberInB1Tab(locale, memberID string) {
	if memberID == "" {
		return
	}
	s.c1.init()
	s.showArchived = false
	sc, _ := s.syncB1Scope(locale)

	// If memberID corresponds to an existing session tab inside the active scope, activate it.
	sessTabID := "sess:" + memberID
	if _, idx := sc.findTab(sessTabID); idx >= 0 {
		setActiveB1Tab(sc, sessTabID)
		s.nav.selectedID = memberID
		s.nav.markSessionRead(memberID)
		s.b1.lastNavSelectedID = memberID
		s.b1.lastNavSelectGen = s.nav.selectGen
		return
	}

	// Otherwise open or reuse a closable session/subagent tab inside the active B1 tab bar.
	tabID := "collab:" + memberID
	if _, idx := sc.findTab(tabID); idx >= 0 {
		setActiveB1Tab(sc, tabID)
		return
	}
	label := memberID
	for _, m := range s.collaborationData(locale).Members {
		if m.ID == memberID && m.Title != "" {
			label = m.Title
			break
		}
	}
	sc.tabs = append(sc.tabs, &b1Tab{
		id:       tabID,
		kind:     b1TabSession,
		label:    label,
		closable: true,
	})
	setActiveB1Tab(sc, tabID)
}

func (s *State) openFileInB1Tab(locale, filePath string) {
	if filePath == "" {
		return
	}
	s.c1.init()
	s.showArchived = false
	sc, _ := s.syncB1Scope(locale)
	tabID := "file:" + filePath
	if _, idx := sc.findTab(tabID); idx >= 0 {
		setActiveB1Tab(sc, tabID)
		return
	}
	base := path.Base(strings.ReplaceAll(filePath, `\`, "/"))
	sc.tabs = append(sc.tabs, &b1Tab{
		id:       tabID,
		kind:     b1TabFile,
		label:    base,
		closable: true,
		filePath: filePath,
	})
	setActiveB1Tab(sc, tabID)
}

func (s *State) openDiffInB1Tab(locale, filePath string) {
	if filePath == "" {
		return
	}
	s.c1.init()
	s.showArchived = false
	sc, _ := s.syncB1Scope(locale)
	scope := s.c1.changesScope
	if scope == "" {
		scope = threadpanel.ChangeScopeUncommitted
	}
	sha := ""
	tabID := "diff:" + string(scope) + ":" + filePath
	base := path.Base(strings.ReplaceAll(filePath, `\`, "/"))
	label := base + " · Diff"
	if scope == threadpanel.ChangeScopeCommit {
		sha = s.c1.resolvedCommitSHA(locale, "")
		tabID = "diff:commit:" + sha + ":" + filePath
		if sha != "" {
			short := sha
			if len(short) > 7 {
				short = short[:7]
			}
			label = base + " · Diff (" + short + ")"
		}
	}
	if _, idx := sc.findTab(tabID); idx >= 0 {
		setActiveB1Tab(sc, tabID)
		return
	}
	sc.tabs = append(sc.tabs, &b1Tab{
		id:        tabID,
		kind:      b1TabDiff,
		label:     label,
		closable:  true,
		filePath:  filePath,
		diffScope: scope,
		diffSHA:   sha,
	})
	setActiveB1Tab(sc, tabID)
}

func (s *State) openArtifactInB1Tab(locale, artifactID, filePath string) {
	if artifactID == "" {
		return
	}
	s.c1.init()
	s.showArchived = false
	sc, _ := s.syncB1Scope(locale)
	tabID := "artifact:" + artifactID
	if _, idx := sc.findTab(tabID); idx >= 0 {
		setActiveB1Tab(sc, tabID)
		return
	}
	label := artifactID
	if art, ok := s.c1.findArtifact(locale, artifactID); ok && art.Title != "" {
		label = art.Title
	} else if filePath != "" {
		label = path.Base(strings.ReplaceAll(filePath, `\`, "/"))
	}
	sc.tabs = append(sc.tabs, &b1Tab{
		id:         tabID,
		kind:       b1TabArtifact,
		label:      label,
		closable:   true,
		filePath:   filePath,
		artifactID: artifactID,
	})
	setActiveB1Tab(sc, tabID)
}

func (s *State) addLocalSessionTab(sc *b1TabScope, locale string) {
	sc.nextSeq++
	id := fmt.Sprintf("sess-local:%s:%d", sc.key, sc.nextSeq)
	tab := &b1Tab{
		id:       id,
		kind:     b1TabSession,
		label:    fmt.Sprintf(wbText(locale, "新标签 %d", "New tab %d"), sc.nextSeq),
		closable: true,
		localSeq: sc.nextSeq,
	}
	sc.tabs = append(sc.tabs, tab)
	setActiveB1Tab(sc, id)
	s.showArchived = false
}

func (s *State) closeB1Tab(sc *b1TabScope, id string) {
	tab, idx := sc.findTab(id)
	if idx < 0 || !tab.closable {
		return
	}
	tab.close()
	sc.tabs = slices.Delete(sc.tabs, idx, idx+1)
	ensurePrimarySessionProtected(sc)
	if sc.activeTabID == id {
		if idx < len(sc.tabs) {
			sc.activeTabID = sc.tabs[idx].id
		} else if len(sc.tabs) > 0 {
			sc.activeTabID = sc.tabs[len(sc.tabs)-1].id
		} else {
			sc.activeTabID = ""
		}
	}
}

func (s *State) moveB1Tab(sc *b1TabScope, id string, toIndex int) {
	_, from := sc.findTab(id)
	if from < 0 || toIndex < 0 || toIndex >= len(sc.tabs) || from == toIndex {
		return
	}
	moved := sc.tabs[from]
	sc.tabs = slices.Delete(sc.tabs, from, from+1)
	sc.tabs = slices.Insert(sc.tabs, toIndex, moved)
}

func b1TabIcon(tab *b1Tab) *ui.SVG {
	switch tab.kind {
	case b1TabFile:
		switch threadpanel.ResolveFileKind(tab.filePath, threadpanel.FileKindAuto) {
		case threadpanel.FileKindMarkdown:
			return icons.FileText()
		case threadpanel.FileKindImage:
			return icons.Image()
		case threadpanel.FileKindHTML:
			return icons.Globe()
		case threadpanel.FileKindBinary:
			return icons.Binary()
		default:
			return icons.FileCode()
		}
	case b1TabDiff:
		return icons.FileDiff()
	case b1TabArtifact:
		return icons.Layers()
	default:
		return icons.MessageSquare()
	}
}

func (s *State) renderB1Workspace(c *ui.Context, locale string, chrome ChromeStyle, canvasBg ui.Color, reduced bool, host Host) {
	s.c1.init()
	sc, ctx := s.syncB1Scope(locale)
	showWebExit := chrome == ChromeWeb && host.OnExit != nil

	var trailingFn func(*ui.Context)
	if showWebExit || s.toolClosed {
		trailingFn = func(c *ui.Context) {
			if showWebExit {
				exitLabel := wbText(locale, "返回展厅", "Back to gallery")
				c.Key("wb-exit-showcase")
				button.Button(c, exitLabel, button.Options{
					Icon: icons.ArrowLeft(),
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						ReduceMotion: reduced,
					},
				}).OnClick(host.OnExit)
			}
			if s.toolClosed {
				openLabel := wbText(locale, "展开右侧面板", "Expand tool panel")
				c.Key("wb-open-tool")
				button.IconButton(c, openLabel, icons.PanelRight(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				}).Tooltip(openLabel).OnClick(func() {
					s.toolClosed = false
				})
			}
		}
	}

	items := make([]tabs.TabItem, len(sc.tabs))
	for i, tab := range sc.tabs {
		captured := tab
		items[i] = tabs.TabItem{
			ID:       captured.id,
			Label:    captured.label,
			Icon:     b1TabIcon(captured),
			Closable: captured.closable,
			Content: func(c *ui.Context) {
				s.renderB1TabContent(c, locale, ctx, captured, reduced)
			},
		}
	}

	if sc.lastRenderedActiveTabID != "" && sc.lastRenderedActiveTabID != sc.activeTabID {
		s.onB1ActiveTabChanged(sc, sc.lastRenderedActiveTabID)
	}

	prevActive := sc.activeTabID
	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(canvasBg).
		Label(wbText(locale, "主工作区", "Main Workspace")).Children(func() {
		tabs.Tabs(c.Key("wb-b1-tabs-"+sc.key), &sc.activeTabID, items, tabs.Options{
			Label:           wbText(locale, "工作区标签页", "Workspace tabs"),
			Variant:         tabs.TabsDeck,
			Compact:         true,
			FillContent:     true,
			MountActiveOnly: true,
			MaxTabWidth:     220,
			ReduceMotion:    reduced,
			OnClose: func(id string) {
				s.closeB1Tab(sc, id)
			},
			OnAdd: func() {
				s.addLocalSessionTab(sc, locale)
			},
			OnReorder: func(id string, toIndex int) {
				s.moveB1Tab(sc, id, toIndex)
			},
			Trailing: trailingFn,
		})
	})

	if sc.activeTabID != prevActive {
		s.onB1ActiveTabChanged(sc, prevActive)
	}
	sc.lastRenderedActiveTabID = sc.activeTabID
}

func (s *State) onB1ActiveTabChanged(sc *b1TabScope, prevID string) {
	if prevTab, idx := sc.findTab(prevID); idx >= 0 {
		prevTab.imageViewer.Close()
	}
	if activeTab, idx := sc.findTab(sc.activeTabID); idx >= 0 && activeTab.kind == b1TabSession && activeTab.sessionID != "" {
		s.nav.selectedID = activeTab.sessionID
		s.nav.markSessionRead(activeTab.sessionID)
		s.b1.lastNavSelectedID = activeTab.sessionID
		s.b1.lastNavSelectGen = s.nav.selectGen
	}
}

func (s *State) renderB1TabContent(c *ui.Context, locale string, ctx b1ScopeContext, tab *b1Tab, reduced bool) {
	if s.showArchived {
		c.Key("wb-workspace-archived")
		sidebar.ArchivedSessionsView(c, &s.archivedView, s.nav.archivedEntries(), sidebar.ArchivedSessionsOptions{
			ReduceMotion: reduced,
			OnRestore: func(ids []string) {
				s.nav.restoreArchivedSessions(ids)
			},
			OnDelete: func(ids []string) {
				s.nav.deleteArchivedSessions(ids)
				for _, id := range ids {
					s.retireB1Scope("session:" + id)
				}
			},
			OnClose: func() {
				s.showArchived = false
			},
		}).Fill().Grow(1).MinHeight(0)
		return
	}

	switch tab.kind {
	case b1TabFile:
		s.renderB1FileTab(c, locale, tab, reduced)
	case b1TabDiff:
		s.renderB1DiffTab(c, locale, tab, reduced)
	case b1TabArtifact:
		s.renderB1ArtifactTab(c, locale, tab, reduced)
	default:
		s.renderB1SessionTab(c, locale, ctx, tab, reduced)
	}
}

func (s *State) renderB1SessionTab(c *ui.Context, locale string, ctx b1ScopeContext, tab *b1Tab, reduced bool) {
	tok := theme.TokensOf(c)
	scopeBadge := wbText(locale, "独立会话标签", "Session-scoped tabs")
	scopeTone := badge.BadgeNeutral
	if ctx.isWorktree {
		scopeBadge = wbText(locale, "Worktree 共享标签", "Shared worktree tabs")
		scopeTone = badge.BadgeAccent
	}

	ui.Column(c.Key("b1-session-view")).Fill().MinWidth(0).MinHeight(0).Center().
		Padding(theme.SpaceSection).Gap(theme.SpaceTight).Children(func() {
		ui.Icon(c, icons.MessageSquare()).Size(theme.IconDefault, theme.IconDefault).
			TextColor(tok.Text.Muted).AccessHidden(true)
		ui.Text(c, tab.label).FontSize(tok.Typography.Title).FontWeight(600).
			TextColor(tok.Text.Primary).TextAlign(ui.Center)
		ui.Row(c.Key("b1-session-meta")).Wrap().Center().Gap(theme.SpaceMicro).Children(func() {
			if ctx.projectLabel != "" {
				badge.Badge(c.Key("proj"), badge.Options{Text: ctx.projectLabel, Tone: badge.BadgeNeutral, Size: badge.BadgeSmall, ReduceMotion: reduced})
			}
			if ctx.branch != "" {
				badge.Badge(c.Key("branch"), badge.Options{Text: ctx.branch, Tone: badge.BadgeNeutral, Size: badge.BadgeSmall, ReduceMotion: reduced})
			}
			badge.Badge(c.Key("scope"), badge.Options{Text: scopeBadge, Tone: scopeTone, Size: badge.BadgeSmall, ReduceMotion: reduced})
		})
		tip := wbText(locale,
			"从右侧文件、变更或产物面板点击 ↗ 可在此打开文档、Diff 或产物标签页。",
			"Use ↗ in the right Files, Changes, or Artifacts panel to open files, diffs, or artifacts in this tab bar.")
		ui.Text(c, tip).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).
			MaxWidth(420).TextAlign(ui.Center)
	})
}

func observeB1TabBody(c *ui.Context, tab *b1Tab, body ui.Element) (float32, float32) {
	body.Bind(&tab.bodyHandle)
	body.Draw(func(_ *ui.Painter, r ui.Rect) {
		hDiff := r.H > 0 && math.Abs(float64(r.H-tab.lastBodyH)) > 0.5
		wDiff := r.W > 0 && math.Abs(float64(r.W-tab.lastBodyW)) > 0.5
		if hDiff || wDiff {
			if r.H > 0 {
				tab.lastBodyH = r.H
			}
			if r.W > 0 {
				tab.lastBodyW = r.W
			}
			c.Invalidate()
		}
	})
	h := tab.bodyHandle.Bounds(c).H
	if !(h > 0) {
		h = tab.lastBodyH
	}
	if !(h > 0) {
		if _, winH := c.Size(); winH > shellHeaderHeight+b1SubHeaderHeight+shellTitleBarHeight {
			h = winH - shellHeaderHeight - b1SubHeaderHeight - shellTitleBarHeight
		} else {
			h = b1DefaultBodyH
		}
	}
	w := tab.bodyHandle.Bounds(c).W
	if !(w > 0) {
		w = tab.lastBodyW
	}
	return max(b1MinBodyH, h), w
}

func (s *State) renderB1FileTab(c *ui.Context, locale string, tab *b1Tab, reduced bool) {
	tok := theme.TokensOf(c)
	rec := s.c1.files[tab.filePath]
	if rec == nil {
		ui.Column(c.Key("b1-file-missing")).Fill().Center().Padding(theme.SpaceSection).Gap(theme.SpaceMicro).Children(func() {
			ui.Text(c, wbText(locale, "未找到文件", "File not found")).FontSize(tok.Typography.Body).TextColor(tok.Text.Secondary)
			ui.Text(c, tab.filePath).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
		})
		return
	}

	kind := threadpanel.ResolveFileKind(rec.path, rec.kind)
	if rec.binary {
		kind = threadpanel.FileKindBinary
	}
	if !tab.previewInit {
		tab.previewInit = true
		tab.previewMode = kind == threadpanel.FileKindImage || kind == threadpanel.FileKindHTML
	}

	if kind == threadpanel.FileKindMarkdown && (!tab.hasMDRev || tab.mdRev != rec.revision) {
		tab.md.SetMarkdown(rec.content)
		tab.mdRev = rec.revision
		tab.hasMDRev = true
	}
	showCode := kind == threadpanel.FileKindCode || ((kind == threadpanel.FileKindHTML || kind == threadpanel.FileKindImage) && !tab.previewMode && rec.content != "")
	if showCode && (!tab.hasCodeRev || tab.codeRev != rec.revision || tab.code.Buffer == nil) {
		buf := editor.NewBuffer(rec.content)
		if lang := wbCodeLanguage(rec.path, rec.language); lang != nil {
			buf.SetLanguage(lang)
		}
		buf.MarkSaved()
		tab.code.Buffer = buf
		tab.codeRev = rec.revision
		tab.hasCodeRev = true
	}

	dualToggle := (kind == threadpanel.FileKindHTML || kind == threadpanel.FileKindImage) && rec.content != ""
	dirty := (kind == threadpanel.FileKindMarkdown && tab.md.Dirty()) ||
		(showCode && tab.code.Buffer != nil && tab.code.Buffer.Modified())

	palette := icons.NewFileTypePalette(tok, tok.Text.Muted)

	ui.Column(c.Key("b1-file-tab")).Fill().MinWidth(0).MinHeight(0).Children(func() {
		ui.Row(c.Key("b1-file-bar")).FillWidth().Height(b1SubHeaderHeight).Shrink(0).MinWidth(0).
			Padding(0, theme.SpaceControl).Gap(theme.SpaceMicro).AlignItems(ui.Center).
			Background(tok.Surface.Subtle).
			BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(wbSeamColor(tok)).Children(func() {
			palette.DrawFile(c, rec.path, theme.IconSmall, theme.Tint{})
			ui.Text(c, rec.path).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary).
				SingleLine().Ellipsis("…").MinWidth(0).Shrink(1).Tooltip(rec.path)
			if dirty {
				ui.Box(c.Key("dirty")).Size(6, 6).Radius(theme.RadiusPill).Shrink(0).
					Background(tok.Status.Warning.Mark).Label(wbText(locale, "有未保存的更改", "Unsaved changes"))
			}
			ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)
			if dualToggle {
				lbl := wbText(locale, "查看源码", "View source")
				ic := icons.Code()
				if !tab.previewMode {
					lbl = wbText(locale, "预览", "Preview")
					ic = icons.Eye()
				}
				button.IconButton(c.Key("toggle-preview"), lbl, ic, button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					Selected:     !tab.previewMode,
					ReduceMotion: reduced,
				}).Tooltip(lbl).OnClick(func() {
					tab.previewMode = !tab.previewMode
				})
			}
			if showCode && !rec.readOnly && tab.code.Buffer != nil && tab.code.Buffer.Modified() {
				button.Button(c.Key("save-code"), wbText(locale, "保存", "Save"), button.Options{
					Icon: icons.Save(),
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						ReduceMotion: reduced,
					},
				}).OnClick(func() {
					if tab.code.Buffer != nil {
						s.c1.saveFile(rec.path, tab.code.Buffer.String())
						tab.code.Buffer.MarkSaved()
						tab.codeRev = rec.revision
					}
				})
			}
		})

		body := ui.Column(c.Key("b1-file-body")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Clip()
		bodyH, bodyW := observeB1TabBody(c, tab, body)
		body.Children(func() {
			switch kind {
			case threadpanel.FileKindBinary:
				ui.Column(c.Key("b1-bin")).Fill().Center().Padding(theme.SpaceSection).Gap(theme.SpaceMicro).Children(func() {
					ui.Icon(c, icons.Binary()).Size(theme.IconDefault, theme.IconDefault).TextColor(tok.Text.Muted).AccessHidden(true)
					ui.Text(c, wbText(locale, "二进制文件", "Binary file")).FontSize(tok.Typography.Body).FontWeight(600).TextColor(tok.Text.Primary)
					if rec.sizeLabel != "" {
						ui.Text(c, rec.sizeLabel).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).FontFeatures("tnum")
					}
				})
			case threadpanel.FileKindMarkdown:
				markdowneditor.MarkdownEditor(c.Key("b1-md"), &tab.md, markdowneditor.Options{
					Label:        rec.path,
					Frameless:    true,
					Height:       bodyH,
					ReadOnly:     rec.readOnly,
					ReduceMotion: reduced,
					OnSave: func(md string) {
						s.c1.saveFile(rec.path, md)
						tab.md.MarkSaved()
						tab.mdRev = rec.revision
					},
				})
			case threadpanel.FileKindImage:
				if tab.previewMode && rec.image != nil {
					thumbW := min(float32(640), max(float32(200), bodyW-2*theme.SpaceSection))
					thumbH := min(float32(460), max(float32(160), bodyH-112))
					ui.Scroll(c.Key("b1-img-scroll")).TrackScroll(&tab.scroll).Fill().MinWidth(0).MinHeight(0).Children(func() {
						ui.Column(c.Key("b1-img-stage")).FillWidth().MinHeight(bodyH).Center().
							Padding(theme.SpaceSection).Gap(theme.SpaceTight).Children(func() {
							imageviewer.Thumbnail(c.Key("b1-img-thumb"), &tab.imageViewer, imageviewer.Item{
								Origin:   imageviewer.Origin{Source: "wb-b1-tab", Item: tab.id},
								Image:    rec.image,
								Title:    tab.label,
								Caption:  rec.imageCaption,
								Metadata: rec.imageMetadata,
							}, imageviewer.ThumbnailOptions{
								Width:        thumbW,
								Height:       thumbH,
								Fit:          ui.Contain,
								ReduceMotion: reduced,
							})
							if rec.imageCaption != "" {
								ui.Text(c, rec.imageCaption).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary)
							}
						})
					})
					imageviewer.Viewer(c.Key("b1-img-viewer"), &tab.imageViewer, imageviewer.Options{ReduceMotion: reduced})
					return
				}
				renderB1CodeEditor(c, s, tab, rec, bodyH)
			case threadpanel.FileKindHTML:
				if tab.previewMode {
					s.c1.renderSampleHTMLPreview(c, locale, rec)
					return
				}
				renderB1CodeEditor(c, s, tab, rec, bodyH)
			default:
				renderB1CodeEditor(c, s, tab, rec, bodyH)
			}
		})
	})
}

func renderB1CodeEditor(c *ui.Context, s *State, tab *b1Tab, rec *wbFileRecord, bodyH float32) {
	tab.code.ReadOnly = rec.readOnly
	codeeditor.CodeEditor(c.Key("b1-code"), &tab.code, codeeditor.Options{
		Label:      rec.path,
		Frameless:  true,
		HideHeader: true,
		HideStatus: true,
		Height:     bodyH,
		Save: func() {
			if !rec.readOnly && tab.code.Buffer != nil {
				s.c1.saveFile(rec.path, tab.code.Buffer.String())
				tab.code.Buffer.MarkSaved()
				tab.codeRev = rec.revision
			}
		},
	})
}

func (s *State) renderB1DiffTab(c *ui.Context, locale string, tab *b1Tab, _ bool) {
	tok := theme.TokensOf(c)
	file, ok := s.c1.findChangeFileForScope(locale, tab.diffScope, tab.diffSHA, tab.filePath)
	if !ok {
		ui.Column(c.Key("b1-diff-missing")).Fill().Center().Padding(theme.SpaceSection).Gap(theme.SpaceMicro).Children(func() {
			ui.Icon(c, icons.FileDiff()).Size(theme.IconDefault, theme.IconDefault).TextColor(tok.Text.Muted).AccessHidden(true)
			ui.Text(c, wbText(locale, "该文件当前没有可展示的 Diff", "No diff available for this file")).
				FontSize(tok.Typography.Body).TextColor(tok.Text.Secondary)
			ui.Text(c, tab.filePath).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
		})
		return
	}

	sig := fmt.Sprintf("%s|%s|%s|%s|%d|%d", tab.diffScope, tab.diffSHA, file.Path, file.Revision, len(file.OldText), len(file.NewText))
	if tab.diffSig != sig || tab.diff.Old == nil || tab.diff.New == nil {
		oldBuf := editor.NewBuffer(file.OldText)
		newBuf := editor.NewBuffer(file.NewText)
		if lang := wbCodeLanguage(file.Path, file.Language); lang != nil {
			oldBuf.SetLanguage(lang)
			newBuf.SetLanguage(lang)
		}
		tab.diff.Old = oldBuf
		tab.diff.New = newBuf
		tab.diff.Editable = false
		tab.diff.SetScrollY(0)
		tab.diffSig = sig
	}

	palette := icons.NewFileTypePalette(tok, tok.Text.Muted)
	ui.Column(c.Key("b1-diff-tab")).Fill().MinWidth(0).MinHeight(0).Children(func() {
		ui.Row(c.Key("b1-diff-bar")).FillWidth().Height(b1SubHeaderHeight).Shrink(0).MinWidth(0).
			Padding(0, theme.SpaceControl).Gap(theme.SpaceMicro).AlignItems(ui.Center).
			Background(tok.Surface.Subtle).
			BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(wbSeamColor(tok)).Children(func() {
			palette.DrawFile(c, file.Path, theme.IconSmall, theme.Tint{})
			ui.Text(c, file.Path).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary).
				SingleLine().Ellipsis("…").Grow(1).MinWidth(0).Tooltip(file.Path)
			diffviewer.DiffStats(c.Key("stats"), diffviewer.DiffStatsOptions{
				Added:    file.Added,
				Deleted:  file.Deleted,
				Status:   diffviewer.StatsComplete,
				Variant:  diffviewer.StatsNumbers,
				OmitZero: true,
			}).Shrink(0)
		})

		body := ui.Column(c.Key("b1-diff-body")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Clip()
		bodyH, bodyW := observeB1TabBody(c, tab, body)
		if bodyW >= b1DiffSplitMinW {
			tab.diff.Layout = editor.DiffSplit
		} else {
			tab.diff.Layout = editor.DiffUnified
		}
		body.Children(func() {
			diffviewer.DiffViewer(c.Key("b1-diff-view"), &tab.diff, diffviewer.Options{
				Title:            file.Path,
				Height:           bodyH,
				HideHeader:       true,
				HideStatus:       true,
				Frameless:        true,
				ShowScopeContext: true,
			})
		})
	})
}

func (s *State) renderB1ArtifactTab(c *ui.Context, locale string, tab *b1Tab, reduced bool) {
	tok := theme.TokensOf(c)
	art, ok := s.c1.findArtifact(locale, tab.artifactID)
	if !ok {
		ui.Column(c.Key("b1-art-missing")).Fill().Center().Padding(theme.SpaceSection).Children(func() {
			ui.Text(c, wbText(locale, "未找到产物", "Artifact not found")).
				FontSize(tok.Typography.Body).TextColor(tok.Text.Secondary)
		})
		return
	}
	rev, _ := s.c1.artifacts.ActiveRevision(art)
	revLabel := "v1"
	if rev.ID != "" {
		revLabel = "v" + strings.TrimPrefix(strings.TrimPrefix(rev.ID, "v"), "V")
	}

	ui.Column(c.Key("b1-artifact-tab")).Fill().MinWidth(0).MinHeight(0).Children(func() {
		ui.Row(c.Key("b1-art-bar")).FillWidth().Height(b1SubHeaderHeight).Shrink(0).MinWidth(0).
			Padding(0, theme.SpaceControl).Gap(theme.SpaceMicro).AlignItems(ui.Center).
			Background(tok.Surface.Subtle).
			BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(wbSeamColor(tok)).Children(func() {
			ui.Icon(c, icons.Layers()).Size(theme.IconSmall, theme.IconSmall).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
			ui.Text(c, art.Title).FontSize(tok.Typography.Caption).FontWeight(600).
				TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").Shrink(0)
			badge.Badge(c.Key("rev"), badge.Options{Text: revLabel, Tone: badge.BadgeNeutral, Size: badge.BadgeSmall, ReduceMotion: reduced})
			if rev.Path != "" {
				ui.Text(c, rev.Path).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).
					SingleLine().Ellipsis("…").Grow(1).MinWidth(0).Tooltip(rev.Path)
			}
		})

		ui.Scroll(c.Key("b1-art-scroll")).TrackScroll(&tab.scroll).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
			ui.Column(c.Key("b1-art-content")).FillWidth().MaxWidth(780).MinWidth(0).
				Padding(theme.SpacePanel, theme.SpaceSection).Gap(theme.SpaceControl).AlignSelf(ui.Center).Children(func() {
				switch art.Kind {
				case threadpanel.ArtifactKindDoc:
					markdown.MarkdownReader(c.Key("b1-art-md"), &tab.artMarkdown, rev.Content, markdown.MarkdownReaderOptions{
						Label:        art.Title,
						HideHeader:   true,
						CopyCode:     true,
						ReduceMotion: reduced,
					})
				case threadpanel.ArtifactKindData:
					codeblock.CodeBlock(c.Key("b1-art-code"), &tab.artCode, rev.Content, codeblock.Options{
						Title:    path.Base(rev.Path),
						Language: rev.Language,
						Label:    art.Title,
						Copy:     true,
					})
				default:
					ui.Column(c.Key("b1-art-summary")).FillWidth().Padding(theme.SpacePanel).Gap(theme.SpaceMicro).
						Radius(tok.Radius.Card).Border(theme.BorderWidthBase, tok.Border.Subtle).
						Background(tok.Surface.Subtle).Children(func() {
						ui.Text(c, art.Title).FontSize(tok.Typography.Body).FontWeight(600).TextColor(tok.Text.Primary)
						if rev.Summary != "" {
							ui.Text(c, rev.Summary).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary)
						}
						if rev.SizeLabel != "" {
							ui.Text(c, rev.SizeLabel).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).FontFeatures("tnum")
						}
					})
				}
			})
		})
	})
}

func wbCodeLanguage(filePath, explicit string) *editor.Language {
	if explicit != "" {
		if lang := editor.LanguageNamed(explicit); lang != nil {
			return lang
		}
	}
	if filePath != "" {
		if lang := editor.LanguageFor(filePath); lang != nil {
			return lang
		}
		if strings.EqualFold(path.Ext(filePath), ".svg") {
			if lang := editor.LanguageNamed("xml"); lang != nil {
				return lang
			}
			return editor.LanguageNamed("html")
		}
	}
	return nil
}
