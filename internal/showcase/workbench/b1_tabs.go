package workbench

import (
	"cmp"
	"fmt"
	"path"
	"runtime"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

type b1TabKind uint8

const (
	b1TabSession b1TabKind = iota
	b1TabNew
	b1TabShell
	b1TabFile
	b1TabDiff
	b1TabArtifact
)

const (
	b1MaxRecentlyClosed         = 16
	b1CompressMaxTabW   float32 = 200
)

type b1ViewContext struct {
	key          string
	isWorktree   bool
	projectID    string
	projectLabel string
	worktreeID   string
	branch       string
	node         string
	sessionID    string
	sessions     []sidebar.WorkspaceSession
}

// b1ClosedTab stores lightweight metadata only for restoring recently closed
// child tabs without retaining closed editor buffers or viewer state.
type b1ClosedTab struct {
	id              string
	kind            b1TabKind
	label           string
	ownerSessionID  string
	collabMemberID  string
	localSeq        int
	filePath        string
	diffScope       threadpanel.ChangeScope
	diffSHA         string
	artifactID      string
	shellWorktreeID string
	shellNode       string
	shellDir        string
	shellBranch     string
	closedSeq       uint64
}

type b1Tab struct {
	id              string
	kind            b1TabKind
	label           string
	closable        bool
	sessionID       string // bound sidebar anchor session ID; empty for child/local/collab/empty tabs
	ownerSessionID  string // owning sidebar session ID; empty only for empty-worktree placeholder
	collabMemberID  string // collaborator member ID for collab aux tabs
	localSeq        int
	filePath        string
	diffScope       threadpanel.ChangeScope
	diffSHA         string
	artifactID      string
	shellWorktreeID string
	shellNode       string
	shellDir        string
	shellBranch     string

	// Per-tab retained component states (cleaned up on close and workbench Close).
	cliViewport  bool
	cli          cliSessionState
	sessionView  sessionViewState
	fileView     threadpanel.FileViewState
	diffView     threadpanel.DiffViewState
	artifactView threadpanel.ArtifactViewState
}

func (t *b1Tab) close() {
	if t == nil {
		return
	}
	t.sessionView.close()
	t.fileView.Close()
}

type b1SessionBucket struct {
	sessionID      string
	anchor         *b1Tab
	children       []*b1Tab
	recentlyClosed []b1ClosedTab // newest first, deduplicated by id, capped at b1MaxRecentlyClosed
	nextSeq        int
}

func (bk *b1SessionBucket) close() {
	if bk == nil {
		return
	}
	bk.anchor.close()
	bk.anchor = nil
	for _, tab := range bk.children {
		tab.close()
	}
	bk.children = nil
	bk.recentlyClosed = nil
}

func (bk *b1SessionBucket) findTab(id string) (*b1Tab, int) {
	if bk == nil || id == "" {
		return nil, -1
	}
	if bk.anchor != nil && bk.anchor.id == id {
		return bk.anchor, 0
	}
	for i, t := range bk.children {
		if t.id == id {
			return t, i + 1
		}
	}
	return nil, -1
}

func (bk *b1SessionBucket) recordClosed(entry b1ClosedTab) {
	if bk == nil || entry.id == "" {
		return
	}
	bk.recentlyClosed = slices.DeleteFunc(bk.recentlyClosed, func(e b1ClosedTab) bool {
		return e.id == entry.id
	})
	next := make([]b1ClosedTab, 0, min(b1MaxRecentlyClosed, 1+len(bk.recentlyClosed)))
	next = append(next, entry)
	limit := min(len(bk.recentlyClosed), b1MaxRecentlyClosed-1)
	next = append(next, bk.recentlyClosed[:limit]...)
	bk.recentlyClosed = next
}

func (bk *b1SessionBucket) removeClosed(id string) (b1ClosedTab, bool) {
	if bk == nil || id == "" {
		return b1ClosedTab{}, false
	}
	for i, e := range bk.recentlyClosed {
		if e.id == id {
			bk.recentlyClosed = slices.Delete(bk.recentlyClosed, i, i+1)
			return e, true
		}
	}
	return b1ClosedTab{}, false
}

type b1TabsState struct {
	sessions                map[string]*b1SessionBucket
	emptyTabs               map[string]*b1Tab
	viewActiveTab           map[string]string
	wtLastOwner             map[string]string
	closedSeq               uint64
	activeViewKey           string
	lastRenderedViewKey     string
	lastRenderedActiveTabID string
	lastNavSelectedID       string
	lastNavSelectGen        uint64
	lastLocale              string
}

func (b *b1TabsState) ensureInit() {
	if b.sessions == nil {
		b.sessions = make(map[string]*b1SessionBucket)
	}
	if b.emptyTabs == nil {
		b.emptyTabs = make(map[string]*b1Tab)
	}
	if b.viewActiveTab == nil {
		b.viewActiveTab = make(map[string]string)
	}
	if b.wtLastOwner == nil {
		b.wtLastOwner = make(map[string]string)
	}
}

func (b *b1TabsState) close() {
	if b == nil {
		return
	}
	for _, bk := range b.sessions {
		bk.close()
	}
	clear(b.sessions)
	for _, tab := range b.emptyTabs {
		tab.close()
	}
	clear(b.emptyTabs)
	clear(b.viewActiveTab)
	clear(b.wtLastOwner)
	b.activeViewKey = ""
	b.lastRenderedViewKey = ""
	b.lastRenderedActiveTabID = ""
	b.lastNavSelectedID = ""
	b.lastNavSelectGen = 0
}

func (s *State) findB1Tab(id string) *b1Tab {
	if s == nil || id == "" {
		return nil
	}
	for _, bk := range s.b1.sessions {
		if t, idx := bk.findTab(id); idx >= 0 {
			return t
		}
	}
	for _, t := range s.b1.emptyTabs {
		if t != nil && t.id == id {
			return t
		}
	}
	return nil
}

func (s *State) closeB1ImageViewer(tabID string) {
	if tab := s.findB1Tab(tabID); tab != nil {
		tab.fileView.ImageViewer.Close()
	}
}

func (s *State) dismissB1Transient() {
	if s == nil {
		return
	}
	for _, bk := range s.b1.sessions {
		if bk == nil {
			continue
		}
		if bk.anchor != nil {
			bk.anchor.sessionView.dismissTransient()
		}
		for _, tab := range bk.children {
			if tab != nil {
				tab.sessionView.dismissTransient()
			}
		}
	}
	for _, tab := range s.b1.emptyTabs {
		if tab != nil {
			tab.sessionView.dismissTransient()
		}
	}
}

func (s *State) setViewActiveTab(viewKey, nextID string) {
	if s == nil || viewKey == "" {
		return
	}
	s.b1.ensureInit()
	prev := s.b1.viewActiveTab[viewKey]
	if prev == nextID {
		return
	}
	if prev != "" {
		s.closeB1ImageViewer(prev)
		if prevTab := s.findB1Tab(prev); prevTab != nil {
			prevTab.sessionView.dismissTransient()
		}
	}
	if nextID == "" {
		delete(s.b1.viewActiveTab, viewKey)
		return
	}
	s.b1.viewActiveTab[viewKey] = nextID
}

// retireB1Session permanently closes and removes one session's tab bucket and
// view references. Archiving keeps the bucket stashed so Undo/Restore recovers
// its tabs cleanly; only permanent deletion or worktree removal calls this.
func (s *State) retireB1Session(sessID string) {
	if s == nil || sessID == "" {
		return
	}
	if bk := s.b1.sessions[sessID]; bk != nil {
		for _, child := range bk.children {
			if child != nil && child.kind == b1TabShell && child.shellWorktreeID != "" {
				s.adjustWorktreeActiveShells(child.shellWorktreeID, -1)
			}
		}
		bk.close()
		delete(s.b1.sessions, sessID)
	}
	viewKey := "session:" + sessID
	delete(s.b1.viewActiveTab, viewKey)
	for wtID, owner := range s.b1.wtLastOwner {
		if owner == sessID {
			delete(s.b1.wtLastOwner, wtID)
		}
	}
	if s.b1.activeViewKey == viewKey {
		s.b1.activeViewKey = ""
	}
	if s.b1.lastRenderedViewKey == viewKey {
		s.b1.lastRenderedViewKey = ""
		s.b1.lastRenderedActiveTabID = ""
	}
}

// retireB1Worktree removes view state for a deleted worktree and permanently
// retires the tab buckets of its live sessions removed along with it.
func (s *State) retireB1Worktree(wtID string, removedSessionIDs []string) {
	if s == nil {
		return
	}
	if wtID != "" {
		viewKey := "wt:" + wtID
		if empty := s.b1.emptyTabs[viewKey]; empty != nil {
			empty.close()
			delete(s.b1.emptyTabs, viewKey)
		}
		delete(s.b1.viewActiveTab, viewKey)
		delete(s.b1.wtLastOwner, wtID)
		if s.b1.activeViewKey == viewKey {
			s.b1.activeViewKey = ""
		}
		if s.b1.lastRenderedViewKey == viewKey {
			s.b1.lastRenderedViewKey = ""
			s.b1.lastRenderedActiveTabID = ""
		}
	}
	for _, sid := range removedSessionIDs {
		s.retireB1Session(sid)
	}
}

func (s *State) ensureSessionBucket(sess sidebar.WorkspaceSession) *b1SessionBucket {
	s.b1.ensureInit()
	bk := s.b1.sessions[sess.ID]
	if bk == nil {
		bk = &b1SessionBucket{sessionID: sess.ID}
		s.b1.sessions[sess.ID] = bk
	}
	title := sess.Title
	if title == "" {
		title = sess.ID
	}
	if bk.anchor == nil {
		bk.anchor = &b1Tab{
			id:             "sess:" + sess.ID,
			kind:           b1TabSession,
			label:          title,
			closable:       false,
			sessionID:      sess.ID,
			ownerSessionID: sess.ID,
		}
	} else {
		bk.anchor.label = title
		bk.anchor.closable = false
		bk.anchor.sessionID = sess.ID
		bk.anchor.ownerSessionID = sess.ID
	}
	return bk
}

func (s *State) ensureEmptyB1Tab(locale string, ctx b1ViewContext) *b1Tab {
	s.b1.ensureInit()
	label := ctx.branch
	if label == "" {
		label = wbText(locale, "工作区", "Workspace")
	}
	tab := s.b1.emptyTabs[ctx.key]
	if tab == nil {
		tab = &b1Tab{
			id:       "sess-empty:" + ctx.key,
			kind:     b1TabSession,
			label:    label,
			closable: false,
		}
		s.b1.emptyTabs[ctx.key] = tab
	} else {
		tab.label = label
		tab.closable = false
	}
	return tab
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

func (s *State) isLiveSession(sessID string) bool {
	if s == nil || sessID == "" || s.nav.archived[sessID] {
		return false
	}
	for pi := range s.nav.projects {
		proj := &s.nav.projects[pi]
		for wi := range proj.Worktrees {
			for _, sess := range proj.Worktrees[wi].Sessions {
				if sess.ID == sessID {
					return !sess.Exiting
				}
			}
		}
		for _, sess := range proj.Sessions {
			if sess.ID == sessID {
				return !sess.Exiting
			}
		}
	}
	return false
}

func makeSessionViewContext(proj *sidebar.WorkspaceProject, wt *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession) b1ViewContext {
	ctx := b1ViewContext{
		key:          "session:" + sess.ID,
		isWorktree:   false,
		projectID:    proj.ID,
		projectLabel: proj.Label,
		sessionID:    sess.ID,
		sessions:     []sidebar.WorkspaceSession{sess},
	}
	if wt != nil {
		ctx.worktreeID = wt.ID
		ctx.branch = wt.Branch
		ctx.node = wt.Node
	}
	return ctx
}

func makeWorktreeViewContext(proj *sidebar.WorkspaceProject, wt *sidebar.WorkspaceWorktree, live []sidebar.WorkspaceSession) b1ViewContext {
	return b1ViewContext{
		key:          "wt:" + wt.ID,
		isWorktree:   true,
		projectID:    proj.ID,
		projectLabel: proj.Label,
		worktreeID:   wt.ID,
		branch:       wt.Branch,
		node:         wt.Node,
		sessions:     live,
	}
}

// resolveActiveB1View projects strictly from sidebar selection:
//   - Selecting any worktree row (primary or independent) opens its live union view.
//   - Selecting any session row (primary checkout, independent worktree, or non-git project)
//     opens that single session's isolated view.
func (s *State) resolveActiveB1View() b1ViewContext {
	d := &s.nav
	sel := d.selectedID

	var firstFallback *b1ViewContext
	for pi := range d.projects {
		proj := &d.projects[pi]
		for wi := range proj.Worktrees {
			wt := &proj.Worktrees[wi]
			live := liveWorktreeSessions(wt.Sessions, d.archived)
			if firstFallback == nil && len(live) > 0 {
				fb := makeSessionViewContext(proj, wt, live[0])
				firstFallback = &fb
			}
			if wt.ID == sel {
				return makeWorktreeViewContext(proj, wt, live)
			}
			for _, sess := range live {
				if sess.ID == sel {
					return makeSessionViewContext(proj, wt, sess)
				}
			}
		}
		liveProj := liveWorktreeSessions(proj.Sessions, d.archived)
		if firstFallback == nil && len(liveProj) > 0 {
			fb := makeSessionViewContext(proj, nil, liveProj[0])
			firstFallback = &fb
		}
		for _, sess := range liveProj {
			if sess.ID == sel {
				return makeSessionViewContext(proj, nil, sess)
			}
		}
	}
	if firstFallback != nil {
		return *firstFallback
	}
	return b1ViewContext{key: "session:default"}
}

func hasLiveSessionID(sessions []sidebar.WorkspaceSession, id string) bool {
	if id == "" {
		return false
	}
	for _, sess := range sessions {
		if sess.ID == id {
			return true
		}
	}
	return false
}

func findProjectedTab(projected []*b1Tab, id string) (*b1Tab, int) {
	if id == "" {
		return nil, -1
	}
	for i, t := range projected {
		if t.id == id {
			return t, i
		}
	}
	return nil, -1
}

// resolveEffectiveOwner resolves the owning live session for inspector routing,
// promotions, and '+' tab creation:
//  1. Session view -> that session (when live).
//  2. Worktree union view -> active tab's ownerSessionID (if live in wt) ->
//     wtLastOwner[wtID] (if live in wt) -> first live session in wt -> "".
func (s *State) resolveEffectiveOwner(ctx b1ViewContext) string {
	if len(ctx.sessions) == 0 {
		return ""
	}
	if !ctx.isWorktree {
		if hasLiveSessionID(ctx.sessions, ctx.sessionID) {
			return ctx.sessionID
		}
		return ctx.sessions[0].ID
	}
	if activeID := s.b1.viewActiveTab[ctx.key]; activeID != "" {
		if tab := s.findB1Tab(activeID); tab != nil && hasLiveSessionID(ctx.sessions, tab.ownerSessionID) {
			return tab.ownerSessionID
		}
	}
	if last := s.b1.wtLastOwner[ctx.worktreeID]; hasLiveSessionID(ctx.sessions, last) {
		return last
	}
	return ctx.sessions[0].ID
}

func (s *State) relabelAllB1Buckets(locale string, ctx b1ViewContext) {
	collabTitle := func(ownerID, memberID string) string {
		for _, m := range s.collaborationDataForOwner(locale, ctx, ownerID).Members {
			if m.ID == memberID && m.Title != "" {
				return m.Title
			}
		}
		return ""
	}
	for _, bk := range s.b1.sessions {
		if bk == nil {
			continue
		}
		for _, tab := range bk.children {
			if (tab.kind == b1TabNew || tab.kind == b1TabSession) && tab.localSeq > 0 {
				tab.label = fmt.Sprintf(wbText(locale, "新标签 %d", "New tab %d"), tab.localSeq)
			} else if tab.kind == b1TabShell {
				tab.label = formatB1ShellTabLabel(tab.shellBranch, tab.localSeq)
			} else if tab.kind == b1TabArtifact {
				if art, ok := s.c1.findArtifact(locale, tab.artifactID); ok && art.Title != "" {
					tab.label = art.Title
				}
			} else if tab.collabMemberID != "" {
				if title := collabTitle(bk.sessionID, tab.collabMemberID); title != "" {
					tab.label = title
				}
			}
		}
		for i := range bk.recentlyClosed {
			rec := &bk.recentlyClosed[i]
			if (rec.kind == b1TabNew || rec.kind == b1TabSession) && rec.localSeq > 0 {
				rec.label = fmt.Sprintf(wbText(locale, "新标签 %d", "New tab %d"), rec.localSeq)
			} else if rec.kind == b1TabShell {
				rec.label = formatB1ShellTabLabel(rec.shellBranch, rec.localSeq)
			} else if rec.kind == b1TabArtifact {
				if art, ok := s.c1.findArtifact(locale, rec.artifactID); ok && art.Title != "" {
					rec.label = art.Title
				}
			} else if rec.collabMemberID != "" {
				if title := collabTitle(bk.sessionID, rec.collabMemberID); title != "" {
					rec.label = title
				}
			}
		}
	}
}

func (s *State) syncB1View(locale string) ([]*b1Tab, b1ViewContext, string) {
	s.b1.ensureInit()
	ctx := s.resolveActiveB1View()

	if s.b1.activeViewKey != "" && s.b1.activeViewKey != ctx.key {
		s.closeB1ImageViewer(s.b1.viewActiveTab[s.b1.activeViewKey])
	}
	if s.b1.lastRenderedViewKey != "" && s.b1.lastRenderedViewKey != ctx.key && s.b1.lastRenderedActiveTabID != "" {
		s.closeB1ImageViewer(s.b1.lastRenderedActiveTabID)
	}

	if s.b1.lastLocale != "" && s.b1.lastLocale != locale {
		s.relabelAllB1Buckets(locale, ctx)
	}

	var projected []*b1Tab
	for _, sess := range ctx.sessions {
		bk := s.ensureSessionBucket(sess)
		projected = append(projected, bk.anchor)
		projected = append(projected, bk.children...)
	}

	if len(projected) == 0 {
		projected = []*b1Tab{s.ensureEmptyB1Tab(locale, ctx)}
	} else if empty := s.b1.emptyTabs[ctx.key]; empty != nil {
		empty.close()
		delete(s.b1.emptyTabs, ctx.key)
	}

	navChanged := s.nav.selectedID != s.b1.lastNavSelectedID || s.nav.selectGen != s.b1.lastNavSelectGen
	activeID := s.b1.viewActiveTab[ctx.key]

	if !ctx.isWorktree {
		if ctx.worktreeID != "" && ctx.sessionID != "" && hasLiveSessionID(ctx.sessions, ctx.sessionID) {
			s.b1.wtLastOwner[ctx.worktreeID] = ctx.sessionID
		}
		if navChanged && ctx.sessionID != "" {
			wantID := "sess:" + ctx.sessionID
			if _, idx := findProjectedTab(projected, wantID); idx >= 0 {
				activeID = wantID
			}
		}
	}

	if _, idx := findProjectedTab(projected, activeID); idx < 0 {
		nextID := projected[0].id
		if ctx.isWorktree {
			if last := s.b1.wtLastOwner[ctx.worktreeID]; last != "" {
				if _, sidx := findProjectedTab(projected, "sess:"+last); sidx >= 0 {
					nextID = "sess:" + last
				}
			}
		} else if ctx.sessionID != "" {
			if _, sidx := findProjectedTab(projected, "sess:"+ctx.sessionID); sidx >= 0 {
				nextID = "sess:" + ctx.sessionID
			}
		}
		activeID = nextID
	}

	s.setViewActiveTab(ctx.key, activeID)
	if ctx.isWorktree {
		if activeTab, idx := findProjectedTab(projected, activeID); idx >= 0 && hasLiveSessionID(ctx.sessions, activeTab.ownerSessionID) {
			if _, has := s.b1.wtLastOwner[ctx.worktreeID]; !has || !hasLiveSessionID(ctx.sessions, s.b1.wtLastOwner[ctx.worktreeID]) {
				s.b1.wtLastOwner[ctx.worktreeID] = activeTab.ownerSessionID
			}
		}
	}

	s.b1.activeViewKey = ctx.key
	s.b1.lastNavSelectedID = s.nav.selectedID
	s.b1.lastNavSelectGen = s.nav.selectGen
	s.b1.lastLocale = locale
	return projected, ctx, activeID
}

func (s *State) sameViewSiblingSessions(ctx b1ViewContext, currentID string) []sidebar.WorkspaceSession {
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
			if sess.ID != currentID {
				out = append(out, sess)
			}
		}
		return out
	}
	return nil
}

func (s *State) resolveOwnerBucket(locale string) (*b1SessionBucket, b1ViewContext, []*b1Tab) {
	projected, ctx, _ := s.syncB1View(locale)
	ownerID := s.resolveEffectiveOwner(ctx)
	if ownerID == "" {
		return nil, ctx, projected
	}
	for _, sess := range ctx.sessions {
		if sess.ID == ownerID {
			bk := s.ensureSessionBucket(sess)
			if ctx.isWorktree && ctx.worktreeID != "" {
				s.b1.wtLastOwner[ctx.worktreeID] = ownerID
			}
			return bk, ctx, projected
		}
	}
	return nil, ctx, projected
}

func (s *State) openCollabMemberInB1Tab(locale, memberID string) {
	if memberID == "" {
		return
	}
	s.c1.init()
	s.showArchived = false
	s.leaveProjectsManager()
	s.closeNewSession()
	projected, ctx, _ := s.syncB1View(locale)

	// In Worktree union view, activating a live sibling session selects its anchor tab
	// without tearing down the union view.
	sessTabID := "sess:" + memberID
	if ctx.isWorktree {
		if _, idx := findProjectedTab(projected, sessTabID); idx >= 0 {
			s.setViewActiveTab(ctx.key, sessTabID)
			s.b1.wtLastOwner[ctx.worktreeID] = memberID
			s.nav.markSessionRead(memberID)
			s.nav.reveal(memberID)
			return
		}
	} else if s.isLiveSession(memberID) {
		if memberID == ctx.sessionID {
			s.setViewActiveTab(ctx.key, sessTabID)
			return
		}
		s.nav.selectID(memberID)
		s.nav.markSessionRead(memberID)
		return
	}

	bk, ctx, _ := s.resolveOwnerBucket(locale)
	if bk == nil {
		return
	}
	tabID := "collab:" + bk.sessionID + ":" + memberID
	bk.removeClosed(tabID)
	if _, idx := bk.findTab(tabID); idx >= 0 {
		s.setViewActiveTab(ctx.key, tabID)
		return
	}
	label := memberID
	for _, m := range s.collaborationDataForOwner(locale, ctx, bk.sessionID).Members {
		if m.ID == memberID && m.Title != "" {
			label = m.Title
			break
		}
	}
	bk.children = append(bk.children, &b1Tab{
		id:             tabID,
		kind:           b1TabSession,
		label:          label,
		closable:       true,
		ownerSessionID: bk.sessionID,
		collabMemberID: memberID,
	})
	s.setViewActiveTab(ctx.key, tabID)
}

func (s *State) openFileInB1Tab(locale, filePath string) {
	if filePath == "" {
		return
	}
	s.c1.init()
	s.showArchived = false
	s.leaveProjectsManager()
	s.closeNewSession()
	bk, ctx, _ := s.resolveOwnerBucket(locale)
	if bk == nil {
		return
	}
	tabID := "file:" + bk.sessionID + ":" + filePath
	bk.removeClosed(tabID)
	if _, idx := bk.findTab(tabID); idx >= 0 {
		s.setViewActiveTab(ctx.key, tabID)
		return
	}
	base := path.Base(strings.ReplaceAll(filePath, `\`, "/"))
	bk.children = append(bk.children, &b1Tab{
		id:             tabID,
		kind:           b1TabFile,
		label:          base,
		closable:       true,
		ownerSessionID: bk.sessionID,
		filePath:       filePath,
	})
	s.setViewActiveTab(ctx.key, tabID)
}

func (s *State) openDiffInB1Tab(locale, filePath string) {
	if filePath == "" {
		return
	}
	s.c1.init()
	s.showArchived = false
	s.leaveProjectsManager()
	s.closeNewSession()
	bk, ctx, _ := s.resolveOwnerBucket(locale)
	if bk == nil {
		return
	}
	scope := s.c1.changesScope
	if scope == "" {
		scope = threadpanel.ChangeScopeUncommitted
	}
	sha := ""
	base := path.Base(strings.ReplaceAll(filePath, `\`, "/"))
	label := base + " · Diff"
	if scope == threadpanel.ChangeScopeCommit {
		sha = s.c1.resolvedCommitSHA(locale, "")
		if sha != "" {
			short := sha
			if len(short) > 7 {
				short = short[:7]
			}
			label = base + " · Diff (" + short + ")"
		}
	}
	tabID := "diff:" + bk.sessionID + ":" + string(scope) + ":" + sha + ":" + filePath
	bk.removeClosed(tabID)
	if _, idx := bk.findTab(tabID); idx >= 0 {
		s.setViewActiveTab(ctx.key, tabID)
		return
	}
	bk.children = append(bk.children, &b1Tab{
		id:             tabID,
		kind:           b1TabDiff,
		label:          label,
		closable:       true,
		ownerSessionID: bk.sessionID,
		filePath:       filePath,
		diffScope:      scope,
		diffSHA:        sha,
	})
	s.setViewActiveTab(ctx.key, tabID)
}

func (s *State) openArtifactInB1Tab(locale, artifactID, filePath string) {
	if artifactID == "" {
		return
	}
	s.c1.init()
	s.showArchived = false
	s.leaveProjectsManager()
	s.closeNewSession()
	bk, ctx, _ := s.resolveOwnerBucket(locale)
	if bk == nil {
		return
	}
	tabID := "artifact:" + bk.sessionID + ":" + artifactID
	bk.removeClosed(tabID)
	if _, idx := bk.findTab(tabID); idx >= 0 {
		s.setViewActiveTab(ctx.key, tabID)
		return
	}
	label := artifactID
	if art, ok := s.c1.findArtifact(locale, artifactID); ok && art.Title != "" {
		label = art.Title
	} else if filePath != "" {
		label = path.Base(strings.ReplaceAll(filePath, `\`, "/"))
	}
	bk.children = append(bk.children, &b1Tab{
		id:             tabID,
		kind:           b1TabArtifact,
		label:          label,
		closable:       true,
		ownerSessionID: bk.sessionID,
		filePath:       filePath,
		artifactID:     artifactID,
	})
	s.setViewActiveTab(ctx.key, tabID)
}

func (s *State) addB1Tab(locale string, ctx b1ViewContext) {
	s.showArchived = false
	ownerID := s.resolveEffectiveOwner(ctx)
	if ownerID == "" {
		if ctx.isWorktree && ctx.worktreeID != "" {
			if newSessID := s.nav.createSessionInWorktree(locale, ctx.projectID, ctx.worktreeID, false); newSessID != "" {
				s.b1.ensureInit()
				s.b1.wtLastOwner[ctx.worktreeID] = newSessID
				s.setViewActiveTab(ctx.key, "sess:"+newSessID)
			}
		}
		return
	}
	bk := s.b1.sessions[ownerID]
	if bk == nil {
		return
	}
	bk.nextSeq++
	id := fmt.Sprintf("local:%s:%d", ownerID, bk.nextSeq)
	tab := &b1Tab{
		id:             id,
		kind:           b1TabNew,
		label:          fmt.Sprintf(wbText(locale, "新标签 %d", "New tab %d"), bk.nextSeq),
		closable:       true,
		ownerSessionID: ownerID,
		localSeq:       bk.nextSeq,
	}
	bk.children = append(bk.children, tab)
	if ctx.isWorktree && ctx.worktreeID != "" {
		s.b1.wtLastOwner[ctx.worktreeID] = ownerID
	}
	s.setViewActiveTab(ctx.key, id)
}

func (s *State) closeB1Tab(ctx b1ViewContext, projected []*b1Tab, id string) {
	tab, projIdx := findProjectedTab(projected, id)
	if projIdx < 0 || !tab.closable || tab.sessionID != "" {
		return
	}
	bk := s.b1.sessions[tab.ownerSessionID]
	if bk == nil {
		return
	}
	childIdx := slices.IndexFunc(bk.children, func(t *b1Tab) bool { return t.id == id })
	if childIdx < 0 {
		return
	}
	if tab.kind == b1TabShell && tab.shellWorktreeID != "" {
		s.adjustWorktreeActiveShells(tab.shellWorktreeID, -1)
	}
	if tab.kind != b1TabNew {
		s.b1.closedSeq++
		bk.recordClosed(b1ClosedTab{
			id:              tab.id,
			kind:            tab.kind,
			label:           tab.label,
			ownerSessionID:  tab.ownerSessionID,
			collabMemberID:  tab.collabMemberID,
			localSeq:        tab.localSeq,
			filePath:        tab.filePath,
			diffScope:       tab.diffScope,
			diffSHA:         tab.diffSHA,
			artifactID:      tab.artifactID,
			shellWorktreeID: tab.shellWorktreeID,
			shellNode:       tab.shellNode,
			shellDir:        tab.shellDir,
			shellBranch:     tab.shellBranch,
			closedSeq:       s.b1.closedSeq,
		})
	}
	tab.close()
	bk.children = slices.Delete(bk.children, childIdx, childIdx+1)

	// Reconcile the current view's active tab to an adjacent remaining tab.
	if s.b1.viewActiveTab[ctx.key] == id {
		nextID := ""
		if projIdx+1 < len(projected) {
			nextID = projected[projIdx+1].id
		} else if projIdx-1 >= 0 {
			nextID = projected[projIdx-1].id
		}
		s.b1.viewActiveTab[ctx.key] = nextID
		if ctx.isWorktree && ctx.worktreeID != "" {
			if nt, nidx := findProjectedTab(projected, nextID); nidx >= 0 && hasLiveSessionID(ctx.sessions, nt.ownerSessionID) {
				s.b1.wtLastOwner[ctx.worktreeID] = nt.ownerSessionID
			}
		}
	}
	// If closed while in Worktree union view and the owner's single-session view pointed at it, fall back to anchor.
	ownerViewKey := "session:" + bk.sessionID
	if ownerViewKey != ctx.key && s.b1.viewActiveTab[ownerViewKey] == id && bk.anchor != nil {
		s.b1.viewActiveTab[ownerViewKey] = bk.anchor.id
	}
}

func (s *State) moveB1SessionTab(bk *b1SessionBucket, id string, toIndex int) {
	if bk == nil || len(bk.children) < 2 {
		return
	}
	// Anchor tab stays permanently pinned at slot 0.
	if bk.anchor != nil && bk.anchor.id == id {
		return
	}
	_, from := bk.findTab(id)
	if from <= 0 {
		return
	}
	clampedTo := max(1, min(toIndex, len(bk.children)))
	if from == clampedTo {
		return
	}
	fromChild := from - 1
	toChild := clampedTo - 1
	moved := bk.children[fromChild]
	bk.children = slices.Delete(bk.children, fromChild, fromChild+1)
	bk.children = slices.Insert(bk.children, toChild, moved)
}

func (s *State) restoreClosedB1Tab(locale string, ctx b1ViewContext, closedID string) {
	if closedID == "" {
		return
	}
	var targetBucket *b1SessionBucket
	var rec b1ClosedTab
	found := false
	for _, sess := range ctx.sessions {
		bk := s.b1.sessions[sess.ID]
		if bk == nil {
			continue
		}
		if r, ok := bk.removeClosed(closedID); ok {
			targetBucket = bk
			rec = r
			found = true
			break
		}
	}
	if !found || targetBucket == nil {
		return
	}
	if !s.isLiveSession(rec.ownerSessionID) {
		return
	}
	s.showArchived = false
	if existing, idx := targetBucket.findTab(rec.id); idx >= 0 {
		s.setViewActiveTab(ctx.key, existing.id)
		if ctx.isWorktree && ctx.worktreeID != "" {
			s.b1.wtLastOwner[ctx.worktreeID] = rec.ownerSessionID
			s.nav.reveal(rec.ownerSessionID)
		}
		if existing.kind == b1TabFile {
			s.syncC1FileReveal(existing.filePath)
		}
		return
	}
	label := rec.label
	if (rec.kind == b1TabNew || rec.kind == b1TabSession) && rec.localSeq > 0 {
		label = fmt.Sprintf(wbText(locale, "新标签 %d", "New tab %d"), rec.localSeq)
	} else if rec.kind == b1TabShell {
		label = formatB1ShellTabLabel(rec.shellBranch, rec.localSeq)
	} else if rec.kind == b1TabArtifact {
		if art, ok := s.c1.findArtifact(locale, rec.artifactID); ok && art.Title != "" {
			label = art.Title
		}
	} else if rec.collabMemberID != "" {
		for _, m := range s.collaborationDataForOwner(locale, ctx, rec.ownerSessionID).Members {
			if m.ID == rec.collabMemberID && m.Title != "" {
				label = m.Title
				break
			}
		}
	}
	restored := &b1Tab{
		id:              rec.id,
		kind:            rec.kind,
		label:           label,
		closable:        true,
		ownerSessionID:  rec.ownerSessionID,
		collabMemberID:  rec.collabMemberID,
		localSeq:        rec.localSeq,
		filePath:        rec.filePath,
		diffScope:       rec.diffScope,
		diffSHA:         rec.diffSHA,
		artifactID:      rec.artifactID,
		shellWorktreeID: rec.shellWorktreeID,
		shellNode:       rec.shellNode,
		shellDir:        rec.shellDir,
		shellBranch:     rec.shellBranch,
	}
	if restored.kind == b1TabShell {
		restored.cli = newCLISessionState(locale, "shell", "Shell", "zsh", icons.Terminal(), "", rec.shellNode, rec.shellDir, rec.shellBranch, "")
		s.adjustWorktreeActiveShells(rec.shellWorktreeID, +1)
	}
	targetBucket.children = append(targetBucket.children, restored)
	s.setViewActiveTab(ctx.key, restored.id)
	if ctx.isWorktree && ctx.worktreeID != "" {
		s.b1.wtLastOwner[ctx.worktreeID] = rec.ownerSessionID
		s.nav.reveal(rec.ownerSessionID)
	}
	if restored.kind == b1TabFile {
		s.syncC1FileReveal(restored.filePath)
	}
}

func (s *State) recentlyClosedEntries(ctx b1ViewContext, titleBySess map[string]string) []tabs.TabSearchEntry {
	if len(ctx.sessions) == 0 {
		return nil
	}
	var merged []b1ClosedTab
	for _, sess := range ctx.sessions {
		if bk := s.b1.sessions[sess.ID]; bk != nil && len(bk.recentlyClosed) > 0 {
			merged = append(merged, bk.recentlyClosed...)
		}
	}
	if len(merged) == 0 {
		return nil
	}
	if len(ctx.sessions) > 1 {
		slices.SortFunc(merged, func(a, b b1ClosedTab) int {
			return cmp.Compare(b.closedSeq, a.closedSeq)
		})
	}
	if len(merged) > b1MaxRecentlyClosed {
		merged = merged[:b1MaxRecentlyClosed]
	}
	out := make([]tabs.TabSearchEntry, len(merged))
	for i, rec := range merged {
		out[i] = tabs.TabSearchEntry{
			ID:       rec.id,
			Label:    rec.label,
			Subtitle: b1ItemSubtitle(rec.kind, false, rec.label, titleBySess[rec.ownerSessionID], rec.filePath, ctx.isWorktree),
			Icon:     b1KindIcon(rec.kind, rec.filePath),
		}
	}
	return out
}

func (s *State) syncC1FileReveal(filePath string) {
	if filePath == "" || s.layoutPrefs.ToolClosed || s.c1Panel != c1PanelFiles {
		return
	}
	if !s.c1.openFile(filePath) {
		return
	}
	s.c1.filesRevealSeq++
}

func (s *State) onB1TabSelected(ctx b1ViewContext, projected []*b1Tab, nextID string) {
	prevID := s.b1.viewActiveTab[ctx.key]
	if prevID != "" && prevID != nextID {
		s.closeB1ImageViewer(prevID)
	}
	s.b1.viewActiveTab[ctx.key] = nextID

	tab, idx := findProjectedTab(projected, nextID)
	if idx < 0 {
		return
	}
	if ctx.isWorktree {
		// Never overwrite s.nav.selectedID inside a Worktree union view.
		if tab.ownerSessionID != "" && hasLiveSessionID(ctx.sessions, tab.ownerSessionID) {
			s.b1.wtLastOwner[ctx.worktreeID] = tab.ownerSessionID
			if tab.kind == b1TabSession && tab.sessionID != "" {
				s.nav.markSessionRead(tab.sessionID)
			}
			s.nav.reveal(tab.ownerSessionID)
		}
		if tab.kind == b1TabFile {
			s.syncC1FileReveal(tab.filePath)
		}
		return
	}
	// Session view: avoid redundant sidebar reveal sweep on the already-selected session.
	if tab.kind == b1TabFile {
		s.syncC1FileReveal(tab.filePath)
	}
}

func b1KindIcon(kind b1TabKind, filePath string) *ui.SVG {
	switch kind {
	case b1TabNew:
		return icons.LayoutGrid()
	case b1TabShell:
		return icons.Terminal()
	case b1TabFile:
		switch threadpanel.ResolveFileKind(filePath, threadpanel.FileKindAuto) {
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

func b1ItemSubtitle(kind b1TabKind, isAnchor bool, label, ownerTitle, filePath string, isWorktree bool) string {
	if isWorktree {
		if isAnchor {
			return ""
		}
		if kind == b1TabFile || kind == b1TabDiff {
			if ownerTitle != "" && filePath != "" {
				return ownerTitle + " · " + filePath
			}
			if ownerTitle != "" {
				return ownerTitle
			}
			return filePath
		}
		return ownerTitle
	}
	if (kind == b1TabFile || kind == b1TabDiff) && filePath != "" && filePath != label {
		return filePath
	}
	return ""
}

func wbShortcutHint(macHint, otherHint string) string {
	if runtime.GOOS == "darwin" {
		return macHint
	}
	return otherHint
}

func (s *State) renderB1Workspace(c *ui.Context, locale string, canvasBg ui.Color, reduced bool) {
	s.c1.init()
	switch s.activeSurface() {
	case wbSurfaceProjects:
		var trailingFn func(*ui.Context)
		if s.layoutPrefs.ToolClosed {
			trailingFn = func(c *ui.Context) {
				s.renderExpandToolButton(c, locale, reduced)
			}
		}
		c.Key("wb-projects-manager")
		renderProjectsManagerView(c, &s.projectMgr, &s.projectRecords, s.nodes, locale, reduced, projectManagerActions{
			ExternalDialog: true,
			Trailing:       trailingFn,
			OnClose: func() {
				s.leaveProjectsManager()
			},
			OnSaved: func(rec projectRecord) {
				s.syncSavedProject(locale, rec)
			},
			OnToggleHidden: func(_ string, _ bool) {
				s.syncHiddenProjects()
			},
			OnRemoved: func(projectID string) {
				s.syncRemovedProject(projectID)
			},
		})
	case wbSurfaceArchived:
		c.Key("wb-workspace-archived")
		sidebar.ArchivedSessionsView(c, &s.archivedView, s.nav.archivedEntries(), sidebar.ArchivedSessionsOptions{
			ReduceMotion: reduced,
			OnRestore: func(ids []string) {
				s.restoreArchivedSessions(locale, ids)
			},
			OnDelete: func(ids []string) {
				s.nav.deleteArchivedSessions(ids)
				for _, id := range ids {
					s.retireB1Session(id)
				}
			},
			OnClose: func() {
				s.showArchived = false
			},
		}).Fill().MinWidth(0).MinHeight(0)
	case wbSurfaceNewSession:
		s.renderNewSessionView(c, locale, canvasBg, reduced)
	default:
		s.renderB1WorkspaceTabs(c, locale, canvasBg, reduced)
	}
}

func (s *State) renderB1WorkspaceTabs(c *ui.Context, locale string, canvasBg ui.Color, reduced bool) {
	s.c1.init()
	projected, ctx, activeID := s.syncB1View(locale)

	// Close any transient session popovers or lightbox left open across tab/view switches.
	if s.b1.lastRenderedActiveTabID != "" &&
		(s.b1.lastRenderedViewKey != ctx.key || s.b1.lastRenderedActiveTabID != activeID) {
		s.closeB1ImageViewer(s.b1.lastRenderedActiveTabID)
		if prevTab := s.findB1Tab(s.b1.lastRenderedActiveTabID); prevTab != nil {
			prevTab.sessionView.dismissTransient()
		}
	}

	var trailingFn func()
	activeTab, _ := findProjectedTab(projected, activeID)
	showEnvRestore := s.hideSessionEnvFooter && !s.showArchived &&
		activeTab != nil && activeTab.kind == b1TabSession && !activeTab.cliViewport
	if showEnvRestore || s.layoutPrefs.ToolClosed {
		trailingFn = func() {
			if showEnvRestore {
				s.renderRestoreEnvFooterButton(c, locale, reduced)
			}
			s.renderExpandToolButton(c, locale, reduced)
		}
	}

	titleBySess := make(map[string]string, len(ctx.sessions))
	for _, sess := range ctx.sessions {
		titleBySess[sess.ID] = sess.Title
	}

	items := make([]tabs.Item, len(projected))
	for i, tab := range projected {
		captured := tab
		tabIcon := b1KindIcon(captured.kind, captured.filePath)
		if captured.cliViewport {
			tabIcon = icons.Terminal()
		}
		items[i] = tabs.Item{
			ID:       captured.id,
			Label:    captured.label,
			Subtitle: b1ItemSubtitle(captured.kind, captured.sessionID != "", captured.label, titleBySess[captured.ownerSessionID], captured.filePath, ctx.isWorktree),
			Icon:     tabIcon,
			Closable: captured.closable,
			Content: func() {
				s.renderB1TabContent(c, locale, ctx, captured, reduced)
			},
		}
	}

	var onReorder func(id string, toIndex int)
	if !ctx.isWorktree && ctx.sessionID != "" {
		if ownerBucket := s.b1.sessions[ctx.sessionID]; ownerBucket != nil {
			onReorder = func(id string, toIndex int) {
				s.moveB1SessionTab(ownerBucket, id, toIndex)
			}
		}
	}

	recentEntries := s.recentlyClosedEntries(ctx, titleBySess)
	shortcutHint := wbShortcutHint("⇧⌘A", "Ctrl+Shift+A")

	viewBefore := activeID
	selected := activeID
	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(canvasBg).
		Label(wbText(locale, "主工作区", "Main Workspace")).Children(func() {
		tabs.Tabs(c.Key("wb-b1-tabs-"+ctx.key), &selected, items, tabs.Options{
			Label:           wbText(locale, "工作区标签页", "Workspace tabs"),
			Variant:         tabs.Deck,
			Overflow:        tabs.TabOverflowCompress,
			Compact:         true,
			FillContent:     true,
			MountActiveOnly: true,
			MaxTabWidth:     b1CompressMaxTabW,
			ReduceMotion:    reduced,
			Search: &tabs.TabSearchOptions{
				EnableShortcut: true,
				ShortcutHint:   shortcutHint,
				RecentlyClosed: recentEntries,
				OnRestoreClosed: func(id string) {
					s.restoreClosedB1Tab(locale, ctx, id)
				},
			},
			OnSelect: func(id string) {
				s.onB1TabSelected(ctx, projected, id)
			},
			OnClose: func(id string) {
				s.closeB1Tab(ctx, projected, id)
			},
			OnAdd: func() {
				s.addB1Tab(locale, ctx)
			},
			OnReorder: onReorder,
			Trailing:  trailingFn,
		})
	})

	// Apply fallback tab adjustments only when no callback already updated viewActiveTab.
	if s.b1.viewActiveTab[ctx.key] == viewBefore && selected != viewBefore {
		s.setViewActiveTab(ctx.key, selected)
	}
	s.b1.lastRenderedViewKey = ctx.key
	s.b1.lastRenderedActiveTabID = s.b1.viewActiveTab[ctx.key]
}

func (s *State) renderB1TabContent(c *ui.Context, locale string, ctx b1ViewContext, tab *b1Tab, reduced bool) {
	switch tab.kind {
	case b1TabNew:
		s.renderB1NewTabPage(c, locale, ctx, tab, reduced)
	case b1TabShell:
		s.renderB1ShellTab(c, locale, tab, reduced)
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

func (s *State) renderB1SessionTab(c *ui.Context, locale string, ctx b1ViewContext, tab *b1Tab, reduced bool) {
	if tab.cliViewport {
		renderCLISessionViewport(c, &tab.cli, locale, reduced)
		return
	}
	s.c1.init()
	workspaceFiles := s.c1.filePaths()

	var wtPath string
	hasWorktree := ctx.worktreeID != ""
	isPrimaryWorktree := false
	if hasWorktree {
		if m := s.nav.worktreeMeta[ctx.worktreeID]; m != nil {
			wtPath = m.path
		}
		if wt := s.nav.findWorktreeByID(ctx.worktreeID); wt != nil {
			isPrimaryWorktree = wt.Primary
		}
	}
	envNode := ctx.node
	if envNode == "" && ctx.projectID != "" {
		if proj, ok := findProjectRecord(s.projectRecords, ctx.projectID); ok {
			if primary, ok := proj.primaryBinding(); ok && primary.NodeID != "" {
				envNode = primary.NodeID
			} else if proj.PinnedNodeID != "" {
				envNode = proj.PinnedNodeID
			}
		}
	}
	hasActiveWorkers := false
	for _, sess := range ctx.sessions {
		if sess.ID == ctx.sessionID {
			hasActiveWorkers = sess.ActiveWorkers > 0
			break
		}
	}

	b2Data := defaultSessionB2Data(locale, b2ContextMeta{
		projectLabel:     ctx.projectLabel,
		branch:           ctx.branch,
		node:             envNode,
		directory:        wtPath,
		hasWorktree:      hasWorktree,
		hasActiveWorkers: hasActiveWorkers,
	}, func() {
		s.setToolClosed(false)
		s.c1Panel = c1PanelCollaboration
	})

	renderSessionView(c, &tab.sessionView, sessionViewOptions{
		Locale:          locale,
		Placeholder:     wbText(locale, "输入指令，或按 @ 引用文件、/ 调用命令…", "Ask anything, type @ for files or / for commands…"),
		ReduceMotion:    reduced,
		WorkspaceFiles:  workspaceFiles,
		B2Prefs:         &s.b2Prefs,
		B2Data:          b2Data,
		WorkingMinimal:  s.uiPrefs.workingMinimal,
		WorkingHideAct:  s.uiPrefs.workingHideActivity,
		PlanTint:        s.uiPrefs.composerPlanTint,
		HideUsageBorder: s.uiPrefs.composerHideUsageBorder,
		EnvFooter: &sessionEnvFooterData{
			Visible:           !s.hideSessionEnvFooter,
			Node:              envNode,
			ProjectLabel:      ctx.projectLabel,
			Branch:            ctx.branch,
			IsPrimaryWorktree: isPrimaryWorktree,
			HasWorktree:       hasWorktree,
			OnHide: func() {
				s.hideSessionEnvFooter = true
			},
		},
		OnOpenChanges: func(path string) {
			s.openChangeInC1Changes(path)
		},
		OnOpenFile: func(path string) {
			s.openFileInC1Files(path)
		},
		ProviderRemaining: func(providerID string) (float64, bool) {
			for _, pool := range s.quotaPools {
				if pool.ID == providerID {
					return pool.Primary, true
				}
			}
			return 0, false
		},
	})
}

func (s *State) renderB1FileTab(c *ui.Context, locale string, tab *b1Tab, reduced bool) {
	var doc *threadpanel.FileDocument
	rec := s.c1.files[tab.filePath]
	if rec != nil {
		doc = &threadpanel.FileDocument{
			Path:          rec.path,
			Revision:      fmt.Sprintf("rev-%d", rec.revision),
			Content:       rec.content,
			Language:      rec.language,
			SizeLabel:     rec.sizeLabel,
			Image:         rec.image,
			ImageCaption:  rec.imageCaption,
			ImageMetadata: rec.imageMetadata,
			Kind:          rec.kind,
			Binary:        rec.binary,
			ReadOnly:      rec.readOnly,
		}
	}
	c.Key("b1-file-tab")
	threadpanel.FileView(c, &tab.fileView, doc, threadpanel.FileViewOptions{
		Prefs:         &s.c1.filesPrefs,
		OnPrefsChange: func(next threadpanel.FilesPrefs) { s.c1.filesPrefs = next },
		RootPath:      "/workspace/atlas",
		MissingPath:   tab.filePath,
		OriginSource:  "wb-b1-tab",
		OriginItem:    tab.id,
		ReduceMotion:  reduced,
		OnSave: func(filePath, content string) {
			s.c1.saveFile(filePath, content)
		},
		RenderHTML: func(_ threadpanel.FileDocument) {
			if rec != nil {
				s.c1.renderSampleHTMLPreview(c, locale, rec)
			}
		},
	})
}

func (s *State) renderB1DiffTab(c *ui.Context, locale string, tab *b1Tab, reduced bool) {
	var filePtr *threadpanel.ChangeFile
	if file, ok := s.c1.findChangeFileForScope(locale, tab.diffScope, tab.diffSHA, tab.filePath); ok {
		filePtr = &file
	}
	c.Key("b1-diff-tab")
	threadpanel.DiffView(c, &tab.diffView, filePtr, threadpanel.DiffViewOptions{
		ScopeKey:     fmt.Sprintf("%s|%s", tab.diffScope, tab.diffSHA),
		MissingPath:  tab.filePath,
		ReduceMotion: reduced,
	})
}

func (s *State) renderB1ArtifactTab(c *ui.Context, locale string, tab *b1Tab, reduced bool) {
	var artPtr *threadpanel.Artifact
	var rev threadpanel.ArtifactRevision
	if art, ok := s.c1.findArtifact(locale, tab.artifactID); ok {
		artPtr = &art
		rev, _ = s.c1.artifacts.ActiveRevision(art)
	}
	c.Key("b1-artifact-tab")
	threadpanel.ArtifactView(c, &tab.artifactView, artPtr, threadpanel.ArtifactViewOptions{
		Revision:     rev,
		ReduceMotion: reduced,
	})
}
