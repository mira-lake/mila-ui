package workbench

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func (d *navState) ensureWorktreeMeta(projectID string, wt sidebar.WorkspaceWorktree) *worktreeMeta {
	key := navParentKey{projectID, wt.ID}
	if m := d.worktreeMeta[key]; m != nil {
		return m
	}
	node := wt.Node
	if node == "" {
		node = "node-west"
	}
	m := &worktreeMeta{
		baseRef:     "main",
		hasRemote:   true,
		hasUpstream: true,
		node:        node,
		path:        "~/worktrees/" + wt.Branch,
	}
	d.setWorktreeMeta(key, m)
	return m
}

func (d *navState) ensureSessionMeta(locale string, sess sidebar.WorkspaceSession, wt *sidebar.WorkspaceWorktree) *sessionMeta {
	if d.sessionMeta == nil {
		d.sessionMeta = make(map[string]*sessionMeta)
	}
	if m := d.sessionMeta[sess.ID]; m != nil {
		return m
	}
	node, branch := "node-west", "main"
	if wt != nil {
		if wt.Node != "" {
			node = wt.Node
		}
		if wt.Branch != "" {
			branch = wt.Branch
		}
	}
	m := &sessionMeta{
		program: "Agent",
		fields: []sidebar.SessionHoverField{
			{Label: wbText(locale, "节点", "Node"), Value: node},
			{Label: wbText(locale, "分支", "Branch"), Value: branch},
		},
	}
	d.sessionMeta[sess.ID] = m
	return m
}

func (d *navState) findWorktree(key navParentKey) *sidebar.WorkspaceWorktree {
	if p := d.findProjectByID(key.projectID); p != nil {
		for i := range p.Worktrees {
			if p.Worktrees[i].ID == key.worktreeID {
				return &p.Worktrees[i]
			}
		}
	}
	return nil
}

func (d *navState) findProjectByID(projID string) *sidebar.WorkspaceProject {
	for pi := range d.projects {
		if d.projects[pi].ID == projID {
			return &d.projects[pi]
		}
	}
	return nil
}

func (d *navState) setWorktreeMeta(key navParentKey, meta *worktreeMeta) {
	if key.worktreeID == "" || meta == nil {
		return
	}
	if d.worktreeMeta == nil {
		d.worktreeMeta = make(map[navParentKey]*worktreeMeta)
	}
	d.worktreeMeta[key] = meta
}

func (d *navState) setSessionMeta(sessID string, meta *sessionMeta) {
	if sessID == "" || meta == nil {
		return
	}
	if d.sessionMeta == nil {
		d.sessionMeta = make(map[string]*sessionMeta)
	}
	d.sessionMeta[sessID] = meta
}

func (d *navState) insertLaunchedSession(projectID, worktreeID string, sess sidebar.WorkspaceSession, selectCreated bool) bool {
	d.clearCollapsedAndAttention()
	p := d.findProjectByID(projectID)
	if p == nil {
		return false
	}
	p.Expanded = true
	if worktreeID != "" {
		wtIdx := -1
		for wi := range p.Worktrees {
			if p.Worktrees[wi].ID == worktreeID {
				wtIdx = wi
				break
			}
		}
		if wtIdx < 0 {
			return false
		}
		p.Worktrees[wtIdx].Expanded = true
		p.Worktrees[wtIdx].Sessions = append([]sidebar.WorkspaceSession{sess}, p.Worktrees[wtIdx].Sessions...)
	} else {
		p.Sessions = append([]sidebar.WorkspaceSession{sess}, p.Sessions...)
	}
	if selectCreated {
		d.selectID(sess.ID)
	}
	d.reveal(sess.ID)
	return true
}

func (d *navState) removeProjectByID(projectID string) ([]string, []string) {
	idx := -1
	for pi := range d.projects {
		if d.projects[pi].ID == projectID {
			idx = pi
			break
		}
	}
	if idx < 0 {
		return nil, nil
	}
	p := d.projects[idx]
	selInside := false
	var removedWTs []string
	var removedSessions []string
	for _, wt := range p.Worktrees {
		removedWTs = append(removedWTs, wt.ID)
		if d.selectedWorktree(p.ID, wt.ID) {
			selInside = true
		}
		for _, sess := range wt.Sessions {
			removedSessions = append(removedSessions, sess.ID)
			if d.selectedID == sess.ID {
				selInside = true
			}
			d.disposeSessionState(sess.ID)
		}
		delete(d.worktreeMenus, navParentKey{p.ID, wt.ID})
		delete(d.worktreeMeta, navParentKey{p.ID, wt.ID})
	}
	for _, sess := range p.Sessions {
		removedSessions = append(removedSessions, sess.ID)
		if d.selectedID == sess.ID {
			selInside = true
		}
		d.disposeSessionState(sess.ID)
	}
	copy(d.projects[idx:], d.projects[idx+1:])
	d.projects[len(d.projects)-1] = sidebar.WorkspaceProject{}
	d.projects = d.projects[:len(d.projects)-1]
	if selInside {
		d.selectFallback()
	}
	return removedWTs, removedSessions
}

func worktreeRunningCount(wt sidebar.WorkspaceWorktree) int {
	n := 0
	for _, s := range wt.Sessions {
		if !s.Exiting && (s.Status.Tone == session.Running || s.Status.Tone == session.Interrupting) {
			n++
		}
	}
	return n
}

func (d *navState) targetProjectAndWorktree() (projectID, worktreeID string) {
	for pi := range d.projects {
		p := &d.projects[pi]
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			if d.selectedWorktree(p.ID, w.ID) {
				return p.ID, w.ID
			}
			for si := range w.Sessions {
				if w.Sessions[si].ID == d.selectedID {
					return p.ID, w.ID
				}
			}
		}
		for si := range p.Sessions {
			if p.Sessions[si].ID == d.selectedID {
				return p.ID, ""
			}
		}
	}
	if len(d.projects) > 0 {
		p := &d.projects[0]
		if len(p.Worktrees) > 0 {
			return p.ID, p.Worktrees[0].ID
		}
		return p.ID, ""
	}
	return "", ""
}

func (d *navState) createBot() {
	d.botsCollapsed = false
	d.bots = append(d.bots, fmt.Sprintf("Bot %d", len(d.bots)+1))
}

func (d *navState) clearCollapsedAndAttention() {
	if !d.prefs.SectionCollapsed && !d.prefs.AttentionOnly {
		return
	}
	d.prefs.SectionCollapsed = false
	d.prefs.AttentionOnly = false
	d.notifyPrefsChange()
}

func (d *navState) createProject(locale string) {
	d.clearCollapsedAndAttention()
	d.nextSeq++
	seq := d.nextSeq
	projID := fmt.Sprintf("wb-gen-p-%d", seq)
	wtID := fmt.Sprintf("wb-gen-wt-%d", seq)
	sessID := fmt.Sprintf("wb-gen-ps-%d", seq)
	label := fmt.Sprintf("workspace-%02d", seq)
	title := fmt.Sprintf("%s #%d", wbText(locale, "新会话", "New session"), seq)
	d.projects = append(d.projects, sidebar.WorkspaceProject{
		ID: projID, Label: label, Expanded: true,
		Worktrees: []sidebar.WorkspaceWorktree{
			{
				ID: wtID, Branch: "main", Node: "node-west", Primary: true, Expanded: true,
				Sessions: []sidebar.WorkspaceSession{
					{
						ID: sessID, Title: title, ProviderIcon: brands.OpenAI(), Runtime: session.RuntimeAgent,
						Status: sidebar.SessionStatus{Tone: session.Running},
					},
				},
			},
		},
	})
	d.selectID(sessID)
	d.reveal(sessID)
}

func (d *navState) createSessionInTarget(locale, projectID, worktreeID string) {
	d.createSessionInWorktree(locale, projectID, worktreeID, true)
}

func (d *navState) createSessionInWorktree(locale, projectID, worktreeID string, selectCreated bool) string {
	d.clearCollapsedAndAttention()
	for pi := range d.projects {
		p := &d.projects[pi]
		if projectID != "" && p.ID != projectID {
			continue
		}
		wtIdx := -1
		if len(p.Worktrees) > 0 {
			if worktreeID == "" {
				wtIdx = 0
			} else {
				for wi := range p.Worktrees {
					if p.Worktrees[wi].ID == worktreeID {
						wtIdx = wi
						break
					}
				}
				if wtIdx < 0 {
					return ""
				}
			}
		} else if worktreeID != "" {
			return ""
		}

		d.nextSeq++
		seq := d.nextSeq
		id := fmt.Sprintf("wb-gen-s-%d", seq)
		title := fmt.Sprintf("%s #%d", wbText(locale, "新会话", "New session"), seq)
		icon := brands.OpenAI()
		if seq%3 == 2 {
			icon = brands.Claude()
		} else if seq%3 == 0 {
			icon = brands.Gemini()
		}
		sess := sidebar.WorkspaceSession{
			ID: id, Title: title, ProviderIcon: icon, Runtime: session.RuntimeAgent,
			Status: sidebar.SessionStatus{Tone: session.Running},
		}
		p.Expanded = true
		if wtIdx >= 0 {
			p.Worktrees[wtIdx].Expanded = true
			p.Worktrees[wtIdx].Sessions = append([]sidebar.WorkspaceSession{sess}, p.Worktrees[wtIdx].Sessions...)
		} else {
			p.Sessions = append([]sidebar.WorkspaceSession{sess}, p.Sessions...)
		}
		if selectCreated {
			d.selectID(id)
		}
		d.reveal(id)
		return id
	}
	return ""
}

func expandNavParent(expanded, open *bool) {
	*expanded = true
	if open != nil {
		*open = true
	}
}

func (d *navState) expandAllWorktrees() {
	if d.prefs.SectionCollapsed {
		d.prefs.SectionCollapsed = false
		d.notifyPrefsChange()
	}
	for pi := range d.projects {
		p := &d.projects[pi]
		expandNavParent(&p.Expanded, p.Open)
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			expandNavParent(&w.Expanded, w.Open)
		}
	}
	d.filter.ExpandAllOverrides()
}

func (d *navState) markSessionRead(sessionID string) {
	for pi := range d.projects {
		p := &d.projects[pi]
		for si := range p.Sessions {
			if p.Sessions[si].ID == sessionID {
				p.Sessions[si].Status.Unread = false
				return
			}
		}
		for wi := range p.Worktrees {
			for si := range p.Worktrees[wi].Sessions {
				if p.Worktrees[wi].Sessions[si].ID == sessionID {
					p.Worktrees[wi].Sessions[si].Status.Unread = false
					return
				}
			}
		}
	}
}

func (d *navState) markAllSessionsRead() {
	for pi := range d.projects {
		for si := range d.projects[pi].Sessions {
			d.projects[pi].Sessions[si].Status.Unread = false
		}
		for wi := range d.projects[pi].Worktrees {
			for si := range d.projects[pi].Worktrees[wi].Sessions {
				d.projects[pi].Worktrees[wi].Sessions[si].Status.Unread = false
			}
		}
	}
}

func (d *navState) toggleHibernateByID(id string) {
	flip := func(s *sidebar.WorkspaceSession) {
		if s.Status.Tone == session.Hibernated {
			s.Status.Tone = session.Running
		} else {
			s.Status.Tone = session.Hibernated
			s.Status.QueuePaused = false
		}
	}
	for pi := range d.projects {
		p := &d.projects[pi]
		for si := range p.Sessions {
			if p.Sessions[si].ID == id {
				flip(&p.Sessions[si])
				return
			}
		}
		for wi := range p.Worktrees {
			for si := range p.Worktrees[wi].Sessions {
				if p.Worktrees[wi].Sessions[si].ID == id {
					flip(&p.Worktrees[wi].Sessions[si])
					return
				}
			}
		}
	}
}

func (d *navState) disposeSessionState(id string) {
	// An archive and restore can share a turn. Invalidate the old ticket
	// and menu immediately, but let the keyed row own their lifetime.
	d.archives[id].Reset()
	d.sessionMenus[id].Dismiss()
	delete(d.archived, id)
	delete(d.sessionMeta, id)
}

func (d *navState) removeSessionByID(id string) {
	dropFrom := func(dst *[]sidebar.WorkspaceSession) bool {
		list := *dst
		for idx, s := range list {
			if s.ID == id {
				d.disposeSessionState(id)
				copy(list[idx:], list[idx+1:])
				list[len(list)-1] = sidebar.WorkspaceSession{}
				*dst = list[:len(list)-1]
				if d.selectedID == id {
					d.selectFallback()
				}
				return true
			}
		}
		return false
	}
	for pi := range d.projects {
		p := &d.projects[pi]
		if dropFrom(&p.Sessions) {
			return
		}
		for wi := range p.Worktrees {
			if dropFrom(&p.Worktrees[wi].Sessions) {
				return
			}
		}
	}
}

// A clean Git status can still hide edits in a retained tab, an inspector
// draft or a stash. Check on menu open and again after hold confirmation.
func (s *State) worktreeRemovalBlock(key navParentKey) string {
	p := s.checkouts[key]
	if p != nil {
		p.gitRev.Get()
		for _, path := range p.filePaths() {
			if reason := p.draftBlockReason(s.nav.locale, path); reason != "" {
				return reason
			}
		}
	}
	if m := s.nav.worktreeMeta[key]; m != nil && len(m.stashes) != 0 {
		return wbText(s.nav.locale, "请先恢复收起的改动", "Restore stashed changes first")
	}
	return ""
}

func (s *State) removeWorktree(key navParentKey) {
	d := &s.nav
	project := d.findProjectByID(key.projectID)
	if project == nil || project.Disabled {
		return
	}
	i := slices.IndexFunc(project.Worktrees, func(w sidebar.WorkspaceWorktree) bool { return w.ID == key.worktreeID })
	if i < 0 {
		return
	}
	w := project.Worktrees[i]
	meta := d.ensureWorktreeMeta(project.ID, w)
	if w.Disabled || w.Primary || meta.locked || len(meta.changes) > 0 || meta.unmergedCommits > 0 ||
		worktreeRunningCount(w) > 0 || s.worktreeRemovalBlock(key) != "" {
		return
	}
	selected := d.selectedWorktree(project.ID, w.ID)
	for _, sess := range w.Sessions {
		selected = selected || d.selectedID == sess.ID
		d.disposeSessionState(sess.ID)
		s.retireB1Session(sess.ID)
	}
	s.retireWorktree(key)
	project.Worktrees = slices.Delete(project.Worktrees, i, i+1)
	if selected {
		d.selectFallback()
	}
	s.syncRemovedWorktree(key.projectID, key.worktreeID)
}

func (d *navState) selectFallback() {
	d.selectedProject = ""
	for pi := range d.projects {
		p := &d.projects[pi]
		for wi := range p.Worktrees {
			for si := range p.Worktrees[wi].Sessions {
				s := p.Worktrees[wi].Sessions[si]
				if !d.archived[s.ID] && !s.Exiting {
					d.selectedID = s.ID
					return
				}
			}
		}
		for si := range p.Sessions {
			s := p.Sessions[si]
			if !d.archived[s.ID] && !s.Exiting {
				d.selectedID = s.ID
				return
			}
		}
	}
	d.selectedID = ""
}

func (m *worktreeMeta) pushBranch() {
	if m.hasRemote {
		m.hasUpstream = true
		m.ahead = 0
	}
}

func (s *State) handleWorktreeAction(key navParentKey, action sidebar.WorktreeMenuActionID) {
	if s.closed {
		return
	}
	if action == sidebar.WorktreeActionRemove {
		s.removeWorktree(key)
		return
	}
	d := &s.nav
	wt := d.findWorktree(key)
	if wt == nil || wt.Disabled {
		return
	}
	meta := d.ensureWorktreeMeta(key.projectID, *wt)
	switch action {
	case sidebar.WorktreeActionOpenWorkspace:
		d.selectWorktree(key)
		s.showNavSelection()
	case sidebar.WorktreeActionNewSession:
		s.openNewSession(d.locale, key.projectID, key.worktreeID)
		return
	case sidebar.WorktreeActionCommit:
		s.commitWorktree(d.locale, key)
		return
	case sidebar.WorktreeActionCopyPath:
		if meta.path != "" {
			ui.Current().WriteClipboard(meta.path)
		}
		return
	case sidebar.WorktreeActionMergeToBase:
		meta.unmergedCommits = 0
	case sidebar.WorktreeActionPublishBranch, sidebar.WorktreeActionPush:
		meta.pushBranch()
	case sidebar.WorktreeActionSyncBase:
		meta.behind = 0
	default:
		return
	}
	if p := s.checkouts[key]; p != nil && action != sidebar.WorktreeActionOpenWorkspace {
		p.gitChanged()
	}
	s.workspaceChanged()
}

func (d *navState) handleSessionAction(locale, projID, wtID string, sess sidebar.WorkspaceSession, action sidebar.SessionMenuActionID) bool {
	switch action {
	case sidebar.SessionActionOpen:
		d.selectID(sess.ID)
		d.markSessionRead(sess.ID)
	case sidebar.SessionActionFork:
		if d.prefs.AttentionOnly {
			d.prefs.AttentionOnly = false
			d.notifyPrefsChange()
		}
		d.createSessionInTarget(locale, projID, wtID)
	case sidebar.SessionActionHibernate:
		d.toggleHibernateByID(sess.ID)
	case sidebar.SessionActionMarkRead:
		d.markSessionRead(sess.ID)
	case sidebar.SessionActionArchive:
		d.archiveSessionByID(locale, sess.ID)
	case sidebar.SessionActionDelete:
		d.removeSessionByID(sess.ID)
		return true
	}
	return false
}

func (d *navState) setHiddenProjects(records []projectRecord) {
	hiddenCount := 0
	for _, r := range records {
		if r.Hidden && r.ID != "" {
			hiddenCount++
		}
	}
	if hiddenCount == 0 {
		if len(d.hiddenProjects) > 0 {
			d.hiddenProjects = nil
		}
		return
	}
	if len(d.hiddenProjects) == hiddenCount {
		same := true
		for _, r := range records {
			if r.Hidden && r.ID != "" && !d.hiddenProjects[r.ID] {
				same = false
				break
			}
		}
		if same {
			return
		}
	}
	hidden := make(map[string]bool, hiddenCount)
	for _, r := range records {
		if r.Hidden && r.ID != "" {
			hidden[r.ID] = true
		}
	}
	d.hiddenProjects = hidden
}

func (d *navState) visibleProjects() []sidebar.WorkspaceProject {
	if len(d.hiddenProjects) == 0 {
		return d.projects
	}
	out := make([]sidebar.WorkspaceProject, 0, len(d.projects))
	for pi := range d.projects {
		origP := &d.projects[pi]
		if d.hiddenProjects[origP.ID] {
			continue
		}
		proj := *origP
		if proj.Open == nil {
			proj.Open = &origP.Expanded
		}
		if len(origP.Worktrees) > 0 {
			proj.Worktrees = make([]sidebar.WorkspaceWorktree, len(origP.Worktrees))
			for wi := range origP.Worktrees {
				origW := &origP.Worktrees[wi]
				wt := *origW
				if wt.Open == nil {
					wt.Open = &origW.Expanded
				}
				proj.Worktrees[wi] = wt
			}
		}
		out = append(out, proj)
	}
	return out
}

func (d *navState) reorderVisibleProject(displayed []sidebar.WorkspaceProject, projectID string, toIndex int) {
	if len(d.hiddenProjects) == 0 {
		d.reorderProject(projectID, toIndex)
		return
	}
	if projectID == "" || toIndex < 0 || toIndex >= len(displayed) {
		return
	}
	targetID := displayed[toIndex].ID
	if targetID == "" || targetID == projectID {
		return
	}
	fromIdx, toIdx := -1, -1
	for i := range d.projects {
		if d.projects[i].ID == projectID {
			fromIdx = i
		}
		if d.projects[i].ID == targetID {
			toIdx = i
		}
	}
	if fromIdx >= 0 && toIdx >= 0 {
		d.projects = reorderlist.MoveSlice(d.projects, fromIdx, toIdx)
	}
}

func (d *navState) reorderProject(projectID string, toIndex int) {
	if projectID == "" {
		return
	}
	for i := range d.projects {
		if d.projects[i].ID == projectID {
			d.projects = reorderlist.MoveSlice(d.projects, i, toIndex)
			return
		}
	}
}

func (d *navState) reorderWorktree(projectID, worktreeID string, toIndex int) {
	if projectID == "" || worktreeID == "" {
		return
	}
	for pi := range d.projects {
		if d.projects[pi].ID != projectID {
			continue
		}
		for wi := range d.projects[pi].Worktrees {
			if d.projects[pi].Worktrees[wi].ID == worktreeID {
				d.projects[pi].Worktrees = reorderlist.MoveSlice(d.projects[pi].Worktrees, wi, toIndex)
				return
			}
		}
		return
	}
}

func reorderSessionsByDisplayedOrder(auth, displayed []sidebar.WorkspaceSession) {
	if len(auth) <= 1 || len(displayed) == 0 {
		return
	}
	if len(auth) == len(displayed) {
		same := true
		for i := range auth {
			if auth[i].ID != displayed[i].ID {
				same = false
				break
			}
		}
		if same {
			return
		}
	}
	byID := make(map[string]int, len(auth))
	for i := range auth {
		if _, exists := byID[auth[i].ID]; !exists {
			byID[auth[i].ID] = i
		}
	}
	used := make([]bool, len(auth))
	reordered := make([]sidebar.WorkspaceSession, 0, len(auth))
	for _, ds := range displayed {
		if idx, ok := byID[ds.ID]; ok && !used[idx] {
			reordered = append(reordered, auth[idx])
			used[idx] = true
		}
	}
	for i := range auth {
		if !used[i] {
			reordered = append(reordered, auth[i])
		}
	}
	copy(auth, reordered)
}

// syncDisplayedSessionOrder materializes the session order currently rendered
// by FilterProjects back into authoritative d.projects by matching project,
// worktree, and session IDs in place so project, worktree, and disclosure
// identities stay intact.
func (d *navState) syncDisplayedSessionOrder(displayed []sidebar.WorkspaceProject) {
	for di := range displayed {
		dp := &displayed[di]
		var ap *sidebar.WorkspaceProject
		for pi := range d.projects {
			if d.projects[pi].ID == dp.ID {
				ap = &d.projects[pi]
				break
			}
		}
		if ap == nil {
			continue
		}
		if len(ap.Worktrees) > 0 {
			for dwi := range dp.Worktrees {
				dw := &dp.Worktrees[dwi]
				for wi := range ap.Worktrees {
					if ap.Worktrees[wi].ID == dw.ID {
						reorderSessionsByDisplayedOrder(ap.Worktrees[wi].Sessions, dw.Sessions)
						break
					}
				}
			}
			continue
		}
		reorderSessionsByDisplayedOrder(ap.Sessions, dp.Sessions)
	}
}

func (d *navState) reorderSessionFromView(displayed []sidebar.WorkspaceProject, projectID, worktreeID, sessionID string, toIndex int) {
	if d.prefs.SwitchToManualSort() {
		d.syncDisplayedSessionOrder(displayed)
		d.notifyPrefsChange()
	}
	d.reorderSession(projectID, worktreeID, sessionID, toIndex)
}

func (d *navState) reorderSession(projectID, worktreeID, sessionID string, toIndex int) {
	if projectID == "" || sessionID == "" {
		return
	}
	for pi := range d.projects {
		if d.projects[pi].ID != projectID {
			continue
		}
		if worktreeID != "" {
			for wi := range d.projects[pi].Worktrees {
				if d.projects[pi].Worktrees[wi].ID != worktreeID {
					continue
				}
				for si := range d.projects[pi].Worktrees[wi].Sessions {
					if d.projects[pi].Worktrees[wi].Sessions[si].ID == sessionID {
						d.projects[pi].Worktrees[wi].Sessions = reorderlist.MoveSlice(d.projects[pi].Worktrees[wi].Sessions, si, toIndex)
						return
					}
				}
				return
			}
			return
		}
		for si := range d.projects[pi].Sessions {
			if d.projects[pi].Sessions[si].ID == sessionID {
				d.projects[pi].Sessions = reorderlist.MoveSlice(d.projects[pi].Sessions, si, toIndex)
				return
			}
		}
		return
	}
}
