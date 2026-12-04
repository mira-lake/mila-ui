package workbench

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
	"github.com/mira-lake/mila-ui/ui/working"
)

// Host supplies optional host-window controls (return to gallery, theme mode,
// locale, and zoom) so the workbench stays fully decoupled from any gallery
// internals while sharing the active window appearance.
type Host struct {
	OnExit         func()
	AppearanceMode func() theme.AppearanceMode
	OnAppearance   func(theme.AppearanceMode)
	SetLocale      func(string)
	OnResetZoom    func()
	CodeStyle      func() codeblock.CodeStyle
}

// State owns all retained UI and workspace state for one mounted fullscreen
// ADE workbench instance. Always call Close when discarding State.
type State struct {
	closed bool

	// Shell layout & pane visibility.
	navWidth         float32
	toolWidth        float32
	navClosed        bool
	toolClosed       bool
	cardsClosed      bool
	activeInspector  inspectorPane
	narrowPane       split.WorkbenchPane
	showWorktrees    bool
	hideWorktreeNode bool
	hideWorkerBadges bool

	// Workspace tree & metadata.
	projects          []sidebar.WorkspaceProject
	worktrees         map[string]*worktreeMeta
	sessions          map[string]*sessionMeta
	sidebarFilter     string
	sidebarScroll     ui.ScrollState
	treeVersion       uint64
	cachedFilterQuery string
	cachedFilterVer   uint64
	cachedFiltered    []sidebar.WorkspaceProject
	viewMenuOpen      bool
	worktreeMenus     map[string]*menu.ActionMenuState
	worktreeNote      string
	hoverScope        *hovercard.Scope
	nextSessionSeq    int
	nextTurnSeq       int

	// Center tabs (sessions + opened code files).
	tabs          []*centerTab
	activeTabID   string
	lastSessionID string

	// Composer & execution settings.
	providers        []composer.ExecutionProvider
	models           []composer.ExecutionModel
	permissions      []composer.ExecutionPermission
	fastEnabled      bool
	permissionID     string
	focusComposer    bool
	compacting       bool
	cachedCompLocale string
	cachedCompItems  []composer.CompletionItem

	// Right inspector panes.
	infoOverviewOpen bool
	infoChangesOpen  bool
	infoWorkersOpen  bool
	infoScroll       ui.ScrollState
	infoChangesList  list.State
	infoWorkersList  list.State
	fileTreeState    filetree.State
	fileDocs         map[string]workspaceFileDoc
	filePaths        []string
	diffFiles        []*diffFileEntry
	diffByPath       map[string]*diffFileEntry
	activeDiffID     string
	nextAnnSeq       int

	// Rail & top bar widgets.
	headerToolbar    toolbar.State
	notifState       notificationcenter.State
	notifItems       []notificationcenter.Item
	notifLocale      string
	notifInitialized bool
	notifDismissed   map[string]bool
	quotaRailState   quotapool.RailState
	quotaMode        quotapool.DisplayMode
	cachedQuotaLoc   string
	cachedQuotaPools []quotapool.Pool
	quotaSyncSeq     int
	palette          commandpalette.State
	paletteMounted   bool

	// Clock anchor for deterministic relative times.
	anchorTime time.Time
}

const topBarHeight float32 = 40

// New creates a ready-to-render black-box ADE workbench state.
func New() *State {
	diffs := buildInitialDiffFiles()
	docs := buildWorkspaceFileDocs(diffs)
	projects, worktrees, sessions := buildInitialWorkspace()
	providers, models, perms := buildExecutionCatalog()

	wtMenus := make(map[string]*menu.ActionMenuState, len(worktrees))
	for id := range worktrees {
		wtMenus[id] = &menu.ActionMenuState{}
	}
	filePaths := make([]string, 0, len(docs))
	for p := range docs {
		filePaths = append(filePaths, p)
	}
	slices.Sort(filePaths)
	diffByPath := make(map[string]*diffFileEntry, len(diffs))
	for _, df := range diffs {
		diffByPath[df.Path] = df
	}

	s := &State{
		navWidth:         272,
		toolWidth:        396,
		cardsClosed:      true,
		activeInspector:  inspectorDiff,
		narrowPane:       split.WorkbenchConversation,
		showWorktrees:    true,
		projects:         projects,
		worktrees:        worktrees,
		sessions:         sessions,
		worktreeMenus:    wtMenus,
		hoverScope:       &hovercard.Scope{},
		nextSessionSeq:   1,
		nextTurnSeq:      10,
		lastSessionID:    "sess-stream-sse",
		providers:        providers,
		models:           models,
		permissions:      perms,
		permissionID:     "review",
		infoOverviewOpen: true,
		infoChangesOpen:  true,
		infoWorkersOpen:  true,
		fileDocs:         docs,
		filePaths:        filePaths,
		diffFiles:        diffs,
		diffByPath:       diffByPath,
		activeDiffID:     diffs[0].ID,
		nextAnnSeq:       2,
		notifDismissed:   make(map[string]bool),
		anchorTime:       time.Now(),
	}
	s.fileTreeState.Ref = filetree.FileRef{Source: "atlas-engine", Path: "."}
	s.fileTreeState.CWD = "atlas-engine/main"
	s.fileTreeState.Replace(buildFileTreeNodes())

	s.tabs = []*centerTab{
		{ID: "tab:sess-stream-sse", Kind: tabSession, SessionID: "sess-stream-sse", Title: "SSE 多行帧解析与上限保护"},
		{ID: "tab:sess-bench-approval", Kind: tabSession, SessionID: "sess-bench-approval", Title: "高并发帧解码基准压测"},
	}
	s.activeTabID = s.tabs[0].ID
	for _, df := range s.diffFiles {
		s.syncFileAnnotations(df)
	}
	return s
}

// Leave dismisses transient overlays and popups when navigating away from the
// workbench while retaining workspace session data for subsequent re-entry.
func (s *State) Leave() {
	if s == nil || s.closed {
		return
	}
	s.palette.Open = false
	s.notifState.Open = false
	s.viewMenuOpen = false
	s.focusComposer = false
	s.quotaRailState.Dismiss()
	if s.hoverScope != nil {
		s.hoverScope.Close()
	}
	for _, sess := range s.sessions {
		sess.ExecutionUI.Open = false
		if sess.ContextCap != nil {
			sess.ContextCap.Close()
		}
	}
}

// Close releases all retained component states owned by this workbench.
func (s *State) Close() {
	if s == nil || s.closed {
		return
	}
	s.closed = true
	if s.hoverScope != nil {
		s.hoverScope.Close()
	}
	s.quotaRailState.Close()
	s.headerToolbar.Close()
	for _, sess := range s.sessions {
		if sess.Composer != nil {
			sess.Composer.Close()
		}
		sess.ExecutionUI.Close()
		if sess.ContextCap != nil {
			sess.ContextCap.Close()
		}
		for _, turn := range sess.Turns {
			if turn.ToolGroupState != nil {
				turn.ToolGroupState.Close()
			}
		}
	}
}

func (s *State) activeSession() *sessionMeta {
	for _, tab := range s.tabs {
		if tab.ID == s.activeTabID && tab.Kind == tabSession {
			if sess, ok := s.sessions[tab.SessionID]; ok {
				return sess
			}
		}
	}
	if s.lastSessionID != "" {
		if sess, ok := s.sessions[s.lastSessionID]; ok {
			return sess
		}
	}
	for _, tab := range s.tabs {
		if tab.Kind == tabSession {
			if sess, ok := s.sessions[tab.SessionID]; ok {
				return sess
			}
		}
	}
	if sess, ok := s.sessions["sess-stream-sse"]; ok {
		return sess
	}
	for _, sess := range s.sessions {
		return sess
	}
	return nil
}

func (s *State) activeSessionID() string {
	if sess := s.activeSession(); sess != nil {
		return sess.ID
	}
	return ""
}

func (s *State) findWorkspaceSession(sessionID string) (*sidebar.WorkspaceProject, *sidebar.WorkspaceWorktree, *sidebar.WorkspaceSession) {
	for pi := range s.projects {
		p := &s.projects[pi]
		for wi := range p.Worktrees {
			wt := &p.Worktrees[wi]
			for si := range wt.Sessions {
				if wt.Sessions[si].ID == sessionID {
					return p, wt, &wt.Sessions[si]
				}
			}
		}
		for si := range p.Sessions {
			if p.Sessions[si].ID == sessionID {
				return p, nil, &p.Sessions[si]
			}
		}
	}
	return nil, nil, nil
}

func (s *State) openSession(sessionID string) {
	if _, ok := s.sessions[sessionID]; !ok {
		return
	}
	s.lastSessionID = sessionID
	_, _, ws := s.findWorkspaceSession(sessionID)
	title := sessionID
	if ws != nil {
		if ws.Status.Unread {
			ws.Status.Unread = false
			s.treeVersion++
		}
		title = ws.Title
	}
	tabID := "tab:" + sessionID
	for _, tab := range s.tabs {
		if tab.ID == tabID {
			s.activeTabID = tab.ID
			return
		}
	}
	s.tabs = append(s.tabs, &centerTab{
		ID:        tabID,
		Kind:      tabSession,
		SessionID: sessionID,
		Title:     title,
	})
	s.activeTabID = tabID
}

func (s *State) providerForModel(modelID string) string {
	for _, m := range s.models {
		if m.ID == modelID {
			return m.ProviderID
		}
	}
	if len(s.providers) > 0 {
		return s.providers[0].ID
	}
	return ""
}

func (s *State) openFileTab(filePath string) {
	doc, ok := s.fileDocs[filePath]
	if !ok {
		return
	}
	tabID := "file:" + doc.Path
	for _, tab := range s.tabs {
		if tab.ID == tabID {
			s.activeTabID = tab.ID
			return
		}
	}
	base := doc.Path
	if idx := strings.LastIndexByte(base, '/'); idx >= 0 {
		base = base[idx+1:]
	}
	s.tabs = append(s.tabs, &centerTab{
		ID:        tabID,
		Kind:      tabFile,
		FilePath:  doc.Path,
		Title:     base,
		CodeState: &codeblock.State{},
	})
	s.activeTabID = tabID
}

func (s *State) openDiffFile(fileID string) {
	for _, df := range s.diffFiles {
		if df.ID == fileID || df.Path == fileID {
			s.activeDiffID = df.ID
			s.activeInspector = inspectorDiff
			s.toolClosed = false
			return
		}
	}
}

func (s *State) createNewSession(locale, projectID, worktreeID string) {
	if len(s.projects) == 0 {
		return
	}
	// Resolve target (project, optional worktree) first so sidebar insertion and
	// session metadata always describe the exact same destination.
	var targetProj *sidebar.WorkspaceProject
	var targetWT *sidebar.WorkspaceWorktree
	for pi := range s.projects {
		p := &s.projects[pi]
		if projectID != "" && p.ID != projectID {
			continue
		}
		targetProj = p
		if len(p.Worktrees) > 0 {
			for wi := range p.Worktrees {
				if worktreeID == "" || p.Worktrees[wi].ID == worktreeID {
					targetWT = &p.Worktrees[wi]
					break
				}
			}
			if targetWT == nil {
				targetWT = &p.Worktrees[0]
			}
		}
		break
	}
	if targetProj == nil {
		targetProj = &s.projects[0]
		if len(targetProj.Worktrees) > 0 {
			targetWT = &targetProj.Worktrees[0]
		}
	}

	id := fmt.Sprintf("sess-new-%d", s.nextSessionSeq)
	s.nextSessionSeq++
	title := wbText(locale, fmt.Sprintf("新会话 #%d", s.nextSessionSeq-1), fmt.Sprintf("New Session #%d", s.nextSessionSeq-1))
	wsRow := sidebar.WorkspaceSession{
		ID:           id,
		Title:        title,
		ProviderIcon: brands.Codex(),
		Runtime:      status.RuntimeAgent,
		Status:       status.SessionStatusOptions{Tone: status.SessionIdle},
	}

	resolvedWTID := ""
	branch := ""
	node := "local"
	workDir := targetProj.Label
	if targetWT != nil {
		resolvedWTID = targetWT.ID
		branch = targetWT.Branch
		if targetWT.Node != "" {
			node = targetWT.Node
		}
		if wtMeta, ok := s.worktrees[targetWT.ID]; ok {
			branch = wtMeta.Branch
			node = wtMeta.Node
			workDir = wtMeta.Path
		}
		targetWT.Sessions = append([]sidebar.WorkspaceSession{wsRow}, targetWT.Sessions...)
		if targetWT.Open != nil {
			*targetWT.Open = true
		}
	} else {
		targetProj.Sessions = append([]sidebar.WorkspaceSession{wsRow}, targetProj.Sessions...)
	}
	if targetProj.Open != nil {
		*targetProj.Open = true
	}
	s.treeVersion++

	modelID := "codex-5.4"
	modelLabel := "Codex 5.4"
	effort := "high"
	if cur := s.activeSession(); cur != nil && cur.ModelID != "" {
		modelID = cur.ModelID
		modelLabel = cur.ModelLabel
		if cur.Effort != "" {
			effort = cur.Effort
		}
	}

	s.sessions[id] = &sessionMeta{
		ID:             id,
		ProjectID:      targetProj.ID,
		WorktreeID:     resolvedWTID,
		Branch:         branch,
		Node:           node,
		WorkDir:        workDir,
		ProviderName:   "Codex",
		ProviderIcon:   brands.Codex(),
		Runtime:        status.RuntimeAgent,
		ModelID:        modelID,
		ModelLabel:     modelLabel,
		Effort:         effort,
		UpdatedAgo:     0,
		Execution:      working.ExecutionReady,
		WorkingStatusZ: "新会话已就绪，输入目标开始执行",
		WorkingStatusE: "Ready for instructions",
		TokensUsed:     12000,
		ContextWindow:  256000,
		ContextPct:     "5%",
		Turns: []*conversationTurn{
			{
				ID:            fmt.Sprintf("turn-init-%d", s.nextTurnSeq),
				MdState:       &markdown.State{},
				AssistantMdZh: "新工作区会话已创建。可以直接使用 `@` 引用文件、`/` 触发快捷命令，或从右侧文件树拖拽文件到输入框。",
				AssistantMdEn: "Session ready. Use `@` to reference workspace files, `/` for commands, or drag files from the Files pane into the composer.",
				AssistantMeta: modelLabel,
			},
		},
	}
	s.nextTurnSeq++
	s.openSession(id)
	s.focusComposer = true
}

func (s *State) activeDiff() *diffFileEntry {
	for _, df := range s.diffFiles {
		if df.ID == s.activeDiffID {
			return df
		}
	}
	if len(s.diffFiles) > 0 {
		return s.diffFiles[0]
	}
	return nil
}

func (s *State) syncFileAnnotations(df *diffFileEntry) {
	if df == nil || df.State == nil {
		return
	}
	anns := make([]editor.DiffAnnotation, 0, len(df.Annotations))
	byID := make(map[string]*diffAnnotationEntry, len(df.Annotations))
	for i := range df.Annotations {
		a := &df.Annotations[i]
		byID[a.ID] = a
		anns = append(anns, editor.DiffAnnotation{
			Side:   a.Side,
			Line:   a.Line,
			Height: 58,
			Key:    a.ID,
		})
	}
	df.AnnByID = byID
	df.State.Annotations = anns
}

func (s *State) ensureNotifications(locale string) {
	if s.notifInitialized && s.notifLocale == locale {
		return
	}
	prevRead := make(map[string]bool, len(s.notifItems))
	for _, it := range s.notifItems {
		prevRead[it.ID] = it.Read
	}
	base := buildNotifications(locale)
	items := make([]notificationcenter.Item, 0, len(base))
	for _, it := range base {
		if s.notifDismissed[it.ID] {
			continue
		}
		if r, ok := prevRead[it.ID]; ok {
			it.Read = r
		}
		items = append(items, it)
	}
	s.notifItems = items
	s.notifLocale = locale
	s.notifInitialized = true
	_ = s.notifState.SetItems(items)
}

func registerModShortcut(c *ui.Context, key ui.Key, fn func()) {
	c.OnWindowShortcut(ui.Cmd, key, fn)
	if ui.Ctrl != ui.Cmd {
		c.OnWindowShortcut(ui.Ctrl, key, fn)
	}
}

// View renders the complete full-viewport ADE workbench.
func (s *State) View(c *ui.Context, host Host) {
	if s.closed {
		return
	}
	locale := c.Locale()
	s.ensureNotifications(locale)
	tok := theme.TokensOf(c)
	w, h := c.Size()
	reduced := motion.Reduced(c, false)

	// Workbench-owned window shortcuts (isolated from Gallery chrome).
	registerModShortcut(c, ui.KeyK, func() {
		s.palette.Query = ""
		s.palette.Open = true
	})
	registerModShortcut(c, ui.KeyB, func() {
		s.navClosed = !s.navClosed
	})
	registerModShortcut(c, ui.KeyJ, func() {
		s.toolClosed = !s.toolClosed
	})

	ui.Column(c).Fill().Background(tok.Surface.Canvas).Children(func() {
		s.renderTopBar(c, host, locale, w, reduced)

		shellH := max(float32(0), h-topBarHeight)
		compact := w < 860
		pane := split.WorkbenchAll
		if compact {
			pane = s.narrowPane
			if pane == split.WorkbenchAll {
				pane = split.WorkbenchConversation
			}
		}
		c.Key("workbench-shell")
		ui.Column(c).FillWidth().Height(shellH).MinHeight(0).Clip().Children(func() {
			split.ShellLayout(c, split.ShellLayoutOptions{
				Width:            w,
				NavigationWidth:  &s.navWidth,
				ToolWidth:        &s.toolWidth,
				NavigationClosed: s.navClosed,
				ToolClosed:       s.toolClosed,
				CardsClosed:      s.cardsClosed,
				Pane:             pane,
			}, split.ShellLayoutSlots{
				NavigationRail: func() { s.renderRail(c, locale, compact, reduced) },
				Navigation:     func() { s.renderWorkspaceSidebar(c, locale, reduced) },
				Conversation:   func() { s.renderConversationPane(c, host, locale, reduced) },
				Cards:          func() { s.renderWorkerChainCard(c, locale, reduced) },
				Tool:           func() { s.renderInspectorBody(c, host, locale, reduced) },
				ToolSwitch:     func() { s.renderInspectorSwitch(c, locale, compact) },
			}).FillHeight()
		})

		s.renderCommandPalette(c, host, locale)
	})
}

func (s *State) renderTopBar(c *ui.Context, host Host, locale string, width float32, reduced bool) {
	tok := theme.TokensOf(c)
	sess := s.activeSession()
	projectName := "atlas-engine"
	branchName := ""
	sessionTitle := ""
	if sess != nil {
		if p, _, ws := s.findWorkspaceSession(sess.ID); p != nil {
			projectName = p.Label
			if ws != nil {
				sessionTitle = ws.Title
			}
		}
		branchName = sess.Branch
	}

	barBg := tok.Surface.Canvas
	if tok.Mode == theme.AppearanceLight {
		barBg = tok.Surface.Subtle
	}
	c.Key("workbench-topbar")
	ui.Row(c).FillWidth().Height(topBarHeight).Padding(0, theme.SpaceControl).Gap(theme.SpaceInline).
		AlignItems(ui.Center).Background(barBg).BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
		if host.OnExit != nil {
			c.Key("wb-exit-gallery")
			button.Button(c, wbText(locale, "返回组件库", "Gallery"), button.Options{
				Icon:  icons.ArrowLeft(),
				Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced},
			}).Shrink(0).OnClick(host.OnExit)
			ui.Box(c).Width(1).Height(16).Background(tok.Border.Hairline).Shrink(0)
		}

		// Active project / branch / session breadcrumb.
		ui.Row(c).Gap(6).AlignItems(ui.Center).MinWidth(0).Shrink(1).Children(func() {
			ui.Text(c, projectName).FontSize(tok.Typography.Label).FontWeight(600).
				TextColor(tok.Text.Primary).SingleLine().Shrink(0)
			if branchName != "" {
				ui.Row(c).Gap(4).Padding(2, 6).Radius(tok.Radius.Pill).
					Background(tok.Surface.Inset).Border(1, tok.Border.Hairline).
					AlignItems(ui.Center).Shrink(0).Children(func() {
					ui.Icon(c, icons.GitBranch()).Size(12, 12).TextColor(tok.Text.Tertiary)
					ui.Text(c, branchName).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).
						TextColor(tok.Text.Secondary).SingleLine()
				})
			}
			if sessionTitle != "" && width >= 1040 {
				ui.Text(c, "/").FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).Shrink(0)
				ui.Text(c, sessionTitle).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary).
					SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
			}
		})

		ui.Box(c).Grow(1).MinWidth(8)

		// Action toolbar (command palette + pane toggles).
		navOpen := !s.navClosed
		toolOpen := !s.toolClosed
		cardsOpen := !s.cardsClosed
		var workerBadge *badge.Options
		if sess != nil && len(sess.Workers) > 0 {
			workerBadge = &badge.Options{Count: len(sess.Workers), Tone: badge.BadgeAccent, Size: badge.BadgeSmall}
		}
		groups := []toolbar.Group{
			{
				ID: "wb-commands",
				Items: []toolbar.Item{
					{
						ID:        "wb-palette",
						Label:     wbText(locale, "命令 ⌘K", "Commands ⌘K"),
						Tooltip:   wbText(locale, "打开工作台命令面板 (⌘/Ctrl+K)", "Open Command Palette (⌘/Ctrl+K)"),
						Icon:      icons.Command(),
						ShowLabel: width >= 1120,
						Pinned:    true,
						OnClick: func() {
							s.palette.Query = ""
							s.palette.Open = true
						},
					},
				},
			},
			{
				ID: "wb-panes",
				Items: []toolbar.Item{
					{
						ID:      "wb-toggle-nav",
						Label:   wbText(locale, "工作区侧栏", "Workspace Sidebar"),
						Tooltip: wbText(locale, "切换左侧工作区 (⌘/Ctrl+B)", "Toggle Workspace Sidebar (⌘/Ctrl+B)"),
						Icon:    icons.PanelLeft(),
						Checked: &navOpen,
						OnClick: func() { s.navClosed = !s.navClosed },
					},
					{
						ID:      "wb-toggle-workers",
						Label:   wbText(locale, "活跃工作链", "Worker Chain"),
						Tooltip: wbText(locale, "切换后台协作浮层", "Toggle Worker Chain Card"),
						Icon:    icons.Layers(),
						Badge:   workerBadge,
						Checked: &cardsOpen,
						OnClick: func() { s.cardsClosed = !s.cardsClosed },
					},
					{
						ID:      "wb-toggle-tool",
						Label:   wbText(locale, "检查面板", "Inspector Pane"),
						Tooltip: wbText(locale, "切换右侧检查面板 (⌘/Ctrl+J)", "Toggle Inspector Pane (⌘/Ctrl+J)"),
						Icon:    icons.PanelRight(),
						Checked: &toolOpen,
						OnClick: func() { s.toolClosed = !s.toolClosed },
					},
				},
			},
		}
		tbWidth := float32(156)
		if width >= 1120 {
			tbWidth = 244
		}
		ui.Box(c).Width(tbWidth).Shrink(0).Children(func() {
			c.Key("wb-header-toolbar")
			toolbar.Toolbar(c, &s.headerToolbar, groups, toolbar.Options{
				Label:        wbText(locale, "工作台操作栏", "Workbench Actions"),
				Size:         button.Small,
				Align:        toolbar.AlignEnd,
				Width:        tbWidth,
				ReduceMotion: reduced,
			})
		})

		// Optional host zoom / locale / theme controls.
		if host.OnResetZoom != nil {
			if z := c.Zoom(); z < 0.999 || z > 1.001 {
				pct := int(z*100 + 0.5)
				c.Key("wb-zoom-badge")
				button.Button(c, fmt.Sprintf("%d%%", pct), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: true},
				}).Shrink(0).OnClick(host.OnResetZoom)
			}
		}
		if host.SetLocale != nil {
			nextTag := "en"
			nextLabel := "EN"
			if isEnglish(locale) {
				nextTag = "zh-Hans"
				nextLabel = "中"
			}
			c.Key("wb-locale-toggle")
			button.Button(c, nextLabel, button.Options{
				Icon:  icons.Languages(),
				Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced},
			}).Shrink(0).Tooltip(wbText(locale, "切换英文", "Switch to Chinese")).OnClick(func() {
				host.SetLocale(nextTag)
			})
		}
		if host.AppearanceMode != nil && host.OnAppearance != nil {
			mode := host.AppearanceMode()
			choices := []segmented.SegmentOption{
				{ID: string(theme.AppearanceLight), Label: wbText(locale, "浅色", "Light"), Icon: icons.Sun()},
				{ID: string(theme.AppearanceDark), Label: wbText(locale, "深色", "Dark"), Icon: icons.Moon()},
				{ID: string(theme.AppearanceBlack), Label: wbText(locale, "纯黑", "OLED"), Icon: icons.Eclipse()},
			}
			c.Key("wb-theme-switch")
			segmented.Segmented(c, &mode, choices, segmented.Options{
				Label:        wbText(locale, "外观模式", "Appearance"),
				Size:         button.Small,
				IconOnly:     true,
				ReduceMotion: reduced,
				OnChange:     func(id string) { host.OnAppearance(theme.AppearanceMode(id)) },
			}).Shrink(0)
		}
	})
}
