package workbench

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
)

func (d *navState) ensureWorktreeMeta(wt sidebar.WorkspaceWorktree) *worktreeMeta {
	if d.worktreeMeta == nil {
		d.worktreeMeta = make(map[string]*worktreeMeta)
	}
	if m := d.worktreeMeta[wt.ID]; m != nil {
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
	d.worktreeMeta[wt.ID] = m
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

func (d *navState) findWorktreeByID(wtID string) *sidebar.WorkspaceWorktree {
	for pi := range d.projects {
		for wi := range d.projects[pi].Worktrees {
			if d.projects[pi].Worktrees[wi].ID == wtID {
				return &d.projects[pi].Worktrees[wi]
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

func (d *navState) setWorktreeMeta(wtID string, meta *worktreeMeta) {
	if wtID == "" || meta == nil {
		return
	}
	if d.worktreeMeta == nil {
		d.worktreeMeta = make(map[string]*worktreeMeta)
	}
	d.worktreeMeta[wtID] = meta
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
		if d.selectedID == wt.ID {
			selInside = true
		}
		for _, sess := range wt.Sessions {
			removedSessions = append(removedSessions, sess.ID)
			if d.selectedID == sess.ID {
				selInside = true
			}
			d.disposeSessionState(sess.ID)
		}
		delete(d.worktreeMenus, wt.ID)
		delete(d.worktreeMeta, wt.ID)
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
		if !s.Exiting && (s.Status.Tone == status.SessionRunning || s.Status.Tone == status.SessionInterrupting) {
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
			if w.ID == d.selectedID {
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

func (d *navState) createSessionInActiveTarget(locale string) {
	d.clearCollapsedAndAttention()
	pID, wID := d.targetProjectAndWorktree()
	d.createSessionInTarget(locale, pID, wID)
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
						ID: sessID, Title: title, ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeAgent,
						Status: sidebar.SessionStatus{Tone: status.SessionRunning},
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
			ID: id, Title: title, ProviderIcon: icon, Runtime: status.RuntimeAgent,
			Status: sidebar.SessionStatus{Tone: status.SessionRunning},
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
		if s.Status.Tone == status.SessionHibernated {
			s.Status.Tone = status.SessionRunning
		} else {
			s.Status.Tone = status.SessionHibernated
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
	d.sessionMenus[id].Close()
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

func (d *navState) removeWorktreeByID(wtID string) (bool, []string) {
	for pi := range d.projects {
		p := &d.projects[pi]
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			if w.ID != wtID {
				continue
			}
			meta := d.ensureWorktreeMeta(*w)
			if w.Primary || meta.locked || meta.dirtyFiles > 0 || meta.unmergedCommits > 0 || worktreeRunningCount(*w) > 0 {
				return false, nil
			}
			selInside := d.selectedID == w.ID
			removedSessions := make([]string, 0, len(w.Sessions))
			for _, s := range w.Sessions {
				if d.selectedID == s.ID {
					selInside = true
				}
				removedSessions = append(removedSessions, s.ID)
				d.disposeSessionState(s.ID)
			}
			d.worktreeMenus[w.ID].Close()
			delete(d.worktreeMeta, w.ID)
			copy(p.Worktrees[wi:], p.Worktrees[wi+1:])
			p.Worktrees[len(p.Worktrees)-1] = sidebar.WorkspaceWorktree{}
			p.Worktrees = p.Worktrees[:len(p.Worktrees)-1]
			if selInside {
				d.selectFallback()
			}
			return true, removedSessions
		}
	}
	return false, nil
}

func (d *navState) selectFallback() {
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

func (d *navState) handleWorktreeAction(locale, projID, wtID string, action sidebar.WorktreeMenuActionID) (bool, []string) {
	orig := d.findWorktreeByID(wtID)
	if orig == nil {
		return false, nil
	}
	meta := d.ensureWorktreeMeta(*orig)
	switch action {
	case sidebar.WorktreeActionOpenWorkspace:
		d.selectID(orig.ID)
	case sidebar.WorktreeActionNewSession:
		d.createSessionInTarget(locale, projID, orig.ID)
	case sidebar.WorktreeActionCopyPath:
		if meta.path != "" {
			ui.Current().WriteClipboard(meta.path)
		}
	case sidebar.WorktreeActionCommit:
		meta.dirtyFiles = 0
		meta.ahead++
		meta.unmergedCommits++
	case sidebar.WorktreeActionMergeToBase:
		meta.unmergedCommits = 0
	case sidebar.WorktreeActionPublishBranch:
		meta.hasUpstream = true
		meta.ahead = 0
	case sidebar.WorktreeActionPush:
		meta.ahead = 0
	case sidebar.WorktreeActionSyncBase:
		meta.behind = 0
	case sidebar.WorktreeActionRemove:
		return d.removeWorktreeByID(orig.ID)
	}
	return false, nil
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
