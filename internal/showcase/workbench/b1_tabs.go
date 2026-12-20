package workbench

import (
	"fmt"
	"net/url"
	"runtime"
	"sort"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/x/sidebar"
	"github.com/mira-lake/mila-ui/x/threadpanel"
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

func (ctx b1ViewContext) parentKey() navParentKey {
	return navParentKey{ctx.projectID, ctx.worktreeID}
}

func (k navParentKey) worktreeViewKey() string {
	return "wt:" + url.PathEscape(k.projectID) + "/" + k.worktreeID
}

// b1ClosedTab stores lightweight metadata only for restoring recently closed
// child tabs without retaining closed editor buffers or viewer state.
type b1ClosedTab struct {
	id             string
	kind           b1TabKind
	label          string
	ownerSessionID string
	collabMemberID string
	localSeq       int
	filePath       string
	diffScope      threadpanel.ChangeScope
	diffSHA        string
	artifactID     string
	shellParent    navParentKey
	shellNode      string
	shellDir       string
	shellBranch    string
	closedSeq      uint64
}

type b1Tab struct {
	id             string
	kind           b1TabKind
	label          string
	closable       bool
	sessionID      string // bound sidebar anchor session ID; empty for child/local/collab/empty tabs
	ownerSessionID string // owning sidebar session ID; empty only for empty-worktree placeholder
	collabMemberID string // collaborator member ID for collab aux tabs
	localSeq       int
	filePath       string
	diffScope      threadpanel.ChangeScope
	diffSHA        string
	artifactID     string
	shellParent    navParentKey
	shellNode      string
	shellDir       string
	shellBranch    string

	// Per-tab retained component states (cleaned up on close and workbench Close).
	cliViewport bool
	cli         cliSessionState
	sessionView sessionViewState
	workspaceFile
	diffView     threadpanel.DiffViewState
	artifactView threadpanel.ArtifactViewState
}

func (t *b1Tab) close() {
	if t == nil {
		return
	}
	t.sessionView.close()
	t.workspaceFile.close()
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
	n := 0
	for _, e := range bk.recentlyClosed {
		if e.id != entry.id {
			bk.recentlyClosed[n] = e
			n++
		}
	}
	clear(bk.recentlyClosed[n:])
	bk.recentlyClosed = bk.recentlyClosed[:n]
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
			copy(bk.recentlyClosed[i:], bk.recentlyClosed[i+1:])
			bk.recentlyClosed[len(bk.recentlyClosed)-1] = b1ClosedTab{}
			bk.recentlyClosed = bk.recentlyClosed[:len(bk.recentlyClosed)-1]
			return e, true
		}
	}
	return b1ClosedTab{}, false
}

type b1TabsState struct {
	deck                    *ui.Signal[*workspaceDeck]
	sessions                map[string]*b1SessionBucket
	emptyTabs               map[string]*b1Tab
	viewActiveTab           map[string]string
	wtLastOwner             map[navParentKey]string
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
		b.wtLastOwner = make(map[navParentKey]string)
	}
}

func (b *b1TabsState) close() {
	if b == nil {
		return
	}
	// The shell can outlive the tabs. Unmount their content and overlays
	// even when there will be no further navigation changes.
	if b.deck != nil {
		b.deck.Set(nil)
		b.deck = nil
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
	if tab := s.findB1Tab(tabID); tab != nil && tab.fileView.ImageViewer.IsOpen() {
		tab.fileView.ImageViewer.Dismiss()
	}
}

func (s *State) dismissB1Transient() {
	if s == nil {
		return
	}
	s.closeB1ImageViewer(s.b1.lastRenderedActiveTabID)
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
			if child != nil && child.kind == b1TabShell && child.shellParent.worktreeID != "" {
				s.adjustWorktreeActiveShells(child.shellParent, -1)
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
func (s *State) retireB1Worktree(key navParentKey, removedSessionIDs []string) {
	if s == nil {
		return
	}
	if key.worktreeID != "" {
		viewKey := key.worktreeViewKey()
		if empty := s.b1.emptyTabs[viewKey]; empty != nil {
			empty.close()
			delete(s.b1.emptyTabs, viewKey)
		}
		delete(s.b1.viewActiveTab, viewKey)
		delete(s.b1.wtLastOwner, key)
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
		id := sess.ID
		view := &bk.anchor.sessionView
		view.progress = func() { s.publishSessionProgress(id, view) }
	} else {
		bk.anchor.label = title
		bk.anchor.closable = false
		bk.anchor.sessionID = sess.ID
		bk.anchor.ownerSessionID = sess.ID
	}
	return bk
}

func (s *State) ensureEmptyB1Tab(ctx b1ViewContext) *b1Tab {
	s.b1.ensureInit()
	label := ctx.branch
	if label == "" {
		label = "Workspace"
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

func (s *State) isLiveSession(id string) bool { return s.liveSession(id) != nil }

func (s *State) liveSession(id string) *sidebar.WorkspaceSession {
	if s == nil || id == "" || s.nav.archived[id] {
		return nil
	}
	find := func(rows []sidebar.WorkspaceSession) *sidebar.WorkspaceSession {
		for i := range rows {
			if rows[i].ID == id && !rows[i].Exiting {
				return &rows[i]
			}
		}
		return nil
	}
	for i := range s.nav.projects {
		p := &s.nav.projects[i]
		for j := range p.Worktrees {
			if row := find(p.Worktrees[j].Sessions); row != nil {
				return row
			}
		}
		if row := find(p.Sessions); row != nil {
			return row
		}
	}
	return nil
}

// Find the selected item before taking a snapshot. A single-session view
// and a check for a stale action do not need a copy of every sibling.
func (s *State) activeB1Target() navEntry {
	d := &s.nav
	var fallback navEntry
	find := func(p *sidebar.WorkspaceProject, wt *sidebar.WorkspaceWorktree, rows []sidebar.WorkspaceSession) *sidebar.WorkspaceSession {
		for i := range rows {
			row := &rows[i]
			if row.ID != d.selectedID && fallback.session != nil {
				continue
			}
			if row.Exiting || d.archived[row.ID] {
				continue
			}
			if row.ID == d.selectedID {
				return row
			}
			fallback = navEntry{project: p, wt: wt, session: row}
		}
		return nil
	}
	for pi := range d.projects {
		p := &d.projects[pi]
		for wi := range p.Worktrees {
			wt := &p.Worktrees[wi]
			if d.selectedWorktree(p.ID, wt.ID) {
				return navEntry{project: p, wt: wt}
			}
			if row := find(p, wt, wt.Sessions); row != nil {
				return navEntry{project: p, wt: wt, session: row}
			}
		}
		if row := find(p, nil, p.Sessions); row != nil {
			return navEntry{project: p, session: row}
		}
	}
	return fallback
}

func (e navEntry) viewKey() string {
	if e.session != nil {
		return "session:" + e.session.ID
	}
	if e.wt != nil {
		return (navParentKey{e.project.ID, e.wt.ID}).worktreeViewKey()
	}
	return "session:default"
}

func (e navEntry) viewContext() b1ViewContext {
	ctx := b1ViewContext{key: e.viewKey()}
	if e.project == nil {
		return ctx
	}
	ctx.projectID, ctx.projectLabel = e.project.ID, e.project.Label
	if e.wt != nil {
		ctx.worktreeID, ctx.branch, ctx.node = e.wt.ID, e.wt.Branch, e.wt.Node
	}
	return ctx
}

// Only selecting a worktree projects all its live sessions. A session
// selected directly has its own tab strip, even in an independent worktree.
func (s *State) resolveActiveB1View() b1ViewContext {
	e := s.activeB1Target()
	ctx := e.viewContext()
	if e.session != nil {
		ctx.sessionID = e.session.ID
		ctx.sessions = []sidebar.WorkspaceSession{*e.session}
	} else if e.wt != nil {
		ctx.isWorktree = true
		ctx.sessions = liveWorktreeSessions(e.wt.Sessions, s.nav.archived)
	}
	return ctx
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
//     wtLastOwner[checkout] (if live in wt) -> first live session in wt -> "".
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
	if last := s.b1.wtLastOwner[ctx.parentKey()]; hasLiveSessionID(ctx.sessions, last) {
		return last
	}
	return ctx.sessions[0].ID
}

func (s *State) relabelTab(
	locale string,
	ctx b1ViewContext,
	ownerID string,
	kind b1TabKind,
	localSeq int,
	shellBranch, artifactID, collabMemberID, fallback string,
) string {
	switch {
	case (kind == b1TabNew || kind == b1TabSession) && localSeq > 0:
		return fmt.Sprintf(wbText(locale, "新标签 %d", "New tab %d"), localSeq)
	case kind == b1TabShell:
		return formatB1ShellTabLabel(shellBranch, localSeq)
	case kind == b1TabArtifact:
		if art, ok := s.panels().findArtifact(locale, artifactID); ok && art.Title != "" {
			return art.Title
		}
	case collabMemberID != "":
		for _, m := range s.collaborationDataForOwner(locale, ctx, ownerID).Members {
			if m.ID == collabMemberID && m.Title != "" {
				return m.Title
			}
		}
	}
	return fallback
}

func (s *State) relabelTabs(locale string, ctx b1ViewContext) {
	for _, bk := range s.b1.sessions {
		if bk == nil {
			continue
		}
		for _, tab := range bk.children {
			tab.label = s.relabelTab(locale, ctx, bk.sessionID, tab.kind, tab.localSeq, tab.shellBranch, tab.artifactID, tab.collabMemberID, tab.label)
		}
		for i := range bk.recentlyClosed {
			rec := &bk.recentlyClosed[i]
			rec.label = s.relabelTab(locale, ctx, bk.sessionID, rec.kind, rec.localSeq, rec.shellBranch, rec.artifactID, rec.collabMemberID, rec.label)
		}
	}
}

func (s *State) syncB1View(locale string) ([]*b1Tab, b1ViewContext, string) {
	s.b1.ensureInit()
	ctx := s.resolveActiveB1View()
	s.selectPanels(ctx)

	if s.b1.activeViewKey != "" && s.b1.activeViewKey != ctx.key {
		s.closeB1ImageViewer(s.b1.viewActiveTab[s.b1.activeViewKey])
	}
	if s.b1.lastRenderedViewKey != "" && s.b1.lastRenderedViewKey != ctx.key && s.b1.lastRenderedActiveTabID != "" {
		s.closeB1ImageViewer(s.b1.lastRenderedActiveTabID)
	}

	if s.b1.lastLocale != "" && s.b1.lastLocale != locale {
		s.relabelTabs(locale, ctx)
	}

	var projected []*b1Tab
	for _, sess := range ctx.sessions {
		bk := s.ensureSessionBucket(sess)
		projected = append(projected, bk.anchor)
		projected = append(projected, bk.children...)
	}

	if len(projected) == 0 {
		projected = []*b1Tab{s.ensureEmptyB1Tab(ctx)}
	} else if empty := s.b1.emptyTabs[ctx.key]; empty != nil {
		empty.close()
		delete(s.b1.emptyTabs, ctx.key)
	}

	navChanged := s.nav.selectedID != s.b1.lastNavSelectedID || s.nav.selectGen != s.b1.lastNavSelectGen
	activeID := s.b1.viewActiveTab[ctx.key]

	if !ctx.isWorktree {
		if ctx.worktreeID != "" && ctx.sessionID != "" && hasLiveSessionID(ctx.sessions, ctx.sessionID) {
			s.b1.wtLastOwner[ctx.parentKey()] = ctx.sessionID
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
			if last := s.b1.wtLastOwner[ctx.parentKey()]; last != "" {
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
			if _, has := s.b1.wtLastOwner[ctx.parentKey()]; !has || !hasLiveSessionID(ctx.sessions, s.b1.wtLastOwner[ctx.parentKey()]) {
				s.b1.wtLastOwner[ctx.parentKey()] = activeTab.ownerSessionID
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
				s.b1.wtLastOwner[ctx.parentKey()] = ownerID
			}
			return bk, ctx, projected
		}
	}
	return nil, ctx, projected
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
		sort.Slice(merged, func(i, j int) bool {
			return merged[i].closedSeq > merged[j].closedSeq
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
	if !s.panels().openFile(filePath) {
		return
	}
	s.panels().requestFilesReveal()
}

func (s *State) onB1TabSelected(ctx b1ViewContext, projected []*b1Tab, nextID string) {
	tab, idx := findProjectedTab(projected, nextID)
	if idx < 0 || s.findB1Tab(nextID) != tab {
		return
	}
	s.setViewActiveTab(ctx.key, nextID)
	if ctx.isWorktree {
		// Never overwrite s.nav.selectedID inside a Worktree union view.
		if tab.ownerSessionID != "" && hasLiveSessionID(ctx.sessions, tab.ownerSessionID) {
			s.b1.wtLastOwner[ctx.parentKey()] = tab.ownerSessionID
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
