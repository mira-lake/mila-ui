package workbench

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/undobutton"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

type worktreeMeta struct {
	baseRef         string
	ahead           int
	behind          int
	changes         []threadpanel.ChangeFile
	stashes         [][]threadpanel.ChangeFile
	gitCommits      []threadpanel.GitCommit
	gitCommitLocale string
	gitCommitSeq    int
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
	notices       notification.State
	bots          []string
	botsCollapsed bool

	projects        []sidebar.WorkspaceProject
	hiddenProjects  map[string]bool
	selectedID      string
	selectedProject string
	selectGen       uint64
	worktreeMeta    map[navParentKey]*worktreeMeta
	sessionMeta     map[string]*sessionMeta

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
	worktreeMenus map[navParentKey]*menu.ActionMenuState
	sessionMenus  map[string]*menu.ActionMenuState
	archives      map[string]*undobutton.State
	archived      map[string]bool

	scroll        *ui.ScrollState
	revealID      string
	revealProject string
	revealSeq     uint64
	revealedSeq   uint64
	nextSeq       int
	locale        string
	initialized   bool
}

func (d *navState) selectID(id string) {
	d.selectedID = id
	d.selectedProject = ""
	d.selectGen++
}

func (d *navState) selectWorktree(key navParentKey) {
	d.selectID(key.worktreeID)
	d.selectedProject = key.projectID
}

func (d *navState) selectedWorktree(projectID, worktreeID string) bool {
	return d.selectedID == worktreeID && d.selectedProject == projectID
}

func (d *navState) applyPrefsChange(next sidebar.WorkspacePrefs) {
	d.prefs = next
	if d.onPrefsChange != nil {
		d.onPrefsChange(next.Clone())
	}
}

func (d *navState) notifyPrefsChange() {
	d.filter.Invalidate()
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
		d.scroll = ui.NewScrollState()
		d.worktreeMenus = make(map[navParentKey]*menu.ActionMenuState)
		d.sessionMenus = make(map[string]*menu.ActionMenuState)
		d.archives = make(map[string]*undobutton.State)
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
	d.notices.DismissAll()
	d.hoverScope.Dismiss()
	if d.filter.ViewMenuOpen {
		d.filter.ViewMenuOpen = false
		d.filter.Invalidate()
	}
	for _, st := range d.worktreeMenus {
		st.Dismiss()
	}
	for _, st := range d.sessionMenus {
		st.Dismiss()
	}
}

func (d *navState) close() {
	d.dismissTransient()
	for _, st := range d.archives {
		if st != nil {
			st.Reset()
		}
	}
	clear(d.archives)
	clear(d.archived)
	clear(d.worktreeMenus)
	clear(d.sessionMenus)
	clear(d.hiddenProjects)
	d.hiddenProjects = nil
	d.worktreeMeta = nil
	d.archivedRecords = nil
	d.archivedCache = nil
}

func (d *navState) runtimeTagMode() sidebar.RuntimeTagMode {
	if !d.prefs.ShowRuntimeTag() {
		return sidebar.RuntimeTagHidden
	}
	return sidebar.RuntimeTagHover
}

func (d *navState) reveal(id string) {
	d.revealInProject("", id)
}

func (d *navState) revealInProject(projectID, id string) {
	d.revealProject = projectID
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
					ID: "wb-wt-ui-main", Branch: "main", Node: "node-west", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-shell", Title: wbText(locale, "桌面壳层与侧栏装配", "Desktop shell and sidebar wiring"),
							ProviderIcon: brands.OpenAI(), Runtime: session.RuntimeAgent, ActiveWorkers: 2,
							Status: sidebar.SessionStatus{Tone: session.Running},
						},
						{
							ID: "wb-sess-contrast", Title: wbText(locale, "纯黑主题对比度复核", "OLED contrast verification"),
							ProviderIcon: brands.Gemini(), Runtime: session.RuntimeAgent,
							Status: sidebar.SessionStatus{Tone: session.Idle, Unread: true},
						},
					},
				},
				{
					ID: "wb-wt-ui-nav", Branch: "feat/nav-bar", Node: "workstation-a", Expanded: true, ActiveShells: 1,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-review", Title: wbText(locale, "异源审阅与回归检查", "Cross-review and regression check"),
							ProviderIcon: brands.Claude(), Runtime: session.RuntimeAgent, ActiveWorkers: 1,
							Status: sidebar.SessionStatus{Tone: session.Waiting, QueuePaused: true},
						},
						{
							ID: "wb-sess-cli", Title: wbText(locale, "本地构建与单测终端", "Local build and test CLI"),
							ProviderIcon: brands.OpenAI(), Runtime: session.RuntimeCLI,
							Status: sidebar.SessionStatus{Tone: session.Hibernated},
						},
					},
				},
				{
					ID: "wb-wt-ui-scroll", Branch: "fix/scroll-clip", Node: "node-east", Expanded: false,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-clip", Title: wbText(locale, "滚动裁剪与虚拟化边界", "Scroll clip and virtualization edge"),
							ProviderIcon: brands.OpenAI(), Runtime: session.RuntimeAgent,
							Status: sidebar.SessionStatus{Tone: session.Running},
						},
					},
				},
				{
					ID: "wb-wt-ui-empty", Branch: "chore/sandbox", Node: "node-west", Expanded: false,
				},
			},
		},
		{
			ID: "wb-proj-code", Label: "docs-site", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wb-wt-code-main", Branch: "main", Node: "node-west", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-pty", Title: wbText(locale, "终端会话流重连排查", "Terminal session reconnect check"),
							ProviderIcon: brands.Claude(), Runtime: session.RuntimeAgent,
							Status: sidebar.SessionStatus{Tone: session.Error},
						},
						{
							ID: "wb-sess-docs", Title: wbText(locale, "组件指南与示例同步", "Component guide and example sync"),
							ProviderIcon: brands.Gemini(), Runtime: session.RuntimeAgent,
							Status: sidebar.SessionStatus{Tone: session.Idle},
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
					ProviderIcon: brands.Gemini(), Runtime: session.RuntimeAgent,
					Status: sidebar.SessionStatus{Tone: session.Idle},
				},
			},
		},
	}
}

func initialWorktreeMeta() map[navParentKey]*worktreeMeta {
	return map[navParentKey]*worktreeMeta{
		{"wb-proj-ui", "wb-wt-ui-main"}: {
			baseRef: "origin/main", ahead: 1, changes: sampleChanges(), hasRemote: true, hasUpstream: true,
			node: "node-west", path: "~/workspaces/studio-app",
		},
		{"wb-proj-ui", "wb-wt-ui-nav"}: {
			baseRef: "main", ahead: 3, behind: 1, changes: sampleChanges(), unmergedCommits: 3,
			hasRemote: true, hasUpstream: true,
			node: "workstation-a", path: "~/worktrees/studio-app/nav-bar",
			activeShells: []string{"zsh"}, prURL: "PR #142",
		},
		{"wb-proj-ui", "wb-wt-ui-scroll"}: {
			baseRef: "main", ahead: 2, unmergedCommits: 2, hasRemote: true, hasUpstream: false,
			node: "node-east", path: "~/worktrees/studio-app/scroll-clip",
		},
		{"wb-proj-ui", "wb-wt-ui-empty"}: {
			baseRef: "main", hasRemote: true, hasUpstream: true,
			node: "node-west", path: "~/worktrees/studio-app/sandbox",
		},
		{"wb-proj-code", "wb-wt-code-main"}: {
			baseRef: "origin/main", hasRemote: true, hasUpstream: true,
			node: "node-west", path: "~/workspaces/docs-site",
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
				{Label: lblNode, Value: "node-west"},
				{Label: lblBranch, Value: "main"},
				{Label: lblGit, Value: wbText(locale, "3 个文件已修改", "3 modified files")},
			},
			workers: []sidebar.SessionHoverWorker{
				{ID: "w-layout", Title: "layout-check", Runtime: session.RuntimeExec, Tone: session.Running, Detail: wbText(locale, "运行中", "Running")},
				{ID: "w-visual", Title: "visual-capture", Runtime: session.RuntimeExec, Tone: session.Running, Detail: wbText(locale, "运行中", "Running")},
			},
		},
		"wb-sess-review": {
			program:       "Claude",
			familyWorkers: 2,
			fields: []sidebar.SessionHoverField{
				{Label: lblNode, Value: "workstation-a"},
				{Label: lblBranch, Value: "feat/nav-bar"},
				{Label: lblGit, Value: wbText(locale, "4 处未提交改动", "4 uncommitted changes")},
				{Label: lblQueue, Value: wbText(locale, "已暂停 · 2 条待发送", "Paused · 2 queued")},
			},
			workers: []sidebar.SessionHoverWorker{
				{ID: "w-review", Title: "code-reviewer", Runtime: session.RuntimeExec, Tone: session.Waiting, Detail: wbText(locale, "等待确认", "Waiting")},
			},
		},
		"wb-sess-pty": {
			program: "Claude",
			fields: []sidebar.SessionHoverField{
				{Label: lblNode, Value: "node-west"},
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
	titles[longSessionID] = longSessionTitle(locale)
	titles[reportSessionID] = reportSessionTitle(locale)
	titles[pagingSessionID] = pagingSessionTitle(locale)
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
