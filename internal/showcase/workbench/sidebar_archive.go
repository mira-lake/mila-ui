package workbench

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

func initialArchivedRecords(locale string) []archivedSessionRecord {
	makeRec := func(id, zhTitle, enTitle, projID, projZh, projEn, wtID, branch, node, zhTime, enTime string, order int64, icon *ui.SVG, rt status.SessionRuntimeKind) archivedSessionRecord {
		title := wbText(locale, zhTitle, enTitle)
		projLabel := wbText(locale, projZh, projEn)
		return archivedSessionRecord{
			entry: sidebar.ArchivedSession{
				ID:              id,
				Title:           title,
				ProjectID:       projID,
				ProjectLabel:    projLabel,
				WorktreeID:      wtID,
				Worktree:        branch,
				Node:            node,
				ProviderIcon:    icon,
				ArchivedAtLabel: wbText(locale, zhTime, enTime),
				ArchivedAtOrder: order,
			},
			session: sidebar.WorkspaceSession{
				ID:           id,
				Title:        title,
				Runtime:      rt,
				ProviderIcon: icon,
				Status:       sidebar.SessionStatus{Tone: status.SessionIdle},
			},
			zhTitle: zhTitle,
			enTitle: enTitle,
			zhTime:  zhTime,
			enTime:  enTime,
		}
	}
	return []archivedSessionRecord{
		makeRec("wb-arch-palette-focus", "命令面板焦点回退排查", "Command palette focus return check", "wb-proj-ui", "studio-app", "studio-app", "wb-wt-ui-main", "main", "node-west", "2h", "2h", 40, brands.OpenAI(), status.RuntimeAgent),
		makeRec("wb-arch-split-drag", "分栏最小宽度钳制验证", "Split pane min-width clamp verification", "wb-proj-ui", "studio-app", "studio-app", "wb-wt-ui-nav", "feat/nav-bar", "workstation-a", "昨天", "Yesterday", 30, brands.Claude(), status.RuntimeAgent),
		makeRec("wb-arch-stream-eof", "流式 SSE 断线重试日志", "Streaming SSE reconnect logs", "wb-proj-code", "docs-site", "docs-site", "wb-wt-code-main", "main", "node-west", "3d", "3d", 20, brands.Gemini(), status.RuntimeCLI),
		makeRec("wb-arch-release-draft", "首版桌面壳层交互备忘", "Desktop shell layout draft notes", "wb-proj-notes", "日常笔记", "Notes", "", "", "", "1w", "1w", 10, brands.OpenAI(), status.RuntimeAgent),
	}
}

func (d *navState) archivedEntries() []sidebar.ArchivedSession {
	if d.archivedCache != nil && d.archivedCacheV == d.archivedVersion {
		return d.archivedCache
	}
	out := make([]sidebar.ArchivedSession, len(d.archivedRecords))
	for i := range d.archivedRecords {
		out[i] = d.archivedRecords[i].entry
	}
	d.archivedCache = out
	d.archivedCacheV = d.archivedVersion
	return out
}

func (d *navState) archivedCount() int {
	return len(d.archivedRecords)
}

func (d *navState) makeArchivedRecord(locale string, proj *sidebar.WorkspaceProject, wt *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession) archivedSessionRecord {
	d.archivedOrder++
	wtID, branch, node := "", "", ""
	if wt != nil {
		wtID = wt.ID
		branch = wt.Branch
		node = wt.Node
	}
	sess.Exiting = false
	sess.Status.Unread = false
	return archivedSessionRecord{
		entry: sidebar.ArchivedSession{
			ID:              sess.ID,
			Title:           sess.Title,
			ProjectID:       proj.ID,
			ProjectLabel:    proj.Label,
			WorktreeID:      wtID,
			Worktree:        branch,
			Node:            node,
			ProviderIcon:    sess.ProviderIcon,
			ArchivedAtLabel: wbText(locale, "刚刚", "Just now"),
			ArchivedAtOrder: d.archivedOrder,
		},
		session: sess,
		zhTime:  "刚刚",
		enTime:  "Just now",
	}
}

func (d *navState) recordArchivedSession(locale string, proj *sidebar.WorkspaceProject, wt *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession) {
	if sess.ID == "" {
		return
	}
	for _, rec := range d.archivedRecords {
		if rec.entry.ID == sess.ID {
			return
		}
	}
	rec := d.makeArchivedRecord(locale, proj, wt, sess)
	next := make([]archivedSessionRecord, 1+len(d.archivedRecords))
	next[0] = rec
	copy(next[1:], d.archivedRecords)
	d.archivedRecords = next
	d.archivedVersion++
}

func (d *navState) archiveSessionByID(locale, sessID string) {
	for pi := range d.projects {
		p := &d.projects[pi]
		for si := range p.Sessions {
			if p.Sessions[si].ID == sessID {
				d.recordArchivedSession(locale, p, nil, p.Sessions[si])
				d.removeSessionByID(sessID)
				return
			}
		}
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			for si := range w.Sessions {
				if w.Sessions[si].ID == sessID {
					d.recordArchivedSession(locale, p, w, w.Sessions[si])
					d.removeSessionByID(sessID)
					return
				}
			}
		}
	}
}

type restoreParentKey struct {
	projectID  string
	worktreeID string
}

func prependWorkspaceSessions(dst *[]sidebar.WorkspaceSession, batch []sidebar.WorkspaceSession) {
	if len(batch) == 0 {
		return
	}
	next := make([]sidebar.WorkspaceSession, len(batch)+len(*dst))
	copy(next, batch)
	copy(next[len(batch):], *dst)
	*dst = next
}

func (d *navState) restoreArchivedSessions(ids []string) []string {
	if len(ids) == 0 {
		return nil
	}
	want := make(map[string]bool, len(ids))
	for _, id := range ids {
		want[id] = true
	}
	batches := make(map[restoreParentKey][]sidebar.WorkspaceSession)
	var restoredProjIDs []string
	seenProj := make(map[string]bool)
	lastRestored := ""
	kept := make([]archivedSessionRecord, 0, len(d.archivedRecords))
	for _, rec := range d.archivedRecords {
		if !want[rec.entry.ID] {
			kept = append(kept, rec)
			continue
		}
		key, sess := d.prepareRestoredSession(rec)
		batches[key] = append(batches[key], sess)
		if key.projectID != "" && !seenProj[key.projectID] {
			seenProj[key.projectID] = true
			restoredProjIDs = append(restoredProjIDs, key.projectID)
		}
		lastRestored = rec.entry.ID
	}
	if len(batches) == 0 {
		return nil
	}
	reverseSessions := func(s []sidebar.WorkspaceSession) {
		for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
			s[i], s[j] = s[j], s[i]
		}
	}
	for pi := range d.projects {
		p := &d.projects[pi]
		if batch := batches[restoreParentKey{projectID: p.ID}]; len(batch) > 0 {
			reverseSessions(batch)
			prependWorkspaceSessions(&p.Sessions, batch)
		}
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			if batch := batches[restoreParentKey{projectID: p.ID, worktreeID: w.ID}]; len(batch) > 0 {
				reverseSessions(batch)
				prependWorkspaceSessions(&w.Sessions, batch)
			}
		}
	}
	d.archivedRecords = kept
	d.archivedVersion++
	if lastRestored != "" {
		d.reveal(lastRestored)
	}
	return restoredProjIDs
}

func (d *navState) prepareRestoredSession(rec archivedSessionRecord) (restoreParentKey, sidebar.WorkspaceSession) {
	sess := rec.session
	sess.Exiting = false
	if sess.ID == "" {
		sess.ID = rec.entry.ID
	}
	if sess.Title == "" {
		sess.Title = rec.entry.Title
	}
	if sess.ProviderIcon == nil {
		sess.ProviderIcon = rec.entry.ProviderIcon
	}

	// Find or recreate owning project.
	var targetProj *sidebar.WorkspaceProject
	for pi := range d.projects {
		if d.projects[pi].ID == rec.entry.ProjectID {
			targetProj = &d.projects[pi]
			break
		}
	}
	if targetProj == nil {
		pid := rec.entry.ProjectID
		if pid == "" {
			pid = "wb-proj-restored"
		}
		plabel := rec.entry.ProjectLabel
		if plabel == "" {
			plabel = pid
		}
		d.projects = append(d.projects, sidebar.WorkspaceProject{
			ID:       pid,
			Label:    plabel,
			Expanded: true,
		})
		targetProj = &d.projects[len(d.projects)-1]
	}
	targetProj.Expanded = true

	if rec.entry.WorktreeID == "" && rec.entry.Worktree == "" {
		return restoreParentKey{projectID: targetProj.ID}, sess
	}

	var targetWT *sidebar.WorkspaceWorktree
	for wi := range targetProj.Worktrees {
		w := &targetProj.Worktrees[wi]
		if rec.entry.WorktreeID != "" {
			if w.ID == rec.entry.WorktreeID {
				targetWT = w
				break
			}
		} else if rec.entry.Worktree != "" && w.Branch == rec.entry.Worktree {
			targetWT = w
			break
		}
	}
	if targetWT == nil {
		wtID := rec.entry.WorktreeID
		if wtID == "" {
			wtID = targetProj.ID + "-wt-" + rec.entry.Worktree
		}
		branch := rec.entry.Worktree
		if branch == "" {
			branch = "main"
		}
		targetProj.Worktrees = append(targetProj.Worktrees, sidebar.WorkspaceWorktree{
			ID:       wtID,
			Branch:   branch,
			Node:     rec.entry.Node,
			Expanded: true,
		})
		targetWT = &targetProj.Worktrees[len(targetProj.Worktrees)-1]
	}
	targetWT.Expanded = true
	return restoreParentKey{projectID: targetProj.ID, worktreeID: targetWT.ID}, sess
}

func (d *navState) deleteArchivedSessions(ids []string) {
	if len(ids) == 0 {
		return
	}
	drop := make(map[string]bool, len(ids))
	for _, id := range ids {
		drop[id] = true
	}
	n := 0
	for _, rec := range d.archivedRecords {
		if !drop[rec.entry.ID] {
			d.archivedRecords[n] = rec
			n++
		}
	}
	if n != len(d.archivedRecords) {
		clear(d.archivedRecords[n:])
		d.archivedRecords = d.archivedRecords[:n]
		d.archivedVersion++
	}
}

func (d *navState) pruneSettledArchives(locale string) {
	if len(d.archived) == 0 {
		return
	}
	isSettled := func(s sidebar.WorkspaceSession) bool {
		if !d.archived[s.ID] {
			return false
		}
		st := d.archives[s.ID]
		return st == nil || ui.Untrack(func() bool { return st.Phase() != undobutton.Succeeded || st.Settled() })
	}
	var existing map[string]bool
	var added []archivedSessionRecord
	collect := func(p *sidebar.WorkspaceProject, wt *sidebar.WorkspaceWorktree, s sidebar.WorkspaceSession) {
		if s.ID == "" {
			return
		}
		if existing == nil {
			existing = make(map[string]bool, len(d.archivedRecords))
			for _, rec := range d.archivedRecords {
				existing[rec.entry.ID] = true
			}
		}
		if existing[s.ID] {
			return
		}
		existing[s.ID] = true
		added = append(added, d.makeArchivedRecord(locale, p, wt, s))
	}

	prunedSelected := false
	pruneSessions := func(dst *[]sidebar.WorkspaceSession, p *sidebar.WorkspaceProject, w *sidebar.WorkspaceWorktree) {
		list := *dst
		n := 0
		for _, s := range list {
			if isSettled(s) {
				if d.selectedID == s.ID {
					prunedSelected = true
				}
				collect(p, w, s)
				d.disposeSessionState(s.ID)
				continue
			}
			s.Exiting = d.archived[s.ID]
			list[n] = s
			n++
		}
		clear(list[n:])
		*dst = list[:n]
	}
	for pi := range d.projects {
		p := &d.projects[pi]
		pruneSessions(&p.Sessions, p, nil)
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			pruneSessions(&w.Sessions, p, w)
		}
	}
	if len(added) > 0 {
		for i, j := 0, len(added)-1; i < j; i, j = i+1, j-1 {
			added[i], added[j] = added[j], added[i]
		}
		next := make([]archivedSessionRecord, len(added)+len(d.archivedRecords))
		copy(next, added)
		copy(next[len(added):], d.archivedRecords)
		d.archivedRecords = next
		d.archivedVersion++
	}
	if prunedSelected {
		d.selectFallback()
	}
}
