package workbench

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
)

type worktreeMeta struct {
	baseRef         string
	ahead           int
	behind          int
	dirtyFiles      int
	unmergedCommits int
	hasRemote       bool
	hasUpstream     bool
	locked          bool
	node            string
	path            string
	activeShells    []string
	prURL           string
}

type sessionMeta struct {
	program       string
	familyWorkers int
	fields        []sidebar.SessionHoverField
	workers       []sidebar.SessionHoverWorker
}

type archivedSessionRecord struct {
	entry   sidebar.ArchivedSession
	session sidebar.WorkspaceSession
	zhTitle string
	enTitle string
	zhTime  string
	enTime  string
}

type navState struct {
	bots          []string
	botsCollapsed bool

	projects       []sidebar.WorkspaceProject
	hiddenProjects map[string]bool
	selectedID     string
	selectGen      uint64
	worktreeMeta   map[string]*worktreeMeta
	sessionMeta    map[string]*sessionMeta

	archivedRecords []archivedSessionRecord
	archivedCache   []sidebar.ArchivedSession
	archivedCacheV  uint64
	archivedVersion uint64
	archivedOrder   int64

	prefs sidebar.WorkspacePrefs

	filter sidebar.WorkspaceFilterState

	onPrefsChange    func(sidebar.WorkspacePrefs)
	onProjectToggle  func(projectID string, expanded bool)
	onWorktreeToggle func(projectID, worktreeID string, expanded bool)

	hoverScope    hovercard.Scope
	worktreeMenus map[string]*menu.ActionMenuState
	sessionMenus  map[string]*menu.ActionMenuState
	archives      map[string]*button.UndoButtonState
	archived      map[string]bool

	scroll      ui.ScrollState
	revealID    string
	revealSeq   uint64
	nextSeq     int
	locale      string
	initialized bool
}

func (d *navState) selectID(id string) {
	d.selectedID = id
	d.selectGen++
}

func (d *navState) applyPrefsChange(next sidebar.WorkspacePrefs) {
	d.prefs = next
	if d.onPrefsChange != nil {
		d.onPrefsChange(next.Clone())
	}
}

func (d *navState) notifyPrefsChange() {
	if d.onPrefsChange != nil {
		d.onPrefsChange(d.prefs.Clone())
	}
}

func (d *navState) handleProjectToggle(projectID string, expanded bool) {
	if d.onProjectToggle != nil {
		d.onProjectToggle(projectID, expanded)
	}
}

func (d *navState) handleWorktreeToggle(projectID, worktreeID string, expanded bool) {
	if d.onWorktreeToggle != nil {
		d.onWorktreeToggle(projectID, worktreeID, expanded)
	}
}

func (d *navState) init(locale string) {
	if !d.initialized {
		d.bots = []string{"Bot 1", "Bot 2", "Bot 3"}
		d.prefs = sidebar.WorkspacePrefs{}
		d.filter.Reset()
		d.worktreeMenus = make(map[string]*menu.ActionMenuState)
		d.sessionMenus = make(map[string]*menu.ActionMenuState)
		d.archives = make(map[string]*button.UndoButtonState)
		d.archived = make(map[string]bool)
		d.seedData(locale)
		d.locale = locale
		d.initialized = true
		return
	}
	if d.locale != locale {
		d.relabelBuiltins(locale)
		d.locale = locale
	}
}

func (d *navState) dismissTransient() {
	d.hoverScope.Close()
	d.filter.ViewMenuOpen = false
	for _, st := range d.worktreeMenus {
		if st != nil {
			st.Open = false
			st.ContextOpen = false
		}
	}
	for _, st := range d.sessionMenus {
		if st != nil {
			st.Open = false
			st.ContextOpen = false
		}
	}
}

func (d *navState) close() {
	d.hoverScope.Close()
	for _, st := range d.archives {
		if st != nil {
			st.Close()
		}
	}
	clear(d.archives)
	clear(d.archived)
	clear(d.worktreeMenus)
	clear(d.sessionMenus)
	clear(d.hiddenProjects)
	d.hiddenProjects = nil
	d.archivedRecords = nil
	d.archivedCache = nil
}

func (d *navState) runtimeTagMode() sidebar.RuntimeTagMode {
	if !d.prefs.ShowRuntimeTag() {
		return sidebar.RuntimeTagHidden
	}
	return sidebar.RuntimeTagHover
}

func (d *navState) worktreeMenuState(id string) *menu.ActionMenuState {
	if d.worktreeMenus == nil {
		d.worktreeMenus = make(map[string]*menu.ActionMenuState)
	}
	st := d.worktreeMenus[id]
	if st == nil {
		st = new(menu.ActionMenuState)
		d.worktreeMenus[id] = st
	}
	return st
}

func (d *navState) sessionMenuState(id string) *menu.ActionMenuState {
	if d.sessionMenus == nil {
		d.sessionMenus = make(map[string]*menu.ActionMenuState)
	}
	st := d.sessionMenus[id]
	if st == nil {
		st = new(menu.ActionMenuState)
		d.sessionMenus[id] = st
	}
	return st
}

func (d *navState) reveal(id string) {
	d.revealID = id
	d.revealSeq++
}

func (d *navState) seedData(locale string) {
	d.projects = initialProjects(locale)
	d.worktreeMeta = initialWorktreeMeta()
	d.sessionMeta = initialSessionMeta(locale)
	d.archivedRecords = initialArchivedRecords(locale)
	d.archivedOrder = 100
	d.archivedVersion++
	d.selectedID = "wb-sess-shell"
}

func initialProjects(locale string) []sidebar.WorkspaceProject {
	return []sidebar.WorkspaceProject{
		{
			ID: "wb-proj-ui", Label: "studio-app", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wb-wt-ui-main", Branch: "main", Node: "usw1", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-shell", Title: wbText(locale, "桌面壳层与侧栏装配", "Desktop shell and sidebar wiring"),
							ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeAgent, ActiveWorkers: 2,
							Status: status.SessionStatusOptions{Tone: status.SessionRunning},
						},
						{
							ID: "wb-sess-contrast", Title: wbText(locale, "纯黑主题对比度复核", "OLED contrast verification"),
							ProviderIcon: brands.Gemini(), Runtime: status.RuntimeAgent,
							Status: status.SessionStatusOptions{Tone: status.SessionIdle, Unread: true},
						},
					},
				},
				{
					ID: "wb-wt-ui-nav", Branch: "feat/nav-bar", Node: "L-PC", Expanded: true, ActiveShells: 1,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-review", Title: wbText(locale, "异源审阅与回归检查", "Cross-review and regression check"),
							ProviderIcon: brands.Claude(), Runtime: status.RuntimeAgent, ActiveWorkers: 1,
							Status: status.SessionStatusOptions{Tone: status.SessionWaiting, QueuePaused: true},
						},
						{
							ID: "wb-sess-cli", Title: wbText(locale, "本地构建与单测终端", "Local build and test CLI"),
							ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeCLI,
							Status: status.SessionStatusOptions{Tone: status.SessionHibernated},
						},
					},
				},
				{
					ID: "wb-wt-ui-scroll", Branch: "fix/scroll-clip", Node: "sfo3", Expanded: false,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-clip", Title: wbText(locale, "滚动裁剪与虚拟化边界", "Scroll clip and virtualization edge"),
							ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeAgent,
							Status: status.SessionStatusOptions{Tone: status.SessionRunning},
						},
					},
				},
				{
					ID: "wb-wt-ui-empty", Branch: "chore/sandbox", Node: "usw1", Expanded: false,
				},
			},
		},
		{
			ID: "wb-proj-code", Label: "docs-site", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wb-wt-code-main", Branch: "main", Node: "usw1", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-pty", Title: wbText(locale, "终端会话流重连排查", "Terminal session reconnect check"),
							ProviderIcon: brands.Claude(), Runtime: status.RuntimeAgent,
							Status: status.SessionStatusOptions{Tone: status.SessionError},
						},
						{
							ID: "wb-sess-docs", Title: wbText(locale, "组件指南与示例同步", "Component guide and example sync"),
							ProviderIcon: brands.Gemini(), Runtime: status.RuntimeAgent,
							Status: status.SessionStatusOptions{Tone: status.SessionIdle},
						},
					},
				},
			},
		},
		{
			ID: "wb-proj-notes", Label: wbText(locale, "日常笔记", "Notes"), Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{
					ID: "wb-sess-plan", Title: wbText(locale, "发布前核对清单", "Pre-release checklist"),
					ProviderIcon: brands.Gemini(), Runtime: status.RuntimeAgent,
					Status: status.SessionStatusOptions{Tone: status.SessionIdle},
				},
			},
		},
	}
}

func initialWorktreeMeta() map[string]*worktreeMeta {
	return map[string]*worktreeMeta{
		"wb-wt-ui-main": {
			baseRef: "origin/main", ahead: 1, hasRemote: true, hasUpstream: true,
			node: "usw1", path: "~/workspaces/studio-app",
		},
		"wb-wt-ui-nav": {
			baseRef: "main", ahead: 3, behind: 1, dirtyFiles: 4, unmergedCommits: 3,
			hasRemote: true, hasUpstream: true,
			node: "L-PC", path: "~/worktrees/studio-app/nav-bar",
			activeShells: []string{"zsh"}, prURL: "PR #142",
		},
		"wb-wt-ui-scroll": {
			baseRef: "main", ahead: 2, unmergedCommits: 2, hasRemote: true, hasUpstream: false,
			node: "sfo3", path: "~/worktrees/studio-app/scroll-clip",
		},
		"wb-wt-ui-empty": {
			baseRef: "main", hasRemote: true, hasUpstream: true,
			node: "usw1", path: "~/worktrees/studio-app/sandbox",
		},
		"wb-wt-code-main": {
			baseRef: "origin/main", hasRemote: true, hasUpstream: true,
			node: "usw1", path: "~/workspaces/docs-site",
		},
	}
}

func initialSessionMeta(locale string) map[string]*sessionMeta {
	lblNode := wbText(locale, "节点", "Node")
	lblBranch := wbText(locale, "分支", "Branch")
	lblGit := wbText(locale, "改动", "Git changes")
	lblQueue := wbText(locale, "排队", "Queue")
	return map[string]*sessionMeta{
		"wb-sess-shell": {
			program:       "Codex",
			familyWorkers: 4,
			fields: []sidebar.SessionHoverField{
				{Label: lblNode, Value: "usw1"},
				{Label: lblBranch, Value: "main"},
				{Label: lblGit, Value: wbText(locale, "3 个文件已修改", "3 modified files")},
			},
			workers: []sidebar.SessionHoverWorker{
				{ID: "w-layout", Title: "layout-check", Runtime: status.RuntimeExec, Tone: status.SessionRunning, Detail: wbText(locale, "运行中", "Running")},
				{ID: "w-visual", Title: "visual-capture", Runtime: status.RuntimeExec, Tone: status.SessionRunning, Detail: wbText(locale, "运行中", "Running")},
			},
		},
		"wb-sess-review": {
			program:       "Claude",
			familyWorkers: 2,
			fields: []sidebar.SessionHoverField{
				{Label: lblNode, Value: "L-PC"},
				{Label: lblBranch, Value: "feat/nav-bar"},
				{Label: lblGit, Value: wbText(locale, "4 处未提交改动", "4 uncommitted changes")},
				{Label: lblQueue, Value: wbText(locale, "已暂停 · 2 条待发送", "Paused · 2 queued")},
			},
			workers: []sidebar.SessionHoverWorker{
				{ID: "w-review", Title: "code-reviewer", Runtime: status.RuntimeExec, Tone: status.SessionWaiting, Detail: wbText(locale, "等待确认", "Waiting")},
			},
		},
		"wb-sess-pty": {
			program: "Claude",
			fields: []sidebar.SessionHoverField{
				{Label: lblNode, Value: "usw1"},
				{Label: lblBranch, Value: "main"},
				{Label: lblGit, Value: wbText(locale, "干净", "Clean")},
			},
		},
	}
}

func (d *navState) relabelBuiltins(locale string) {
	prevFresh := initialProjects(d.locale)
	prevProjLabels := make(map[string]string, len(prevFresh))
	for _, p := range prevFresh {
		prevProjLabels[p.ID] = p.Label
	}
	fresh := initialProjects(locale)
	titles := make(map[string]string)
	projLabels := make(map[string]string)
	for _, p := range fresh {
		projLabels[p.ID] = p.Label
		for _, s := range p.Sessions {
			titles[s.ID] = s.Title
		}
		for _, w := range p.Worktrees {
			for _, s := range w.Sessions {
				titles[s.ID] = s.Title
			}
		}
	}
	for pi := range d.projects {
		p := &d.projects[pi]
		if label, ok := projLabels[p.ID]; ok && p.Label == prevProjLabels[p.ID] {
			p.Label = label
		}
		for si := range p.Sessions {
			if title, ok := titles[p.Sessions[si].ID]; ok {
				p.Sessions[si].Title = title
			}
		}
		for wi := range p.Worktrees {
			for si := range p.Worktrees[wi].Sessions {
				if title, ok := titles[p.Worktrees[wi].Sessions[si].ID]; ok {
					p.Worktrees[wi].Sessions[si].Title = title
				}
			}
		}
	}
	d.sessionMeta = initialSessionMeta(locale)
	for i := range d.archivedRecords {
		rec := &d.archivedRecords[i]
		if label, ok := projLabels[rec.entry.ProjectID]; ok {
			rec.entry.ProjectLabel = label
		}
		if rec.zhTitle != "" || rec.enTitle != "" {
			rec.entry.Title = wbText(locale, rec.zhTitle, rec.enTitle)
			rec.session.Title = rec.entry.Title
		} else if title, ok := titles[rec.entry.ID]; ok {
			rec.entry.Title = title
			rec.session.Title = title
		}
		if rec.zhTime != "" || rec.enTime != "" {
			rec.entry.ArchivedAtLabel = wbText(locale, rec.zhTime, rec.enTime)
		}
	}
	d.archivedVersion++
}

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
				Status:       status.SessionStatusOptions{Tone: status.SessionIdle},
			},
			zhTitle: zhTitle,
			enTitle: enTitle,
			zhTime:  zhTime,
			enTime:  enTime,
		}
	}
	return []archivedSessionRecord{
		makeRec("wb-arch-palette-focus", "命令面板焦点回退排查", "Command palette focus return check", "wb-proj-ui", "studio-app", "studio-app", "wb-wt-ui-main", "main", "usw1", "2h", "2h", 40, brands.OpenAI(), status.RuntimeAgent),
		makeRec("wb-arch-split-drag", "分栏最小宽度钳制验证", "Split pane min-width clamp verification", "wb-proj-ui", "studio-app", "studio-app", "wb-wt-ui-nav", "feat/nav-bar", "L-PC", "昨天", "Yesterday", 30, brands.Claude(), status.RuntimeAgent),
		makeRec("wb-arch-stream-eof", "流式 SSE 断线重试日志", "Streaming SSE reconnect logs", "wb-proj-code", "docs-site", "docs-site", "wb-wt-code-main", "main", "usw1", "3d", "3d", 20, brands.Gemini(), status.RuntimeCLI),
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
	for pi := range d.projects {
		p := &d.projects[pi]
		if batch := batches[restoreParentKey{projectID: p.ID}]; len(batch) > 0 {
			slices.Reverse(batch)
			prependWorkspaceSessions(&p.Sessions, batch)
		}
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			if batch := batches[restoreParentKey{projectID: p.ID, worktreeID: w.ID}]; len(batch) > 0 {
				slices.Reverse(batch)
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
	next := slices.DeleteFunc(d.archivedRecords, func(rec archivedSessionRecord) bool {
		return drop[rec.entry.ID]
	})
	if len(next) != len(d.archivedRecords) {
		d.archivedRecords = next
		d.archivedVersion++
	}
}

func (d *navState) ensureWorktreeMeta(wt sidebar.WorkspaceWorktree) *worktreeMeta {
	if d.worktreeMeta == nil {
		d.worktreeMeta = make(map[string]*worktreeMeta)
	}
	if m := d.worktreeMeta[wt.ID]; m != nil {
		return m
	}
	node := wt.Node
	if node == "" {
		node = "usw1"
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
	node, branch := "usw1", "main"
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
	d.projects = slices.Delete(d.projects, idx, idx+1)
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
				ID: wtID, Branch: "main", Node: "usw1", Primary: true, Expanded: true,
				Sessions: []sidebar.WorkspaceSession{
					{
						ID: sessID, Title: title, ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeAgent,
						Status: status.SessionStatusOptions{Tone: status.SessionRunning},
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
			Status: status.SessionStatusOptions{Tone: status.SessionRunning},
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

func (d *navState) expandAllWorktrees() {
	if d.prefs.SectionCollapsed {
		d.prefs.SectionCollapsed = false
		d.notifyPrefsChange()
	}
	for pi := range d.projects {
		d.projects[pi].Expanded = true
		for wi := range d.projects[pi].Worktrees {
			d.projects[pi].Worktrees[wi].Expanded = true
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
	if st := d.archives[id]; st != nil {
		st.Close()
		delete(d.archives, id)
	}
	delete(d.archived, id)
	delete(d.sessionMenus, id)
	delete(d.sessionMeta, id)
}

func (d *navState) removeSessionByID(id string) {
	for pi := range d.projects {
		p := &d.projects[pi]
		if idx := slices.IndexFunc(p.Sessions, func(s sidebar.WorkspaceSession) bool { return s.ID == id }); idx >= 0 {
			d.disposeSessionState(id)
			p.Sessions = slices.Delete(p.Sessions, idx, idx+1)
			if d.selectedID == id {
				d.selectFallback()
			}
			return
		}
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			if idx := slices.IndexFunc(w.Sessions, func(s sidebar.WorkspaceSession) bool { return s.ID == id }); idx >= 0 {
				d.disposeSessionState(id)
				w.Sessions = slices.Delete(w.Sessions, idx, idx+1)
				if d.selectedID == id {
					d.selectFallback()
				}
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
			delete(d.worktreeMenus, w.ID)
			delete(d.worktreeMeta, w.ID)
			p.Worktrees = slices.Delete(p.Worktrees, wi, wi+1)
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

func (d *navState) pruneSettledArchives(locale string) {
	if len(d.archived) == 0 {
		return
	}
	isSettled := func(s sidebar.WorkspaceSession) bool {
		if !d.archived[s.ID] {
			return false
		}
		st := d.archives[s.ID]
		return st == nil || st.Phase() != button.UndoSucceeded || st.Settled()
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
	for pi := range d.projects {
		p := &d.projects[pi]
		p.Sessions = slices.DeleteFunc(p.Sessions, func(s sidebar.WorkspaceSession) bool {
			if isSettled(s) {
				if d.selectedID == s.ID {
					prunedSelected = true
				}
				collect(p, nil, s)
				d.disposeSessionState(s.ID)
				return true
			}
			return false
		})
		for si := range p.Sessions {
			p.Sessions[si].Exiting = d.archived[p.Sessions[si].ID]
		}
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			w.Sessions = slices.DeleteFunc(w.Sessions, func(s sidebar.WorkspaceSession) bool {
				if isSettled(s) {
					if d.selectedID == s.ID {
						prunedSelected = true
					}
					collect(p, w, s)
					d.disposeSessionState(s.ID)
					return true
				}
				return false
			})
			for si := range w.Sessions {
				w.Sessions[si].Exiting = d.archived[w.Sessions[si].ID]
			}
		}
	}
	if len(added) > 0 {
		slices.Reverse(added)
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

func (d *navState) handleWorktreeAction(c *ui.Context, locale, projID, wtID string, action sidebar.WorktreeMenuActionID) (bool, []string) {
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
		if meta.path != "" && c != nil {
			c.Services().WriteClipboard(meta.path)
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

func moveSliceItem[T any](items []T, from, to int) bool {
	if from < 0 || from >= len(items) || to < 0 || to >= len(items) || from == to {
		return false
	}
	item := items[from]
	if from < to {
		copy(items[from:to], items[from+1:to+1])
	} else {
		copy(items[to+1:from+1], items[to:from])
	}
	items[to] = item
	return true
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
		moveSliceItem(d.projects, fromIdx, toIdx)
	}
}

func (d *navState) reorderProject(projectID string, toIndex int) {
	if projectID == "" {
		return
	}
	for i := range d.projects {
		if d.projects[i].ID == projectID {
			moveSliceItem(d.projects, i, toIndex)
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
				moveSliceItem(d.projects[pi].Worktrees, wi, toIndex)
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
						moveSliceItem(d.projects[pi].Worktrees[wi].Sessions, si, toIndex)
						return
					}
				}
				return
			}
			return
		}
		for si := range d.projects[pi].Sessions {
			if d.projects[pi].Sessions[si].ID == sessionID {
				moveSliceItem(d.projects[pi].Sessions, si, toIndex)
				return
			}
		}
		return
	}
}
